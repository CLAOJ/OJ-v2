package v2

import (
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// Flat pages are rendered with raw HTML on the public origin, so their content
// gets the same write-time sanitizer as blog posts
// (audit finding cms:flatpage-content-raw-html-render).
func TestAdminFlatPage_SanitizesContent(t *testing.T) {
	setupCMSDB(t)
	create := cmsRouter(1, http.MethodPost, "/admin/flat-pages", AdminFlatPageCreate)
	w := doRequest(create, http.MethodPost, "/admin/flat-pages",
		`{"url":"/x/","title":"X","content":"# Hi <script>alert(1)</script><img src=x onerror=alert(2)>"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var page models.FlatPage
	require.NoError(t, db.DB.First(&page).Error)
	require.NotContains(t, page.Content, "<script")
	require.NotContains(t, page.Content, "onerror")
	require.Contains(t, page.Content, "# Hi")

	update := cmsRouter(1, http.MethodPatch, "/admin/flat-pages/:id", AdminFlatPageUpdate)
	w = doRequest(update, http.MethodPatch, "/admin/flat-pages/"+itoa(page.ID), `{"content":"<script>x</script>ok"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.NoError(t, db.DB.First(&page, page.ID).Error)
	require.NotContains(t, page.Content, "<script")
}
