// Package suggestion holds the rules for problems, exams and organizations that
// users propose: what one contains, how many a person may send, and its files.
package suggestion

import (
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
)

const (
	maxStatement = 100_000 // bytes; the site cuts a longer statement
	maxSolution  = 50_000  // bytes; solution and code share one editorial
	maxCode      = 45_000
	maxNote      = 2_000 // characters
	maxLink      = 1_000
	maxProblems  = 30
	maxContacts  = 5

	minAbout   = 50 // characters
	minPurpose = 30
)

// Refusal is a reason the sender can act on. Code is what the web translates.
type Refusal struct {
	Code  string
	Field string // the input at fault, such as problems.2.points
	Text  string
	Args  map[string]any
}

func (r *Refusal) Error() string { return r.Text }

func refuse(field, code, text string) error { return &Refusal{Code: code, Field: field, Text: text} }

// Material is an uploaded file or a link to a cloud drive.
type Material struct {
	File string `json:"file,omitempty"` // SuggestionFile.ID
	Link string `json:"link,omitempty"`
}

func (m Material) given() bool { return m.File != "" || m.Link != "" }

// Problem is the material of one problem.
type Problem struct {
	Name          string   `json:"name"`
	Statement     string   `json:"statement,omitempty"` // Markdown
	StatementFile Material `json:"statement_file"`      // PDF
	Archive       Material `json:"archive"`             // tests, or a Polygon package
	Types         []uint   `json:"types,omitempty"`
	Solution      string   `json:"solution,omitempty"`
	Code          string   `json:"code,omitempty"`
	Language      string   `json:"language,omitempty"` // judge_language.key of Code
	Note          string   `json:"note,omitempty"`     // to the reviewer
}

// ExamProblem is a new problem, or one on the site when Existing is its code.
type ExamProblem struct {
	Problem
	Existing string  `json:"existing,omitempty"`
	Points   float64 `json:"points"`
	Folder   string  `json:"folder,omitempty"` // its tests in the common archive, a Group.Folder
}

type Exam struct {
	Name         string        `json:"name"`
	Date         string        `json:"date"` // 2026-03-05
	CategoryID   uint          `json:"category_id,omitempty"`
	CategoryName string        `json:"category_name,omitempty"` // proposed
	Paper        Material      `json:"paper"`
	Tests        Material      `json:"tests"` // of all problems
	Note         string        `json:"note,omitempty"`
	Problems     []ExamProblem `json:"problems"`
}

type Organization struct {
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	About   string `json:"about"`
	Purpose string `json:"purpose"`
	Logo    string `json:"logo,omitempty"`  // address of an image
	Proof   string `json:"proof,omitempty"` // SuggestionFile.ID
	// Problems asks for the right to create problems too, which needs a review.
	Problems bool `json:"problems,omitempty"`
}

// Right asks for the right of an organization to create problems.
type Right struct {
	OrganizationID uint   `json:"organization_id"`
	Name           string `json:"name"` // of the organization, set by the server
	Reason         string `json:"reason"`
}

// Content is what a suggestion consists of; the part of its kind is set.
type Content struct {
	Problem      *Problem      `json:"problem,omitempty"`
	Exam         *Exam         `json:"exam,omitempty"`
	Organization *Organization `json:"organization,omitempty"`
	Right        *Right        `json:"right,omitempty"`
}

// Contact is a way to reach the suggester.
type Contact struct {
	Type  string `json:"type"` // email, discord, facebook, zalo or other
	Value string `json:"value"`
}

var contactTypes = []string{"email", "discord", "facebook", "zalo", "other"}

// SlugRe is the form of an organization's address.
var SlugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Title is the name shown in lists.
func (c *Content) Title() string {
	switch {
	case c.Problem != nil:
		return c.Problem.Name
	case c.Exam != nil:
		return c.Exam.Name
	case c.Organization != nil:
		return c.Organization.Name
	case c.Right != nil:
		return c.Right.Name
	}
	return ""
}

// Files lists the files the content names, with the kind each must have.
func (c *Content) Files() map[string]string {
	files := map[string]string{}
	add := func(id, kind string) {
		if id != "" {
			files[id] = kind
		}
	}
	problem := func(p Problem) {
		add(p.StatementFile.File, FilePDF)
		add(p.Archive.File, FileArchive)
	}
	switch {
	case c.Problem != nil:
		problem(*c.Problem)
	case c.Exam != nil:
		add(c.Exam.Paper.File, FilePDF)
		add(c.Exam.Tests.File, FileArchive)
		for _, p := range c.Exam.Problems {
			problem(p.Problem)
		}
	case c.Organization != nil:
		add(c.Organization.Proof, FileProof)
	}
	return files
}

