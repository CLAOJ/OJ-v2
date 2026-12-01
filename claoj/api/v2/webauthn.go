package v2

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/cookie"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"
)

// WebAuthnConfig holds the WebAuthn configuration
var WebAuthnConfig *webauthn.WebAuthn

// InitWebAuthn initializes the WebAuthn configuration
func InitWebAuthn() error {
	siteURL, err := url.Parse(config.C.App.SiteFullURL)
	if err != nil {
		return fmt.Errorf("failed to parse site URL: %w", err)
	}

	webauthnConfig := &webauthn.Config{
		RPDisplayName:         config.C.Email.FromName,
		RPID:                  siteURL.Host,
		RPOrigins:             []string{config.C.App.SiteFullURL},
		AttestationPreference: protocol.PreferDirectAttestation,
		// No attachment restriction: CrossPlatform excluded built-in passkeys
		// (Windows Hello, Touch ID, phones).
		// ResidentKey preferred: without it Android stores a device-bound
		// Play Services key that never syncs and fails over QR (hybrid).
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		},
	}

	if config.C.App.SecretKey == "" {
		return fmt.Errorf("secret key is required for WebAuthn")
	}

	WebAuthnConfig, err = webauthn.New(webauthnConfig)
	if err != nil {
		return fmt.Errorf("failed to initialize WebAuthn: %w", err)
	}

	return nil
}

// webauthnUser implements the webauthn.User interface
type webauthnUser struct {
	userID   uint
	username string
	creds    []webauthn.Credential
}

func (u *webauthnUser) WebAuthnID() []byte {
	return []byte(fmt.Sprintf("%d", u.userID))
}

func (u *webauthnUser) WebAuthnName() string {
	return u.username
}

func (u *webauthnUser) WebAuthnDisplayName() string {
	return u.username
}

func (u *webauthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.creds
}

func (u *webauthnUser) WebAuthnIcon() string {
	return ""
}

// webauthnProfileID resolves an auth_user id to its judge_profile id.
func webauthnProfileID(authUserID uint) (uint, error) {
	var profile models.Profile
	if err := db.DB.Select("id").Where("user_id = ?", authUserID).First(&profile).Error; err != nil {
		return 0, err
	}
	return profile.ID, nil
}

// loadWebAuthnCredentials loads WebAuthn credentials for a user from the
// database. Takes the auth_user id and resolves the profile internally:
// judge_webauthncredential.user_id is a judge_profile.id FK (Django parity).
func loadWebAuthnCredentials(authUserID uint) ([]webauthn.Credential, error) {
	profileID, err := webauthnProfileID(authUserID)
	if err != nil {
		return nil, err
	}
	var creds []models.WebAuthnCredential
	if err := db.DB.Where("user_id = ?", profileID).Find(&creds).Error; err != nil {
		return nil, err
	}

	result := make([]webauthn.Credential, 0, len(creds))
	for _, cred := range creds {
		// v2 stores padded base64url, v1 (py_webauthn) stored it unpadded.
		credID, err := decodeB64URL(cred.CredID)
		if err != nil {
			continue // Skip invalid credentials
		}

		publicKey, err := decodeB64URL(cred.PublicKey)
		if err != nil {
			continue // Skip invalid credentials
		}

		result = append(result, webauthn.Credential{
			ID:              credID,
			PublicKey:       publicKey,
			AttestationType: "none",
			// No Transport hint: the table can't store the real transports,
			// and the old hardcoded usb/nfc/ble/internal list left out
			// "hybrid", so browsers never offered a phone passkey (QR /
			// nearby device) and login failed with NotAllowedError.
			Authenticator: webauthn.Authenticator{
				SignCount: uint32(cred.Counter),
			},
		})
	}

	return result, nil
}

// decodeB64URL accepts base64url with or without '=' padding.
func decodeB64URL(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}

// WebAuthnBeginRegistrationRequest - POST /api/v2/auth/webauthn/register/begin
type WebAuthnBeginRegistrationRequest struct {
	Password string `json:"password" binding:"required"`
}

