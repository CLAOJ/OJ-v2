package v2

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/cookie"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/lockout"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// issueAuthSession finalises a login for a user who has cleared the second
// factor. It mirrors the tail of auth.Login: generate a JWT pair, persist the
// refresh token so /auth/refresh rotation-reuse detection works, and plant the
// httpOnly auth cookies. The v2 frontend authenticates solely via those
// cookies, so a login-completion path that skips this leaves the browser
// effectively logged out. Returns the tokens (also echoed in the JSON body for
// backwards compatibility).
func issueAuthSession(c *gin.Context, user models.AuthUser) (accessToken, refreshToken string, err error) {
	var familyID string
	accessToken, refreshToken, familyID, err = auth.GenerateTokens(user.ID, user.Username, user.IsSuperuser, "", false)
	if err != nil {
		return "", "", err
	}

	// Persist the refresh token (7-day TTL, matching a non-remember-me
	// password login) for revocation tracking and rotation-reuse detection.
	if saveErr := authHandlers.RefreshStore.Save(refreshToken, tokenstore.Entry{
		UserID:    user.ID,
		FamilyID:  familyID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		CreatedAt: time.Now(),
		UserAgent: c.Request.UserAgent(),
		ClientIP:  c.ClientIP(),
	}); saveErr != nil {
		// Don't fail the login; the access token still works until it expires.
	}

	// Plant the httpOnly cookies the frontend reads on every request.
	cookie.Helper().SetAuthTokens(c, accessToken, refreshToken, cookie.RefreshTokenDuration)

	return accessToken, refreshToken, nil
}

// TOTPKey holds TOTP key information
type TOTPKey struct {
	Secret   string `json:"secret"`
	URL      string `json:"url"`
	QRCode   string `json:"qr_code"` // base64 encoded
}

// encryptSecret encrypts the TOTP secret using AES-GCM
func encryptSecret(plaintext string) (string, error) {
	key := sha256.Sum256([]byte(config.C.App.SecretKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decryptSecret decrypts the TOTP secret
func decryptSecret(ciphertext string) (string, error) {
	key := sha256.Sum256([]byte(config.C.App.SecretKey))
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// generateQRCodeURL generates a QR code URL for the TOTP secret
func generateQRCodeURL(username, secret string) string {
	issuer := config.C.Email.FromName
	if issuer == "" {
		issuer = "CLAOJ"
	}
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s",
		issuer, username, secret, issuer)
}

// generateQRCodeDataURI generates a base64 data URI for a QR code
func generateQRCodeDataURI(url string) (string, error) {
	// For now, return the URL - frontend can generate the QR code
	// In production, you might want to use a library like skip2/go-qrcode
	return url, nil
}

// TotpSetupRequest - POST /api/v2/auth/totp/setup
// Generates TOTP secret and QR code for setup
type TotpSetupRequest struct {
	Password string `json:"password" binding:"required"`
}

func TotpSetup(c *gin.Context) {
	userID := c.GetUint("user_id")
	username := c.GetString("username")

	var req TotpSetupRequest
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

	// Check if TOTP is already set up
	var existingDevice models.TotpDevice
	if err := db.DB.Where("user_id = ?", userID).First(&existingDevice).Error; err == nil {
		if existingDevice.Confirmed {
			c.JSON(http.StatusBadRequest, apiUserError("TOTP is already enabled. Disable it first to reconfigure."))
			return
		}
		// Delete unconfirmed device
		db.DB.Delete(&existingDevice)
	}

	// Generate new TOTP secret
	secret, err := totp.Generate(totp.GenerateOpts{
		Issuer:      config.C.Email.FromName,
		AccountName: username,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to generate TOTP secret"))
		return
	}

	// Encrypt secret for storage
	encryptedSecret, err := encryptSecret(secret.Secret())
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to encrypt secret"))
		return
	}

	// Store unconfirmed device
	device := models.TotpDevice{
		UserID:    userID,
		Secret:    encryptedSecret,
		Confirmed: false,
		CreatedAt: time.Now(),
	}
	if err := db.DB.Create(&device).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to store TOTP device"))
		return
	}

	// Generate QR code URL
	url := generateQRCodeURL(username, secret.Secret())

	c.JSON(http.StatusOK, gin.H{
		"secret":    secret.Secret(),
		"url":       url,
		"qr_code":   url, // Frontend can generate QR from this URL
		"backup_codes_remaining": 0,
	})
}

// TotpConfirmRequest - POST /api/v2/auth/totp/confirm
// Confirms TOTP setup with verification code
type TotpConfirmRequest struct {
	Code string `json:"code" binding:"required"`
}

func TotpConfirm(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req TotpConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Get unconfirmed device
	var device models.TotpDevice
	if err := db.DB.Where("user_id = ? AND confirmed = ?", userID, false).First(&device).Error; err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("no pending TOTP setup found"))
		return
	}

	// Decrypt secret
	secret, err := decryptSecret(device.Secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to decrypt secret"))
		return
	}

	// Verify code
	valid := totp.Validate(req.Code, secret)
	if !valid {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid TOTP code"))
		return
	}

	// Confirm device
	device.Confirmed = true
	if err := db.DB.Save(&device).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to confirm TOTP"))
		return
	}

	// Generate backup codes
	backupCodes, err := generateBackupCodes(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to generate backup codes"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "TOTP enabled successfully",
		"backup_codes": backupCodes,
	})
}

