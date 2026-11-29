package v2

import (
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/gin-gonic/gin"
)

// Sitemap and feed links come from the configured site URL, never from a
// request header a client controls.
func TestSiteBase_FromConfigNotHeader(t *testing.T) {
	old := config.C.App.SiteFullURL
	config.C.App.SiteFullURL = "https://claoj.edu.vn/"
	t.Cleanup(func() { config.C.App.SiteFullURL = old })

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/api/sitemap.xml", nil)
	c.Request.Header.Set("X-Site-URL", "https://evil.example")

	if got := getBaseURL(c); got != "https://claoj.edu.vn" {
		t.Errorf("sitemap base = %q", got)
	}
	if got := siteBase(); got != "https://claoj.edu.vn" {
		t.Errorf("feed base = %q", got)
	}
}
