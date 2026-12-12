package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An enabled provider with neither its own redirect URL nor SITE_URL builds a
// relative redirect (DefaultOAuthRedirectURL) that every provider rejects. The
// flow then fails at the provider, not at startup, which is hard to diagnose -
// so startup warns.
func TestOAuthRedirectWarnings(t *testing.T) {
	savedApp, savedOAuth := C.App.SiteFullURL, C.OAuth
	t.Cleanup(func() {
		C.App.SiteFullURL = savedApp
		C.OAuth = savedOAuth
	})

	C.App.SiteFullURL = ""
	C.OAuth = OAuthConfig{
		Google:  OAuthProviderConfig{Enabled: true, ClientID: "id", RedirectURL: "https://claoj.test/oauth/callback/google"},
		GitHub:  OAuthProviderConfig{Enabled: true, ClientID: "id"},
		Discord: OAuthProviderConfig{Enabled: false, ClientID: "id"},
	}

	warnings := oauthRedirectWarnings()
	require.Len(t, warnings, 1, "only github has neither a redirect URL nor SITE_URL")
	assert.Contains(t, warnings[0], "github")
	assert.Contains(t, warnings[0], "/oauth/callback/github")

	// SITE_URL makes the default redirect absolute again.
	C.App.SiteFullURL = "https://claoj.test"
	assert.Empty(t, oauthRedirectWarnings())

	// Whitespace is not a URL.
	C.App.SiteFullURL = "   "
	require.Len(t, oauthRedirectWarnings(), 1)

	// A disabled provider has no flow to break, so it is not worth a warning.
	C.App.SiteFullURL = ""
	C.OAuth.GitHub.Enabled = false
	assert.Empty(t, oauthRedirectWarnings())
}
