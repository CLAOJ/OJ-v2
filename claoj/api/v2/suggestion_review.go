package v2

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/api/v2/admin"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/suggestion"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// DECIDING ON SUGGESTIONS
// ============================================================

// acceptingFor is how long making the drafts may take. Later the server is taken
// to have stopped in between, and the suggestion waits again.
const acceptingFor = 15 * time.Minute

// Limits of a draft whose suggestion does not name any; the reviewer checks them.
const (
	draftTimeLimit   = 1.0        // second
	draftMemoryLimit = 256 * 1024 // KB
	draftPoints      = 2.0
)

// reviewKinds are the kinds the viewer decides on.
func reviewKinds(c *gin.Context) []string {
	kinds := []string{}
	for _, kind := range suggestionKinds {
		if auth.HasPerm(c, auth.ReviewPerm(kind)) {
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

// AdminSuggestionList - GET /api/admin/suggestions?kind=&state=&page=
// The oldest that wait first; decided ones newest first.
func AdminSuggestionList(c *gin.Context) {
	kinds := reviewKinds(c)
	if len(kinds) == 0 {
		c.JSON(http.StatusForbidden, apiUserError("permission denied"))
		return
	}
	counts := map[string]int64{}
	for _, kind := range kinds {
		counts[kind] = 0
	}
	var waiting []struct {
		Kind string
		N    int64
	}
	if err := db.DB.Model(&models.Suggestion{}).Select("kind, COUNT(*) AS n").
		Where("kind IN ? AND state IN ?", kinds, []string{models.SuggestionWaiting, models.SuggestionAccepting}).
		Group("kind").Scan(&waiting).Error; !answerSuggestionError(c, err) {
		return
	}
	for _, w := range waiting {
		counts[w.Kind] = w.N
	}
	if kind := c.Query("kind"); kind != "" {
		if !slices.Contains(kinds, kind) {
			kinds = []string{}
		} else {
			kinds = []string{kind}
		}
	}
	states, order := []string{models.SuggestionWaiting, models.SuggestionAccepting}, "s.sent_at, s.id"
	if state := cmp.Or(c.Query("state"), models.SuggestionWaiting); state != models.SuggestionWaiting {
		states, order = []string{state}, "s.updated_at DESC, s.id DESC"
	}
	page, pageSize := parsePagination(c)
	q := db.DB.Table("suggestion s").Where("s.kind IN ? AND s.state IN ?", kinds, states)
	var total int64
	var rows []struct {
		models.Suggestion
		Username string
	}
	err := q.Session(&gorm.Session{}).Count(&total).Error
	if err == nil {
		err = q.Session(&gorm.Session{}).
			Select("s.id, s.kind, s.state, s.title, s.sent_at, s.decided_at, s.comment, s.result_id, s.result_code, s.spam_at, u.username").
			Joins("JOIN judge_profile p ON p.id = s.author_id").Joins("JOIN auth_user u ON u.id = p.user_id").
			Order(order).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&rows).Error
	}
	if !answerSuggestionError(c, err) {
		return
	}
	out := make([]suggestionRow, len(rows))
	for i, r := range rows {
		out[i] = suggestionRowOf(r.Suggestion, r.Username, suggestionResult{})
	}
	c.JSON(http.StatusOK, gin.H{"data": out, "total": total, "waiting": counts})
}

// loadForReview answers 404 unless the viewer decides on the suggestion.
func loadForReview(c *gin.Context) (models.Suggestion, uint, bool) {
	s, _, reviewer, ok := loadSuggestion(c)
	if !ok {
		return s, 0, false
	}
	actor, known := auth.CurrentProfileID(c)
	if !reviewer || !known {
		c.JSON(http.StatusNotFound, apiUserError("suggestion not found"))
		return s, 0, false
	}
	return s, actor, true
}

// AdminSuggestionDecide - POST /api/admin/suggestion/:id/decision
func AdminSuggestionDecide(c *gin.Context) {
	s, actor, ok := loadForReview(c)
	if !ok {
		return
	}
	var req struct {
		Action  string `json:"action"`
		Comment string `json:"comment"`
		Version int    `json:"version"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("the request cannot be read"))
		return
	}
	req.Comment = strings.TrimSpace(req.Comment)
	if len(req.Comment) > 8000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the comment is too long", "code": "too_long", "field": "comment", "args": gin.H{"max": 8000}})
		return
	}
	if req.Comment == "" && (req.Action == "changes" || req.Action == "decline") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tell the author why", "code": "comment_required", "field": "comment"})
		return
	}
	states := map[string]string{"changes": models.SuggestionChanges, "decline": models.SuggestionDeclined, "spam": models.SuggestionDeclined, "undo_spam": ""}
	state, known := states[req.Action]
	if !known {
		c.JSON(http.StatusBadRequest, apiUserError("unknown action"))
		return
	}
	now := time.Now()
	if !suggestionTx(c, func(tx *gorm.DB) error {
		if req.Action == "undo_spam" {
			var cur models.Suggestion
			if err := lockRow(tx, &cur, s.ID, http.StatusNotFound, "suggestion not found"); err != nil {
				return err
			}
			if cur.SpamAt == nil {
				return errSuggestionChanged
			}
			if err := tx.Model(&cur).Update("spam_at", nil).Error; err != nil {
				return err
			}
			return addSuggestionEvent(tx, s.ID, actor, "spam_undone", "")
		}
		cur, err := lockOpenSuggestion(tx, s.ID, req.Version)
		if err != nil {
			return err
		}
		action := cur.State
		cur.State, cur.Comment, cur.DecidedBy, cur.DecidedAt, cur.ClaimedAt = state, req.Comment, &actor, &now, nil
		switch req.Action {
		case "changes":
			action = "changes"
		case "decline":
			action = "declined"
		case "spam":
			action, cur.SpamAt = "spam", &now
		}
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		return addSuggestionEvent(tx, s.ID, actor, action, req.Comment)
	}) {
		return
	}
	switch req.Action {
	case "changes":
		notifySuggester(s, "suggestionChanges", req.Comment, "")
	case "decline":
		notifySuggester(s, "suggestionDeclined", req.Comment, "")
	case "spam":
		notifySuggester(s, "suggestionSpam", req.Comment, "")
	}
	c.JSON(http.StatusOK, gin.H{"message": "saved"})
}

func suggestionLink(id uint) string { return fmt.Sprintf("/suggest/%d", id) }

func decisionParams(s models.Suggestion, comment string) map[string]any {
	return map[string]any{"title": s.Title, "comment": comment}
}

// acceptedMessage is the stored text of the notification that s was accepted. It links
// to what came of s, so only this tells which suggestion it is about.
func acceptedMessage(s models.Suggestion) string {
	return models.TemplatedNotification(0, "suggestion", "suggestionAccepted", decisionParams(s, ""), "", time.Time{}).Message
}

// rightDecision is the notification to the administrators about a decision on s.
func rightDecision(s models.Suggestion, key, comment string) models.Notification {
	return models.TemplatedNotification(0, "suggestion", key, map[string]any{"organization": s.Title, "comment": comment}, organizationManageLink(*s.ResultID), time.Now())
}

// lastRightDecision is the one that stands now, ok if there is one.
func lastRightDecision(s models.Suggestion) (n models.Notification, ok bool) {
	key := map[string]string{models.SuggestionAccepted: "organizationRightAccepted", models.SuggestionChanges: "organizationRightChanges",
		models.SuggestionDeclined: "organizationRightDeclined"}[s.State]
	if s.Kind != models.SuggestRight || s.ResultID == nil || key == "" {
		return n, false
	}
	comment := s.Comment
	if s.State == models.SuggestionAccepted {
		comment = ""
	}
	return rightDecision(s, key, comment), true
}

// unseenSuggestions are those of one author with an answer they have not looked at.
func unseenSuggestions(userID uint, rows []models.Suggestion) (map[uint]bool, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	links, messages := make([]string, len(rows)), make([]string, len(rows))
	newest := map[uint]uint{} // by organization: a notification about a right does not name the request
	for i, s := range rows {
		links[i] = suggestionLink(s.ID)
		if s.State == models.SuggestionAccepted { // not an earlier try with the same title
			messages[i] = acceptedMessage(s)
		}
		if n, ok := lastRightDecision(s); ok {
			links = append(links, n.Link)
			newest[*s.ResultID] = max(newest[*s.ResultID], s.ID)
		}
	}
	var unread []models.Notification
	err := db.DB.Select("title, link, message").Where("user_id = ? AND `read` = ? AND type = ? AND (link IN ? OR (title = ? AND message IN ?))",
		userID, false, "suggestion", links, "@suggestionAccepted", messages).Find(&unread).Error
	unseen := map[uint]bool{}
	for i, s := range rows {
		right, isRight := lastRightDecision(s)
		unseen[s.ID] = slices.ContainsFunc(unread, func(n models.Notification) bool {
			return n.Link == links[i] || n.Title == "@suggestionAccepted" && n.Message == messages[i] ||
				isRight && s.ID == newest[*s.ResultID] && n.Title == right.Title && n.Link == right.Link && n.Message == right.Message
		})
	}
	return unseen, err
}

// readDecisions marks what the author was told about the suggestion as read.
func readDecisions(userID uint, s models.Suggestion) {
	if s.Kind == models.SuggestRight && s.ResultID != nil {
		readNotifications(userID, "title IN ? AND link = ?", organizationRightTitles, organizationManageLink(*s.ResultID))
	}
	readNotifications(userID, "type = ? AND link = ?", "suggestion", suggestionLink(s.ID))
	if s.State == models.SuggestionAccepted {
		readNotifications(userID, "type = ? AND title = ? AND message = ?", "suggestion", "@suggestionAccepted", acceptedMessage(s))
	}
}

// notifyRightDecision tells every administrator of the organization what became of
// its request to create problems, as each of them could have sent it. Best effort.
func notifyRightDecision(s models.Suggestion, key, comment string) {
	if s.ResultID == nil {
		return
	}
	n := rightDecision(s, key, comment)
	if err := db.DB.Exec("INSERT INTO notification (user_id, type, title, message, link, `read`, created_at) "+
		"SELECT p.user_id, ?, ?, ?, ?, 0, ? FROM judge_organization_admins oa JOIN judge_profile p ON p.id = oa.profile_id WHERE oa.organization_id = ?",
		n.Type, n.Title, n.Message, n.Link, n.CreatedAt, *s.ResultID).Error; err != nil {
		log.Printf("suggestion %d: notify the administrators: %v", s.ID, err)
	}
}

// notifySuggester tells the author of a decision. Best effort.
func notifySuggester(s models.Suggestion, key, comment, link string) {
	if s.Kind == models.SuggestRight {
		notifyRightDecision(s, map[string]string{"suggestionAccepted": "organizationRightAccepted", "suggestionChanges": "organizationRightChanges",
			"suggestionDeclined": "organizationRightDeclined", "suggestionSpam": "organizationRightDeclined"}[key], comment)
		return
	}
	var userID uint
	err := db.DB.Model(&models.Profile{}).Where("id = ?", s.AuthorID).Pluck("user_id", &userID).Error
	if err == nil && userID != 0 {
		n := models.TemplatedNotification(userID, "suggestion", key, decisionParams(s, comment),
			cmp.Or(link, suggestionLink(s.ID)), time.Now())
		err = db.DB.Create(&n).Error
	}
	if err != nil {
		log.Printf("suggestion %d: notify its author: %v", s.ID, err)
	}
}

type acceptProblem struct {
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Points  float64 `json:"points"`
	GroupID uint    `json:"group_id"`
	Pages   string  `json:"pages"` // of the paper of an exam
}

type acceptRequest struct {
	Version int `json:"version"`
	acceptProblem
	Slug        string          `json:"slug"`
	CategoryID  uint            `json:"category_id"`
	NewCategory string          `json:"new_category"`
	Problems    []acceptProblem `json:"problems"` // as in the suggestion, one each
	// Of an organization; as requested when missing.
	AllowProblems *bool `json:"allow_problems"`
}

// accepted is what accepting made, to be recorded with the decision.
type accepted struct {
	id     uint
	code   string
	link   string
	notes  []suggestion.Note
	drafts []models.SuggestionDraft
}

// AdminSuggestionAccept - POST /api/admin/suggestion/:id/accept
//
// The row is claimed first, so that only one request makes the drafts. Whatever
// was made is taken back unless the last transaction records all of it.
func AdminSuggestionAccept(c *gin.Context) {
	s, actor, ok := loadForReview(c)
	if !ok {
		return
	}
	var req acceptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("the request cannot be read"))
		return
	}
	// Whole seconds, so that the database gives back the value it is compared with.
	claimed := time.Now().UTC().Truncate(time.Second)
	before := ""
	if !suggestionTx(c, func(tx *gorm.DB) error {
		cur, err := lockOpenSuggestion(tx, s.ID, req.Version)
		if err != nil {
			return err
		}
		s, before = cur, cur.State
		return tx.Model(&models.Suggestion{}).Where("id = ?", s.ID).
			UpdateColumns(map[string]any{"state": models.SuggestionAccepting, "claimed_at": claimed}).Error
	}) {
		return
	}
	var undo []func()
	done := false
	defer func() {
		if done {
			return
		}
		for _, step := range slices.Backward(undo) {
			step()
		}
		if err := db.DB.Model(&models.Suggestion{}).Where("id = ? AND state = ? AND claimed_at = ?", s.ID, models.SuggestionAccepting, claimed).
			UpdateColumns(map[string]any{"state": before, "claimed_at": nil}).Error; err != nil {
			log.Printf("suggestion %d: stays claimed for a while: %v", s.ID, err)
		}
	}()

	finish := func(tx *gorm.DB, a accepted) error {
		res := tx.Model(&models.Suggestion{}).Where("id = ? AND state = ? AND claimed_at = ?", s.ID, models.SuggestionAccepting, claimed).
			Updates(map[string]any{"state": models.SuggestionAccepted, "claimed_at": nil, "decided_by": actor, "decided_at": time.Now(),
				"comment": "", "result_id": a.id, "result_code": a.code, "notes": suggestion.JSON(append([]suggestion.Note{}, a.notes...))})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errSuggestionChanged
		}
		if len(a.drafts) > 0 {
			if err := tx.Create(&a.drafts).Error; err != nil {
				return err
			}
		}
		return addSuggestionEvent(tx, s.ID, actor, "accepted", "")
	}

	content := suggestion.Decode[suggestion.Content](s.Content)
	var a accepted
	var err error
	switch s.Kind {
	case models.SuggestProblem:
		a, err = acceptSuggestedProblem(c.Request.Context(), s, content.Problem, req.acceptProblem, &undo, finish)
	case models.SuggestExam:
		a, err = acceptSuggestedExam(c, s, content.Exam, req, &undo, finish)
	case models.SuggestOrganization:
		a, err = acceptOrganization(s, content.Organization, req, actor, finish)
	case models.SuggestRight:
		a, err = acceptRight(s, actor, finish)
	}
	if err != nil {
		if _, code, text, _ := admin.DraftRefusal(err); code != "" {
			var field *draftError
			at := ""
			if errors.As(err, &field) {
				at = field.at
			}
			if errors.Is(err, problem.ErrInvalidGroup) {
				code, at, text = "bad_group", "group_id", "choose a problem group"
			}
			err = &suggestion.Refusal{Code: code, Field: at, Text: text}
		}
		answerSuggestionError(c, err)
		return
	}
	done = true
	notifySuggester(s, "suggestionAccepted", "", a.link)
	c.JSON(http.StatusOK, gin.H{"result_id": a.id, "result_code": a.code, "notes": append([]suggestion.Note{}, a.notes...)})
}

// draftError says which problem of an exam could not be made.
type draftError struct {
	at string
	error
}

func (e *draftError) Unwrap() error { return e.error }

// makeDraft turns the material of one problem into a hidden problem. Material that
// cannot be read is noted and left out. paper is the PDF for a problem without a
// statement of its own, and tests reads its tests from the archive of an exam.
func makeDraft(ctx context.Context, s models.Suggestion, p suggestion.Problem, in acceptProblem, langs []uint,
	paper func() (io.ReadSeeker, *suggestion.Note), folder func() (archive, folder string)) (created admin.Created, notes []suggestion.Note, err error) {
	note := func(code, detail string) {
		notes = append(notes, suggestion.Note{Code: code, Problem: in.Code, Detail: detail})
	}
	draft := admin.ProblemDraft{Code: in.Code, Name: cmp.Or(strings.TrimSpace(in.Name), p.Name), Description: p.Statement,
		Points: in.Points, GroupID: in.GroupID, TypeIDs: p.Types, AllowedLangIDs: langs, SuggesterID: &s.AuthorID,
		TimeLimit: draftTimeLimit, MemoryLimit: draftMemoryLimit, Partial: true}
	if draft.Points == 0 {
		draft.Points = draftPoints
	}

	if p.StatementFile.File != "" {
		pdf, err := os.Open(suggestion.Path(p.StatementFile.File))
		if err != nil {
			note("statement_missing", "")
		} else {
			defer pdf.Close()
			draft.PDF = pdf
			if _, err := suggestion.PageCount(p.StatementFile.File); err != nil {
				log.Printf("suggestion %d: statement %s: %v", s.ID, p.StatementFile.File, err)
				note("statement_unread", "")
			}
		}
	} else if p.StatementFile.Link != "" {
		note("statement_link", p.StatementFile.Link)
	}

	// Archives are read in a place of their own: each takes disk and memory.
	archive, dir := p.Archive.File, ""
	if archive == "" && folder != nil {
		archive, dir = folder()
	}
	limits := false
	switch {
	case archive != "":
		leave, err := admin.TakePlace()
		if err != nil {
			return created, nil, err
		}
		defer leave()
		report, err := archiveReport(archive)
		if err != nil {
			return created, nil, err
		}
		if report.Package {
			cleanup, err := draft.FromPackage(ctx, suggestion.Path(archive))
			if _, code, text, _ := admin.DraftRefusal(err); code != "" && !slices.Contains([]string{"bad_code", "bad_options", "no_language"}, code) {
				note("package_unread", text)
			} else if err != nil {
				return created, nil, err
			} else {
				defer cleanup()
				for _, m := range draft.Notes {
					// A paper for all problems may still give the statement: no_statement says it below.
					if m.Code != "statement_none" {
						notes = append(notes, suggestion.Note{Code: "package_note", Problem: in.Code, Message: &m})
					}
				}
				// Limits that the site does not take must not block the whole suggestion.
				limits = problem.CheckTimeLimit(draft.TimeLimit) == nil && problem.CheckMemoryLimit(int64(draft.MemoryLimit)) == nil
				if !limits {
					draft.TimeLimit, draft.MemoryLimit = draftTimeLimit, draftMemoryLimit
				}
			}
		} else if cases, err := suggestion.Tests(archive, dir); err != nil {
			note("tests_unread", err.Error())
		} else {
			draft.SetTests(cases)
		}
	case p.Archive.Link != "":
		note("archive_link", p.Archive.Link)
	default:
		note("no_tests", "")
	}
	if !limits {
		note("default_limits", "")
	}

	if draft.Description == "" && draft.PDF == nil && paper != nil {
		pdf, problem := paper()
		if problem != nil {
			problem.Problem = in.Code
			notes = append(notes, *problem)
		}
		if pdf != nil {
			draft.PDF = pdf
			if closer, ok := pdf.(io.Closer); ok {
				defer closer.Close()
			}
		}
	}
	if draft.Description == "" && draft.PDF == nil {
		note("no_statement", "")
	}
	created, err = draft.Create(ctx)
	return created, notes, err
}

func archiveReport(id string) (suggestion.Report, error) {
	var f models.SuggestionFile
	err := db.DB.Select("report").Where("id = ?", id).Limit(1).Find(&f).Error
	return suggestion.Decode[suggestion.Report](f.Report), err
}

// saveEditorial keeps the solution and code as a hidden editorial.
func saveEditorial(tx *gorm.DB, problemID, authorID uint, p suggestion.Problem) error {
	content := p.Solution
	if p.Code != "" {
		var lang models.Language
		if err := tx.Where("`key` = ?", p.Language).Limit(1).Find(&lang).Error; err != nil {
			return err
		}
		fence := "```"
		for strings.Contains(p.Code, fence) {
			fence += "`"
		}
		content = strings.TrimSpace(content + "\n\n" + fence + lang.Pygments + "\n" + strings.TrimRight(p.Code, "\n") + "\n" + fence)
	}
	if content == "" {
		return nil
	}
	editorial := models.Solution{ProblemID: problemID, Content: content, Language: "vi"}
	if err := tx.Omit("Problem", "Authors").Create(&editorial).Error; err != nil {
		return err
	}
	return tx.Table("judge_solution_authors").Create(map[string]any{"solution_id": editorial.ID, "profile_id": authorID}).Error
}

func suggestionLanguages() ([]uint, error) {
	var ids []uint
	err := db.DB.Model(&models.Language{}).Where("include_in_problem = ?", true).Pluck("id", &ids).Error
	return ids, err
}

func acceptSuggestedProblem(ctx context.Context, s models.Suggestion, p *suggestion.Problem, in acceptProblem, undo *[]func(),
	finish func(*gorm.DB, accepted) error) (accepted, error) {
	langs, err := suggestionLanguages()
	if err != nil {
		return accepted{}, err
	}
	created, notes, err := makeDraft(ctx, s, *p, in, langs, nil, nil)
	if err != nil {
		return accepted{}, err
	}
	*undo = append(*undo, created.Undo)
	a := accepted{id: created.ID, code: created.Code, notes: notes,
		drafts: []models.SuggestionDraft{{Kind: models.SuggestProblem, ObjectID: created.ID, SuggestionID: s.ID, AuthorID: s.AuthorID}}}
	err = db.InTx(db.DB, func(tx *gorm.DB) error {
		if err := saveEditorial(tx, created.ID, s.AuthorID, *p); err != nil {
			return err
		}
		return finish(tx, a)
	})
	return a, err
}

func acceptSuggestedExam(c *gin.Context, s models.Suggestion, e *suggestion.Exam, req acceptRequest, undo *[]func(),
	finish func(*gorm.DB, accepted) error) (accepted, error) {
	if len(req.Problems) != len(e.Problems) {
		return accepted{}, errSuggestionChanged
	}
	date, err := time.Parse(time.DateOnly, e.Date)
	if err != nil {
		return accepted{}, err
	}
	// The exam is checked like one from the editor before any draft is made.
	form := examRequest{Name: cmp.Or(strings.TrimSpace(req.Name), e.Name), Slug: req.Slug, CategoryID: req.CategoryID, Year: date.Year(), Date: &e.Date}
	if field, msg := form.check(); msg != "" {
		return accepted{}, refuseField(http.StatusBadRequest, field, msg)
	}
	req.NewCategory = strings.TrimSpace(req.NewCategory)
	if req.NewCategory != "" && !auth.HasPerm(c, "judge.publish_exam") {
		return accepted{}, refuseField(http.StatusForbidden, "category_id", "a new category needs the permission to publish exams; choose one")
	}
	if len([]rune(req.NewCategory)) > 100 {
		return accepted{}, refuseField(http.StatusBadRequest, "category_id", "a category has at most 100 characters")
	}
	paperPages := -1 // not counted yet; 0 when the paper cannot be read
	for i, p := range req.Problems {
		if e.Problems[i].Existing != "" {
			continue
		}
		pages := strings.ReplaceAll(p.Pages, " ", "")
		if pages != "" && !suggestion.PagesRe.MatchString(pages) {
			return accepted{}, &suggestion.Refusal{Code: "bad_pages", Field: fmt.Sprintf("problems.%d.pages", i), Text: "the pages must look like 2-3 or 1,4-5"}
		}
		if pages != "" && e.Paper.File != "" {
			if paperPages < 0 {
				paperPages, _ = suggestion.PageCount(e.Paper.File)
			}
			// Without this the draft would show the statements of the other problems too.
			if paperPages > 0 && !suggestion.PagesWithin(pages, paperPages) {
				return accepted{}, &suggestion.Refusal{Code: "pages_outside", Field: fmt.Sprintf("problems.%d.pages", i),
					Text: fmt.Sprintf("the paper has pages 1 to %d", paperPages), Args: map[string]any{"max": paperPages}}
			}
		}
		for _, q := range req.Problems[:i] {
			if strings.EqualFold(q.Code, p.Code) {
				return accepted{}, &suggestion.Refusal{Code: "code_twice", Field: fmt.Sprintf("problems.%d.code", i), Text: "two problems have the same code"}
			}
		}
	}
	langs, err := suggestionLanguages()
	if err != nil {
		return accepted{}, err
	}

	a := accepted{}
	rows := make([]models.ExamProblem, len(e.Problems))
	for i, p := range e.Problems {
		points := p.Points
		rows[i] = models.ExamProblem{Position: i + 1, MaxScore: &points}
		if p.Existing != "" {
			if err := db.DB.Model(&models.Problem{}).Where("code = ?", p.Existing).Pluck("id", &rows[i].ProblemID).Error; err != nil {
				return a, err
			}
			if rows[i].ProblemID == 0 {
				return a, &suggestion.Refusal{Code: "unknown_problem", Field: fmt.Sprintf("problems.%d.existing", i), Text: "there is no problem with this code"}
			}
			continue
		}
		in := req.Problems[i]
		paper := func() (io.ReadSeeker, *suggestion.Note) { return examPaper(e.Paper, in.Pages) }
		var folder func() (string, string)
		if e.Tests.File != "" && (p.Folder != "" || len(e.Problems) == 1) {
			folder = func() (string, string) { return e.Tests.File, p.Folder }
		}
		created, notes, err := makeDraft(c.Request.Context(), s, p.Problem, in, langs, paper, folder)
		if err != nil {
			return a, &draftError{fmt.Sprintf("problems.%d.code", i), err}
		}
		*undo = append(*undo, created.Undo)
		rows[i].ProblemID = created.ID
		a.notes = append(a.notes, notes...)
		a.drafts = append(a.drafts, models.SuggestionDraft{Kind: models.SuggestProblem, ObjectID: created.ID, SuggestionID: s.ID, AuthorID: s.AuthorID})
	}
	if e.Tests.Link != "" {
		a.notes = append(a.notes, suggestion.Note{Code: "archive_link", Detail: e.Tests.Link})
	}

	err = db.InTx(db.DB, func(tx *gorm.DB) error {
		if req.NewCategory != "" {
			id, err := newExamCategory(tx, req.NewCategory)
			if err != nil {
				return err
			}
			form.CategoryID = id
		}
		if err := lockExamCategory(tx, form.CategoryID); err != nil {
			return err
		}
		row := models.Exam{Version: 1}
		form.apply(&row)
		if err := tx.Create(&row).Error; err != nil {
			return examWriteError(err)
		}
		if err := checkExamSlug(tx, row); err != nil {
			return err
		}
		problems := slices.Clone(rows)
		for i := range problems {
			problems[i].ExamID = row.ID
			if created := e.Problems[i]; created.Existing == "" {
				if err := saveEditorial(tx, problems[i].ProblemID, s.AuthorID, created.Problem); err != nil {
					return err
				}
			}
		}
		if err := tx.Create(&problems).Error; err != nil {
			return err
		}
		a.id, a.code = row.ID, row.Slug
		all := a
		all.drafts = append(slices.Clone(a.drafts), models.SuggestionDraft{Kind: models.SuggestExam, ObjectID: row.ID, SuggestionID: s.ID, AuthorID: s.AuthorID})
		return finish(tx, all)
	})
	return a, err
}

// examPaper is the paper of an exam, or its chosen pages.
func examPaper(paper suggestion.Material, pages string) (io.ReadSeeker, *suggestion.Note) {
	if paper.File == "" {
		return nil, &suggestion.Note{Code: "paper_link", Detail: paper.Link}
	}
	var failed *suggestion.Note
	if pages != "" {
		cut, err := suggestion.CutPages(paper.File, pages)
		if err == nil {
			return cut, nil
		}
		log.Printf("suggestion: pages %s of %s: %v", pages, paper.File, err)
		failed = &suggestion.Note{Code: "pages_failed", Detail: pages}
	}
	f, err := os.Open(suggestion.Path(paper.File))
	if err != nil {
		return nil, &suggestion.Note{Code: "statement_missing"}
	}
	return f, failed
}

// newExamCategory finds the category with the name or adds it at the end.
func newExamCategory(tx *gorm.DB, name string) (uint, error) {
	var same models.ExamCategory
	if err := tx.Where("LOWER(name) = LOWER(?)", name).Limit(1).Find(&same).Error; err != nil || same.ID != 0 {
		return same.ID, err
	}
	position, err := nextPosition(tx.Model(&models.ExamCategory{}))
	if err != nil {
		return 0, err
	}
	base := cmp.Or(exam.Slug(name), "category")
	row := models.ExamCategory{Name: name, Position: position}
	for n := 1; ; n++ {
		row.Slug = base
		if n > 1 {
			row.Slug = fmt.Sprintf("%s-%d", base, n)
		}
		var taken int64
		if err := tx.Model(&models.ExamCategory{}).Where("slug = ?", row.Slug).Count(&taken).Error; err != nil {
			return 0, err
		}
		if taken == 0 {
			break
		}
	}
	err = tx.Create(&row).Error
	return row.ID, err
}

func acceptOrganization(s models.Suggestion, o *suggestion.Organization, req acceptRequest, actor uint, finish func(*gorm.DB, accepted) error) (accepted, error) {
	slug := cmp.Or(strings.TrimSpace(req.Slug), o.Slug)
	if len(slug) > 60 || !suggestion.SlugRe.MatchString(slug) {
		return accepted{}, &suggestion.Refusal{Code: "bad_slug", Field: "slug", Text: "an address has at most 60 characters of a-z, 0-9 and single hyphens between them"}
	}
	allow := o.Problems
	if req.AllowProblems != nil {
		allow = *req.AllowProblems
	}
	var a accepted
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		if err := suggestion.LockPerson(tx, s.AuthorID); err != nil {
			return err
		}
		org, err := requestedOrganization(tx, s.AuthorID, o, slug)
		if err != nil {
			return err
		}
		if err := models.SetOrganizationRight(tx, org.ID, actor, allow); err != nil {
			return err
		}
		a = accepted{id: org.ID, code: org.Slug, link: fmt.Sprintf("/organization/%d", org.ID)}
		return finish(tx, a)
	})
	return a, err
}

