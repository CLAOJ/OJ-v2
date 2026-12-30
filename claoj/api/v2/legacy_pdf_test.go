package v2

import (
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const legacyPDFFile = "72137fb3-a657-4c3e-ae9f-ba1dbb4b7266.pdf"

func setupLegacyPDFDB(t *testing.T) {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}))
	db.DB = database
}

func TestLegacyPDFRedirectsPublicProblem(t *testing.T) {
	setupLegacyPDFDB(t)
	require.NoError(t, db.DB.Create(&models.Problem{
		Code: "triangular", Name: "Triangular", PdfURL: "/pdf/" + legacyPDFFile, IsPublic: true,
	}).Error)

	router := cmsRouter(0, http.MethodGet, "/legacy-pdf/:file", LegacyPDFRedirect)
	w := doRequest(router, http.MethodGet, "/legacy-pdf/"+legacyPDFFile, "")

	require.Equal(t, http.StatusMovedPermanently, w.Code)
	require.Equal(t, "/problem/triangular", w.Header().Get("Location"))
	require.Equal(t, "public, max-age=86400", w.Header().Get("Cache-Control"))
}

func TestLegacyPDFHidesPrivateProblem(t *testing.T) {
	setupLegacyPDFDB(t)
	require.NoError(t, db.DB.Create(&models.Problem{
		Code: "hidden", Name: "Hidden", PdfURL: "/pdf/private.pdf",
	}).Error)
	require.NoError(t, db.DB.Create(&models.Problem{
		Code: "orgonly", Name: "Org", PdfURL: "/pdf/org.pdf", IsPublic: true, IsOrganizationPrivate: true,
	}).Error)

	router := cmsRouter(0, http.MethodGet, "/legacy-pdf/:file", LegacyPDFRedirect)
	for _, file := range []string{"private.pdf", "org.pdf"} {
		w := doRequest(router, http.MethodGet, "/legacy-pdf/"+file, "")
		require.Equal(t, http.StatusNotFound, w.Code, file)
		require.Empty(t, w.Header().Get("Location"), file)
	}
}

func TestLegacyPDFUnknownFile(t *testing.T) {
	setupLegacyPDFDB(t)

	router := cmsRouter(0, http.MethodGet, "/legacy-pdf/:file", LegacyPDFRedirect)
	w := doRequest(router, http.MethodGet, "/legacy-pdf/nope.pdf", "")

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestLegacyPDFRejectsTraversal(t *testing.T) {
	setupLegacyPDFDB(t)

	router := cmsRouter(0, http.MethodGet, "/legacy-pdf/:file", LegacyPDFRedirect)
	for _, file := range []string{"..", "..%2Fsecret.pdf"} {
		w := doRequest(router, http.MethodGet, "/legacy-pdf/"+file, "")
		require.Equal(t, http.StatusNotFound, w.Code, file)
	}
}
