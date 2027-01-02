package v2

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/media"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// An uploader sees and deletes their own images only, and an image some page
// still shows is never deleted.
func TestUserImages(t *testing.T) {
	useTempMediaDir(t)
	fx := setupProblemListDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserImage{}))
	for _, in := range imageColumns {
		if !db.DB.Migrator().HasTable(in.table) {
			require.NoError(t, db.DB.Exec("CREATE TABLE "+in.table+" (id INTEGER PRIMARY KEY)").Error)
		}
		if !db.DB.Migrator().HasColumn(in.table, in.column) {
			require.NoError(t, db.DB.Exec("ALTER TABLE "+in.table+" ADD COLUMN "+in.column+" TEXT").Error)
		}
	}
	var other models.AuthUser
	require.NoError(t, db.DB.Where("username = ?", "sug").First(&other).Error)

	png, err := base64.StdEncoding.DecodeString(tinyPNGBase64)
	require.NoError(t, err)
	send := func(name string) string {
		body, contentType := multipartUpload(t, "image", name, png)
		req := httptest.NewRequest(http.MethodPost, "/user/markdown/image", body)
		req.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		authedRouter(fx.admin.ID, http.MethodPost, "/user/markdown/image", AdminMarkdownImageUpload).ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var got struct{ URL string }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		return got.URL
	}
	type listed struct {
		Total  int
		Images []struct {
			ID     uint
			URL    string
			Name   string
			UsedIn []string `json:"used_in"`
		}
	}
	list := func(userID uint) (got listed) {
		w := doRequest(authedRouter(userID, http.MethodGet, "/user/images", UserImageList), http.MethodGet, "/user/images", "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		return got
	}
	remove := func(userID, id uint) int {
		return doRequest(authedRouter(userID, http.MethodDelete, "/user/images/:id", UserImageDelete),
			http.MethodDelete, "/user/images/"+uintStr(id), "").Code
	}

	first, second := send("hình 1.png"), send("b.png")
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "typed").Update("description", "![x]("+first+")").Error)

	got := list(fx.admin.ID)
	require.Equal(t, 2, got.Total)
	require.Equal(t, second, got.Images[0].URL, "newest first")
	require.Empty(t, got.Images[0].UsedIn)
	require.Equal(t, "hình 1.png", got.Images[1].Name)
	require.Equal(t, []string{"typed"}, got.Images[1].UsedIn)
	require.Zero(t, list(other.ID).Total)

	require.Equal(t, http.StatusNotFound, remove(other.ID, got.Images[0].ID), "someone else's image")
	require.Equal(t, http.StatusConflict, remove(fx.admin.ID, got.Images[1].ID), "shown in a statement")
	require.NoError(t, db.DB.Exec("INSERT INTO django_flatpage (content) VALUES (?)", second).Error)
	require.Equal(t, http.StatusConflict, remove(fx.admin.ID, got.Images[0].ID), "shown on another page")
	require.NoError(t, db.DB.Exec("DELETE FROM django_flatpage").Error)

	require.Equal(t, http.StatusOK, remove(fx.admin.ID, got.Images[0].ID))
	_, err = os.Stat(filepath.Join(media.Dir, path.Base(second)))
	require.ErrorIs(t, err, os.ErrNotExist)
	require.FileExists(t, filepath.Join(media.Dir, path.Base(first)))
	require.Equal(t, 1, list(fx.admin.ID).Total)
}
