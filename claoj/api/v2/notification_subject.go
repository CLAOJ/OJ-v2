package v2

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// shownNotifications selects the caller's notifications without announcements that
// are too old and without what the caller may not open now.
func shownNotifications(c *gin.Context, userID uint) (*gorm.DB, error) {
	now := time.Now()
	query := db.DB.Model(&models.Notification{}).Where("notification.user_id = ?", userID).
		Where("NOT (notification.title IN ? AND notification.created_at < ?)", models.AnnouncementTitles, now.Add(-models.AnnouncementLife))
	// Only the rules that this person needs, as the count is read often.
	var kinds []string
	if err := db.DB.Model(&models.NotificationSubject{}).Where("user_id = ?", userID).Distinct().Pluck("kind", &kinds).Error; err != nil {
		return nil, err
	}
	for _, kind := range kinds {
		open, args := subjectOpen(c, kind, now)
		if open == "" {
			continue
		}
		query = query.Where("NOT EXISTS (SELECT 1 FROM notification_subject s WHERE s.notification_id = notification.id AND s.user_id = ? AND s.kind = ? AND NOT ("+open+"))",
			append([]any{userID, kind}, args...)...)
	}
	return query, nil
}

// postOpen is the condition for reading a post whose table is called t.
func postOpen(c *gin.Context, t string, now time.Time) (string, []any) {
	open, args := t+".visible = ? AND "+t+".publish_on <= ?", []any{true, now}
	if !auth.HasPerm(c, "judge.edit_all_post") {
		profileID, _ := auth.CurrentProfileID(c)
		open += " AND (" + t + ".organization_id IS NULL OR EXISTS (SELECT 1 FROM judge_profile_organizations m WHERE m.organization_id = " + t + ".organization_id AND m.profile_id = ?))"
		args = append(args, profileID)
	}
	return open, args
}

// commentsOf are the comments r that a notification s of a kind is about.
func commentsOf(kind string, profileID uint) (string, []any) {
	const between = "r.id BETWEEN s.first_id AND s.last_id AND r.hidden = ? AND r.author_id <> ? AND "
	args := []any{false, profileID}
	if kind == models.SubjectComment {
		return between + "r.parent_id = s.subject_id", args
	}
	// Without those that the person was told of as replies.
	return between + "r.page = CONCAT('b:', s.subject_id) AND NOT EXISTS (SELECT 1 FROM notification_subject q WHERE q.kind = ? AND q.subject_id = r.parent_id AND q.user_id = s.user_id AND r.id BETWEEN q.first_id AND q.last_id)",
		append(args, models.SubjectComment)
}

// subjectOpen is the condition on notification_subject s for showing a notification.
func subjectOpen(c *gin.Context, kind string, now time.Time) (string, []any) {
	switch kind {
	case models.SubjectContest:
		visible, args := auth.VisibleContestFilterFor(c, "nc")
		return "EXISTS (SELECT 1 FROM judge_contest nc WHERE nc.id = s.subject_id AND " + visible + ")", args
	case models.SubjectPost:
		open, args := postOpen(c, "np", now)
		return "EXISTS (SELECT 1 FROM judge_blogpost np WHERE np.id = s.subject_id AND " + open + ")", args
	case models.SubjectUpdate:
		return "EXISTS (SELECT 1 FROM site_update su WHERE su.id = s.subject_id AND su.published_at IS NOT NULL)", nil
	case models.SubjectInvitation:
		return "EXISTS (SELECT 1 FROM organization_invitation i WHERE i.id = s.subject_id AND i.state = ? AND i.expires_at > ?)", []any{models.InvitationWaiting, now}
	case models.SubjectComment, models.SubjectPostComments:
		profileID, _ := auth.CurrentProfileID(c)
		some, args := commentsOf(kind, profileID)
		sql := "EXISTS (SELECT 1 FROM judge_comment r WHERE " + some + ") AND "
		post, postArgs := postOpen(c, "np", now)
		if kind == models.SubjectPostComments {
			return sql + "EXISTS (SELECT 1 FROM judge_blogpost np WHERE np.id = s.subject_id AND " + post + ")", append(args, postArgs...)
		}
		page, pageArgs := commentPageVisible(c, false)
		sql += "EXISTS (SELECT 1 FROM judge_comment WHERE judge_comment.id = s.subject_id AND judge_comment.hidden = ? AND " + page +
			" AND (judge_comment.page NOT LIKE 'b:%' OR EXISTS (SELECT 1 FROM judge_blogpost np WHERE np.id = CAST(SUBSTR(judge_comment.page, 3) AS UNSIGNED) AND " + post + ")))"
		return sql, append(append(append(args, false), pageArgs...), postArgs...)
	}
	return "", nil
}