// requestedOrganization creates the organization with its requester as administrator.
// The caller has locked the person.
func requestedOrganization(tx *gorm.DB, authorID uint, o *suggestion.Organization, slug string) (*models.Organization, error) {
	n, err := administers(tx, authorID)
	if err != nil {
		return nil, err
	}
	if n >= organizationAdminLimit {
		return nil, &suggestion.Refusal{Code: "admin_limit", Text: "this person already administers as many organizations as one person may", Args: map[string]any{"max": organizationAdminLimit}}
	}
	free, err := slugFree(tx, slug)
	if err != nil {
		return nil, err
	}
	if !free {
		return nil, errOrganizationSlug
	}
	return organization.CreateIn(tx, organization.CreateOrganizationRequest{
		Name: o.Name, Slug: slug, ShortName: slug[:min(len(slug), 20)], About: o.About,
		IsUnlisted: true, LogoOverrideImage: o.Logo, AdminIDs: []uint{authorID},
	})
}

// acceptRight lets the organization create problems.
func acceptRight(s models.Suggestion, actor uint, finish func(*gorm.DB, accepted) error) (accepted, error) {
	a := accepted{id: *s.ResultID, code: s.ResultCode, link: fmt.Sprintf("/organization/%d", *s.ResultID)}
	return a, db.InTx(db.DB, func(tx *gorm.DB) error {
		if !isOrgAdmin(tx, a.id, s.AuthorID) {
			return &suggestion.Refusal{Code: "left_organization", Text: "this person no longer administers the organization"}
		}
		if err := models.SetOrganizationRight(tx, a.id, actor, true); err != nil {
			return err
		}
		return finish(tx, a)
	})
}
