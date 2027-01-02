package admin

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/storage"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A stored pdf_url must not steer the delete outside the problem's data
// directory (audit finding AdminProblemPdfDelete-pdf_url-uncontained-delete).
func TestAdminProblemPdfDelete_RejectsTraversal(t *testing.T) {
	t.Chdir(t.TempDir())
	victim := filepath.Join("data", "problems", "P2", "testcase", "1.in")
	require.NoError(t, os.MkdirAll(filepath.Dir(victim), 0o755))
	require.NoError(t, os.WriteFile(victim, []byte("x"), 0o644))

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}))
	db.DB = database
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "P1", Name: "P1", PdfURL: "../P2/testcase/1.in"}).Error)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.DELETE("/problem/:code/pdf", AdminProblemPdfDelete)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/problem/P1/pdf", nil))

	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	_, statErr := os.Stat(victim)
	require.NoError(t, statErr, "victim file was deleted")
}

// failPDFUpdate lets every change of pdf_url fail.
func failPDFUpdate(t *testing.T) {
	t.Helper()
	require.NoError(t, db.DB.Callback().Update().Before("gorm:update").Register("fail_pdf", func(tx *gorm.DB) {
		if fields, ok := tx.Statement.Dest.(map[string]any); ok && fields["pdf_url"] != nil {
			tx.AddError(errors.New("update failed"))
		}
	}))
}

func TestAdminProblemPdfUpload(t *testing.T) {
	setupPolygonTest(t)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "P1", Name: "P1"}).Error)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/problem/:code/pdf", AdminProblemPdfUpload)
	r.DELETE("/problem/:code/pdf", AdminProblemPdfDelete)
	send := func(name string, content []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, err := mw.CreateFormFile("pdf_file", name)
		require.NoError(t, err)
		_, _ = part.Write(content)
		require.NoError(t, mw.Close())
		req := httptest.NewRequest(http.MethodPost, "/problem/P1/pdf", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	files := func() []string {
		got, err := filepath.Glob("data/problems/P1/*")
		require.NoError(t, err)
		return got
	}

	w := send("a.pdf", []byte("\x89PNG\r\n\x1a\n"))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), "not_pdf")
	w = send("a.pdf", append([]byte("%PDF-1.7"), make([]byte, storage.MaxPDFBytes)...))
	require.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	require.Contains(t, w.Body.String(), "pdf_too_large")
	require.Empty(t, files())

	require.Equal(t, http.StatusOK, send("a.pdf", []byte("%PDF-1")).Code)
	first := loadProblem(t, "P1").PdfURL
	require.Regexp(t, `^statement-[0-9a-f]{16}\.pdf$`, first)
	require.Equal(t, http.StatusOK, send("a.PDF", []byte("%PDF-2")).Code)
	second := loadProblem(t, "P1").PdfURL
	require.NotEqual(t, first, second)
	require.Len(t, files(), 2, "who reads the old one may go on")

	failPDFUpdate(t)
	require.Equal(t, http.StatusInternalServerError, send("a.pdf", []byte("%PDF-3")).Code)
	require.Equal(t, second, loadProblem(t, "P1").PdfURL)
	require.Len(t, files(), 2)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/problem/P1/pdf", nil))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.Len(t, files(), 2, "the row still names it")
}