// offers are the notifications with a button to register.
var offers = []string{"@ratedContest", "@organizationContest"}

// nameSubjects puts into notifications what their subjects are called now, and how
// many comments a merged one stands for.
func nameSubjects(c *gin.Context, rows []models.Notification) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]uint, len(rows))
	for i, n := range rows {
		ids[i] = n.ID
	}
	var subjects []models.NotificationSubject
	if err := db.DB.Where("notification_id IN ?", ids).Find(&subjects).Error; err != nil || len(subjects) == 0 {
		return err
	}
	of, byKind := map[uint]models.NotificationSubject{}, map[string][]uint{}
	for _, s := range subjects {
		of[s.NotificationID] = s
		byKind[s.Kind] = append(byKind[s.Kind], s.SubjectID)
	}
	profileID, _ := auth.CurrentProfileID(c)
	values := map[string]map[uint]map[string]any{} // by kind and subject
	put := func(kind string, id uint, v map[string]any) {
		if values[kind] == nil {
			values[kind] = map[uint]map[string]any{}
		}
		values[kind][id] = v
	}
	if ids := byKind[models.SubjectContest]; len(ids) > 0 {
		var contests []struct {
			ID                 uint
			Name               string
			StartTime, EndTime time.Time
			TimeLimit          int64
			Registered         bool
		}
		if err := db.DB.Model(&models.Contest{}).Select("id, name, start_time, end_time, COALESCE(time_limit, 0) AS time_limit, EXISTS (SELECT 1 FROM contest_registration r WHERE r.contest_id = judge_contest.id AND r.profile_id = ?) AS registered", profileID).
			Where("id IN ?", ids).Scan(&contests).Error; err != nil {
			return err
		}
		for _, x := range contests {
			put(models.SubjectContest, x.ID, map[string]any{"name": x.Name, "start": x.StartTime, "end": x.EndTime, "limit": x.TimeLimit, "registered": x.Registered, "open": x.StartTime.After(time.Now())})
		}
	}
	if ids := append(byKind[models.SubjectPost], byKind[models.SubjectPostComments]...); len(ids) > 0 {
		var posts []models.BlogPost
		if err := db.DB.Select("id", "title").Where("id IN ?", ids).Find(&posts).Error; err != nil {
			return err
		}
		for _, p := range posts {
			put(models.SubjectPost, p.ID, map[string]any{"name": p.Title})
			put(models.SubjectPostComments, p.ID, map[string]any{"name": p.Title})
		}
	}
	if ids := byKind[models.SubjectUpdate]; len(ids) > 0 {
		var updates []models.SiteUpdate
		if err := db.DB.Select("id", "title_vi", "title_en").Where("id IN ?", ids).Find(&updates).Error; err != nil {
			return err
		}
		for _, u := range updates {
			put(models.SubjectUpdate, u.ID, map[string]any{"nameVi": u.TitleVi, "nameEn": u.TitleEn})
		}
	}
	merged, err := mergedComments(byKind, ids, profileID)
	if err != nil {
		return err
	}
	for i := range rows {
		s, ok := of[rows[i].ID]
		if !ok {
			continue
		}
		params := map[string]any{}
		if err := json.Unmarshal([]byte(rows[i].Message), &params); err != nil || params == nil {
			params = map[string]any{}
		}
		for key, v := range values[s.Kind][s.SubjectID] {
			_, used := params[key]
			switch {
			case rows[i].Title == "@contestMoved" && slices.Contains([]string{"start", "end", "limit"}, key): // the times are the news
			case used, slices.Contains(offers, rows[i].Title), s.Kind == models.SubjectPostComments:
				params[key] = v
			}
		}
		if m, ok := merged[s.NotificationID]; ok {
			params["user"], params["count"] = m.user, m.N
			if s.Kind == models.SubjectComment {
				params["name"] = m.name
			}
			link, _, _ := strings.Cut(rows[i].Link, "#")
			rows[i].Link = link + "#comment-" + strconv.FormatUint(uint64(m.First), 10)
		}
		message, err := json.Marshal(params)
		if err != nil {
			return err
		}
		rows[i].Message = string(message)
	}
	return nil
}

