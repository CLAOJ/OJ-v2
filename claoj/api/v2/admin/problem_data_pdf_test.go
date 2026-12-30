package admin

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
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