// Check trims the content and returns a *Refusal when it cannot be sent.
// report describes an uploaded archive.
func (c *Content) Check(kind string, report func(fileID string) Report) error {
	switch {
	case kind == models.SuggestProblem && c.Problem != nil:
		c.Exam, c.Organization, c.Right = nil, nil, nil
		return c.Problem.check("", true, report)
	case kind == models.SuggestExam && c.Exam != nil:
		c.Problem, c.Organization, c.Right = nil, nil, nil
		return c.Exam.check(report)
	case kind == models.SuggestOrganization && c.Organization != nil:
		c.Problem, c.Exam, c.Right = nil, nil, nil
		return c.Organization.check()
	case kind == models.SuggestRight && c.Right != nil:
		c.Problem, c.Exam, c.Organization = nil, nil, nil
		c.Right.Reason = strings.TrimSpace(c.Right.Reason)
		return checkLength("reason", c.Right.Reason, minPurpose, 8_000)
	}
	return refuse("", "invalid", "the content does not fit the kind")
}

func checkName(field string, name *string, limit int) error {
	*name = strings.TrimSpace(*name)
	if *name == "" {
		return refuse(field, "required", "a name is needed")
	}
	if n := utf8.RuneCountInString(*name); n > limit || len(*name) > 2*limit {
		return &Refusal{Code: "too_long", Field: field, Text: fmt.Sprintf("the name is longer than %d characters", limit), Args: map[string]any{"max": limit}}
	}
	return nil
}

func checkText(field, text string, limit int) error {
	if len(text) > limit {
		return &Refusal{Code: "too_long", Field: field, Text: fmt.Sprintf("the text is longer than %d bytes", limit), Args: map[string]any{"max": limit}}
	}
	return nil
}

// checkLength is checkText with a least number of characters.
func checkLength(field, text string, least, limit int) error {
	if utf8.RuneCountInString(text) < least {
		return &Refusal{Code: "too_short", Field: field, Text: fmt.Sprintf("write at least %d characters", least), Args: map[string]any{"min": least}}
	}
	return checkText(field, text, limit)
}

func (m *Material) check(field string) error {
	m.Link = strings.TrimSpace(m.Link)
	if m.File != "" {
		m.Link = ""
	}
	if m.Link == "" {
		return nil
	}
	u, err := url.Parse(m.Link)
	if err != nil || u.Scheme != "https" || u.User != nil || !strings.Contains(u.Hostname(), ".") || len(m.Link) > maxLink {
		return refuse(field, "bad_link", "a link must start with https:// and lead to a cloud drive")
	}
	return nil
}

func (p *Problem) check(at string, needsStatement bool, report func(string) Report) error {
	p.Statement, p.Solution, p.Note = strings.TrimSpace(p.Statement), strings.TrimSpace(p.Solution), strings.TrimSpace(p.Note)
	if err := p.StatementFile.check(at + "statement"); err != nil {
		return err
	}
	if err := p.Archive.check(at + "archive"); err != nil {
		return err
	}
	fromPackage := false
	if p.Archive.File != "" {
		r := report(p.Archive.File)
		fromPackage = r.Package
		if strings.TrimSpace(p.Name) == "" {
			p.Name = r.Name
		}
	}
	if err := checkName(at+"name", &p.Name, 100); err != nil {
		return err
	}
	// A link to an archive may be a package, which only a reviewer can tell.
	if needsStatement && p.Statement == "" && !p.StatementFile.given() && !fromPackage && p.Archive.Link == "" {
		return refuse(at+"statement", "statement_required", "write or attach the statement, or attach a Polygon package")
	}
	if len(p.Types) > 20 {
		return refuse(at+"types", "invalid", "too many types")
	}
	for _, t := range []struct {
		field, text string
		limit       int
	}{{"statement", p.Statement, maxStatement}, {"solution", p.Solution, maxSolution}, {"code", p.Code, maxCode}, {"note", p.Note, 4 * maxNote}} {
		if err := checkText(at+t.field, t.text, t.limit); err != nil {
			return err
		}
	}
	if strings.TrimSpace(p.Code) == "" {
		p.Code, p.Language = "", ""
	}
	if len(p.Language) > 20 {
		return refuse(at+"language", "invalid", "unknown language")
	}
	return nil
}

