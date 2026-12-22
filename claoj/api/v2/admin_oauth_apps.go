package v2

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oidcprovider"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// oauthAppInput is what an admin sets on an app.
type oauthAppInput struct {
	Name         string   `json:"name"`
	Website      string   `json:"website"`
	RedirectURIs []string `json:"redirect_uris"`
	AllowEmail   bool     `json:"allow_email"`
	Enabled      bool     `json:"enabled"`
}

// oauthAppResponse never holds the secret; the two handlers that make one add it.
type oauthAppResponse struct {
	ID string `json:"id"`
	oauthAppInput
	Builtin   bool      `json:"builtin"`
	CreatedAt time.Time `json:"created_at"`
	Secret    string    `json:"secret,omitempty"`
}

func oauthAppJSON(a models.OAuthClient, secret string) oauthAppResponse {
	uris := a.RedirectURIs
	if uris == nil {
		uris = []string{}
	}
	return oauthAppResponse{
		ID: a.ID, Builtin: a.ID == oidcprovider.BuiltinMCP, CreatedAt: a.CreatedAt, Secret: secret,
		oauthAppInput: oauthAppInput{Name: a.Name, Website: a.Website, RedirectURIs: uris, AllowEmail: a.AllowEmail, Enabled: a.Enabled},
	}
}

func oauthHex(size int) string {
	raw := make([]byte, size)
	rand.Read(raw) // never fails: it ends the process instead
	return hex.EncodeToString(raw)
}

// validate trims the fields and returns what is wrong, or "".
func (in *oauthAppInput) validate() string {
	in.Name, in.Website = strings.TrimSpace(in.Name), strings.TrimSpace(in.Website)
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 100 {
		return "name must have 1 to 100 characters"
	}
	site, err := url.Parse(in.Website)
	if err != nil || (site.Scheme != "https" && site.Scheme != "http") || site.Hostname() == "" || len(in.Website) > 255 {
		return "website must be an http or https address"
	}
	if n := len(in.RedirectURIs); n < 1 || n > 10 {
		return "give 1 to 10 return addresses"
	}
	for i, raw := range in.RedirectURIs {
		in.RedirectURIs[i] = strings.TrimSpace(raw)
		if !validReturnAddress(in.RedirectURIs[i]) {
			return "return address not allowed: use a full https address (http only on localhost), without # or *"
		}
	}
	return ""
}

func validReturnAddress(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Hostname() == "" || strings.ContainsAny(raw, "#*") || len(raw) > 500 {
		return false
	}
	if u.Scheme == "http" {
		ip := net.ParseIP(u.Hostname())
		return u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	}
	return u.Scheme == "https"
}

// RequireOAuthAppAdmin lets only superusers through: an app decides who gets to
// read users' names and e-mails.
func RequireOAuthAppAdmin(c *gin.Context) {
	if !auth.GetAccess(c).IsSuperuser {
		c.AbortWithStatusJSON(http.StatusForbidden, apiUserError("superuser access required"))
	}
}

// oauthAppParam loads the app of the :id parameter, or answers itself.
func oauthAppParam(c *gin.Context) (app models.OAuthClient, ok bool) {
	err := db.DB.Where("id = ?", c.Param("id")).First(&app).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, apiUserError("app not found"))
		return app, false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return app, false
	}
	return app, true
}

// AdminOAuthAppList - GET /api/admin/oauth-apps
func AdminOAuthAppList(c *gin.Context) {
	var apps []models.OAuthClient
	if err := db.DB.Order("created_at, id").Find(&apps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	out := make([]oauthAppResponse, 0, len(apps))
	for _, app := range apps {
		out = append(out, oauthAppJSON(app, ""))
	}
	c.JSON(http.StatusOK, apiList(out))
}

// AdminOAuthAppCreate - POST /api/admin/oauth-apps
// The answer is the only place the secret appears.
func AdminOAuthAppCreate(c *gin.Context) {
	in := oauthAppInput{Enabled: true}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if problem := in.validate(); problem != "" {
		c.JSON(http.StatusBadRequest, apiUserError(problem))
		return
	}
	secret := oauthHex(32)
	app := models.OAuthClient{
		ID: oauthHex(16), Name: in.Name, Website: in.Website, SecretHash: oidcprovider.HashSecret(secret),
		RedirectURIs: in.RedirectURIs, AllowEmail: in.AllowEmail, Enabled: in.Enabled, CreatedAt: time.Now(),
	}
	if err := db.DB.Create(&app).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusCreated, oauthAppJSON(app, secret))
}

// AdminOAuthAppUpdate - PATCH /api/admin/oauth-apps/:id
// Fields left out keep their value. The built-in app can only be switched.
func AdminOAuthAppUpdate(c *gin.Context) {
	app, ok := oauthAppParam(c)
	if !ok {
		return
	}
	if app.ID == oidcprovider.BuiltinMCP {
		var fields map[string]any
		err := c.ShouldBindJSON(&fields)
		enabled, isBool := fields["enabled"].(bool)
		if err != nil || !isBool || len(fields) != 1 {
			c.JSON(http.StatusBadRequest, apiUserError("the built-in app can only be switched on or off"))
			return
		}
		app.Enabled = enabled
	} else {
		in := oauthAppJSON(app, "").oauthAppInput
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, apiBindError(err))
			return
		}
		if problem := in.validate(); problem != "" {
			c.JSON(http.StatusBadRequest, apiUserError(problem))
			return
		}
		app.Name, app.Website, app.RedirectURIs = in.Name, in.Website, in.RedirectURIs
		app.AllowEmail, app.Enabled = in.AllowEmail, in.Enabled
	}
	err := db.DB.Model(&app).Select("name", "website", "redirect_uris", "allow_email", "enabled").Updates(&app).Error
	if err == nil && !app.Enabled {
		err = oidcprovider.DeleteGrants(db.DB, "client_id = ?", app.ID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, oauthAppJSON(app, ""))
}

// AdminOAuthAppDelete - DELETE /api/admin/oauth-apps/:id
func AdminOAuthAppDelete(c *gin.Context) {
	app, ok := oauthAppParam(c)
	if !ok {
		return
	}
	if app.ID == oidcprovider.BuiltinMCP {
		c.JSON(http.StatusBadRequest, apiUserError("the built-in app cannot be deleted, only switched off"))
		return
	}
	err := db.DB.Delete(&app).Error
	if err == nil {
		err = oidcprovider.DeleteGrants(db.DB, "client_id = ?", app.ID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "app deleted"})
}

// AdminOAuthAppSecret - POST /api/admin/oauth-apps/:id/secret
// Replaces the secret at once; users stay signed in.
func AdminOAuthAppSecret(c *gin.Context) {
	app, ok := oauthAppParam(c)
	if !ok {
		return
	}
	if app.ID == oidcprovider.BuiltinMCP {
		c.JSON(http.StatusBadRequest, apiUserError("the built-in app has no secret"))
		return
	}
	secret := oauthHex(32)
	if err := db.DB.Model(&app).Update("secret_hash", oidcprovider.HashSecret(secret)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, oauthAppJSON(app, secret))
}