// WebAuthnBeginRegistration starts WebAuthn registration
func WebAuthnBeginRegistration(c *gin.Context) {
	userID := c.GetUint("user_id")
	username := c.GetString("username")
	cookieHelper := cookie.Helper()

	var req WebAuthnBeginRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Verify password
	var user models.AuthUser
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
		return
	}

	match, err := auth.CheckPassword(req.Password, user.Password)
	if err != nil || !match {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid password"))
		return
	}

	// Multiple passkeys per account are allowed (v1 parity); existing ones
	// are excluded below so the same authenticator isn't registered twice.
	// Load existing credentials
	creds, err := loadWebAuthnCredentials(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to load credentials"))
		return
	}

	u := &webauthnUser{
		userID:   userID,
		username: username,
		creds:    creds,
	}

	// Generate registration options
	options, session, err := WebAuthnConfig.BeginRegistration(u,
		webauthn.WithExclusions(webauthn.Credentials(creds).CredentialDescriptors()))
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(fmt.Sprintf("failed to begin registration: %v", err)))
		return
	}

	// Store session in cookie
	sessionData, _ := json.Marshal(session)
	cookieHelper.SetWebAuthnRegistrationSession(c, base64.StdEncoding.EncodeToString(sessionData))

	c.JSON(http.StatusOK, gin.H{
		"options": options,
	})
}

// WebAuthnFinishRegistrationRequest - POST /api/v2/auth/webauthn/register/finish
type WebAuthnFinishRegistrationRequest struct {
	Response protocol.CredentialCreationResponse `json:"response"`
	Name     string                              `json:"name"`
}

// WebAuthnFinishRegistration completes WebAuthn registration
func WebAuthnFinishRegistration(c *gin.Context) {
	userID := c.GetUint("user_id")
	username := c.GetString("username")
	cookieHelper := cookie.Helper()

	var req WebAuthnFinishRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Get session from cookie
	sessionCookie, err := c.Cookie("webauthn_registration_session")
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("registration session not found"))
		return
	}

	sessionData, err := base64.StdEncoding.DecodeString(sessionCookie)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid registration session"))
		return
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(sessionData, &session); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid registration session data"))
		return
	}

	// Load existing credentials
	creds, err := loadWebAuthnCredentials(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to load credentials"))
		return
	}

	u := &webauthnUser{
		userID:   userID,
		username: username,
		creds:    creds,
	}

	// Parse the response bytes
	responseJSON, _ := json.Marshal(req.Response)
	parsedResponse, err := protocol.ParseCredentialCreationResponseBytes(responseJSON)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid passkey response; please try again"))
		return
	}

	// Validate the response
	credential, err := WebAuthnConfig.CreateCredential(u, session, parsedResponse)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("passkey registration failed; please try again"))
		return
	}

	// Store credential in database (user_id column is a judge_profile.id FK)
	credProfileID, err := webauthnProfileID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("profile not found"))
		return
	}
	newCred := models.WebAuthnCredential{
		UserID:    credProfileID,
		Name:      req.Name,
		CredID:    base64.URLEncoding.EncodeToString(credential.ID),
		PublicKey: base64.URLEncoding.EncodeToString(credential.PublicKey),
		Counter:   int64(credential.Authenticator.SignCount),
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&newCred).Error; err != nil {
			return err
		}

		// Enable WebAuthn on profile
		if err := tx.Model(&models.Profile{}).Where("user_id = ?", userID).Update("is_webauthn_enabled", true).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to store credential"))
		return
	}

	// Clear session cookie
	cookieHelper.ClearWebAuthnRegistrationSession(c)

	c.JSON(http.StatusOK, gin.H{
		"message": "WebAuthn credential registered successfully",
		"credential": gin.H{
			"id":   newCred.ID,
			"name": newCred.Name,
		},
	})
}