func (e *Exam) check(report func(string) Report) error {
	e.CategoryName, e.Note = strings.TrimSpace(e.CategoryName), strings.TrimSpace(e.Note)
	if err := checkName("name", &e.Name, 150); err != nil {
		return err
	}
	date, err := time.Parse(time.DateOnly, e.Date)
	if err != nil || date.Year() < 1980 || date.Year() > 2100 {
		return refuse("date", "bad_date", "choose the date of the exam")
	}
	if e.CategoryID == 0 {
		if err := checkName("category", &e.CategoryName, 100); err != nil {
			return err
		}
	} else {
		e.CategoryName = ""
	}
	if err := e.Paper.check("paper"); err != nil {
		return err
	}
	if !e.Paper.given() {
		return refuse("paper", "paper_required", "attach the PDF of the whole paper, or a link to it")
	}
	if err := e.Tests.check("tests"); err != nil {
		return err
	}
	if err := checkText("note", e.Note, 4*maxNote); err != nil {
		return err
	}
	if len(e.Problems) == 0 || len(e.Problems) > maxProblems {
		return &Refusal{Code: "problem_count", Field: "problems", Text: fmt.Sprintf("an exam has 1 to %d problems", maxProblems), Args: map[string]any{"max": maxProblems}}
	}
	for i := range e.Problems {
		p := &e.Problems[i]
		at := fmt.Sprintf("problems.%d.", i)
		if p.Points <= 0 || p.Points > 1000 || math.Abs(p.Points*100-math.Round(p.Points*100)) > 1e-6 {
			return refuse(at+"points", "bad_points", "points are above 0, at most 1000, with at most 2 decimals")
		}
		p.Existing = strings.TrimSpace(p.Existing)
		if p.Existing != "" {
			if slices.ContainsFunc(e.Problems[:i], func(q ExamProblem) bool { return strings.EqualFold(q.Existing, p.Existing) }) {
				return refuse(at+"existing", "listed_twice", "a problem is listed twice")
			}
			p.Problem, p.Folder = Problem{Name: p.Name}, ""
			continue
		}
		if err := p.Problem.check(at, false, report); err != nil {
			return err
		}
		if e.Tests.File == "" || p.Archive.given() {
			p.Folder = ""
		}
		if len(p.Folder) > 1024 {
			return refuse(at+"folder", "invalid", "unknown folder")
		}
	}
	return nil
}

func (o *Organization) check() error {
	o.Slug, o.About, o.Purpose = strings.TrimSpace(o.Slug), strings.TrimSpace(o.About), strings.TrimSpace(o.Purpose)
	if err := checkName("name", &o.Name, 128); err != nil {
		return err
	}
	if len(o.Slug) > 60 || !SlugRe.MatchString(o.Slug) {
		return refuse("slug", "bad_slug", "an address has at most 60 characters of a-z, 0-9 and single hyphens between them")
	}
	for _, t := range []struct {
		field, text string
		min, max    int
	}{{"about", o.About, minAbout, 20_000}, {"purpose", o.Purpose, minPurpose, 8_000}} {
		if err := checkLength(t.field, t.text, t.min, t.max); err != nil {
			return err
		}
	}
	if o.Logo != "" {
		u, err := url.Parse(o.Logo)
		local := err == nil && u.Host == "" && u.Scheme == "" && strings.HasPrefix(u.Path, "/") && !strings.HasPrefix(o.Logo, "//")
		if err != nil || len(o.Logo) > 150 || !(local || u.Scheme == "https") {
			return refuse("logo", "bad_logo", "choose the logo again")
		}
	}
	return nil
}

// CheckContacts trims the contacts; a problem or exam needs one.
func CheckContacts(kind string, contacts []Contact) ([]Contact, error) {
	if kind == models.SuggestOrganization || kind == models.SuggestRight {
		return []Contact{}, nil
	}
	out := []Contact{}
	for i, c := range contacts {
		c.Value = strings.TrimSpace(c.Value)
		if c.Value == "" {
			continue
		}
		field := fmt.Sprintf("contacts.%d", i)
		if !slices.Contains(contactTypes, c.Type) || utf8.RuneCountInString(c.Value) > 200 {
			return nil, refuse(field, "bad_contact", "check this contact")
		}
		if c.Type == "email" {
			if a, err := mail.ParseAddress(c.Value); err != nil || a.Address != c.Value {
				return nil, refuse(field, "bad_email", "this is not a mail address")
			}
		}
		out = append(out, c)
	}
	if len(out) == 0 || len(out) > maxContacts {
		return nil, refuse("contacts", "contact_required", "give 1 to 5 ways to contact you")
	}
	return out, nil
}

// Note is something accepting could not do by itself.
type Note struct {
	Code    string `json:"code"`
	Problem string `json:"problem,omitempty"` // code of the draft it is about
	Detail  string `json:"detail,omitempty"`
	// Message is what importing a package says, with code "package_note".
	Message *polygon.Message `json:"message,omitempty"`
}

// JSON encodes a value of this package, which never fails.
func JSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

// Decode reads what JSON wrote; a broken row reads as empty.
func Decode[T any](raw string) T {
	var v T
	_ = json.Unmarshal([]byte(raw), &v)
	return v
}
