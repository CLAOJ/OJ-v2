package contest

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/contest_format"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// apiError creates a standard error response
func apiError(msg string) gin.H {
	return gin.H{"error": msg}
}

// apiList creates a standard list response
func apiList(items interface{}) gin.H {
	return gin.H{"results": items}
}

// parsePagination extracts page and pageSize from query params
func parsePagination(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 50

	if p := c.Query("page"); p != "" {
		if val, err := parseInt(p); err == nil && val > 0 {
			page = val
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if val, err := parseInt(ps); err == nil && val > 0 && val <= 100 {
			pageSize = val
		}
	}
	return
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// tagFilter builds the contest-tag predicate for ?tag=. v1 addresses tags by
// name (/contests/tag/<name>); a numeric value is also accepted as an id.
// Returns an empty condition when no tag is requested.
func tagFilter(raw string) (string, []any) {
	tag := strings.TrimSpace(raw)
	if tag == "" {
		return "", nil
	}
	const sub = "id IN (SELECT judge_contest_tags.contest_id FROM judge_contest_tags " +
		"JOIN judge_contesttag ON judge_contesttag.id = judge_contest_tags.contesttag_id WHERE "
	if id, err := strconv.ParseUint(tag, 10, 64); err == nil {
		return sub + "(judge_contesttag.name = ? OR judge_contesttag.id = ?))", []any{tag, id}
	}
	return sub + "judge_contesttag.name = ?)", []any{tag}
}

// ContestList – GET /api/v2/contests
func ContestList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	search := c.Query("search")

	var contests []models.Contest
	// Use raw SQL to properly handle 'key' reserved word in MariaDB.
	// Restrict to contests the requesting user may see - public contests plus,
	// for authenticated users, the organization-private / private contests they
	// belong to and the contests they run (Django parity:
	// Contest.get_visible_contests). Without this, organization-limited contests
	// leak to every user.
	visExpr, visArgs := auth.ListedContestFilterFor(c, "judge_contest")
	if c.Query("restricted") == "0" { // only what is open to everyone
		visExpr += " AND access_code = '' AND is_private = 0 AND is_organization_private = 0"
	}
	sql := "SELECT * FROM judge_contest WHERE " + visExpr
	args := append([]any{}, visArgs...)

	where := sql
	whereArgs := append([]any{}, visArgs...)
	if search != "" {
		sql += " AND (name LIKE ? OR `key` LIKE ?)"
		args = append(args, "%"+search+"%", "%"+search+"%")
		where += " AND (name LIKE ? OR `key` LIKE ?)"
		whereArgs = append(whereArgs, "%"+search+"%", "%"+search+"%")
	}
	// ?tag= mirrors v1's /contests/tag/<name> page (ContestTagDetail): a tag
	// name, or its numeric id. Keep the visibility predicate above in force -
	// a tag must never widen a contest's audience.
	if tagCond, tagArgs := tagFilter(c.Query("tag")); tagCond != "" {
		sql += " AND " + tagCond
		args = append(args, tagArgs...)
		where += " AND " + tagCond
		whereArgs = append(whereArgs, tagArgs...)
	}

	// The filtered row count, so the client can page past the page-size cap
	// instead of requesting page_size=1000 and silently seeing only the first
	// 100 rows.
	var total int64
	if err := db.DB.Raw("SELECT COUNT(*) FROM ("+where+") AS visible_contests", whereArgs...).
		Scan(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	sql += " ORDER BY start_time DESC, id DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	if err := db.DB.Raw(sql, args...).Scan(&contests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Load tags for all contests
	contestIDs := make([]uint, len(contests))
	for i, ct := range contests {
		contestIDs[i] = ct.ID
	}
	contestTagsMap := make(map[uint][]models.ContestTag)
	if len(contestIDs) > 0 {
		var contestTags []struct {
			ContestID uint              `gorm:"column:contest_id"`
			Tag       models.ContestTag `gorm:"embedded"`
		}
		db.DB.Table("judge_contest_tags").
			Joins("JOIN judge_contesttag ON judge_contesttag.id = judge_contest_tags.contesttag_id").
			Where("judge_contest_tags.contest_id IN ?", contestIDs).
			Select("judge_contest_tags.contest_id, judge_contesttag.*").
			Scan(&contestTags)
		for _, ct := range contestTags {
			contestTagsMap[ct.ContestID] = append(contestTagsMap[ct.ContestID], ct.Tag)
		}
	}

	// Get joined contests for the current user
	// judge_contestparticipation.user_id is a judge_profile.id FK
	joinedKeys := make(map[string]bool)
	left := map[uint]bool{}   // strict contests, for good
	timeUp := map[uint]bool{} // their own time is over
	if profileID, ok := auth.CurrentProfileID(c); ok {
		var joined []string
		db.DB.Table("judge_contestparticipation").
			Joins("JOIN judge_contest ON judge_contest.id = judge_contestparticipation.contest_id").
			Where("judge_contestparticipation.user_id = ?", profileID).
			Pluck("judge_contest.`key`", &joined)
		for _, key := range joined {
			joinedKeys[key] = true
		}
		var gone []uint
		if err := db.DB.Table("contest_participation_state s").
			Joins("JOIN judge_contestparticipation cp ON cp.id = s.participation_id").
			Where("cp.user_id = ? AND cp.virtual = ? AND s.left_at IS NOT NULL AND cp.contest_id IN ?", profileID, models.ParticipationLive, contestIDs).
			Pluck("cp.contest_id", &gone).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		for _, id := range gone {
			left[id] = true
		}
		var live []models.ContestParticipation
		if err := db.DB.Where("user_id = ? AND virtual = ? AND contest_id IN ?", profileID, models.ParticipationLive, contestIDs).
			Find(&live).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		for i := range contests {
			for j := range live {
				if live[j].ContestID == contests[i].ID {
					timeUp[live[j].ContestID] = !time.Now().Before(auth.ParticipationEnd(&contests[i], &live[j]))
				}
			}
		}
	}

	// Registrations for upcoming contests: the caller's and the counts.
	ids := make([]uint, len(contests))
	for i, ct := range contests {
		ids[i] = ct.ID
	}
	registered := map[uint]bool{}
	regCount := map[uint]int{}
	if len(ids) > 0 {
		var counts []struct {
			ContestID uint
			N         int
		}
		db.DB.Model(&models.ContestRegistration{}).Select("contest_id, COUNT(*) AS n").
			Where("contest_id IN ?", ids).Group("contest_id").Scan(&counts)
		for _, r := range counts {
			regCount[r.ContestID] = r.N
		}
		if profileID, ok := auth.CurrentProfileID(c); ok {
			var mine []uint
			db.DB.Model(&models.ContestRegistration{}).
				Where("contest_id IN ? AND profile_id = ?", ids, profileID).Pluck("contest_id", &mine)
			for _, id := range mine {
				registered[id] = true
			}
		}
	}

	modes, err := models.ContestModes(db.DB, ids...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Tag struct {
		ID    uint   `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	}

	type Item struct {
		Key       string    `json:"key"`
		Name      string    `json:"name"`
		StartTime time.Time `json:"start_time"`
		EndTime   time.Time `json:"end_time"`
		IsRated   bool      `json:"is_rated"`
		Format    string    `json:"format"`
		UserCount int       `json:"user_count"`
		IsJoined  bool      `json:"is_joined"`
		Tags      []Tag     `json:"tags"`

		IsRegistered    bool `json:"is_registered"`
		RegisteredCount int  `json:"registered_count"`

		Strict         bool    `json:"strict"` // rated contests are, too
		DelayedResults bool    `json:"delayed_results"`
		Counted        *string `json:"counted"`

		HasAccessCode bool `json:"has_access_code"`
		IsPrivate     bool `json:"is_private"` // to people or organizations
		Unlisted      bool `json:"unlisted"`
		Left          bool `json:"left"`
		TimeUp        bool `json:"time_up"`

		TimeLimit *int64 `json:"time_limit"` // microseconds
	}
	items := make([]Item, len(contests))
	for i, ct := range contests {
		tags := make([]Tag, len(contestTagsMap[ct.ID]))
		for j, tag := range contestTagsMap[ct.ID] {
			tags[j] = Tag{ID: tag.ID, Name: tag.Name, Color: tag.Color}
		}
		items[i] = Item{
			ct.Key,
			ct.Name,
			ct.StartTime,
			ct.EndTime,
			ct.IsRated,
			ct.FormatName,
			ct.UserCount,
			joinedKeys[ct.Key],
			tags,
			registered[ct.ID],
			regCount[ct.ID],
			ct.IsRated || modes[ct.ID].Strict,
			modes[ct.ID].DelayedResults,
			countedIn(modes[ct.ID]),
			ct.AccessCode != "",
			ct.IsPrivate || ct.IsOrganizationPrivate,
			modes[ct.ID].Unlisted,
			left[ct.ID] && time.Now().Before(ct.EndTime),
			timeUp[ct.ID] && time.Now().Before(ct.EndTime),
			ct.TimeLimit,
		}
	}
	c.JSON(http.StatusOK, gin.H{"results": items, "total": total, "now": time.Now()})
}

// ContestDetail – GET /api/v2/contest/:key
func ContestDetail(c *gin.Context) {
	key := c.Param("key")
	var ct models.Contest
	if err := db.DB.
		Preload("ContestProblems.Problem").
		Preload("Authors").
		Preload("Curators").
		Where("`key` = ?", key).
		First(&ct).Error; err != nil {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}
	// Enforce organization-private / private-contestant visibility, not just
	// is_visible (Django parity: Contest.access_check). Hidden/restricted
	// contests return 404 so their existence is not revealed.
	if !auth.CanViewContest(c, &ct) {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}

	now := time.Now()
	isActive := now.After(ct.StartTime) && now.Before(ct.EndTime)
	hasEnded := now.After(ct.EndTime)

	mode, err := models.ContestModeOf(db.DB, ct.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	// When the results that the viewer waits for come out, while they are hidden.
	var resultsAt *time.Time
	if mode.DelayedResults && !hasEnded {
		resultsAt = &ct.EndTime
	}
	hasLeft := false // a strict contest, for good
	timeUp := false  // their own time, while the contest runs
	strictRun := false

	// Get user participation and solve status
	isJoined := false
	isInContest := false
	isVirtual := false
	canVirtual := hasEnded // Can only do virtual participation after contest ends
	solvedCodes := make(map[string]bool)
	var partID uint
	// The viewer's own window (virtual participations run from their join).
	var partStart, partEnd *time.Time
	// judge_contestparticipation.user_id is a judge_profile.id FK
	if profileID, ok := auth.CurrentProfileID(c); ok {
		// v1's "in contest" is profile.current_contest (the session), not
		// merely having a scoreboard row: leaving clears only the pointer.
		// Prefer that participation; a user with a live row and virtual rows
		// otherwise got an arbitrary one, and the page showed the wrong clock.
		var prof models.Profile
		db.DB.Select("current_contest_id").Where("id = ?", profileID).Take(&prof)
		var part models.ContestParticipation
		found := prof.CurrentContestID != nil && db.DB.
			Where("id = ? AND contest_id = ? AND user_id = ?", *prof.CurrentContestID, ct.ID, profileID).
			Take(&part).Error == nil
		if !found {
			found = db.DB.Where("contest_id = ? AND user_id = ?", ct.ID, profileID).
				Order("virtual ASC").Take(&part).Error == nil
		}
		if found {
			partID = part.ID
			isJoined = true
			isInContest = prof.CurrentContestID != nil && *prof.CurrentContestID == partID
			isVirtual = part.Virtual > 0
			if isInContest {
				start, end := part.RealStart, auth.ParticipationEnd(&ct, &part)
				partStart, partEnd = &start, &end
				if mode.DelayedResults && isVirtual && now.Before(end) {
					resultsAt = &end
				}
			}
			if isActive && ct.TimeLimit != nil {
				var live models.ContestParticipation
				timeUp = db.DB.Where("contest_id = ? AND user_id = ? AND virtual = ?", ct.ID, profileID, models.ParticipationLive).
					Take(&live).Error == nil && !now.Before(auth.ParticipationEnd(&ct, &live))
			}
			state, err := models.ParticipationState(db.DB, partID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, apiError(err.Error()))
				return
			}
			hasLeft = part.Virtual == models.ParticipationLive && state.LeftAt != nil && !hasEnded
			strictRun = isInContest && partEnd != nil && now.Before(*partEnd) && auth.StrictParticipation(&ct, &part, mode, state)
			var codes []string
			db.DB.Table("judge_contestsubmission").
				Joins("JOIN judge_submission ON judge_submission.id = judge_contestsubmission.submission_id").
				// judge_contestsubmission.problem_id is a judge_contestproblem id.
				Joins("JOIN judge_contestproblem ON judge_contestproblem.id = judge_contestsubmission.problem_id").
				Joins("JOIN judge_problem ON judge_problem.id = judge_contestproblem.problem_id").
				Where("judge_contestsubmission.participation_id = ? AND judge_submission.result = 'AC'", partID).
				Pluck("judge_problem.code", &codes)
			for _, code := range codes {
				solvedCodes[code] = true
			}
		}
	}

	type ProblemItem struct {
		Code     string  `json:"code"`
		Name     string  `json:"name"`
		Points   int     `json:"points"`
		Order    uint    `json:"order"`
		AcRate   float64 `json:"ac_rate"`
		IsSolved bool    `json:"is_solved"`
		Label    string  `json:"label"`
	}
	// v1 contest.html renders the problem list, clarifications and
	// announcements only to viewers in the contest, everyone once it has
	// ended, and superusers/editors/testers. Guests and non-participants of a
	// running or upcoming contest get the count only.
	canSeeProblems := isInContest || auth.CanSeeContestProblems(c, &ct)
	problems := []ProblemItem{}
	// AC rate from this contest's submissions only, not the problem's global rate.
	type acRow struct {
		ProblemID uint
		Total     int64
		Accepted  int64
	}
	acRates := map[uint]float64{}
	if canSeeProblems {
		var rows []acRow
		db.DB.Table("judge_contestsubmission cs").
			Select("cs.problem_id, COUNT(*) AS total, SUM(CASE WHEN s.result = 'AC' THEN 1 ELSE 0 END) AS accepted").
			Joins("JOIN judge_submission s ON s.id = cs.submission_id").
			Joins("JOIN judge_contestproblem cp ON cp.id = cs.problem_id").
			Where("cp.contest_id = ?", ct.ID).
			Group("cs.problem_id").
			Scan(&rows)
		for _, r := range rows {
			if r.Total > 0 {
				acRates[r.ProblemID] = float64(r.Accepted) / float64(r.Total) * 100
			}
		}
	}
	cf := contest_format.GetFormat(ct.FormatName, &ct, ct.FormatConfig)
	for i, cp := range ct.ContestProblems {
		if !canSeeProblems {
			break
		}
		problems = append(problems, ProblemItem{
			Code:     cp.Problem.Code,
			Name:     cp.Problem.Name,
			Points:   cp.Points,
			Order:    cp.Order,
			AcRate:   acRates[cp.ID],
			IsSolved: solvedCodes[cp.Problem.Code],
			Label:    cf.GetLabelForProblem(i),
		})
	}

	// Same block in v1 as the problem list.
	showAnnouncements := canSeeProblems
	type AnnouncementItem struct {
		ID          uint      `json:"id"`
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Date        time.Time `json:"date"`
	}
	announcementItems := []AnnouncementItem{}
	if showAnnouncements {
		var announcements []models.ContestAnnouncement
		if err := db.DB.Where("contest_id = ?", ct.ID).Order("date DESC, id DESC").Find(&announcements).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		for _, a := range announcements {
			announcementItems = append(announcementItems, AnnouncementItem{a.ID, a.Title, a.Description, a.Date})
		}
	}

	var registeredCount int64
	db.DB.Model(&models.ContestRegistration{}).Where("contest_id = ?", ct.ID).Count(&registeredCount)
	isRegistered := false
	if profileID, ok := auth.CurrentProfileID(c); ok {
		var n int64
		db.DB.Model(&models.ContestRegistration{}).Where("contest_id = ? AND profile_id = ?", ct.ID, profileID).Count(&n)
		isRegistered = n > 0
	}

	c.JSON(http.StatusOK, gin.H{
		"strict":                ct.IsRated || mode.Strict,
		"strict_run":            strictRun,
		"has_access_code":       ct.AccessCode != "",
		"unlisted":              mode.Unlisted,
		"is_private":            ct.IsPrivate || ct.IsOrganizationPrivate,
		"delayed_results":       mode.DelayedResults,
		"counted":               countedIn(mode),
		"results_at":            resultsAt,
		"left":                  hasLeft,
		"time_up":               timeUp,
		"use_clarifications":    ct.UseClarifications,
		"comments_locked":       auth.ContestCommentsLocked(c, &ct),
		"scoreboard_visibility": ct.ScoreboardVisibility,
		"now":                   time.Now(),
		"key":                   ct.Key,
		"name":                  ct.Name,
		"description":           ct.Description,
		"summary":               ct.Summary,
		"start_time":            ct.StartTime,
		"end_time":              ct.EndTime,
		"time_limit":            ct.TimeLimit,
		"is_rated":              ct.IsRated,
		"format":                ct.FormatName,
		"problems":              problems,
		"problem_count":         len(ct.ContestProblems),
		"can_see_problems":      canSeeProblems,
		"announcements":         announcementItems,
		"is_joined":             isJoined,
		"is_registered":         isRegistered,
		"registered_count":      registeredCount,
		"is_in_contest":         isInContest,
		"is_virtual":            isVirtual,
		"participation_start":   partStart,
		"participation_end":     partEnd,
		"is_active":             isActive,
		"has_ended":             hasEnded,
		"can_virtual":           canVirtual,
		// v1 contest-tabs.html: "Edit" tab for Contest.is_editable_by.
		"can_edit": auth.CanEditContest(c, &ct),
		// Tells an editor that others cannot see it yet.
		"is_visible": ct.IsVisible,
	})
}

// countedIn names the submission that counts, only where contests may differ.
func countedIn(mode models.ContestMode) *string {
	if !mode.DelayedResults {
		return nil
	}
	return &mode.Counted
}
