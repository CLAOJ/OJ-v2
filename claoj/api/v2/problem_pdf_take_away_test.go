package v2

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// Whoever may edit a statement may take its PDF away, but only site staff name a file.
func TestTakePDFAway(t *testing.T) {
	group := setupAdminProblemDB(t)
	p := models.Problem{Code: "pdf", Name: "P", GroupID: group.ID, TimeLimit: 1, MemoryLimit: 65536}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	redis := asynq.RedisClientOpt{Addr: miniredis.RunT(t).Addr()}
	oldClient := jobs.Client
	jobs.Client = asynq.NewClient(redis)
	t.Cleanup(func() { jobs.Client = oldClient })
	edit := func(who, body string) int {
		r := superRouter(1, http.MethodPatch, "/admin/problem/:code", func(c *gin.Context) {
			if who != "" {
				c.Set(who, true)
			}
			require.Equal(t, who != "", auth.LimitedAuthor(c))
			AdminProblemUpdate(c)
		})
		return doRequest(r, http.MethodPatch, "/admin/problem/pdf", body).Code
	}
	stored := func() models.Problem {
		var got models.Problem
		require.NoError(t, db.DB.First(&got, p.ID).Error)
		return got
	}
	for _, who := range []string{"", "organization_only", "draft_suggester_only"} {
		require.NoError(t, db.DB.Model(&p).Updates(map[string]any{"pdf_url": "s.pdf", "description": "text"}).Error)
		require.Equal(t, http.StatusOK, edit(who, `{"pdf_url":"other.pdf"}`), who)
		require.Equal(t, who == "", stored().PdfURL == "other.pdf", who)
		require.Equal(t, http.StatusBadRequest, edit(who, `{"pdf_url":"","description":" "}`), who)
		require.NotEmpty(t, stored().PdfURL, who)
		require.Equal(t, http.StatusOK, edit(who, `{"pdf_url":"","description":"more"}`), who)
		require.Empty(t, stored().PdfURL, who)
		require.Equal(t, "more", stored().Description, who)
	}

	// The file goes with the PDF that is taken away, not when staff type another address.
	waiting, err := asynq.NewInspector(redis).ListScheduledTasks("low")
	require.NoError(t, err)
	files := []string{}
	for _, task := range waiting {
		var payload map[string]any
		require.NoError(t, json.Unmarshal(task.Payload, &payload))
		for _, v := range payload {
			if name, ok := v.(string); ok && name != p.Code {
				files = append(files, name)
			}
		}
	}
	require.ElementsMatch(t, []string{"other.pdf", "s.pdf", "s.pdf"}, files)
}
