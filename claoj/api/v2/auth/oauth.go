package auth

import (
	"net/http"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/cookie"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oauth"
	"github.com/gin-gonic/gin"
)

// OAuthCallbackRequest - POST /api/v2/auth/oauth/:provider/callback
type OAuthCallbackRequest struct {
	Code  string `json:"code" binding:"required"`
	State string `json:"state" binding:"required"`
}

// OAuthStart - GET /api/v2/auth/oauth/:provider
// Starts the OAuth flow: the browser is sent straight to the provider, so the
// login page can simply navigate here.
func OAuthStart(c *gin.Context) {
	provider := c.Param("provider")

	if !oauth.IsSupported(provider) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider"})
		return
	}

	// Generate state token for CSRF protection
	state, err := oauth.GenerateStateToken(config.C.App.SecretKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate state token"})
		return
	}

	// Store state in cookie with SameSite attribute for CSRF protection
	cookieHelper := cookie.Helper()
	cookieHelper.SetOAuthState(c, state)

	// Get auth URL
	authURL, err := oauth.GetAuthURL(oauth.Provider(provider), state)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "OAuth provider not configured"})
		return
	}

	c.Redirect(http.StatusFound, authURL)
}

// OAuthCallback - POST /api/v2/auth/oauth/:provider/callback
// Handles OAuth callback and returns JWT tokens
func OAuthCallback(c *gin.Context) {
	provider := c.Param("provider")

	if !oauth.IsSupported(provider) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider"})
		return
	}

	var req OAuthCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify state token
	storedState, err := c.Cookie("oauth_state")
	if err != nil || storedState != req.State {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state parameter"})
		return
	}
	// Clear state cookie
	cookieHelper := cookie.Helper()
	cookieHelper.ClearOAuthState(c)

	ctx := c.Request.Context()

	// Exchange code for token
	token, err := oauth.ExchangeCode(ctx, oauth.Provider(provider), req.Code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to exchange code"})
		return
	}

	// Get user info
	userInfo, err := oauth.GetUserInfo(ctx, oauth.Provider(provider), token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user info"})
		return
	}

	// Find or create the local user. Only a verified provider email may match
	// or create an account, and an existing password account is never linked
	// silently: the user signs in normally and connects the provider from
	// Settings (which can prove ownership of the signed-in account).
	userID, err := findOrCreateOAuthUser(userInfo)
	if err != nil {
		switch err.Error() {
		case errEmailNotVerified:
			c.JSON(http.StatusBadRequest, gin.H{"error": errEmailNotVerified})
			return
		case errAccountExists:
			c.JSON(http.StatusConflict, gin.H{
				"error": errAccountExists,
				"email": userInfo.Email,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// OAuth is a first factor only: apply the same gates as password login.
	var user models.AuthUser
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user lookup failed"})
		return
	}
	if RejectInactive(c, user) || SecondFactorGate(c, user) {
		return
	}

	// Generate JWT tokens (OAuth logins don't have remember_me, use default 7 days)
	accessToken, refreshToken, _, err := auth.GenerateTokens(userID, userInfo.Email, false, "", false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate tokens"})
		return
	}

	// Set httpOnly cookies
	cookieHelper.SetAuthTokens(c, accessToken, refreshToken, cookie.RefreshTokenDuration)

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": gin.H{
			"id":       userID,
			"username": userInfo.Email,
			"email":    userInfo.Email,
			"name":     userInfo.Name,
			"avatar":   userInfo.AvatarURL,
			"provider": userInfo.Provider,
			"linked":   true,
		},
	})
}

// OAuthProviders - GET /api/v2/auth/oauth-providers: the enabled providers.
func OAuthProviders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"providers": oauth.EnabledProviders()})
}
