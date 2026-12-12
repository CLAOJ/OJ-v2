// Package csrf provides CSRF protection middleware using the double-submit cookie pattern
package csrf

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// CSRFTokenCookie is the name of the CSRF token cookie
	CSRFTokenCookie = "csrf_token"

	// CSRFTokenHeader is the name of the CSRF token header
	CSRFTokenHeader = "X-CSRF-Token"

	// TokenLength is the length of the CSRF token in bytes
	TokenLength = 32
)

// generateToken creates a new random CSRF token
func generateToken() (string, error) {
	bytes := make([]byte, TokenLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Config holds CSRF middleware configuration
type Config struct {
	// Secure sets cookie Secure flag
	Secure bool

	// Domain sets cookie domain
	Domain string

	// Path sets cookie path
	Path string

	// ExcludedPaths are paths that don't require CSRF validation
	ExcludedPaths []string
}

// DefaultConfig returns a default configuration
func DefaultConfig() Config {
	return Config{
		Secure: true,
		Domain: "",
		Path:   "/",
		ExcludedPaths: []string{
			"/api/auth/login",
			"/api/auth/register",
			"/api/auth/password/reset",
			"/api/auth/password/reset/confirm",
			"/api/auth/verify-email",
			"/api/auth/resend-verification",
			"/health",
		},
	}
}

const oauthPrefix = "/api/auth/oauth/"

// oauthCallbackRequest reports whether the request is exactly
// POST /api/auth/oauth/<provider>/callback, the only pre-session write under
// the oauth prefix.
//
// Today this exemption does no work: the callback is registered on the
// top-level /api group, which only gets csrf.Plant and never csrf.Middleware
// (api/router.go), so the double-submit check it opts out of does not run there
// anyway. It is kept as the explicit statement of intent that it is: the
// callback is reached by a cross-site call from the provider, its visitor may
// hold no csrf cookie yet, and its CSRF defence is the state cookie (httpOnly,
// SameSite=Lax) plus the signed state that the handler compares and verifies.
// Should the callback ever move under csrf.Middleware, this keeps it working.
// Nothing else under the prefix is exempt: the protected routes there - notably
// DELETE /api/auth/oauth/links/:provider - are ordinary signed-in writes and
// stay checked.
func oauthCallbackRequest(method, path string) bool {
	if method != http.MethodPost || !strings.HasPrefix(path, oauthPrefix) {
		return false
	}
	provider, ok := strings.CutSuffix(strings.TrimPrefix(path, oauthPrefix), "/callback")
	return ok && provider != "" && !strings.Contains(provider, "/")
}

func safeMethod(m string) bool { return m == "GET" || m == "HEAD" || m == "OPTIONS" }

// plant makes sure the browser holds a token cookie (once per request).
func plant(c *gin.Context, config Config) {
	if _, done := c.Get("csrf_token"); done {
		return
	}
	token, err := c.Cookie(CSRFTokenCookie)
	if err != nil || token == "" {
		if token, err = generateToken(); err != nil {
			return
		}
	}
	// Re-sent every time, same value: renews the expiry and replaces a copy a
	// proxy stored with other flags (an HttpOnly copy the client cannot echo).
	setCSRFCookie(c, token, config)
	c.Set("csrf_token", token)
}

// Plant sets the token cookie on every safe request. Without it the cookie
// only came from GETs to the protected groups, so a page that reads public
// endpoints only (e.g. admin name styles) had no token for its first write.
func Plant(config Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if safeMethod(c.Request.Method) {
			plant(c, config)
		}
		c.Next()
	}
}

// Middleware returns the CSRF protection middleware
func Middleware(config Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip CSRF for safe methods
		if safeMethod(c.Request.Method) {
			plant(c, config)
			c.Next()
			return
		}

		// Check if path is excluded
		for _, excluded := range config.ExcludedPaths {
			if strings.HasPrefix(c.Request.URL.Path, excluded) {
				c.Next()
				return
			}
		}

		// The provider callback cannot carry the double-submit pair; its own
		// state check covers the request. (It is on a group without this
		// middleware today, so this branch normally never fires - see
		// oauthCallbackRequest.)
		if oauthCallbackRequest(c.Request.Method, c.Request.URL.Path) {
			c.Next()
			return
		}

		// Get token from cookie
		cookieToken, err := c.Cookie(CSRFTokenCookie)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "csrf_token_missing",
				"message": "CSRF token cookie not found",
			})
			return
		}

		// Get token from header
		headerToken := c.GetHeader(CSRFTokenHeader)
		if headerToken == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "csrf_token_missing",
				"message": "CSRF token header not found",
			})
			return
		}

		// Validate tokens match
		if cookieToken != headerToken {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "csrf_token_invalid",
				"message": "CSRF token validation failed",
			})
			return
		}

		c.Set("csrf_token", cookieToken)
		c.Next()
	}
}

// setCSRFCookie sets the CSRF token cookie
func setCSRFCookie(c *gin.Context, token string, config Config) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:   CSRFTokenCookie,
		Value:  token,
		MaxAge: 86400, // 24 hours
		Path:   config.Path,
		Domain: config.Domain,
		Secure: config.Secure,
		// Double-submit pattern: the client must read this cookie to echo
		// it in the X-CSRF-Token header, so it cannot be HttpOnly. Its
		// value is not a secret from same-origin JS - the protection comes
		// from cross-origin pages being unable to read it.
		HttpOnly: false,
		SameSite: http.SameSiteStrictMode,
	})
}

// GetToken returns the current CSRF token from context
func GetToken(c *gin.Context) string {
	token, _ := c.Get("csrf_token")
	if t, ok := token.(string); ok {
		return t
	}
	return ""
}

// GetCookieName returns the CSRF cookie name
func GetCookieName() string {
	return CSRFTokenCookie
}

// GetHeaderName returns the CSRF header name
func GetHeaderName() string {
	return CSRFTokenHeader
}
