package oidcprovider

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/ratelimit"
	"github.com/gin-gonic/gin"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
	"gorm.io/gorm"
)

// A whole school, or a site's server, is one address, so these only stop floods.
var (
	authorizeLimit = ratelimit.Limit{Rate: 300, Window: 60}
	tokenLimit     = ratelimit.Limit{Rate: 600, Window: 60}
)

// Mount adds the addresses apps talk to. The library has more, and they stay
// unmounted: above all its callback, which gives the code of an allowed sign-in
// to anyone who knows the sign-in's id. AnswerRequest replaces it.
func Mount(api *gin.RouterGroup) {
	group := api.Group("/oauth")
	group.GET("/.well-known/openid-configuration", discovery)
	group.GET("/keys", library(nil))
	group.GET("/authorize", library(&authorizeLimit))
	group.POST("/token", library(&tokenLimit))
	group.POST("/revoke", library(&tokenLimit))
	group.GET("/userinfo", liveTokenOnly, library(&tokenLimit))
}

// liveTokenOnly answers 401 for a token that ended: the library says 403 with an
// empty object, which an app cannot tell from "not allowed".
func liveTokenOnly(c *gin.Context) {
	if ready(c) == nil {
		return
	}
	scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if _, _, ok := apiUser(c, token); !ok || !strings.EqualFold(scheme, "Bearer") {
		c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid_token"})
	}
}

// ready returns the provider, or answers 503.
func ready(c *gin.Context) *provider {
	p := active.Load()
	if p == nil {
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "sign in with CLAOJ is not available"})
	}
	return p
}

func library(limit *ratelimit.Limit) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := ready(c)
		if p == nil {
			return
		}
		if limit != nil {
			// A limiter that fails lets the request through, as elsewhere.
			if ok, err := p.limits.IsAllowed(c, "oauth:"+c.FullPath()+":"+c.ClientIP(), *limit); err == nil && !ok {
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
				return
			}
		}
		if limit != &authorizeLimit {
			// Tokens in an address end up in logs, so they are not read there.
			c.Request.URL.RawQuery = ""
		}
		c.Header("Cache-Control", "no-store")
		http.StripPrefix(mountPath, p.Provider).ServeHTTP(c.Writer, c.Request)
	}
}

// discovery is the library's document without what is not mounted.
func discovery(c *gin.Context) {
	p := ready(c)
	if p == nil {
		return
	}
	doc := op.CreateDiscoveryConfig(p.withIssuer(c), p.Provider, p.storage)
	doc.IntrospectionEndpoint, doc.EndSessionEndpoint, doc.DeviceAuthorizationEndpoint = "", "", ""
	doc.IntrospectionEndpointAuthMethodsSupported, doc.IntrospectionEndpointAuthSigningAlgValuesSupported = nil, nil
	doc.ResponseTypesSupported = []string{string(oidc.ResponseTypeCode)}
	doc.ResponseModesSupported = []string{string(oidc.ResponseModeQuery)}
	doc.GrantTypesSupported = []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken}
	doc.TokenEndpointAuthMethodsSupported = []oidc.AuthMethod{oidc.AuthMethodBasic, oidc.AuthMethodPost, oidc.AuthMethodNone}
	doc.RevocationEndpointAuthMethodsSupported = doc.TokenEndpointAuthMethodsSupported
	doc.TokenEndpointAuthSigningAlgValuesSupported, doc.RevocationEndpointAuthSigningAlgValuesSupported = nil, nil
	doc.ClaimsSupported = []string{"sub", "aud", "exp", "iat", "iss", "nonce", "preferred_username", "name", "email"}
	c.JSON(http.StatusOK, doc)
}

const signInAgain = "sign in again, then allow the app"

func requestGone(c *gin.Context, err error) {
	if errors.Is(err, errRequestGone) || errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "this sign-in is unknown, finished or too old"})
		return
	}
	log.Printf("oauth: sign-in request: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
}

// GetRequest - GET /api/oauth/requests/:id
// What the Allow page shows.
func GetRequest(c *gin.Context) {
	p := ready(c)
	if p == nil {
		return
	}
	req, err := p.storage.request(c, c.Param("id"))
	if err != nil {
		requestGone(c, err)
		return
	}
	client, err := p.storage.client(c, req.ClientID)
	if err != nil {
		requestGone(c, err)
		return
	}
	var user models.AuthUser
	if err := p.storage.db.Select("id", "email").First(&user, c.GetUint("user_id")).Error; err != nil {
		requestGone(c, err)
		return
	}
	var grant models.OAuthGrant
	err = p.storage.db.Where("user_id = ? AND client_id = ?", user.ID, client.ID).Take(&grant).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		requestGone(c, err)
		return
	}
	known := err == nil && !slices.ContainsFunc(req.Scopes, func(scope string) bool { return !slices.Contains(grant.Scopes, scope) })

	back, _ := url.Parse(req.RedirectURI) // the library checked it
	out := gin.H{
		"app":         gin.H{"id": client.ID, "name": client.Name, "website": client.Website},
		"return_host": back.Hostname(),
		"scopes":      req.Scopes,
		"full":        slices.Contains(req.Scopes, ScopeFull),
		// The built-in app has no secret, so any program can use its name: ask always.
		"needs_consent": !known || req.AskAgain || client.builtin(),
	}
	if slices.Contains(req.Scopes, oidc.ScopeEmail) {
		out["email"] = user.Email
	}
	c.JSON(http.StatusOK, out)
}

// AnswerRequest - POST /api/oauth/requests/:id
// Allow or Cancel. The answer names where the browser goes next, so only the
// browser that clicked gets the code.
func AnswerRequest(c *gin.Context) {
	p := ready(c)
	if p == nil {
		return
	}
	if c.GetBool("via_api_token") || c.GetUint("impersonator_id") != 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "only the user can allow an app, signed in on the site"})
		return
	}
	var in struct {
		Allow *bool `json:"allow" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "allow must be true or false"})
		return
	}
	ctx := p.withIssuer(c)
	if !*in.Allow {
		req, err := p.storage.Take(ctx, c.Param("id"))
		if err != nil {
			requestGone(c, err)
			return
		}
		back, err := op.TryErrorRedirect(ctx, req, oidc.ErrAccessDenied().WithDescription("the user cancelled"), p.Encoder(), nil)
		if err != nil {
			requestGone(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"redirect_url": back.URL})
		return
	}
	// Checked first, so the sign-in is still there after signing in again.
	ended, err := p.storage.endedAfter(ctx, c.GetUint("user_id"), c.GetInt64("session_start"))
	if err != nil {
		requestGone(c, err)
		return
	}
	if ended {
		c.JSON(http.StatusForbidden, gin.H{"error": signInAgain})
		return
	}
	req, err := p.storage.Approve(ctx, c.Param("id"), c.GetUint("user_id"))
	if err != nil {
		requestGone(c, err)
		return
	}
	// Checked again now that the grant exists, so ending all sessions at this
	// moment either removes the grant or is seen here.
	ended, err = p.storage.endedAfter(ctx, req.UserID, c.GetInt64("session_start"))
	if ended || err != nil {
		if deleted := DeleteGrants(p.storage.db, "id = ?", req.GrantID); deleted != nil || err != nil {
			requestGone(c, errors.Join(err, deleted))
			return
		}
		c.JSON(http.StatusForbidden, gin.H{"error": signInAgain})
		return
	}
	back, err := op.BuildAuthResponseCallbackURL(withApproved(ctx, req), req, p.Provider)
	if err != nil {
		requestGone(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"redirect_url": back})
}
