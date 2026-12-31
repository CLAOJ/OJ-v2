package v2

import (
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/api/v2/admin"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notice"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/suggestion"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// SUGGESTIONS OF PROBLEMS, EXAMS AND ORGANIZATIONS
//
// Only the author and the reviewers of its kind know that a suggestion exists:
// for everyone else it answers 404.
// ============================================================

// maxSuggestionBody limits the JSON of one suggestion: 30 problems with long texts.
const maxSuggestionBody = 6 << 20

const (
	suggestionSlices  = 32 // 256 MB
	suggestionUploads = 4  // in progress at once
)

var suggestionKinds = []string{models.SuggestProblem, models.SuggestExam, models.SuggestOrganization, models.SuggestRight}

// suggestionTx is lessonTx that also answers a *suggestion.Refusal.
func suggestionTx(c *gin.Context, fn func(tx *gorm.DB) error) bool {
	return answerSuggestionError(c, db.InTx(db.DB, fn))
}

func answerSuggestionError(c *gin.Context, err error) bool {
	var refusal *suggestion.Refusal
	var plain lessonRefusal
	switch {
	case err == nil:
		return true
	case errors.As(err, &refusal):
		status := http.StatusBadRequest
		switch refusal.Code {
		case "blocked", "limit_waiting", "limit_today", "organization_waiting", "organization_again", "right_waiting", "right_again":
			status = http.StatusTooManyRequests
		case "not_eligible", "admin_limit", "not_org_admin":
			status = http.StatusForbidden
		case "duplicate", "changed", "slug_taken", "code_taken", "right_held":
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": refusal.Text, "code": refusal.Code, "field": refusal.Field, "args": refusal.Args})
	case errors.As(err, &plain):
		c.JSON(plain.status, gin.H{"error": plain.msg, "field": plain.field})
	default:
		log.Printf("suggestion: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occurred. Please try again."})
	}
	return false
}

type eligibilityOut struct {
	OK         bool   `json:"ok"`
	Reason     string `json:"reason"` // "" when ok
	NeedsProof bool   `json:"needs_proof,omitempty"`
	// An organization without problems of its own is made without a decision.
	AtOnce bool `json:"at_once,omitempty"`
}

// administers counts the organizations the person is an administrator of.
func administers(tx *gorm.DB, profileID uint) (int64, error) {
	var n int64
	err := tx.Table("judge_organization_admins").Where("profile_id = ?", profileID).Count(&n).Error
	return n, err
}

// suggestionRefusal is why the person may not send the kind now, nil if they may.
func suggestionRefusal(tx *gorm.DB, profileID uint, kind string, standing auth.Standing, usage suggestion.Usage) (*suggestion.Refusal, error) {
	switch kind {
	case models.SuggestRight:
		return usage.Refused(kind), nil // checkRight does the rest
	case models.SuggestProblem, models.SuggestExam:
		if !standing.MaySuggest() {
			return &suggestion.Refusal{Code: "not_eligible", Text: "suggesting needs a rated contest and a rating of 1400"}, nil
		}
		return usage.Refused(kind), nil
	}
	n, err := administers(tx, profileID)
	if err != nil {
		return nil, err
	}
	if n >= organizationAdminLimit {
		return &suggestion.Refusal{Code: "admin_limit", Text: "you already administer as many organizations as one person may",
			Args: map[string]any{"max": organizationAdminLimit}}, nil
	}
	return usage.Refused(kind), nil
}

// SuggestionEligibility - GET /api/suggestions/eligibility. Also for guests.
func SuggestionEligibility(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	rules := gin.H{"min_rating": auth.SuggestRating, "organization_rating": auth.OrganizationRating}
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		no := eligibilityOut{Reason: "sign_in"}
		c.JSON(http.StatusOK, gin.H{"signed_in": false, "rules": rules, "problem": no, "exam": no, "organization": no})
		return
	}
	standing, err := auth.SuggesterStanding(c, profileID)
	var usage suggestion.Usage
	if err == nil {
		usage, err = suggestion.UsageOf(db.DB, profileID, standing.Trusted, time.Now())
	}
	restricted, restrictErr := restriction.Active(db.DB, profileID, restriction.KindPost, time.Now())
	if err = errors.Join(err, restrictErr); err != nil {
		answerSuggestionError(c, err)
		return
	}
	var rating *int // null when unrated
	if standing.Rating != 0 {
		rating = &standing.Rating
	}
	out := gin.H{"signed_in": true, "rules": rules, "rating": rating, "rated": standing.Rated, "limits": usage}
	for _, kind := range []string{models.SuggestProblem, models.SuggestExam, models.SuggestOrganization} { // the right depends on the organization
		e := eligibilityOut{OK: true, NeedsProof: kind == models.SuggestOrganization && standing.NeedsProof()}
		refusal, err := suggestionRefusal(db.DB, profileID, kind, standing, usage)
		if err != nil {
			answerSuggestionError(c, err)
			return
		}
		if kind == models.SuggestOrganization {
			if e.AtOnce, err = createsAtOnce(db.DB, models.Suggestion{Kind: kind, AuthorID: profileID}, &suggestion.Organization{}); err != nil {
				answerSuggestionError(c, err)
				return
			}
		}
		if refusal != nil {
			e.OK, e.Reason = false, refusal.Code
		}
		if restricted != nil {
			e.OK, e.Reason = false, "restricted"
		}
		out[kind] = e
	}
	contacts, err := lastContacts(c.GetUint("user_id"), profileID)
	if err != nil {
		answerSuggestionError(c, err)
		return
	}
	out["contacts"] = contacts
	c.JSON(http.StatusOK, out)
}

