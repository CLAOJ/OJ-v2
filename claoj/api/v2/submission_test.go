package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

const testSubmissionFileSource = "/api/submission-file/0123456789abcdef.zip"

// A file-only submission's source is the uploaded file's public URL. v1
// (judge/views/submission.py) gives it only to the submitter, so a public
// submission must not advertise the URL to anonymous or unrelated viewers.
func TestSubmissionDetail_FileOnlySourceOnlyForOwnerAndSuperuser(t *testing.T) {
	setupAdminSubmissionDB(t)

	owner := newSubmissionUser(t, "owner", false)
	other := newSubmissionUser(t, "other", false)
	root := newSubmissionUser(t, "root", true)

	var ownerProfile models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", owner.ID).First(&ownerProfile).Error)

	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "p1", Name: "Problem", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)

	fileLang := models.Language{Key: "ZIP", Name: "ZIP", Extension: "zip", FileOnly: true, FileSizeLimit: 8}
	require.NoError(t, db.DB.Create(&fileLang).Error)
	textLang := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&textLang).Error)

	fileSub := models.Submission{UserID: ownerProfile.ID, ProblemID: problem.ID, LanguageID: fileLang.ID, Date: time.Now(), Status: "D"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&fileSub).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.SubmissionSource{SubmissionID: fileSub.ID, Source: testSubmissionFileSource}).Error)

	textSub := models.Submission{UserID: ownerProfile.ID, ProblemID: problem.ID, LanguageID: textLang.ID, Date: time.Now(), Status: "D"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&textSub).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.SubmissionSource{SubmissionID: textSub.ID, Source: "int main(){}"}).Error)

	status := func(user *models.AuthUser, id uint) int {
		var router *gin.Engine
		if user == nil {
			gin.SetMode(gin.TestMode)
			router = gin.New()
			router.GET("/submission/:id", SubmissionDetail)
		} else {
			router = authedRouter(user.ID, http.MethodGet, "/submission/:id", SubmissionDetail)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/submission/"+itoa(id), nil))
		return w.Code
	}
	detail := func(user *models.AuthUser, id uint) map[string]any {
		var router *gin.Engine
		if user == nil {
			gin.SetMode(gin.TestMode)
			router = gin.New()
			router.GET("/submission/:id", SubmissionDetail)
		} else {
			router = authedRouter(user.ID, http.MethodGet, "/submission/:id", SubmissionDetail)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/submission/"+itoa(id), nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}

	// v1 Submission.can_see_detail: anonymous viewers, and logged-in users who
	// have not fully solved the problem (default "all-solved" visibility), see
	// nothing of someone else's submission.
	for _, id := range []uint{fileSub.ID, textSub.ID} {
		require.Equal(t, http.StatusForbidden, status(nil, id))
		require.Equal(t, http.StatusForbidden, status(&other, id))
	}

	// Once the other user has a full-points AC on the problem they may look.
	var otherProfile models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", other.ID).First(&otherProfile).Error)
	ac, full := "AC", problem.Points
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{UserID: otherProfile.ID, ProblemID: problem.ID, LanguageID: textLang.ID, Date: time.Now(), Status: "D", Result: &ac, Points: &full}).Error)

	// Even then a file-only submission's URL stays with its submitter.
	stranger := detail(&other, fileSub.ID)
	require.Equal(t, "", stranger["source"])

	// Owner and superuser get the stored file URL.
	for _, user := range []*models.AuthUser{&owner, &root} {
		body := detail(user, fileSub.ID)
		require.Equal(t, testSubmissionFileSource, body["source"])
	}

	// A text source is visible to the solver.
	require.Equal(t, "int main(){}", detail(&other, textSub.ID)["source"])
}

// A private problem hid its submissions from everyone, admins included
// (claoj.edu.vn/submission/188106 on private dominos2). It must hide them
// only from viewers who fail can_see_detail.
func TestSubmissionDetail_PrivateProblemVisibleToSuperuser(t *testing.T) {
	setupAdminSubmissionDB(t)
	owner := newSubmissionUser(t, "owner", false)
	other := newSubmissionUser(t, "other", false)
	root := newSubmissionUser(t, "root", true)
	var ownerProfile models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", owner.ID).First(&ownerProfile).Error)

	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "priv", Name: "Private", GroupID: group.ID, IsPublic: false, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	sub := models.Submission{UserID: ownerProfile.ID, ProblemID: problem.ID, LanguageID: lang.ID, Date: time.Now(), Status: "D"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&sub).Error)

	status := func(user *models.AuthUser) int {
		var router *gin.Engine
		if user == nil {
			gin.SetMode(gin.TestMode)
			router = gin.New()
			router.GET("/submission/:id", SubmissionDetail)
		} else {
			router = authedRouter(user.ID, http.MethodGet, "/submission/:id", SubmissionDetail)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/submission/"+itoa(sub.ID), nil))
		return w.Code
	}
	require.Equal(t, http.StatusOK, status(&root))
	require.Equal(t, http.StatusOK, status(&owner))
	require.Equal(t, http.StatusNotFound, status(&other))
	require.Equal(t, http.StatusNotFound, status(nil))
}

// The submitter sees the compiler log of a CE so they can fix it (v1
// status-testcases.html); an IE's internal judge message stays hidden.
func TestSubmissionDetail_CompileErrorLogShownInternalErrorHidden(t *testing.T) {
	setupAdminSubmissionDB(t)
	owner := newSubmissionUser(t, "owner", false)
	var ownerProfile models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", owner.ID).First(&ownerProfile).Error)

	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "p1", Name: "Problem", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)

	errorOf := func(status, log string) any {
		sub := models.Submission{UserID: ownerProfile.ID, ProblemID: problem.ID, LanguageID: lang.ID, Date: time.Now(), Status: status, Error: &log}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&sub).Error)
		router := authedRouter(owner.ID, http.MethodGet, "/submission/:id", SubmissionDetail)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/submission/"+itoa(sub.ID), nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body["error"]
	}

	require.Equal(t, "main.cpp:1: error: expected ';'", errorOf("CE", "main.cpp:1: error: expected ';'"))
	require.Equal(t, "warning: unused", errorOf("D", "warning: unused"))
	require.Equal(t, "", errorOf("IE", "judge crashed at /srv/secret"))
}
