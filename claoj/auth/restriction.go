package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
)

// RestrictedJSON is the one refusal shape the web client renders: what is
// restricted, why, and until when.
func RestrictedJSON(c *gin.Context, r *models.UserRestriction) {
	var endsAt *string
	if r.EndsAt != nil {
		s := r.EndsAt.UTC().Format(time.RFC3339)
		endsAt = &s
	}
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"error": "restricted", "kind": r.Kind, "reason": r.Reason, "ends_at": endsAt,
	})
}

// RequireUnrestricted refuses the request when the caller holds an active
// restriction of that kind.
func RequireUnrestricted(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		profileID, ok := CurrentProfileID(c)
		if !ok { // RequiredMiddleware normally guarantees this
			c.Next()
			return
		}
		row, err := restriction.Active(db.DB, profileID, kind, time.Now())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		if row != nil {
			RestrictedJSON(c, row)
			return
		}
		c.Next()
	}
}

// BlockTimedFull refuses every write of a timed-full user except the paths that
// let them appeal, secure the account, export data and read notifications.
func BlockTimedFull() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		if timedFullAllowed(c.Request.Method, c.FullPath()) {
			c.Next()
			return
		}
		profileID, ok := CurrentProfileID(c)
		if !ok {
			c.Next()
			return
		}
		row, err := restriction.Active(db.DB, profileID, restriction.KindFull, time.Now())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		if row != nil {
			RestrictedJSON(c, row)
			return
		}
		c.Next()
	}
}

// timedFullAllowed matches on c.FullPath(), the route pattern, so no request
// can slip in with a crafted URL. FullPath carries the router's /api group
// prefix, so strip it before comparing with the patterns below.
func timedFullAllowed(method, path string) bool {
	path = strings.TrimPrefix(path, "/api")
	switch path {
	case "/tickets", "/ticket/:id/message", "/me/restrictions/:id/appeal":
		return method == http.MethodPost
	case "/oauth/grants/:id":
		return method == http.MethodDelete
	case "/auth/password/change", "/auth/revoke-all-sessions",
		"/auth/logout", "/user/export/request":
		return true
	}
	for _, prefix := range []string{"/auth/totp/", "/auth/webauthn/", "/notifications/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}