// lastContacts is what the form starts with: the contacts used last, or the mail
// address of the account.
func lastContacts(userID, profileID uint) ([]suggestion.Contact, error) {
	var raw []string
	if err := db.DB.Model(&models.Suggestion{}).Where("author_id = ? AND kind IN ?", profileID, []string{models.SuggestProblem, models.SuggestExam}).
		Order("id DESC").Limit(1).Pluck("contacts", &raw).Error; err != nil {
		return nil, err
	}
	if len(raw) > 0 {
		if last := suggestion.Decode[[]suggestion.Contact](raw[0]); len(last) > 0 {
			return last, nil
		}
	}
	var address string
	if err := db.DB.Model(&models.AuthUser{}).Where("id = ?", userID).Pluck("email", &address).Error; err != nil {
		return nil, err
	}
	return []suggestion.Contact{{Type: "email", Value: address}}, nil
}

func suggestionOwner(c *gin.Context) string { return fmt.Sprintf("suggest~%d", c.GetUint("user_id")) }

// mayAttach reports whether the person may upload archives and PDFs. Everyone may
// upload a proof for an organization request.
func mayAttach(c *gin.Context) (bool, error) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		return false, nil
	}
	standing, err := auth.SuggesterStanding(c, profileID)
	if err != nil || standing.MaySuggest() {
		return err == nil, err
	}
	// Changes may be asked for after the rating dropped.
	var open int64
	err = db.DB.Model(&models.Suggestion{}).Where("author_id = ? AND kind IN ? AND state IN ?", profileID, []string{models.SuggestProblem, models.SuggestExam},
		[]string{models.SuggestionWaiting, models.SuggestionChanges}).Count(&open).Error
	return open > 0, err
}

// SuggestionFileChunk - POST /api/suggestions/files/chunk
func SuggestionFileChunk(c *gin.Context) {
	may, err := mayAttach(c)
	if err != nil {
		answerSuggestionError(c, err)
		return
	}
	slices := suggestionSlices
	if !may {
		slices = 1 // enough for a photo
	}
	admin.SaveChunk(c, suggestionOwner(c), slices, suggestionUploads)
}

type suggestionFileOut struct {
	ID     string            `json:"id"`
	Kind   string            `json:"kind"`
	Name   string            `json:"name"`
	Size   int64             `json:"size"`
	Report suggestion.Report `json:"report"`
}

func suggestionFileJSON(f models.SuggestionFile) suggestionFileOut {
	return suggestionFileOut{f.ID, f.Kind, f.Name, f.Size, suggestion.Decode[suggestion.Report](f.Report)}
}

