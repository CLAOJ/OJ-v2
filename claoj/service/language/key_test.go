package language

import (
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestUpdateLanguage_ChangesKey(t *testing.T) {
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	var err error
	db.DB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.DB.AutoMigrate(&models.Language{}))
	a, b := models.Language{Key: "CPP17", Name: "C++17"}, models.Language{Key: "PY3", Name: "Python"}
	require.NoError(t, db.DB.Create(&a).Error)
	require.NoError(t, db.DB.Create(&b).Error)

	change := func(key string) error {
		_, err := NewLanguageService().UpdateLanguage(UpdateLanguageRequest{LanguageID: a.ID, Key: &key})
		return err
	}
	require.ErrorIs(t, change("PY3"), ErrLanguageKeyExists)
	require.ErrorIs(t, change(""), ErrEmptyLanguageKey)
	require.NoError(t, change("CPP17"))
	require.NoError(t, change("CPP20"))
	require.NoError(t, db.DB.First(&a, a.ID).Error)
	require.Equal(t, "CPP20", a.Key)
}
