package oidcprovider

import (
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
)

// ScopeFull is the whole API as the user. Only BuiltinMCP may ask for it.
const ScopeFull = "claoj:full"

// app is one OAuthClient as the library's op.Client.
type app struct{ models.OAuthClient }

func (a app) builtin() bool { return a.ID == BuiltinMCP }

// mayAsk is the only place that decides which scopes an app can have.
func (a app) mayAsk(scope string) bool {
	switch scope {
	case oidc.ScopeOpenID, oidc.ScopeProfile:
		return true
	case oidc.ScopeEmail:
		return a.AllowEmail
	case ScopeFull, oidc.ScopeOfflineAccess:
		return a.builtin()
	}
	return false
}

func (a app) GetID() string                    { return a.ID }
func (a app) RedirectURIs() []string           { return a.OAuthClient.RedirectURIs }
func (a app) PostLogoutRedirectURIs() []string { return nil }
func (a app) DevMode() bool                    { return false }
func (a app) ClockSkew() time.Duration         { return 0 }
func (a app) IDTokenLifetime() time.Duration   { return accessLifetime }
func (a app) IsScopeAllowed(scope string) bool { return a.mayAsk(scope) }

// The profile is read from the userinfo address, not from the ID token.
func (a app) IDTokenUserinfoClaimsAssertion() bool { return false }

func (a app) AccessTokenType() op.AccessTokenType { return op.AccessTokenTypeBearer }

func (a app) ApplicationType() op.ApplicationType {
	if a.builtin() {
		return op.ApplicationTypeNative // may return to any port of 127.0.0.1
	}
	return op.ApplicationTypeWeb
}

func (a app) AuthMethod() oidc.AuthMethod {
	if a.builtin() {
		return oidc.AuthMethodNone
	}
	return oidc.AuthMethodBasic
}

func (a app) ResponseTypes() []oidc.ResponseType {
	return []oidc.ResponseType{oidc.ResponseTypeCode}
}

func (a app) GrantTypes() []oidc.GrantType {
	if a.builtin() {
		return []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken}
	}
	return []oidc.GrantType{oidc.GrantTypeCode}
}

func (a app) RestrictAdditionalIdTokenScopes() func([]string) []string     { return sameScopes }
func (a app) RestrictAdditionalAccessTokenScopes() func([]string) []string { return sameScopes }

func sameScopes(scopes []string) []string { return scopes }

// LoginURL is the Allow page. It is always on the main site, whichever address
// the app used, because the session cookie lives there.
func (a app) LoginURL(requestID string) string {
	return config.SiteOrigins()[0] + "/oauth/authorize?request=" + requestID
}
