package auth

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// lastAccessInterval throttles judge_profile.last_access writes: every
// authenticated request would otherwise touch the row.
const lastAccessInterval = 5 * time.Minute

// lastAccessSeen remembers when each user's last_access was last written.
// shortcut: the gate is per process, so N API instances can write at most N
// times per interval; move to Redis if that write rate ever matters.
var lastAccessSeen = struct {
	sync.Mutex
	at map[uint]time.Time
}{at: map[uint]time.Time{}}

// touchLastAccess records that userID was active now, at most once per
// lastAccessInterval. It feeds the profile page's "Seen ..." line; a failed
// heartbeat must not fail the request.
func touchLastAccess(userID uint) {
	if db.DB == nil {
		return
	}
	now := time.Now()
	lastAccessSeen.Lock()
	if last, ok := lastAccessSeen.at[userID]; ok && now.Sub(last) < lastAccessInterval {
		lastAccessSeen.Unlock()
		return
	}
	lastAccessSeen.at[userID] = now
	lastAccessSeen.Unlock()
	db.DB.Model(&models.Profile{}).Where("user_id = ?", userID).UpdateColumn("last_access", now)
}

// isJWTFormat checks if a token string is in JWT format (3 base64 parts separated by dots)
func isJWTFormat(token string) bool {
	parts := strings.Split(token, ".")
	return len(parts) == 3 && len(parts[0]) > 0 && len(parts[1]) > 0 && len(parts[2]) > 0
}

// setSessionStart keeps when the session token was made, in Unix seconds.
func setSessionStart(c *gin.Context, claims *Claims) {
	if claims.IssuedAt != nil {
		c.Set("session_start", claims.IssuedAt.Unix())
	}
}

// requestToken reads the access token from the httpOnly cookie, falling back to
// the Authorization header ("Bearer <token>" or a bare API token).
func requestToken(c *gin.Context) string {
	if tok, err := c.Cookie("access_token"); err == nil && tok != "" {
		return tok
	}
	h := c.GetHeader("Authorization")
	return strings.TrimPrefix(h, "Bearer ")
}

// RequiredMiddleware ensures a valid access token is present in httpOnly cookie or Authorization header
func RequiredMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := requestToken(c)

		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "access token required"})
			return
		}

		// Check if this is a JWT access token (JWTs have 3 parts separated by dots)
		if isJWTFormat(tokenString) {
			claims, err := VerifyToken(tokenString, "access")
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
				return
			}

			// Store user properties in context for downstream handlers
			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
			c.Set("is_admin", claims.IsAdmin)
			c.Set("impersonator_id", claims.ImpersonatorID)
			c.Set("family_id", claims.FamilyID)
			setSessionStart(c, claims)
			touchLastAccess(claims.UserID)
			c.Next()
			return
		}

		if isOAuthFormat(tokenString) {
			if !useOAuthToken(c, tokenString) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			}
			c.Next()
			return
		}

		// Otherwise, treat as API token (64 hex character token)
		if len(tokenString) == 64 && isHexString(tokenString) {
			authUser, ok := apiTokenUser(tokenString)
			if !ok {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid API token"})
				return
			}

			// Store user properties in context
			c.Set("user_id", authUser.ID)
			c.Set("username", authUser.Username)
			c.Set("is_admin", authUser.IsSuperuser)
			// A token request is not a browser session: handlers gate what an API
			// token may do (a live-contest submit) on this flag.
			c.Set("via_api_token", true)
			touchLastAccess(authUser.ID)
			c.Next()
			return
		}

		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token format"})
	}
}

// apiTokenUser resolves a 64-hex API token to its account. API tokens never
// expire, so a deactivated (banned, deleted, unverified) account must not
// authenticate with one.
func apiTokenUser(token string) (models.AuthUser, bool) {
	var profile models.Profile
	if err := db.DB.Where("api_token = ?", token).First(&profile).Error; err != nil {
		return models.AuthUser{}, false
	}
	var authUser models.AuthUser
	if err := db.DB.First(&authUser, profile.UserID).Error; err != nil || !authUser.IsActive {
		return models.AuthUser{}, false
	}
	return authUser, true
}

// isHexString checks if a string contains only hexadecimal characters
func isHexString(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// OptionalMiddleware parses the token from the httpOnly cookie or Authorization header if present,
// but doesn't abort if missing or invalid.
// Useful for endpoints that return different data depending on auth state (like problem list).
func OptionalMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if tokenString := requestToken(c); tokenString != "" {
			// Try JWT first
			if isJWTFormat(tokenString) {
				claims, err := VerifyToken(tokenString, "access")
				if err == nil {
					c.Set("user_id", claims.UserID)
					c.Set("username", claims.Username)
					c.Set("is_admin", claims.IsAdmin)
					c.Set("impersonator_id", claims.ImpersonatorID)
					c.Set("family_id", claims.FamilyID)
					setSessionStart(c, claims)
					touchLastAccess(claims.UserID)
				}
			} else if isOAuthFormat(tokenString) {
				useOAuthToken(c, tokenString)
			} else if len(tokenString) == 64 && isHexString(tokenString) {
				// Try API token
				if authUser, ok := apiTokenUser(tokenString); ok {
					c.Set("user_id", authUser.ID)
					c.Set("username", authUser.Username)
					c.Set("is_admin", authUser.IsSuperuser)
					c.Set("via_api_token", true)
					touchLastAccess(authUser.ID)
				}
			}
		}
		c.Next()
	}
}

// AdminRequiredMiddleware ensures the user is authenticated AND may use the admin surface (is_staff OR is_superuser).
func AdminRequiredMiddleware() gin.HandlerFunc { return activeUserMiddleware(true) }

// ActiveUserRequiredMiddleware is AdminRequiredMiddleware without the staff
// gate, for v1's site-facing editor views (ProblemCreate, ProblemEdit,
// problem data) that need only a permission, not is_staff.
func ActiveUserRequiredMiddleware() gin.HandlerFunc { return activeUserMiddleware(false) }

func activeUserMiddleware(requireStaff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First check if user is authenticated
		uid, exists := c.Get("user_id")
		if !exists {
			// A plain link (plagiarism/burst report HTML) never passes through the
			// SPA's refresh-on-401, so once the 15-min access cookie lapses the
			// page dies. Bounce browser navigations that still hold a refresh
			// cookie to /auth/renew, which refreshes and comes straight back.
			if _, err := c.Cookie("refresh_token"); err == nil &&
				c.Request.Method == http.MethodGet && c.GetHeader("Sec-Fetch-Mode") == "navigate" {
				c.Redirect(http.StatusFound, "/auth/renew?next="+url.QueryEscape(c.Request.URL.RequestURI()))
				c.Abort()
				return
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
			return
		}
		userID := uid.(uint)

		var user models.AuthUser
		if err := db.DB.Select("id", "is_active", "is_staff", "is_superuser").First(&user, userID).Error; err != nil || !user.IsActive {
			// A deactivated staff account keeps a valid JWT for up to its TTL;
			// the admin surface must re-check is_active on every request.
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}

		// v1 parity: is_staff opens the admin surface; a superuser bypasses the
		// staff requirement entirely (Django ModelBackend semantics).
		if requireStaff && !user.IsStaff && !user.IsSuperuser {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			return
		}

		c.Set("admin_user_id", user.ID)
		c.Next()
	}
}