type mergedComment struct {
	ID, SubjectID, N, First, Latest uint
	user, name                      string
}

// mergedComments works out what the notifications ids about comments stand for, with
// the same few queries for any number of them.
func mergedComments(byKind map[string][]uint, ids []uint, profileID uint) (map[uint]*mergedComment, error) {
	out := map[uint]*mergedComment{}
	var latest []uint
	for _, kind := range []string{models.SubjectComment, models.SubjectPostComments} {
		if len(byKind[kind]) == 0 {
			continue
		}
		some, args := commentsOf(kind, profileID)
		var rows []*mergedComment
		if err := db.DB.Table("notification_subject s").Select("s.notification_id AS id, s.subject_id, COUNT(*) AS n, MIN(r.id) AS first, MAX(r.id) AS latest").
			Joins("JOIN judge_comment r ON "+some, args...).Where("s.notification_id IN ? AND s.kind = ?", ids, kind).
			Group("s.notification_id, s.subject_id").Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, m := range rows {
			out[m.ID] = m
			latest = append(latest, m.Latest)
		}
	}
	if len(out) == 0 {
		return out, nil
	}
	var authors []struct {
		ID       uint
		Username string
	}
	if err := db.DB.Table("judge_comment r").Select("r.id, u.username").Joins("JOIN judge_profile p ON p.id = r.author_id").Joins("JOIN auth_user u ON u.id = p.user_id").
		Where("r.id IN ?", latest).Scan(&authors).Error; err != nil {
		return nil, err
	}
	users := map[uint]string{}
	for _, a := range authors {
		users[a.ID] = a.Username
	}
	pages := map[uint]string{}
	if parents := byKind[models.SubjectComment]; len(parents) > 0 {
		var comments []models.Comment
		if err := db.DB.Select("id", "page").Where("id IN ?", parents).Find(&comments).Error; err != nil {
			return nil, err
		}
		for _, c := range comments {
			pages[c.ID] = c.Page
		}
	}
	names, err := commentPageNames(pages)
	if err != nil {
		return nil, err
	}
	for _, m := range out {
		m.user, m.name = users[m.Latest], names[pages[m.SubjectID]]
	}
	return out, nil
}

// commentPageNames is what the pages of comments are called, by their key.
func commentPageNames(pages map[uint]string) (map[string]string, error) {
	names, keys := map[string]string{}, map[string][]string{}
	for _, page := range pages {
		kind, key, _ := strings.Cut(page, ":")
		names[page] = key
		keys[kind] = append(keys[kind], key)
	}
	for kind, from := range map[string][3]string{
		"p": {"judge_problem", "code", "name"}, "s": {"judge_problem", "code", "name"}, "c": {"judge_contest", "key", "name"},
		"b": {"judge_blogpost", "id", "title"}, "l": {"lesson", "id", "title"},
	} {
		if len(keys[kind]) == 0 {
			continue
		}
		var rows []struct{ Code, Name string }
		if err := db.DB.Table(from[0]).Select("`"+from[1]+"` AS code, "+from[2]+" AS name").Where("`"+from[1]+"` IN ?", keys[kind]).Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			names[kind+":"+r.Code] = r.Name
		}
	}
	return names, nil
}