// WebAuthnBeginLogin starts WebAuthn login
func WebAuthnBeginLogin(c *gin.Context) {
	cookieHelper := cookie.Helper()
	var req struct {
		Username string `json:"username" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Find user by username
	var user models.AuthUser
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid credentials"))
		return
	}

	// Check if WebAuthn is enabled for this user
	var profile models.Profile
	if err := db.DB.Where("user_id = ?", user.ID).First(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("database error"))
		return
	}

	if !profile.IsWebauthnEnabled {
		c.JSON(http.StatusBadRequest, apiUserError("WebAuthn is not enabled for this account"))
		return
	}

	// Load credentials
	creds, err := loadWebAuthnCredentials(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to load credentials"))
		return
	}

	u := &webauthnUser{
		userID:   user.ID,
		username: user.Username,
		creds:    creds,
	}

	// Generate login options
	options, session, err := WebAuthnConfig.BeginLogin(u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(fmt.Sprintf("failed to begin login: %v", err)))
		return
	}

	// Store session in cookie
	sessionData, _ := json.Marshal(session)
	cookieHelper.SetWebAuthnLoginSession(c, base64.StdEncoding.EncodeToString(sessionData))

	c.JSON(http.StatusOK, gin.H{
		"options":  options,
		"username": user.Username,
	})
}

// WebAuthnFinishLoginRequest - POST /api/v2/auth/webauthn/login/finish
type WebAuthnFinishLoginRequest struct {
	Response protocol.CredentialAssertionResponse `json:"response"`
}

// WebAuthnFinishLogin completes WebAuthn login
func WebAuthnFinishLogin(c *gin.Context) {
	var req WebAuthnFinishLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Get session from cookie
	sessionCookie, err := c.Cookie("webauthn_login_session")
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("login session not found"))
		return
	}

	sessionData, err := base64.StdEncoding.DecodeString(sessionCookie)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid login session"))
		return
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(sessionData, &session); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid login session data"))
		return
	}

	// Find user by ID stored in session
	userID := session.UserID
	if len(userID) == 0 {
		c.JSON(http.StatusBadRequest, apiUserError("invalid session"))
		return
	}

	// Parse user ID from string
	var uid uint
	if _, err := fmt.Sscanf(string(userID), "%d", &uid); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid user ID"))
		return
	}

	// Get user
	var user models.AuthUser
	if err := db.DB.First(&user, uid).Error; err != nil {
		c.JSON(http.StatusUnauthorized, apiUserError("user not found"))
		return
	}
	if authHandlers.RejectInactive(c, user) {
		return
	}

	// Load credentials
	creds, err := loadWebAuthnCredentials(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to load credentials"))
		return
	}

	u := &webauthnUser{
		userID:   uid,
		username: user.Username,
		creds:    creds,
	}

	// Parse the response bytes
	responseJSON, _ := json.Marshal(req.Response)
	parsedResponse, err := protocol.ParseCredentialRequestResponseBytes(responseJSON)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid passkey response; please try again"))
		return
	}

	// The shared Django table has no column for the credential flags, so they
	// load as false and go-webauthn rejects every synced passkey (BE=1) with
	// "Backup Eligible flag inconsistency". Take BE from the response instead.
	// ponytail: drops the BE-change check; persist flags if a column is ever added.
	be := parsedResponse.Response.AuthenticatorData.Flags.HasBackupEligible()
	for i := range u.creds {
		u.creds[i].Flags.BackupEligible = be
	}

	// Validate the response
	cred, err := WebAuthnConfig.ValidateLogin(u, session, parsedResponse)
	if err != nil {
		c.JSON(http.StatusUnauthorized, apiUserError("passkey not recognized or verification failed"))
		return
	}

	// Update counter
	if err := db.DB.Model(&models.WebAuthnCredential{}).
		Where("cred_id IN ?", []string{base64.URLEncoding.EncodeToString(cred.ID), base64.RawURLEncoding.EncodeToString(cred.ID)}).
		Update("counter", int64(cred.Authenticator.SignCount)).Error; err != nil {
		// Log error but don't fail login
	}

	// Clear the WebAuthn login session cookie now that validation succeeded.
	cookie.Helper().ClearWebAuthnLoginSession(c)

	// Finalise the session: generate tokens, persist the refresh token, and
	// plant the httpOnly auth cookies. Shared with the TOTP login paths so a
	// passkey login is authenticated - and refreshable - exactly like a
	// password login. Previously the refresh token was never stored, so
	// /auth/refresh rotation failed and sessions broke once the ~15-minute
	// access token expired.
	accessToken, refreshToken, err := issueAuthSession(c, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to generate tokens"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"is_admin": user.IsSuperuser,
		},
	})
}

// WebAuthnCredentialsList returns list of user's WebAuthn credentials
func WebAuthnCredentialsList(c *gin.Context) {
	userID := c.GetUint("user_id")
	profileID, err := webauthnProfileID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("database error"))
		return
	}

	var creds []models.WebAuthnCredential
	if err := db.DB.Where("user_id = ?", profileID).Find(&creds).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("database error"))
		return
	}

	result := make([]gin.H, len(creds))
	for i, cred := range creds {
		result[i] = gin.H{
			"id":      cred.ID,
			"name":    cred.Name,
			"cred_id": cred.CredID,
			"counter": cred.Counter,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"credentials": result,
	})
}

// WebAuthnCredentialUpdateRequest - PATCH /api/v2/auth/webauthn/credentials/:id
type WebAuthnCredentialUpdateRequest struct {
	Name string `json:"name" binding:"required"`
}

// WebAuthnCredentialUpdate updates a WebAuthn credential
func WebAuthnCredentialUpdate(c *gin.Context) {
	userID := c.GetUint("user_id")
	credID := c.Param("id")

	var req WebAuthnCredentialUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Find and update credential (user_id column is a judge_profile.id FK)
	profileID, err := webauthnProfileID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("database error"))
		return
	}
	result := db.DB.Model(&models.WebAuthnCredential{}).
		Where("id = ? AND user_id = ?", credID, profileID).
		Update("name", req.Name)

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, apiUserError("credential not found"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "credential updated successfully",
	})
}

// WebAuthnCredentialDelete deletes a WebAuthn credential
func WebAuthnCredentialDelete(c *gin.Context) {
	userID := c.GetUint("user_id")
	credID := c.Param("id")

	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Verify password
	var user models.AuthUser
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
		return
	}

	match, err := auth.CheckPassword(req.Password, user.Password)
	if err != nil || !match {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid password"))
		return
	}

	// judge_webauthncredential.user_id is a judge_profile.id FK
	delProfileID, err := webauthnProfileID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("database error"))
		return
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// Delete credential
		result := tx.Where("id = ? AND user_id = ?", credID, delProfileID).Delete(&models.WebAuthnCredential{})
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		// Check if this was the last credential
		var count int64
		if err := tx.Model(&models.WebAuthnCredential{}).Where("user_id = ?", delProfileID).Count(&count).Error; err != nil {
			return err
		}

		// If no more credentials, disable WebAuthn
		if count == 0 {
			if err := tx.Model(&models.Profile{}).Where("user_id = ?", userID).Update("is_webauthn_enabled", false).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, apiUserError("credential not found"))
		} else {
			c.JSON(http.StatusInternalServerError, apiUserError("failed to delete credential"))
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "credential deleted successfully",
	})
}

// WebAuthnStatus returns WebAuthn status for current user
func WebAuthnStatus(c *gin.Context) {
	userID := c.GetUint("user_id")

	var profile models.Profile
	if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("database error"))
		return
	}

	// judge_webauthncredential.user_id is a judge_profile.id FK
	var credCount int64
	db.DB.Model(&models.WebAuthnCredential{}).Where("user_id = ?", profile.ID).Count(&credCount)

	c.JSON(http.StatusOK, gin.H{
		"enabled":           profile.IsWebauthnEnabled,
		"credentials_count": credCount,
	})
}
