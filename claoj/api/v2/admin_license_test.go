package v2

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupLicenseDB(t *testing.T) {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.License{}))
	db.DB = database
}

func seedLicense(t *testing.T, key, name string) models.License {
	t.Helper()
	lic := models.License{Key: key, Name: name, Link: "https://example.com/" + key, Display: name, Icon: "", Text: ""}
	require.NoError(t, db.DB.Create(&lic).Error)
	return lic
}

// The admin search box sends `search`; it narrows the page and the total is
// counted on the same filtered query.
func TestAdminLicenseList_SearchFiltersListAndTotal(t *testing.T) {
	setupLicenseDB(t)
	seedLicense(t, "CC_BY", "Creative Commons BY")
	seedLicense(t, "CCXBY", "Creative Commons XBY")
	seedLicense(t, "MIT", "MIT License")
	router := authedRouter(1, http.MethodGet, "/admin/licenses", AdminLicenseList)

	type body struct {
		Data  []map[string]any `json:"data"`
		Total int64            `json:"total"`
	}
	list := func(query string) body {
		t.Helper()
		w := doRequest(router, http.MethodGet, "/admin/licenses"+query, "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var b body
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
		return b
	}

	t.Run("matches key", func(t *testing.T) {
		b := list("?search=MIT")
		require.Equal(t, int64(1), b.Total)
		require.Equal(t, "MIT", b.Data[0]["key"])
	})

	t.Run("matches name", func(t *testing.T) {
		b := list("?search=License")
		require.Equal(t, int64(1), b.Total)
		require.Equal(t, "MIT", b.Data[0]["key"])
	})

	t.Run("no match is empty", func(t *testing.T) {
		b := list("?search=apache")
		require.Equal(t, int64(0), b.Total)
		require.Empty(t, b.Data)
	})

	t.Run("blank search does not filter", func(t *testing.T) {
		require.Equal(t, int64(3), list("?search=").Total)
	})

	t.Run("total counts the filter, not the page", func(t *testing.T) {
		b := list("?search=Creative&page_size=1")
		require.Equal(t, int64(2), b.Total)
		require.Len(t, b.Data, 1)
	})

	t.Run("LIKE wildcards are literal", func(t *testing.T) {
		require.Equal(t, int64(1), list("?search=CC_BY").Total, "'_' must not act as a wildcard")
		require.Equal(t, int64(2), list("?search=CC").Total)
		require.Equal(t, int64(0), list("?search=C%25").Total, "'%' must not act as a wildcard")
	})
}
