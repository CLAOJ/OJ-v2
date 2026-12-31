package v2

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// LEARNING TRACKS (lessons picked for an exam or a topic)
// ============================================================

// lessonBases loads the prerequisites: lesson id -> ids of the lessons it needs.
func lessonBases(tx *gorm.DB) (map[uint][]uint, error) {
	var rows []models.LessonRequirement
	if err := tx.Order("lesson_id, requires_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	bases := map[uint][]uint{}
	for _, r := range rows {
		bases[r.LessonID] = append(bases[r.LessonID], r.RequiresID)
	}
	return bases, nil
}

type lessonTrackItemOut struct {
	Slug  string `json:"slug"`
	Level int    `json:"level"`
}

type lessonTrackOut struct {
	Slug    string               `json:"slug"`
	Course  string               `json:"course"`
	Title   string               `json:"title"`
	Summary string               `json:"summary"`
	Note    string               `json:"note"`
	Kind    string               `json:"kind"`
	After   *string              `json:"after"`
	Items   []lessonTrackItemOut `json:"items"`
}

// LessonTracks - GET /api/lesson-tracks. The published tracks of every published
// course. A draft lesson is left out, and what it needs passes to the lessons
// above it.
func LessonTracks(c *gin.Context) {
	var tracks []models.LessonTrack
	var items []models.LessonTrackItem
	var courses []models.LessonCourse
	var lessons []struct {
		ID       uint
		Slug     string
		IsPublic bool
		CourseID uint
	}
	var bases map[uint][]uint
	// One snapshot: a track unpublished between the reads must not show its new lessons.
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("is_public = ?", true).Find(&courses).Error; err != nil {
			return err
		}
		if err := tx.Where("is_public = ? AND course_id IN (SELECT id FROM lesson_course WHERE is_public = ?)", true, true).
			Order("position, id").Find(&tracks).Error; err != nil {
			return err
		}
		if err := tx.Find(&items).Error; err != nil {
			return err
		}
		if err := tx.Table("lesson").Select("lesson.id, lesson.slug, lesson.is_public, lesson_stage.course_id").
			Joins("JOIN lesson_stage ON lesson_stage.id = lesson.stage_id").
			Joins("JOIN lesson_course ON lesson_course.id = lesson_stage.course_id AND lesson_course.is_public = ?", true).
			Order("lesson_stage.course_id, lesson_stage.position, lesson_stage.id, lesson.position, lesson.id").
			Scan(&lessons).Error; err != nil {
			return err
		}
		var err error
		bases, err = lessonBases(tx)
		return err
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	slugs := map[uint]string{}   // published lessons
	reached := map[uint]string{} // last published lesson of the course up to and including each one
	last := ""
	for i, l := range lessons {
		if i > 0 && l.CourseID != lessons[i-1].CourseID {
			last = ""
		}
		if l.IsPublic {
			slugs[l.ID], last = l.Slug, l.Slug
		}
		reached[l.ID] = last
	}
	requires := map[string][]string{}
	for id, slug := range slugs {
		seen := map[uint]bool{id: true}
		var walk func(uint)
		walk = func(of uint) {
			for _, base := range bases[of] {
				if seen[base] {
					continue
				}
				seen[base] = true
				if s, ok := slugs[base]; ok {
					requires[slug] = append(requires[slug], s)
				} else {
					walk(base)
				}
			}
		}
		walk(id)
	}

	levels := map[uint]map[uint]int{} // track id -> lesson id -> level
	for _, it := range items {
		if levels[it.TrackID] == nil {
			levels[it.TrackID] = map[uint]int{}
		}
		levels[it.TrackID][it.LessonID] = it.Level
	}
	courseSlugs := map[uint]string{}
	for _, course := range courses {
		courseSlugs[course.ID] = course.Slug
	}
	out := []lessonTrackOut{}
	for _, t := range tracks {
		track := lessonTrackOut{Slug: t.Slug, Course: courseSlugs[t.CourseID], Title: t.Title, Summary: t.Summary, Note: t.Note, Kind: t.Kind, Items: []lessonTrackItemOut{}}
		if t.AfterLessonID != nil {
			if s := reached[*t.AfterLessonID]; s != "" {
				track.After = &s
			}
		}
		opens := false
		for _, l := range lessons {
			if level := levels[t.ID][l.ID]; l.IsPublic && level > 0 {
				track.Items = append(track.Items, lessonTrackItemOut{l.Slug, level})
				opens = opens || level == 1
			}
		}
		// The page opens on level 1; with every lesson of it unpublished there is
		// nothing to show.
		if opens {
			out = append(out, track)
		}
	}
	c.JSON(http.StatusOK, gin.H{"tracks": out, "requires": requires})
}

type lessonTrackItemInput struct {
	LessonID uint `json:"lesson_id"`
	Level    int  `json:"level"`
}

type lessonTrackInput struct {
	CourseID      uint                   `json:"course_id"` // read on create only
	Slug          string                 `json:"slug"`
	Title         string                 `json:"title"`
	Summary       string                 `json:"summary"`
	Note          string                 `json:"note"`
	Kind          string                 `json:"kind"`
	AfterLessonID *uint                  `json:"after_lesson_id"`
	Position      int                    `json:"position"`
	IsPublic      bool                   `json:"is_public"`
	Version       int                    `json:"version"`
	Items         []lessonTrackItemInput `json:"items"`
}

func bindLessonTrack(c *gin.Context) (lessonTrackInput, bool) {
	var req lessonTrackInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return req, false
	}
	req.Title = strings.TrimSpace(req.Title)
	msg := ""
	switch {
	case len(req.Slug) > 100 || !lessonSlugRe.MatchString(req.Slug):
		msg = "slug must be at most 100 characters of a-z, 0-9 and single hyphens between them"
	case req.Title == "" || utf8.RuneCountInString(req.Title) > 150:
		msg = "title is required (max 150 characters)"
	case utf8.RuneCountInString(req.Summary) > 300:
		msg = "summary must be at most 300 characters"
	case len(req.Note) > 65535: // a TEXT column, limited in bytes
		msg = "note is too long"
	case req.Kind != "exam" && req.Kind != "topic":
		msg = "kind must be exam or topic"
	case req.IsPublic && !slices.ContainsFunc(req.Items, func(it lessonTrackItemInput) bool { return it.Level == 1 }):
		msg = "a published track needs a lesson at level 1"
	}
	seen := map[uint]bool{}
	for _, it := range req.Items {
		if seen[it.LessonID] {
			msg = "a lesson is listed twice"
		}
		if it.Level < 1 || it.Level > 3 {
			msg = "level must be 1, 2 or 3"
		}
		seen[it.LessonID] = true
	}
	if msg != "" {
		c.JSON(http.StatusBadRequest, apiUserError(msg))
		return req, false
	}
	return req, true
}

