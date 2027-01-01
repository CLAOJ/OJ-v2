package v2

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// setupProblemDeleteDB builds every table the problem hard delete touches.
// Production runs real foreign keys (all RESTRICT on judge_problem), so a
// wrong delete order fails there; sqlite has no constraints, but the tables
// still have to exist for the deletes to run.
func setupProblemDeleteDB(t *testing.T) {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{},
		&models.License{}, &models.Judge{}, &models.ProblemGroup{}, &models.ProblemType{},
		// Contest is migrated before ContestProblem: GORM pulls it in through
		// Contest.Problems' many2many (same table, join columns only), and
		// migrating it first lets ContestProblem add the rest of the columns.
		&models.Contest{}, &models.ContestProblem{},
		&models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ProblemData{}, &models.ProblemTestCase{},
		&models.ProblemTranslation{}, &models.ProblemClarification{}, &models.LanguageLimit{}, &models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{},
		&models.Solution{}, &models.ContestMoss{}, &models.PlagiarismResult{},
		&models.PlagiarismAIReference{}, &models.Submission{},
		&models.Comment{}, &models.CommentVote{}, &models.CommentRevision{}, &models.CommentLock{},
		&models.LessonProblem{}, &models.ExamProblem{},
	))
	// v1's point-vote table has no GORM model, so AutoMigrate skips it; the
	// delete still has to clear its rows.
	require.NoError(t, database.Exec(
		"CREATE TABLE judge_problempointsvote (id integer PRIMARY KEY AUTOINCREMENT, problem_id int NOT NULL, voter_id int NOT NULL, points int NOT NULL)",
	).Error)
	db.DB = database
}

func seedDeleteProblem(t *testing.T, code string) models.Problem {
	t.Helper()
	group := models.ProblemGroup{Name: "group-" + code}
	require.NoError(t, db.DB.Create(&group).Error)
	now := time.Now()
	problem := models.Problem{
		Code: code, Name: "name-" + code, GroupID: group.ID,
		TimeLimit: 1, MemoryLimit: 64, Points: 100, Date: &now, IsPublic: true,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	return problem
}

// seedProblemDependents fills one row (or two) in every table that has to go
// with the problem: data, test cases, translation, clarification, language
// limit, MOSS/plagiarism rows, lesson link, editorial solution, point votes, the m2m join
// rows, and the comment thread (with votes and revisions) plus its lock.
func seedProblemDependents(t *testing.T, problem models.Problem) {
	t.Helper()
	id := problem.ID
	now := time.Now()

	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ProblemData{ProblemID: id}).Error)
	for _, tc := range []models.ProblemTestCase{
		{DatasetID: id, Order: 1, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
		{DatasetID: id, Order: 2, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
	} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&tc).Error)
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ProblemTranslation{
		ProblemID: id, Language: "vi", Name: "vi-" + problem.Code, Description: "d",
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ProblemClarification{
		ProblemID: id, Description: "clar", Date: now,
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.LanguageLimit{
		ProblemID: id, LanguageID: 1, TimeLimit: 2, MemoryLimit: 128,
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestMoss{
		ContestID: 1, ProblemID: id, Language: "cpp", SubmissionCount: 0,
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.PlagiarismResult{
		ContestID: 1, ProblemID: id, Language: "cpp", CreatedAt: now,
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.PlagiarismAIReference{
		ProblemID: id, Language: "cpp", Source: "int main(){}", Origin: "admin", CreatedAt: now,
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Solution{
		ProblemID: id, Content: "editorial", PublishOn: &now,
	}).Error)
	require.NoError(t, db.DB.Create(&models.LessonProblem{LessonID: 1, ProblemID: id}).Error)
	require.NoError(t, db.DB.Exec(
		"INSERT INTO judge_solution_authors (solution_id, profile_id) SELECT id, 1 FROM judge_solution WHERE problem_id = ?", id,
	).Error)
	require.NoError(t, db.DB.Exec(
		"INSERT INTO judge_problempointsvote (problem_id, voter_id, points) VALUES (?, 1, 10)", id,
	).Error)
	for _, q := range []string{
		"INSERT INTO judge_problem_types (problem_id, problemtype_id) VALUES (?, 1)",
		"INSERT INTO judge_problem_authors (problem_id, profile_id) VALUES (?, 1)",
		"INSERT INTO judge_problem_curators (problem_id, profile_id) VALUES (?, 1)",
		"INSERT INTO judge_problem_testers (problem_id, profile_id) VALUES (?, 1)",
		"INSERT INTO judge_problem_allowed_languages (problem_id, language_id) VALUES (?, 1)",
		"INSERT INTO judge_problem_organizations (problem_id, organization_id) VALUES (?, 1)",
		"INSERT INTO judge_problem_banned_users (problem_id, profile_id) VALUES (?, 1)",
		"INSERT INTO judge_judge_problems (problem_id, judge_id) VALUES (?, 1)",
	} {
		require.NoError(t, db.DB.Exec(q, id).Error)
	}

	for _, page := range []string{"p:" + problem.Code, "s:" + problem.Code} {
		parent := models.Comment{
			AuthorID: 1, Time: now, Page: page, Body: "root", Lft: 1, Rght: 4, TreeID: 1, Level: 0,
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&parent).Error)
		reply := models.Comment{
			AuthorID: 1, Time: now, Page: page, Body: "reply", ParentID: &parent.ID,
			Lft: 2, Rght: 3, TreeID: 1, Level: 1,
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&reply).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.CommentVote{
			CommentID: parent.ID, VoterID: 2, Score: 1,
		}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.CommentRevision{
			CommentID: parent.ID, EditorID: 1, Time: now, Body: "root",
		}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.CommentLock{Page: page}).Error)
	}
}