// TotpDisableRequest - POST /api/v2/auth/totp/disable
// Disables TOTP
type TotpDisableRequest struct {
	Code     string `json:"code" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func TotpDisable(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req TotpDisableRequest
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

	// Get confirmed device
	var device models.TotpDevice
	if err := db.DB.Where("user_id = ? AND confirmed = ?", userID, true).First(&device).Error; err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("TOTP is not enabled"))
		return
	}

	// Decrypt secret and verify code
	secret, err := decryptSecret(device.Secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to decrypt secret"))
		return
	}

	valid := totp.Validate(req.Code, secret)
	if !valid {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid TOTP code"))
		return
	}

	// Delete device and backup codes
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.BackupCode{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&device).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to disable TOTP"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP disabled successfully"})
}

// secondFactorKey is the lockout bucket shared by TOTP and backup-code checks.
// The password step already gates who can reach it, so a per-account budget
// cannot be spent by an anonymous third party.
func secondFactorKey(userID uint) string { return "2fa:" + strconv.FormatUint(uint64(userID), 10) }

func secondFactorRepo() *lockout.Repository {
	if cache.Client == nil {
		return nil
	}
	return lockout.NewRepository(cache.Client)
}

// secondFactorLocked answers 429 once the account's wrong-code budget is spent.
func secondFactorLocked(c *gin.Context, userID uint) bool {
	repo := secondFactorRepo()
	if repo == nil {
		return false
	}
	if locked, ttl, _ := repo.IsLocked(c.Request.Context(), secondFactorKey(userID)); locked {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many wrong codes, try again later", "retry_after": int(ttl.Seconds())})
		return true
	}
	return false
}

func recordSecondFactorFailure(c *gin.Context, userID uint) {
	if repo := secondFactorRepo(); repo != nil {
		repo.RecordFailedAttempt(c.Request.Context(), secondFactorKey(userID))
	}
}

func resetSecondFactor(c *gin.Context, userID uint) {
	if repo := secondFactorRepo(); repo != nil {
		repo.Reset(c.Request.Context(), secondFactorKey(userID))
	}
}

// TotpVerifyRequest - POST /api/v2/auth/totp/verify
// Verifies TOTP code during login
type TotpVerifyRequest struct {
	Username string `json:"username" binding:"required"`
	Code     string `json:"code" binding:"required"`
	Token    string `json:"totp_token" binding:"required"` // from the password step
}

func TotpVerify(c *gin.Context) {
	var req TotpVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Find user
	var user models.AuthUser
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid credentials"))
		return
	}

	if !auth.ValidTOTPChallenge(req.Token, user.ID) {
		c.JSON(http.StatusUnauthorized, apiUserError("login expired, enter your password again"))
		return
	}
	if secondFactorLocked(c, user.ID) {
		return
	}

	// The v2 device, else the key v1 stored (2FA set up on the old site).
	var secret string
	var device models.TotpDevice
	if err := db.DB.Where("user_id = ? AND confirmed = ?", user.ID, true).First(&device).Error; err == nil {
		if secret, err = decryptSecret(device.Secret); err != nil {
			c.JSON(http.StatusInternalServerError, apiUserError("failed to decrypt secret"))
			return
		}
	} else if s, err := auth.V1TOTPSecret(user.ID); err != nil {
		log.Printf("totp: v1 key for user %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, apiUserError("failed to decrypt secret"))
		return
	} else if secret = s; secret == "" {
		c.JSON(http.StatusBadRequest, apiUserError("TOTP not enabled for this account"))
		return
	}

	// Verify TOTP code
	valid := totp.Validate(req.Code, secret)
	if !valid {
		recordSecondFactorFailure(c, user.ID)
		c.JSON(http.StatusUnauthorized, apiUserError("invalid TOTP code"))
		return
	}
	resetSecondFactor(c, user.ID)

	// Finalise the session: generate tokens, persist the refresh token, and
	// plant the httpOnly auth cookies the frontend authenticates with.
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

// TotpStatus - GET /api/v2/auth/totp/status
// Returns TOTP status for current user
func TotpStatus(c *gin.Context) {
	userID := c.GetUint("user_id")

	var device models.TotpDevice
	err := db.DB.Where("user_id = ? AND confirmed = ?", userID, true).First(&device).Error

	var backupCount int64
	db.DB.Model(&models.BackupCode{}).Where("user_id = ? AND used = ?", userID, false).Count(&backupCount)

	c.JSON(http.StatusOK, gin.H{
		"enabled":                err == nil,
		"backup_codes_remaining": backupCount,
	})
}

// TotpBackupCodesGenerate - POST /api/v2/auth/totp/backup-codes
// Generates new backup codes
type TotpBackupCodesGenerateRequest struct {
	Password string `json:"password" binding:"required"`
}

func TotpBackupCodesGenerate(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req TotpBackupCodesGenerateRequest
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

	// Check if TOTP is enabled
	var device models.TotpDevice
	if err := db.DB.Where("user_id = ? AND confirmed = ?", userID, true).First(&device).Error; err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("TOTP is not enabled"))
		return
	}

	// Generate new backup codes
	backupCodes, err := generateBackupCodes(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to generate backup codes"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Backup codes generated successfully",
		"backup_codes": backupCodes,
	})
}

// TotpBackupVerifyRequest - POST /api/v2/auth/totp/verify-backup
// Verifies and uses a backup code
type TotpBackupVerifyRequest struct {
	Username string `json:"username" binding:"required"`
	Code     string `json:"code" binding:"required"`
	Token    string `json:"totp_token" binding:"required"` // from the password step
}

func TotpBackupVerify(c *gin.Context) {
	var req TotpBackupVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Find user
	var user models.AuthUser
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, apiUserError("invalid credentials"))
		return
	}
	if !auth.ValidTOTPChallenge(req.Token, user.ID) {
		c.JSON(http.StatusUnauthorized, apiUserError("login expired, enter your password again"))
		return
	}
	if secondFactorLocked(c, user.ID) {
		return
	}

	// Hash the provided code
	hash := sha256.Sum256([]byte(req.Code))
	codeHash := hex.EncodeToString(hash[:])

	// Find unused backup code
	var backupCode models.BackupCode
	if err := db.DB.Where("user_id = ? AND code = ? AND used = ?", user.ID, codeHash, false).First(&backupCode).Error; err != nil {
		recordSecondFactorFailure(c, user.ID)
		c.JSON(http.StatusUnauthorized, apiUserError("invalid backup code"))
		return
	}
	resetSecondFactor(c, user.ID)

	// Mark code as used
	backupCode.Used = true
	if err := db.DB.Save(&backupCode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to use backup code"))
		return
	}

	// Finalise the session: generate tokens, persist the refresh token, and
	// plant the httpOnly auth cookies the frontend authenticates with.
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
		"warning": "You have used a backup code. Please generate new ones if needed.",
	})
}

// generateBackupCodes generates 10 backup codes for a user
func generateBackupCodes(userID uint) ([]string, error) {
	// Delete existing backup codes
	if err := db.DB.Where("user_id = ?", userID).Delete(&models.BackupCode{}).Error; err != nil {
		return nil, err
	}

	codes := make([]string, 10)
	now := time.Now()

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		for i := 0; i < 10; i++ {
			// Generate random 8-digit code
			codeBytes := make([]byte, 4)
			if _, err := rand.Read(codeBytes); err != nil {
				return err
			}
			code := fmt.Sprintf("%08d", int(codeBytes[0])<<24|int(codeBytes[1])<<16|int(codeBytes[2])<<8|int(codeBytes[3]))
			code = code[:8]

			// Format as XXXX-XXXX
			formattedCode := code[:4] + "-" + code[4:]
			codes[i] = formattedCode

			// Hash the code for storage
			hash := sha256.Sum256([]byte(formattedCode))
			codeHash := hex.EncodeToString(hash[:])

			backupCode := models.BackupCode{
				UserID:    userID,
				Code:      codeHash,
				Used:      false,
				CreatedAt: now,
			}
			if err := tx.Create(&backupCode).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return codes, nil
}


// GenerateTempToken generates a temporary token for TOTP challenge
func GenerateTempToken(userID uint, username string) (string, error) {
	// Create a simple temporary token that expires in 5 minutes
	// This token can only be used for TOTP verification
	tokenData := fmt.Sprintf("%d:%s:%d", userID, username, time.Now().Unix())
	hash := sha256.Sum256([]byte(tokenData + config.C.App.SecretKey))
	return hex.EncodeToString(hash[:]), nil
}

// VerifyTempToken verifies a temporary token
func VerifyTempToken(token string, userID uint, username string) bool {
	// For simplicity, we check tokens generated in the last 5 minutes
	now := time.Now().Unix()
	for i := int64(0); i <= 300; i++ { // Check last 5 minutes
		tokenData := fmt.Sprintf("%d:%s:%d", userID, username, now-i)
		hash := sha256.Sum256([]byte(tokenData + config.C.App.SecretKey))
		expectedToken := hex.EncodeToString(hash[:])
		if token == expectedToken {
			return true
		}
	}
	return false
}

// HashBackupCode hashes a backup code using bcrypt for secure storage
func HashBackupCode(code string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(strings.ToUpper(code)), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyBackupCode verifies a backup code against a hash
func VerifyBackupCode(code, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(strings.ToUpper(code)))
	return err == nil
}

// MigrateV1TOTP copies every v1 2FA key (judge_profile.totp_key) into a
// confirmed v2 TotpDevice, so login stops depending on V1_SECRET_KEY. Users
// who already have a v2 device keep it. Returns how many devices it created.
func MigrateV1TOTP() (int, error) {
	var ids []uint
	if err := db.DB.Model(&models.Profile{}).
		Where("is_totp_enabled = ? AND totp_key IS NOT NULL AND totp_key <> ''", true).
		Where("user_id NOT IN (?)", db.DB.Model(&models.TotpDevice{}).Select("user_id")).
		Pluck("user_id", &ids).Error; err != nil {
		return 0, err
	}
	for i, id := range ids {
		secret, err := auth.V1TOTPSecret(id)
		if err != nil {
			return i, fmt.Errorf("user %d: %w", id, err)
		}
		enc, err := encryptSecret(secret)
		if err != nil {
			return i, err
		}
		if err := db.DB.Create(&models.TotpDevice{UserID: id, Secret: enc, Confirmed: true, CreatedAt: time.Now()}).Error; err != nil {
			return i, fmt.Errorf("user %d: %w", id, err)
		}
	}
	return len(ids), nil
}