// SuggestionFileCreate - POST /api/suggestions/files. Checks a finished upload.
func SuggestionFileCreate(c *gin.Context) {
	var req struct {
		UploadID string `json:"upload_id"`
		Chunks   int    `json:"chunks"`
		Name     string `json:"name"`
		Kind     string `json:"kind"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("the request cannot be read"))
		return
	}
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("profile not found"))
		return
	}
	if req.Kind != suggestion.FileProof {
		if may, err := mayAttach(c); err != nil || !may {
			if err == nil {
				err = &suggestion.Refusal{Code: "not_eligible", Text: "suggesting needs a rated contest and a rating of 1400"}
			}
			answerSuggestionError(c, err)
			return
		}
	}
	path, cleanup, err := admin.JoinUpload(suggestionOwner(c), req.UploadID, req.Chunks)
	if err != nil {
		if _, code, text, _ := admin.DraftRefusal(err); code != "" {
			err = &suggestion.Refusal{Code: code, Text: text}
		}
		answerSuggestionError(c, err)
		return
	}
	defer cleanup()
	file, err := suggestion.Store(db.DB, profileID, req.Kind, req.Name, path)
	if !answerSuggestionError(c, err) {
		return
	}
	c.JSON(http.StatusCreated, suggestionFileJSON(*file))
}

// SuggestionFileGet - GET /api/suggestions/file/:id, for its owner and reviewers.
func SuggestionFileGet(c *gin.Context) {
	profileID, _ := auth.CurrentProfileID(c)
	var file struct {
		models.SuggestionFile
		SuggestionKind string
	}
	if err := db.DB.Table("suggestion_file f").Select("f.*, COALESCE(s.kind, '') AS suggestion_kind").
		Joins("LEFT JOIN suggestion s ON s.id = f.suggestion_id").Where("f.id = ?", c.Param("id")).Limit(1).Scan(&file).Error; err != nil {
		answerSuggestionError(c, err)
		return
	}
	reviewer := file.SuggestionKind != "" && auth.HasPerm(c, auth.ReviewPerm(file.SuggestionKind))
	if file.ID == "" || (file.OwnerID != profileID && !reviewer) {
		c.JSON(http.StatusNotFound, apiUserError("file not found"))
		return
	}
	path := suggestion.Path(file.ID)
	if _, err := os.Stat(path); err != nil {
		c.JSON(http.StatusNotFound, apiUserError("file not found"))
		return
	}
	// The stored type was checked on arrival; only PDFs and photos open in place.
	contentType, disposition := "application/zip", "attachment"
	if file.Kind != suggestion.FileArchive {
		var err error
		if contentType, err = suggestion.ContentType(path); err != nil {
			answerSuggestionError(c, err)
			return
		}
		disposition = "inline"
	}
	c.Header("Content-Type", contentType)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Name}))
	c.File(path)
}

type suggestionRequest struct {
	Kind     string               `json:"kind"`
	Content  suggestion.Content   `json:"content"`
	Contacts []suggestion.Contact `json:"contacts"`
	Version  int                  `json:"version"`
}

func bindSuggestion(c *gin.Context) (suggestionRequest, bool) {
	var req suggestionRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSuggestionBody)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("the request cannot be read, or is too large"))
		return req, false
	}
	return req, true
}

// checkSuggestion checks what the content says against the site. visible limits
// problems to those its author may see: worked out before the transaction, which
// must not wait for a second connection.
func checkSuggestion(tx *gorm.DB, visible func(*gorm.DB) *gorm.DB, authorID uint, req *suggestionRequest, standing auth.Standing) error {
	var broken error
	err := req.Content.Check(req.Kind, func(id string) suggestion.Report {
		var f models.SuggestionFile
		if err := tx.Select("report").Where("id = ? AND owner_id = ?", id, authorID).Limit(1).Find(&f).Error; err != nil {
			broken = err
		}
		return suggestion.Decode[suggestion.Report](f.Report)
	})
	if broken != nil {
		return broken
	}
	if err != nil {
		return err
	}
	if req.Contacts, err = suggestion.CheckContacts(req.Kind, req.Contacts); err != nil {
		return err
	}
	switch req.Kind {
	case models.SuggestExam:
		return checkSuggestedExam(tx, visible, req.Content.Exam)
	case models.SuggestOrganization:
		o := req.Content.Organization
		if standing.NeedsProof() && o.Proof == "" {
			return &suggestion.Refusal{Code: "proof_required", Field: "proof", Text: "attach a photo that shows you are a teacher"}
		}
		free, err := slugFree(tx, o.Slug)
		if err == nil && !free {
			err = errOrganizationSlug
		}
		return err
	}
	return nil
}

var errNotOrgAdmin = &suggestion.Refusal{Code: "not_org_admin", Text: "only an administrator of the organization may ask for this"}

// checkRight checks a request for the right of an organization to create problems.
// It locks the organization, so that two administrators do not ask at once. A request
// that is changed (current) does not stand in its own way.
func checkRight(tx *gorm.DB, authorID uint, r *suggestion.Right, current uint, now time.Time) (models.Organization, error) {
	var org models.Organization
	if err := lockRow(tx, &org, r.OrganizationID, http.StatusNotFound, "organization not found"); err != nil {
		return org, err
	}
	if !isOrgAdmin(tx, org.ID, authorID) {
		s, err := models.OrganizationSettingOf(tx, org.ID)
		role, errRole := models.OrganizationRoleOf(tx, org.ID, authorID)
		if err := errors.Join(err, errRole); err != nil {
			return org, err
		}
		if s.IsPrivate && role == "" { // as for one that does not exist
			return org, lockRow(tx, &models.Organization{}, 0, http.StatusNotFound, "organization not found")
		}
		return org, errNotOrgAdmin
	}
	r.Name = org.Name
	if held, err := models.OrganizationMayCreateProblems(tx, org.ID); err != nil {
		return org, err
	} else if held {
		return org, &suggestion.Refusal{Code: "right_held", Text: "the organization may create problems already"}
	}
	if current != 0 {
		return org, nil
	}
	state, err := suggestion.RightOf(tx, org.ID, now)
	if err != nil {
		return org, err
	}
	if refusal := state.Refused(); refusal != nil {
		return org, refusal
	}
	return org, suggestion.RightAsked(tx, authorID, now)
}

// createsAtOnce reports whether a request for an organization needs no decision: it
// does not ask for own problems, does not rest on a proof that somebody has to look
// at, and no reviewer has refused its author before.
func createsAtOnce(tx *gorm.DB, s models.Suggestion, o *suggestion.Organization) (bool, error) {
	if s.Kind != models.SuggestOrganization || o.Problems || s.DecidedAt != nil {
		return false, nil
	}
	if proof, err := auth.OrganizationNeedsProof(tx, s.AuthorID); err != nil || proof {
		return false, err
	}
	// One that was sent back counts too: it may have been withdrawn to send it anew.
	var refused []uint
	err := tx.Model(&models.Suggestion{}).Where("author_id = ? AND kind = ?", s.AuthorID, s.Kind).
		Where("state = ? OR (state <> ? AND id IN (?))", models.SuggestionDeclined, models.SuggestionAccepted,
			tx.Model(&models.SuggestionEvent{}).Select("suggestion_id").Where("action = ?", "changes")).
		Limit(1).Pluck("id", &refused).Error
	return len(refused) == 0, err
}

// createAtOnce makes the organization of the request if it needs no decision, and
// records that on s, which is saved already.
func createAtOnce(tx *gorm.DB, s *models.Suggestion, o *suggestion.Organization, now time.Time) error {
	if at, err := createsAtOnce(tx, *s, o); err != nil || !at {
		return err
	}
	org, err := requestedOrganization(tx, s.AuthorID, o, o.Slug)
	if err != nil {
		return err
	}
	s.State, s.DecidedAt, s.ResultID, s.ResultCode = models.SuggestionAccepted, &now, &org.ID, org.Slug
	if err := tx.Save(s).Error; err != nil {
		return err
	}
	return addSuggestionEvent(tx, s.ID, s.AuthorID, "created", "")
}

// sentJSON names the organization that was created at once.
func sentJSON(s models.Suggestion, out gin.H) gin.H {
	if s.Kind == models.SuggestOrganization && s.State == models.SuggestionAccepted {
		out["organization_id"] = *s.ResultID
	}
	return out
}

func checkSuggestedExam(tx *gorm.DB, visible func(*gorm.DB) *gorm.DB, e *suggestion.Exam) error {
	if e.CategoryID != 0 {
		var n int64
		if err := tx.Model(&models.ExamCategory{}).Where("id = ?", e.CategoryID).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return &suggestion.Refusal{Code: "required", Field: "category", Text: "choose a category"}
		}
	}
	codes := []string{}
	for _, p := range e.Problems {
		if p.Existing != "" {
			codes = append(codes, p.Existing)
		}
	}
	if len(codes) == 0 {
		return nil
	}
	var found []models.Problem
	if err := tx.Scopes(visible).Select("code", "name").Where("code IN ?", codes).Find(&found).Error; err != nil {
		return err
	}
	for i := range e.Problems {
		p := &e.Problems[i]
		if p.Existing == "" {
			continue
		}
		at := slices.IndexFunc(found, func(f models.Problem) bool { return strings.EqualFold(f.Code, p.Existing) })
		if at < 0 {
			return &suggestion.Refusal{Code: "unknown_problem", Field: fmt.Sprintf("problems.%d.existing", i), Text: "there is no problem with this code"}
		}
		p.Existing, p.Name = found[at].Code, found[at].Name
	}
	return nil
}

var errOrganizationSlug = &suggestion.Refusal{Code: "slug_taken", Field: "slug", Text: "another organization has this address"}

func slugFree(tx *gorm.DB, slug string) (bool, error) {
	var n int64
	err := tx.Model(&models.Organization{}).Where("LOWER(slug) = LOWER(?)", slug).Count(&n).Error
	return n == 0, err
}

// SuggestionSlug - GET /api/suggestions/slug/:slug
func SuggestionSlug(c *gin.Context) {
	slug := c.Param("slug")
	if len(slug) > 60 || !suggestion.SlugRe.MatchString(slug) {
		c.JSON(http.StatusOK, gin.H{"free": false, "valid": false})
		return
	}
	free, err := slugFree(db.DB, slug)
	if !answerSuggestionError(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"free": free, "valid": true})
}

// SuggestionCreate - POST /api/suggestions
func SuggestionCreate(c *gin.Context) {
	req, ok := bindSuggestion(c)
	if !ok {
		return
	}
	user, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	if !slices.Contains(suggestionKinds, req.Kind) {
		c.JSON(http.StatusBadRequest, apiUserError("unknown kind"))
		return
	}
	standing, err := auth.SuggesterStanding(c, profile.ID)
	if !answerSuggestionError(c, err) {
		return
	}
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	visible := func(q *gorm.DB) *gorm.DB { return q.Where(visSQL, visArgs...) }
	now := time.Now()
	var row models.Suggestion
	if !suggestionTx(c, func(tx *gorm.DB) error {
		// Under the lock, so that suggestions sent at once count each other.
		if err := suggestion.LockPerson(tx, profile.ID); err != nil {
			return err
		}
		usage, err := suggestion.UsageOf(tx, profile.ID, standing.Trusted, now)
		if err != nil {
			return err
		}
		refusal, err := suggestionRefusal(tx, profile.ID, req.Kind, standing, usage)
		if err != nil {
			return err
		}
		if refusal != nil {
			return refusal
		}
		if err := checkSuggestion(tx, visible, profile.ID, &req, standing); err != nil {
			return err
		}
		var org models.Organization
		if req.Kind == models.SuggestRight {
			if org, err = checkRight(tx, profile.ID, req.Content.Right, 0, now); err != nil {
				return err
			}
		}
		row = models.Suggestion{Kind: req.Kind, AuthorID: profile.ID, State: models.SuggestionWaiting, Title: req.Content.Title(),
			Content: suggestion.JSON(req.Content), Contacts: suggestion.JSON(req.Contacts), Version: 1, SentAt: now, Notes: "[]"}
		if org.ID != 0 {
			row.ResultID, row.ResultCode = &org.ID, org.Slug
		}
		// Sent again after the answer to the first was lost.
		var same []uint
		if err := tx.Model(&models.Suggestion{}).Where("author_id = ? AND kind = ? AND state = ? AND title = ? AND content = ?",
			profile.ID, row.Kind, models.SuggestionWaiting, row.Title, row.Content).Limit(1).Pluck("id", &same).Error; err != nil {
			return err
		}
		if len(same) > 0 {
			return &suggestion.Refusal{Code: "duplicate", Text: "you already sent this, and it is still waiting", Args: map[string]any{"id": same[0]}}
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := suggestion.Attach(tx, &row, &req.Content); err != nil {
			return err
		}
		if err := addSuggestionEvent(tx, row.ID, profile.ID, "sent", ""); err != nil {
			return err
		}
		return createAtOnce(tx, &row, req.Content.Organization, now)
	}) {
		return
	}
	announceSuggestion(row, user.Username, user.ID)
	c.JSON(http.StatusCreated, sentJSON(row, gin.H{"id": row.ID}))
}

func addSuggestionEvent(tx *gorm.DB, id, actor uint, action, comment string) error {
	return tx.Create(&models.SuggestionEvent{SuggestionID: id, ActorID: actor, Action: action, Comment: comment}).Error
}

// announceSuggestion tells the reviewers, on the site and, if it waits for them,
// outside. Best effort: the suggestion is saved, and the overview shows it.
func announceSuggestion(s models.Suggestion, username string, authorUserID uint) {
	link := fmt.Sprintf("/admin/suggestions/%d", s.ID)
	key := map[string]string{models.SuggestProblem: "suggestedProblem", models.SuggestExam: "suggestedExam",
		models.SuggestOrganization: "requestedOrganization", models.SuggestRight: "requestedRight"}[s.Kind]
	if s.State == models.SuggestionAccepted {
		key = "organizationCreated"
	} else {
		notice.Add(db.DB, s.Kind, s.Title, username, link)
	}

	app, codename, _ := strings.Cut(auth.ReviewPerm(s.Kind), ".")
	reviewers, err := auth.UsersWithPerm(db.DB, app, codename)
	if err != nil {
		log.Printf("suggestion %d: reviewers: %v", s.ID, err)
		return
	}
	rows := []models.Notification{}
	for _, id := range reviewers {
		if id != authorUserID {
			rows = append(rows, models.TemplatedNotification(id, "suggestion", key, map[string]any{"title": s.Title, "user": username}, link, time.Now()))
		}
	}
	if len(rows) == 0 {
		return
	}
	if err := db.DB.CreateInBatches(&rows, 200).Error; err != nil {
		log.Printf("suggestion %d: notify reviewers: %v", s.ID, err)
	}
}

type suggestionRow struct {
	ID         uint       `json:"id"`
	Kind       string     `json:"kind"`
	State      string     `json:"state"`
	Title      string     `json:"title"`
	SentAt     time.Time  `json:"sent_at"`
	DecidedAt  *time.Time `json:"decided_at"`
	Comment    string     `json:"comment"`
	ResultID   *uint      `json:"result_id"`
	ResultCode string     `json:"result_code"`
	Editable   bool       `json:"editable"` // the draft made from it, by its suggester
	Public     bool       `json:"public"`   // what was made can be opened by everybody
	Spam       bool       `json:"spam"`
	Author     string     `json:"author,omitempty"`
	Unseen     bool       `json:"unseen,omitempty"` // its author has not looked at the last answer
}

func suggestionRowOf(s models.Suggestion, author string, result suggestionResult) suggestionRow {
	return suggestionRow{ID: s.ID, Kind: s.Kind, State: shownState(s.State), Title: s.Title, SentAt: s.SentAt, DecidedAt: s.DecidedAt,
		Comment: s.Comment, ResultID: s.ResultID, ResultCode: s.ResultCode, Editable: result.editable, Public: result.public, Spam: s.SpamAt != nil, Author: author}
}

func shownState(state string) string {
	if state == models.SuggestionAccepting {
		return models.SuggestionWaiting
	}
	return state
}

// SuggestionMine - GET /api/suggestions, the caller's own.
func SuggestionMine(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("profile not found"))
		return
	}
	page, pageSize := parsePagination(c)
	mine := ownSuggestions(profileID)
	if c.Query("organizations") == "false" {
		mine = mine.Where("kind NOT IN ?", organizationKinds)
	}
	var total int64
	var rows []models.Suggestion
	err := mine.Session(&gorm.Session{}).Count(&total).Error
	if err == nil {
		err = mine.Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error
	}
	var out []suggestionRow
	if err == nil {
		out, err = ownSuggestionRows(c, rows)
	}
	if !answerSuggestionError(c, err) {
		return
	}
	c.JSON(http.StatusOK, apiListWithTotal(out, total))
}

// ownSuggestions are those of one author, what they have to change first.
func ownSuggestions(profileID uint) *gorm.DB {
	return db.DB.Model(&models.Suggestion{}).Omit("content", "contacts", "notes").Where("author_id = ?", profileID).
		Order("CASE WHEN state = '" + models.SuggestionChanges + "' THEN 0 ELSE 1 END, sent_at DESC, id DESC")
}

// ownSuggestionRows are the viewer's own suggestions as their lists show them.
func ownSuggestionRows(c *gin.Context, rows []models.Suggestion) ([]suggestionRow, error) {
	results, err := suggestionResults(rows)
	if err != nil {
		return nil, err
	}
	unseen, err := unseenSuggestions(c.GetUint("user_id"), rows)
	if err != nil {
		log.Printf("suggestions: unseen of user %d: %v", c.GetUint("user_id"), err)
	}
	out := make([]suggestionRow, len(rows))
	for i, s := range rows {
		out[i] = suggestionRowOf(s, "", results[s.ID])
		out[i].Unseen = unseen[s.ID]
	}
	return out, nil
}

// suggestionResult is what became of the thing made from an accepted suggestion.
type suggestionResult struct {
	editable bool // a draft that its suggester may still work on (auth.CanFillDraft)
	public   bool // everybody can open it
}

// suggestionResults looks up what became of accepted suggestions. A thing that was
// hidden again or deleted is neither editable nor public.
func suggestionResults(rows []models.Suggestion) (map[uint]suggestionResult, error) {
	ids := []uint{}
	for _, s := range rows {
		if s.State == models.SuggestionAccepted {
			ids = append(ids, s.ID)
		}
	}
	out := map[uint]suggestionResult{}
	if len(ids) == 0 {
		return out, nil
	}
	var drafts, public []uint
	err := db.DB.Table("suggestion_draft d").Joins("JOIN suggestion s ON s.id = d.suggestion_id AND s.kind = d.kind").
		Where("s.id IN ?", ids).
		Where("NOT (d.kind = ? AND EXISTS (SELECT 1 FROM judge_contestproblem cp WHERE cp.problem_id = d.object_id))", models.SuggestProblem).
		Pluck("s.id", &drafts).Error
	exists := func(model any, where string, args ...any) *gorm.DB {
		return db.DB.Model(model).Select("id").Where(where, args...)
	}
	err = errors.Join(err, db.DB.Table("suggestion s").Where("s.id IN ?", ids).
		Where("(s.kind = ? AND s.result_id IN (?)) OR (s.kind = ? AND s.result_id IN (?)) OR (s.kind IN ? AND s.result_id IN (?))",
			models.SuggestProblem, exists(&models.Problem{}, "is_public = ? AND is_organization_private = ?", true, false),
			models.SuggestExam, exists(&models.Exam{}, "is_public = ?", true),
			[]string{models.SuggestOrganization, models.SuggestRight}, models.NotDissolved(exists(&models.Organization{}, "1 = 1"))).
		Pluck("s.id", &public).Error)
	for _, id := range public {
		out[id] = suggestionResult{public: true}
	}
	for _, id := range drafts {
		out[id] = suggestionResult{editable: true, public: out[id].public}
	}
	return out, err
}

// loadSuggestion answers 404 unless the viewer is the author or a reviewer.
func loadSuggestion(c *gin.Context) (s models.Suggestion, mine, reviewer, ok bool) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if err := db.DB.Where("id = ?", id).Limit(1).Find(&s).Error; err != nil {
		answerSuggestionError(c, err)
		return s, false, false, false
	}
	profileID, _ := auth.CurrentProfileID(c)
	mine = s.ID != 0 && s.AuthorID == profileID
	reviewer = s.ID != 0 && auth.HasPerm(c, auth.ReviewPerm(s.Kind))
	if !mine && !reviewer {
		c.JSON(http.StatusNotFound, apiUserError("suggestion not found"))
		return s, false, false, false
	}
	return s, mine, reviewer, true
}

// SuggestionDetail - GET /api/suggestion/:id
func SuggestionDetail(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	s, mine, reviewer, ok := loadSuggestion(c)
	if !ok {
		return
	}
	var files []models.SuggestionFile
	events := []struct {
		Action    string    `json:"action"`
		Comment   string    `json:"comment"`
		Actor     string    `json:"actor"`
		CreatedAt time.Time `json:"created_at"`
	}{}
	var author struct {
		Username string
		Rating   *int
	}
	results, err := suggestionResults([]models.Suggestion{s})
	err = errors.Join(err,
		db.DB.Where("suggestion_id = ?", s.ID).Find(&files).Error,
		db.DB.Table("suggestion_event e").Select("e.action, e.comment, u.username AS actor, e.created_at").
			Joins("JOIN judge_profile p ON p.id = e.actor_id").Joins("JOIN auth_user u ON u.id = p.user_id").
			Where("e.suggestion_id = ?", s.ID).Order("e.id").Scan(&events).Error,
		db.DB.Table("judge_profile p").Select("u.username, p.rating").Joins("JOIN auth_user u ON u.id = p.user_id").
			Where("p.id = ?", s.AuthorID).Scan(&author).Error)
	if !answerSuggestionError(c, err) {
		return
	}
	if mine { // seen here is seen in the notifications too
		readDecisions(c.GetUint("user_id"), s)
	}
	shown := map[string]suggestionFileOut{}
	for _, f := range files {
		shown[f.ID] = suggestionFileJSON(f)
	}
	out := gin.H{
		"suggestion": suggestionRowOf(s, author.Username, results[s.ID]), "version": s.Version, "mine": mine, "reviewer": reviewer,
		"content": suggestion.Decode[suggestion.Content](s.Content), "contacts": append([]suggestion.Contact{}, suggestion.Decode[[]suggestion.Contact](s.Contacts)...),
		"files": shown, "files_deleted": s.FilesDeletedAt != nil, "events": events,
	}
	if reviewer {
		out["author_rating"] = author.Rating
		out["notes"] = append([]suggestion.Note{}, suggestion.Decode[[]suggestion.Note](s.Notes)...)
		problems, err := draftsOf(s)
		if !answerSuggestionError(c, err) {
			return
		}
		out["drafts"] = problems
	}
	c.JSON(http.StatusOK, out)
}

type draftProblem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// draftsOf lists the problems made from the suggestion that are not published yet.
func draftsOf(s models.Suggestion) ([]draftProblem, error) {
	out := []draftProblem{}
	err := db.DB.Table("suggestion_draft d").Select("pr.code, pr.name").Joins("JOIN judge_problem pr ON pr.id = d.object_id").
		Where("d.suggestion_id = ? AND d.kind = ?", s.ID, models.SuggestProblem).Order("pr.id").Scan(&out).Error
	return out, err
}

var errSuggestionChanged = &suggestion.Refusal{Code: "changed", Text: "this suggestion was changed or decided in the meantime; reload it"}

// lockOpenSuggestion locks the suggestion while it may still be changed.
func lockOpenSuggestion(tx *gorm.DB, id uint, version int) (models.Suggestion, error) {
	var s models.Suggestion
	if err := lockRow(tx, &s, id, http.StatusNotFound, "suggestion not found"); err != nil {
		return s, err
	}
	// A draft that was being made when the server stopped is made again.
	if s.State == models.SuggestionAccepting && s.ClaimedAt != nil && time.Since(*s.ClaimedAt) > acceptingFor {
		s.State = models.SuggestionWaiting
	}
	if s.Version != version || (s.State != models.SuggestionWaiting && s.State != models.SuggestionChanges) {
		return s, errSuggestionChanged
	}
	return s, nil
}

// SuggestionUpdate - PATCH /api/suggestion/:id. The author changes it, and sends
// it again when changes were requested.
func SuggestionUpdate(c *gin.Context) {
	s, mine, _, ok := loadSuggestion(c)
	if !ok {
		return
	}
	req, ok := bindSuggestion(c)
	if !ok {
		return
	}
	if !mine {
		c.JSON(http.StatusForbidden, apiUserError("only its author changes a suggestion"))
		return
	}
	user, _, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	standing, err := auth.SuggesterStanding(c, s.AuthorID)
	if !answerSuggestionError(c, err) {
		return
	}
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	visible := func(q *gorm.DB) *gorm.DB { return q.Where(visSQL, visArgs...) }
	req.Kind = s.Kind
	if req.Content.Right != nil && s.ResultID != nil {
		req.Content.Right.OrganizationID = *s.ResultID
	}
	now, resent := time.Now(), false
	if !suggestionTx(c, func(tx *gorm.DB) error {
		if err := suggestion.LockPerson(tx, s.AuthorID); err != nil {
			return err
		}
		cur, err := lockOpenSuggestion(tx, s.ID, req.Version)
		if err != nil {
			return err
		}
		usage, err := suggestion.UsageOf(tx, s.AuthorID, standing.Trusted, time.Now())
		if err != nil {
			return err
		}
		if usage.BlockedUntil != nil {
			return usage.Refused(s.Kind)
		}
		if err := checkSuggestion(tx, visible, s.AuthorID, &req, standing); err != nil {
			return err
		}
		if req.Kind == models.SuggestRight {
			if _, err := checkRight(tx, s.AuthorID, req.Content.Right, s.ID, now); err != nil {
				return err
			}
		}
		resent = cur.State == models.SuggestionChanges
		action := "changed"
		cur.State, cur.Version, cur.ClaimedAt = models.SuggestionWaiting, cur.Version+1, nil
		cur.Title, cur.Content, cur.Contacts = req.Content.Title(), suggestion.JSON(req.Content), suggestion.JSON(req.Contacts)
		if resent {
			cur.SentAt, action = time.Now(), "resent"
		}
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		if err := suggestion.Attach(tx, &cur, &req.Content); err != nil {
			return err
		}
		if err := addSuggestionEvent(tx, cur.ID, cur.AuthorID, action, ""); err != nil {
			return err
		}
		if err := createAtOnce(tx, &cur, req.Content.Organization, now); err != nil {
			return err
		}
		s = cur
		return nil
	}) {
		return
	}
	if resent || s.State == models.SuggestionAccepted {
		announceSuggestion(s, user.Username, user.ID)
	}
	c.JSON(http.StatusOK, sentJSON(s, gin.H{"version": s.Version}))
}

// SuggestionWithdraw - POST /api/suggestion/:id/withdraw
func SuggestionWithdraw(c *gin.Context) {
	s, mine, _, ok := loadSuggestion(c)
	if !ok {
		return
	}
	if !mine {
		c.JSON(http.StatusForbidden, apiUserError("only its author withdraws a suggestion"))
		return
	}
	if !suggestionTx(c, func(tx *gorm.DB) error {
		cur, err := lockOpenSuggestion(tx, s.ID, s.Version)
		if err != nil {
			return err
		}
		now := time.Now()
		cur.State, cur.DecidedAt, cur.DecidedBy, cur.ClaimedAt = models.SuggestionWithdrawn, &now, &cur.AuthorID, nil
		if err := suggestion.Release(tx, s.ID, nil); err != nil {
			return err
		}
		cur.FilesDeletedAt = &now
		if err := tx.Save(&cur).Error; err != nil {
			return err
		}
		return addSuggestionEvent(tx, s.ID, s.AuthorID, "withdrawn", "")
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "suggestion withdrawn"})
}

// ExamChoices - GET /api/exam-choices: the categories and provinces to choose from.
func ExamChoices(c *gin.Context) {
	categories, places, err := examChoices()
	if !answerSuggestionError(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"categories": categories, "places": places})
}
