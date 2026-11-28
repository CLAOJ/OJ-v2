package v2

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// display_name lands in a 100-char column and in public JSON-LD; reject longer
// input instead of failing in the DB (audit finding JsonLd script-breakout, write side).
func TestUpdateProfile_RejectsOverlongDisplayName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db.DB = setupLoginTestDB(t)
	user := createTestUser(t, db.DB, "namer", "pw", true)

	r := gin.New()
	r.PATCH("/me", func(c *gin.Context) { c.Set("user_id", user.ID); UpdateProfile(c) })
	body := `{"display_name":"` + strings.Repeat("a", 101) + `"}`
	req := httptest.NewRequest(http.MethodPatch, "/me", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for a 101-char display name, got %d %s", w.Code, w.Body.String())
	}
}

// Blog titles are a 100-char column; every create/update request must bound them.
func TestBlogTitleRequests_RejectOverlongTitle(t *testing.T) {
	long := strings.Repeat("t", 101)
	reqs := map[string]any{
		"public create": PublicBlogPostCreateRequest{Title: long, Content: "c"},
		"public update": PublicBlogPostUpdateRequest{Title: &long},
		"admin create":  AdminBlogPostCreateRequest{Title: long, Content: "c", PublishOn: time.Now()},
		"admin update":  AdminBlogPostUpdateRequest{Title: &long},
	}
	for name, r := range reqs {
		if err := binding.Validator.ValidateStruct(r); err == nil {
			t.Errorf("%s: 101-char title accepted", name)
		}
	}
}