func countRows(t *testing.T, table, where string, args ...any) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.DB.Raw("SELECT COUNT(*) FROM "+table+" WHERE "+where, args...).Scan(&n).Error)
	return n
}

func deleteProblemViaAPI(t *testing.T, code string) (int, map[string]any) {
	t.Helper()
	router := authedRouter(1, http.MethodDelete, "/admin/problem/:code", AdminProblemDelete)
	w := doRequest(router, http.MethodDelete, "/admin/problem/"+code, "")
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	return w.Code, body
}

func TestAdminProblemDelete_RemovesProblemAndDependents(t *testing.T) {
	setupProblemDeleteDB(t)
	problem := seedDeleteProblem(t, "gone")
	seedProblemDependents(t, problem)

	keep := seedDeleteProblem(t, "keep")
	seedProblemDependents(t, keep)

	status, body := deleteProblemViaAPI(t, "gone")
	require.Equal(t, http.StatusOK, status, body)
	require.Equal(t, true, body["success"])
	require.Equal(t, "problem deleted", body["message"])

	require.Equal(t, int64(0), countRows(t, "judge_problem", "id = ?", problem.ID))
	for _, tc := range []struct {
		table string
		where string
	}{
		{"judge_problemdata", "problem_id = ?"},
		{"judge_problemtestcase", "dataset_id = ?"},
		{"judge_problemtranslation", "problem_id = ?"},
		{"judge_problemclarification", "problem_id = ?"},
		{"judge_languagelimit", "problem_id = ?"},
		{"judge_contestmoss", "problem_id = ?"},
		{"plagiarism_result", "problem_id = ?"},
		{"plagiarism_ai_reference", "problem_id = ?"},
		{"judge_solution", "problem_id = ?"},
		{"judge_problempointsvote", "problem_id = ?"},
		{"judge_problem_types", "problem_id = ?"},
		{"judge_problem_authors", "problem_id = ?"},
		{"judge_problem_curators", "problem_id = ?"},
		{"judge_problem_testers", "problem_id = ?"},
		{"judge_problem_allowed_languages", "problem_id = ?"},
		{"judge_problem_organizations", "problem_id = ?"},
		{"judge_problem_banned_users", "problem_id = ?"},
		{"judge_judge_problems", "problem_id = ?"},
		{"lesson_problem", "problem_id = ?"},
	} {
		require.Equal(t, int64(0), countRows(t, tc.table, tc.where, problem.ID), tc.table)
	}
	require.Equal(t, int64(0), countRows(t, "judge_comment", "page IN ('p:gone', 's:gone')"))
	require.Equal(t, int64(0), countRows(t, "judge_commentlock", "page IN ('p:gone', 's:gone')"))
	// One thread per page was seeded for each problem: the deleted problem's
	// votes and revisions go, the kept problem's stay.
	require.Equal(t, int64(2), countRows(t, "judge_commentvote", "1 = 1"))
	require.Equal(t, int64(2), countRows(t, "judge_commentrevision", "1 = 1"))
	require.Equal(t, int64(1), countRows(t, "judge_solution_authors", "1 = 1"))

	// The other problem keeps everything it had.
	require.Equal(t, int64(1), countRows(t, "judge_problem", "id = ?", keep.ID))
	require.Equal(t, int64(1), countRows(t, "judge_problemdata", "problem_id = ?", keep.ID))
	require.Equal(t, int64(2), countRows(t, "judge_problemtestcase", "dataset_id = ?", keep.ID))
	require.Equal(t, int64(4), countRows(t, "judge_comment", "page IN ('p:keep', 's:keep')"))
	require.Equal(t, int64(2), countRows(t, "judge_commentlock", "page IN ('p:keep', 's:keep')"))
	require.Equal(t, int64(1), countRows(t, "judge_solution", "problem_id = ?", keep.ID))
	require.Equal(t, int64(1), countRows(t, "lesson_problem", "problem_id = ?", keep.ID))
}

