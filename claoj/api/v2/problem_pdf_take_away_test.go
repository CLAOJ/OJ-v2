package v2

import (
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// Whoever may edit a statement may take its PDF away, but only site staff name a file.
func TestTakePDFAway(t *testing.T) {
	group := setupAdminProblemDB(t)
	p := models.Problem{Code: "pdf", Name: "P", GroupID: group.ID, TimeLimit: 1, MemoryLimit: 65536}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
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
}