// checkLessonsExist refuses an id that is no lesson of the course, and locks the lessons so
// none is deleted before the caller's rows refer to it. ids must be distinct.
func checkLessonsExist(tx *gorm.DB, courseID uint, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	var found []uint
	if err := tx.Model(&models.Lesson{}).Clauses(forUpdate).
		Where("id IN ? AND stage_id IN (SELECT id FROM lesson_stage WHERE course_id = ?)", ids, courseID).Order("id").Pluck("id", &found).Error; err != nil {
		return err
	}
	if len(found) != len(ids) {
		return refuse(http.StatusBadRequest, "lesson not found")
	}
	return nil
}

// saveLessonTrackItems replaces a track's lessons.
func saveLessonTrackItems(tx *gorm.DB, courseID, trackID uint, req lessonTrackInput) error {
	ids := make([]uint, len(req.Items))
	rows := make([]models.LessonTrackItem, len(req.Items))
	for i, it := range req.Items {
		ids[i] = it.LessonID
		rows[i] = models.LessonTrackItem{TrackID: trackID, LessonID: it.LessonID, Level: it.Level}
	}
	if err := checkLessonsExist(tx, courseID, ids); err != nil {
		return err
	}
	if req.AfterLessonID != nil {
		if err := checkLessonsExist(tx, courseID, []uint{*req.AfterLessonID}); err != nil {
			return err
		}
	}
	if err := tx.Where("track_id = ?", trackID).Delete(&models.LessonTrackItem{}).Error; err != nil || len(rows) == 0 {
		return err
	}
	return tx.Create(&rows).Error
}