func TestAdminProblemDelete_WithSubmission_Conflict(t *testing.T) {
	setupProblemDeleteDB(t)
	problem := seedDeleteProblem(t, "subbed")
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{
		UserID: 1, ProblemID: problem.ID, LanguageID: 1, Date: time.Now(), Status: "AC",
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ProblemData{ProblemID: problem.ID}).Error)

	status, body := deleteProblemViaAPI(t, "subbed")
	require.Equal(t, http.StatusConflict, status, body)
	msg, _ := body["error"].(string)
	require.Contains(t, msg, "has 1 submission")
	require.Contains(t, msg, "hide it instead")

	// Nothing was changed.
	require.Equal(t, int64(1), countRows(t, "judge_problem", "id = ?", problem.ID))
	require.Equal(t, int64(1), countRows(t, "judge_problemdata", "problem_id = ?", problem.ID))
	require.Equal(t, int64(1), countRows(t, "judge_submission", "problem_id = ?", problem.ID))
}

func TestAdminProblemDelete_InContest_Conflict(t *testing.T) {
	setupProblemDeleteDB(t)
	problem := seedDeleteProblem(t, "contested")
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{
		ProblemID: problem.ID, ContestID: 1, Points: 100, Partial: true, Order: 1,
	}).Error)

	status, body := deleteProblemViaAPI(t, "contested")
	require.Equal(t, http.StatusConflict, status, body)
	msg, _ := body["error"].(string)
	require.Contains(t, msg, "is used in 1 contest")

	require.Equal(t, int64(1), countRows(t, "judge_problem", "id = ?", problem.ID))
	require.Equal(t, int64(1), countRows(t, "judge_contestproblem", "problem_id = ?", problem.ID))
}

func TestAdminProblemDelete_UnknownCode_NotFound(t *testing.T) {
	setupProblemDeleteDB(t)

	status, body := deleteProblemViaAPI(t, "nope")
	require.Equal(t, http.StatusNotFound, status, body)
	require.Equal(t, "problem not found", body["error"])
}
