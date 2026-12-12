package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/cookie"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/middleware"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oauth"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// OAuthCallbackRequest - POST /api/auth/oauth/:provider/callback
type OAuthCallbackRequest struct {
	Code  string `json:"code" binding:"required"`
	State string `json:"state" binding:"required"`
}

// OAuthStart - GET /api/auth/oauth/:provider[?mode=link]
// Starts the OAuth flow: the browser is sent straight to the provider, so the
// login page can simply navigate here. With mode=link the state carries the
// signed-in user, so the callback can attach the provider account to it.
func OAuthStart(c *gin.Context) {
	provider := c.Param("provider")

	if !oauth.IsSupported(provider) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider"})
		return
	}

	// Link mode only makes sense for a signed-in visitor: prove who they are
	// before leaving for the provider.
	linkUserID := uint(0)
	if c.Query("mode") == "link" {
		userID, ok := middleware.GetUser(c)
		if !ok {
			c.Redirect(http.StatusFound, siteLoginURL())
			return
		}
		linkUserID = userID
	}

	// Generate state token for CSRF protection
	state, err := oauth.GenerateStateToken(config.C.App.SecretKey, linkUserID)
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

// siteLoginURL is where the web login page lives, used when link mode is hit
// without a session.
func siteLoginURL() string {
	return strings.TrimRight(config.C.App.SiteFullURL, "/") + "/login"
}

// OAuthCallback - POST /api/auth/oauth/:provider/callback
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

	// Verify the state: it must equal the cookie (same browser), be signed by
	// us, and still be inside its 10 minute window.
	storedState, err := c.Cookie("oauth_state")
	if err != nil || storedState != req.State {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_state"})
		return
	}
	linkUserID, err := oauth.VerifyStateToken(req.State, config.C.App.SecretKey)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_state"})
		return
	}
	// Clear state cookie
	cookieHelper := cookie.Helper()
	cookieHelper.ClearOAuthState(c)

	if linkUserID != 0 {
		// A link state names the account it was issued for; a different
		// session must not be able to attach its provider account to it.
		userID, ok := middleware.GetUser(c)
		if !ok || userID != linkUserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "link_session_mismatch"})
			return
		}
		linkOAuthAccount(c, provider, req.Code, linkUserID)
		return
	}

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
		case errProviderAccountInUse:
			// The DB's (provider, provider_id) index caught a parallel
			// callback that claimed the same provider account first.
			c.JSON(http.StatusConflict, gin.H{"error": errProviderAccountInUse})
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
	accessToken, refreshToken, _, err := auth.GenerateTokens(user.ID, user.Username, user.IsSuperuser, "", false)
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
			"username": user.Username,
			"email":    userInfo.Email,
			"name":     userInfo.Name,
			"avatar":   userInfo.AvatarURL,
			"provider": userInfo.Provider,
			"linked":   true,
		},
	})
}

// OAuthProviders - GET /api/auth/oauth-providers: the enabled providers.
func OAuthProviders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"providers": oauth.EnabledProviders()})
}

// oauthLinkResponse is one row of GET /api/auth/oauth/links.
type oauthLinkResponse struct {
	Provider  string    `json:"provider"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// OAuthLinksList - GET /api/auth/oauth/links: the providers linked to the
// signed-in account.
func OAuthLinksList(c *gin.Context) {
	userID, ok := middleware.GetUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
		return
	}

	// Not nil: the client expects , not null, when nothing is linked.
	links := []oauthLinkResponse{}
	var rows []OAuthUserLink
	if err := db.DB.Where("user_id = ?", userID).Order("provider").Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load links"})
		return
	}
	for _, row := range rows {
		links = append(links, oauthLinkResponse{
			Provider:  row.Provider,
			Email:     row.Email,
			CreatedAt: row.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"links": links})
}

// OAuthUnlink - DELETE /api/auth/oauth/links/:provider
// Removes the provider link of the signed-in account. An account with no
// password would be left with no way in, so its last link is kept.
func OAuthUnlink(c *gin.Context) {
	userID, ok := middleware.GetUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
		return
	}

	provider := c.Param("provider")
	var link OAuthUserLink
	err := db.DB.Where("user_id = ? AND provider = ?", userID, provider).First(&link).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load link"})
		return
	}

	var user models.AuthUser
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user lookup failed"})
		return
	}

	// Only a usable password is another way in: Django's unusable marker ("!"
	// + 40 chars) is not, so an account carrying it still depends on its links.
	if !hasUsablePassword(user.Password) {
		var count int64
		if err := db.DB.Model(&OAuthUserLink{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load links"})
			return
		}
		if count <= 1 {
			c.JSON(http.StatusConflict, gin.H{"error": "last_login_method"})
			return
		}
	}

	if err := db.DB.Delete(&OAuthUserLink{}, link.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unlink"})
		return
	}

	c.Status(http.StatusNoContent)
}

// linkOAuthAccount attaches the provider account behind code to userID. The
// session is already proven, so the provider email is metadata only: it needs
// neither to be verified nor to match the account email. No session tokens are
// issued; the user is signed in already.
func linkOAuthAccount(c *gin.Context, provider, code string, userID uint) {
	ctx := c.Request.Context()

	token, err := oauth.ExchangeCode(ctx, oauth.Provider(provider), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to exchange code"})
		return
	}

	userInfo, err := oauth.GetUserInfo(ctx, oauth.Provider(provider), token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user info"})
		return
	}

	// One provider account may belong to exactly one local account.
	var existing OAuthUserLink
	err = db.DB.Where("provider = ? AND provider_id = ?", provider, userInfo.ID).First(&existing).Error
	switch {
	case err == nil && existing.UserID != userID:
		c.JSON(http.StatusConflict, gin.H{"error": "provider_account_in_use"})
		return
	case err == nil:
		// Already this user's link: nothing to do, and not an error the client
		// should retry.
		c.JSON(http.StatusConflict, gin.H{"error": "already_linked"})
		return
	case !errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load link"})
		return
	}

	var sameProvider int64
	if err := db.DB.Model(&OAuthUserLink{}).
		Where("user_id = ? AND provider = ?", userID, provider).Count(&sameProvider).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load link"})
		return
	}
	if sameProvider > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "already_linked"})
		return
	}

	link := OAuthUserLink{
		UserID:     userID,
		Provider:   provider,
		ProviderID: userInfo.ID,
		Email:      userInfo.Email,
		CreatedAt:  time.Now(),
	}
	if err := db.DB.Create(&link).Error; err != nil {
		// The unique indexes may have lost a race with a parallel link: say
		// which one instead of returning a bare 500.
		if isDuplicateKeyError(err) {
			if db.DB.Where("provider = ? AND provider_id = ?", provider, userInfo.ID).
				First(&existing).Error == nil && existing.UserID != userID {
				c.JSON(http.StatusConflict, gin.H{"error": "provider_account_in_use"})
				return
			}
			c.JSON(http.StatusConflict, gin.H{"error": "already_linked"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create link"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"linked": true, "provider": provider})
}
