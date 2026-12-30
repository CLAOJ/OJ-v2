package v2

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

// ============================================================
// EXAM LIBRARY: SUGGESTIONS FROM PROBLEM NAMES
//
// Worked out on every request from the problems the editor may see. Confirming
// one is an ordinary save of an exam; only dismissals are stored.
// ============================================================

type examSuggestionProblem struct {
	ProblemID uint   `json:"problem_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Day       int    `json:"day"`
}

type examSuggestionTarget struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	IsPublic bool   `json:"is_public"`
}

type examSuggestionOut struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// null and 0 are what the names do not tell.
	CategoryID *uint                   `json:"category_id"`
	Year       *int                    `json:"year"`
	Scope      string                  `json:"scope"`
	Place      string                  `json:"place"`
	Problems   []examSuggestionProblem `json:"problems"`
	// The exam to add the problems to; null suggests a new one.
	Exam *examSuggestionTarget `json:"exam"`
}

// examSuggestions works out the suggestions for the caller. exams holds every
// exam by id.
func examSuggestions(c *gin.Context) (suggestions []exam.Suggestion, unmatched []exam.Problem, exams map[uint]models.Exam, err error) {
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	var rows []struct {
		ID         uint
		Code, Name string
		GroupName  string
	}
	if err = db.DB.Table("judge_problem").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, judge_problemgroup.full_name AS group_name").
		Joins("LEFT JOIN judge_problemgroup ON judge_problemgroup.id = judge_problem.group_id").
		Where(visSQL, visArgs...).Order("judge_problem.id").Scan(&rows).Error; err != nil {
		return
	}
	var placed []models.ExamProblem
	if err = db.DB.Select("exam_id, problem_id").Order("exam_id").Find(&placed).Error; err != nil {
		return
	}
	var list []models.Exam
	if err = db.DB.Select("id, name, is_public").Find(&list).Error; err != nil {
		return
	}
	names := map[uint]string{}
	exams = map[uint]models.Exam{}
	for _, e := range list {
		names[e.ID], exams[e.ID] = e.Name, e
	}
	in := map[uint][]uint{}
	for _, p := range placed {
		in[p.ProblemID] = append(in[p.ProblemID], p.ExamID)
	}
	problems := make([]exam.Problem, len(rows))
	for i, r := range rows {
		problems[i] = exam.Problem{ID: r.ID, Code: r.Code, Name: r.Name, Group: r.GroupName, ExamIDs: in[r.ID]}
	}
	suggestions, unmatched = exam.Suggest(problems, names)
	return
}

// AdminExamSuggestions - GET /api/admin/exam-suggestions
func AdminExamSuggestions(c *gin.Context) {
	suggestions, rest, exams, err := examSuggestions(c)
	var dismissals []models.ExamSuggestionDismissal
	if err == nil {
		err = db.DB.Find(&dismissals).Error
	}
	categories, places, choicesErr := examChoices()
	if err == nil {
		err = choicesErr
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	categoryIDs := map[string]uint{}
	for _, cat := range categories {
		categoryIDs[cat.Slug] = cat.ID
	}
	dismissed := map[string][]string{}
	for _, d := range dismissals {
		dismissed[d.SuggestionKey] = strings.Split(d.ProblemIDs, ",")
	}

	open, closed := []examSuggestionOut{}, []examSuggestionOut{}
	for _, s := range suggestions {
		row := examSuggestionOut{Key: s.Key, Name: s.Name, Place: s.Place, Problems: []examSuggestionProblem{}}
		if id, ok := categoryIDs[s.Category]; ok {
			row.CategoryID = &id
		}
		if s.Year != 0 {
			row.Year = &s.Year
		}
		if s.Place != "" {
			row.Scope = "province"
		} else if s.National {
			row.Scope = "national"
		}
		if e, ok := exams[s.ExamID]; ok {
			row.Exam = &examSuggestionTarget{e.ID, e.Name, e.IsPublic}
		}
		ids, isClosed := dismissed[s.Key]
		for _, p := range s.Problems {
			row.Problems = append(row.Problems, examSuggestionProblem{p.ID, p.Code, p.Name, p.Day})
			isClosed = isClosed && slices.Contains(ids, strconv.FormatUint(uint64(p.ID), 10))
		}
		if isClosed {
			closed = append(closed, row)
		} else {
			open = append(open, row)
		}
	}
	unmatched := []gin.H{}
	for _, p := range rest {
		unmatched = append(unmatched, gin.H{"problem_id": p.ID, "code": p.Code, "name": p.Name, "group": p.Group})
	}
	c.JSON(http.StatusOK, gin.H{"data": open, "dismissed": closed, "unmatched": unmatched,
		"categories": categories, "places": places})
}

func bindSuggestionKey(c *gin.Context) (string, bool) {
	var req struct {
		Key string `json:"key" binding:"required,max=64"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("key is required"))
		return "", false
	}
	return req.Key, true
}

// AdminExamSuggestionDismiss - POST /api/admin/exam-suggestions/dismiss
func AdminExamSuggestionDismiss(c *gin.Context) {
	key, ok := bindSuggestionKey(c)
	if !ok {
		return
	}
	suggestions, _, _, err := examSuggestions(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	i := slices.IndexFunc(suggestions, func(s exam.Suggestion) bool { return s.Key == key })
	if i < 0 {
		c.JSON(http.StatusNotFound, apiUserError("suggestion not found"))
		return
	}
	ids := make([]string, len(suggestions[i].Problems))
	for j, p := range suggestions[i].Problems {
		ids[j] = strconv.FormatUint(uint64(p.ID), 10)
	}
	row := models.ExamSuggestionDismissal{SuggestionKey: key, ProblemIDs: strings.Join(ids, ","), CreatedAt: time.Now()}
	if err := db.DB.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "suggestion dismissed"})
}

// AdminExamSuggestionRestore - POST /api/admin/exam-suggestions/restore
func AdminExamSuggestionRestore(c *gin.Context) {
	key, ok := bindSuggestionKey(c)
	if !ok {
		return
	}
	if err := db.DB.Where("suggestion_key = ?", key).Delete(&models.ExamSuggestionDismissal{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "suggestion restored"})
}
