package v2

import (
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

// Revisions of a hidden (moderated or deleted) comment must stay hidden from
// non-moderators (audit finding CommentRevisionList:hidden-comment-revisions).
func TestCommentRevisionList_HiddenCommentIs404ForNonModerator(t *testing.T) {
	setupVisibilityDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Comment{}, &models.CommentRevision{}))
	reader := models.AuthUser{Username: "reader", IsActive: true, DateJoined: time.Now()}
	require.NoError(t, db.DB.Create(&reader).Error)
	author := models.Profile{UserID: 99, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&author).Error)
	cm := models.Comment{AuthorID: author.ID, Time: time.Now(), Page: "p:p1", Body: "[deleted]", Hidden: true}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&cm).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.CommentRevision{CommentID: cm.ID, EditorID: author.ID, Time: time.Now(), Body: "REMOVED_TEXT"}).Error)

	r := gin.New()
	r.GET("/comment/:id/revisions", func(c *gin.Context) { c.Set("user_id", reader.ID); CommentRevisionList(c) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/comment/1/revisions", nil))

	require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "REMOVED_TEXT")
}