// AdminLessonTrackList - GET /api/admin/lesson-tracks?course=<id>
func AdminLessonTrackList(c *gin.Context) {
	courseID, ok := adminCourseID(c)
	if !ok {
		return
	}
	var tracks []models.LessonTrack
	var items []models.LessonTrackItem
	var requirements []models.LessonRequirement
	err := db.DB.Where("course_id = ?", courseID).Order("position, id").Find(&tracks).Error
	if err == nil {
		err = db.DB.Order("track_id, lesson_id").Find(&items).Error
	}
	if err == nil {
		err = db.DB.Where("lesson_id IN (SELECT lesson.id FROM lesson JOIN lesson_stage ON lesson_stage.id = lesson.stage_id WHERE lesson_stage.course_id = ?)", courseID).
			Order("lesson_id, requires_id").Find(&requirements).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	byTrack := map[uint][]lessonTrackItemInput{}
	for _, it := range items {
		byTrack[it.TrackID] = append(byTrack[it.TrackID], lessonTrackItemInput{it.LessonID, it.Level})
	}
	out := make([]gin.H, len(tracks))
	for i, t := range tracks {
		out[i] = gin.H{
			"id": t.ID, "slug": t.Slug, "title": t.Title, "summary": t.Summary, "note": t.Note, "kind": t.Kind,
			"after_lesson_id": t.AfterLessonID, "position": t.Position, "is_public": t.IsPublic, "version": t.Version,
			"items": append([]lessonTrackItemInput{}, byTrack[t.ID]...),
		}
	}
	requires := make([]gin.H, len(requirements))
	for i, r := range requirements {
		requires[i] = gin.H{"lesson_id": r.LessonID, "requires_id": r.RequiresID}
	}
	c.JSON(http.StatusOK, gin.H{"tracks": out, "requires": requires})
}

// AdminLessonTrackCreate - POST /api/admin/lesson-tracks
func AdminLessonTrackCreate(c *gin.Context) {
	req, ok := bindLessonTrack(c)
	if !ok {
		return
	}
	if req.IsPublic && !auth.GetAccess(c).HasPerm("judge.publish_lesson") {
		c.JSON(http.StatusForbidden, apiUserError("publishing a track needs the publish permission"))
		return
	}
	var track models.LessonTrack
	if !lessonTx(c, func(tx *gorm.DB) error {
		courseID := orFirstCourse(req.CourseID)
		if err := lockCourse(tx, courseID); err != nil {
			return err
		}
		track = models.LessonTrack{CourseID: courseID, Slug: req.Slug, Title: req.Title, Summary: req.Summary, Note: req.Note, Kind: req.Kind,
			AfterLessonID: req.AfterLessonID, Position: req.Position, IsPublic: req.IsPublic, Version: 1}
		if err := tx.Create(&track).Error; err != nil {
			return lessonWriteError(err)
		}
		return saveLessonTrackItems(tx, courseID, track.ID, req)
	}) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": track.ID})
}

// AdminLessonTrackUpdate - PATCH /api/admin/lesson-track/:id. The body is the whole track.
func AdminLessonTrackUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	req, ok := bindLessonTrack(c)
	if !ok {
		return
	}
	canPublish := auth.GetAccess(c).HasPerm("judge.publish_lesson")
	if !lessonTx(c, func(tx *gorm.DB) error {
		var t models.LessonTrack
		if err := lockRow(tx, &t, id, http.StatusNotFound, "track not found"); err != nil {
			return err
		}
		if (t.IsPublic || req.IsPublic) && !canPublish {
			return refuse(http.StatusForbidden, "publishing a track or editing a published one needs the publish permission")
		}
		if t.Version != req.Version {
			return refuse(http.StatusConflict, "this track was changed by someone else; reload it before saving")
		}
		if err := tx.Model(&t).Updates(map[string]any{
			"slug": req.Slug, "title": req.Title, "summary": req.Summary, "note": req.Note, "kind": req.Kind,
			"after_lesson_id": req.AfterLessonID, "position": req.Position, "is_public": req.IsPublic, "version": req.Version + 1,
		}).Error; err != nil {
			return lessonWriteError(err)
		}
		return saveLessonTrackItems(tx, t.CourseID, t.ID, req)
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"version": req.Version + 1})
}

// AdminLessonTrackDelete - DELETE /api/admin/lesson-track/:id
func AdminLessonTrackDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var t models.LessonTrack
		if err := lockRow(tx, &t, id, http.StatusNotFound, "track not found"); err != nil {
			return err
		}
		if t.IsPublic {
			return refuse(http.StatusConflict, "unpublish the track before deleting it")
		}
		if err := tx.Where("track_id = ?", t.ID).Delete(&models.LessonTrackItem{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.LessonCourseEnrollment{}).Where("track_id = ?", t.ID).Update("track_id", nil).Error; err != nil {
			return err
		}
		return tx.Delete(&t).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "track deleted"})
}

// saveLessonRequires replaces the lessons that lessonID needs, refusing a
// cycle. nil keeps what is stored.
func saveLessonRequires(tx *gorm.DB, courseID, lessonID uint, requires []uint) error {
	if requires == nil {
		return nil
	}
	if err := checkLessonsExist(tx, courseID, requires); err != nil {
		return err
	}
	// Locks every row, so two saves cannot close a cycle between them.
	bases, err := lessonBases(tx.Clauses(forUpdate))
	if err != nil {
		return err
	}
	bases[lessonID] = requires
	seen := map[uint]bool{}
	var reaches func(uint) bool
	reaches = func(id uint) bool {
		if seen[id] {
			return false
		}
		seen[id] = true
		return slices.Contains(bases[id], lessonID) || slices.ContainsFunc(bases[id], reaches)
	}
	if reaches(lessonID) {
		return refuse(http.StatusBadRequest, "a lesson cannot need itself, directly or through other lessons")
	}
	if err := tx.Where("lesson_id = ?", lessonID).Delete(&models.LessonRequirement{}).Error; err != nil || len(requires) == 0 {
		return err
	}
	rows := make([]models.LessonRequirement, len(requires))
	for i, id := range requires {
		rows[i] = models.LessonRequirement{LessonID: lessonID, RequiresID: id}
	}
	return tx.Create(&rows).Error
}

// removeLessonFromTracks clears what refers to a lesson about to be deleted.
func removeLessonFromTracks(tx *gorm.DB, lessonID uint) error {
	if err := tx.Where("lesson_id = ? OR requires_id = ?", lessonID, lessonID).Delete(&models.LessonRequirement{}).Error; err != nil {
		return err
	}
	if err := tx.Where("lesson_id = ?", lessonID).Delete(&models.LessonTrackItem{}).Error; err != nil {
		return err
	}
	return tx.Model(&models.LessonTrack{}).Where("after_lesson_id = ?", lessonID).Update("after_lesson_id", nil).Error
}
