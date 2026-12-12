package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oauth"
	"gorm.io/gorm"
)

// OAuthUserLink maps OAuth accounts to local users.
//
// Two unique indexes, matching scripts/v2_runtime_tables.sql:
//   - idx_oauth_link (user_id, provider): one link per provider per user;
//   - idx_oauth_provider_account (provider, provider_id): a provider account
//     belongs to exactly one local account, enforced by the DB rather than by
//     the read-then-write check in link mode (two interleaved callbacks must
//     not both insert).
type OAuthUserLink struct {
	ID           uint      `gorm:"primaryKey;column:id"`
	UserID       uint      `gorm:"column:user_id;not null;uniqueIndex:idx_oauth_link"`
	Provider     string    `gorm:"column:provider;size:20;not null;uniqueIndex:idx_oauth_link;uniqueIndex:idx_oauth_provider_account"`
	ProviderID   string    `gorm:"column:provider_id;size:100;not null;uniqueIndex:idx_oauth_provider_account"`
	Email        string    `gorm:"column:email;size:254;not null"`
	AccessToken  string    `gorm:"column:access_token;type:longtext"`
	RefreshToken string    `gorm:"column:refresh_token;type:longtext"`
	Expiry       time.Time `gorm:"column:expiry"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
}

func (OAuthUserLink) TableName() string { return "oauth_user_link" }

// isDuplicateKeyError reports whether err is a unique-index violation. gorm
// does not classify driver errors, so match the documented texts: MySQL 1062
// "Duplicate entry", SQLite "UNIQUE constraint failed", PostgreSQL "duplicate
// key value violates unique constraint".
func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "error 1062") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "duplicate key value")
}

// Errors findOrCreateOAuthUser reports, mapped to responses by the callback.
const (
	errEmailNotVerified     = "email_not_verified"
	errAccountExists        = "account_exists"
	errProviderAccountInUse = "provider_account_in_use"
)

// findOrCreateOAuthUser finds existing user or creates new one from OAuth info.
//
// An email identifies an account only when the provider says it is verified.
// A verified email that already belongs to an account with a password is not
// linked here: the provider's code is single-use, so the callback cannot ask
// for that password. The user signs in normally and connects the provider from
// Settings instead. Accounts created by OAuth (empty password) keep linking
// automatically.
func findOrCreateOAuthUser(userInfo *oauth.UserInfo) (uint, error) {
	// Check if OAuth account is already linked
	var link OAuthUserLink
	err := db.DB.Where("provider = ? AND provider_id = ?", userInfo.Provider, userInfo.ID).First(&link).Error

	if err == nil {
		// OAuth account linked, return user ID
		return link.UserID, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}

	if !userInfo.EmailVerified || userInfo.Email == "" {
		return 0, errors.New(errEmailNotVerified)
	}

	// Check if user with this email exists
	var user models.AuthUser
	err = db.DB.Where("email = ?", userInfo.Email).First(&user).Error

	if err == nil {
		// Never link silently to an account protected by a real password.
		// Django's unusable marker (and the empty value the OAuth signup path
		// writes) cannot be verified, so those accounts have no password login
		// and are linked like any other OAuth-only account.
		if hasUsablePassword(user.Password) {
			return 0, errors.New(errAccountExists)
		}
		// OAuth-only account: link the provider to it.
		link = OAuthUserLink{
			UserID:     user.ID,
			Provider:   userInfo.Provider,
			ProviderID: userInfo.ID,
			Email:      userInfo.Email,
			CreatedAt:  time.Now(),
		}
		if err := db.DB.Create(&link).Error; err != nil {
			// The provider account is already linked to somebody else.
			if isDuplicateKeyError(err) {
				return 0, errors.New(errProviderAccountInUse)
			}
			return 0, err
		}
		return user.ID, nil
	}

	// Create new user
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}

	// Generate unique username from email
	username := generateUsernameFromEmail(userInfo.Email)

	// Create auth user
	now := time.Now()
	user = models.AuthUser{
		Username:    username,
		Password:    "", // Empty password for OAuth users
		Email:       userInfo.Email,
		FirstName:   userInfo.Name,
		LastName:    "",
		IsStaff:     false,
		IsActive:    true,
		IsSuperuser: false,
		DateJoined:  now,
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		// Create profile
		profile := models.Profile{
			UserID:                  user.ID,
			Timezone:                "UTC",
			LanguageID:              1, // Default to first language
			LastAccess:              now,
			DisplayRank:             "user",
			AceTheme:                "auto",
			SiteTheme:               "auto",
			MathEngine:              "TeX",
			UserScript:              "",
			UsernameDisplayOverride: userInfo.Name,
		}
		if err := tx.Create(&profile).Error; err != nil {
			return err
		}

		// Create OAuth link
		link = OAuthUserLink{
			UserID:     user.ID,
			Provider:   userInfo.Provider,
			ProviderID: userInfo.ID,
			Email:      userInfo.Email,
			CreatedAt:  now,
		}
		if err := tx.Create(&link).Error; err != nil {
			// The provider account was claimed by a parallel callback: the
			// unique index decides, and the transaction is rolled back so the
			// half-created user does not survive.
			if isDuplicateKeyError(err) {
				return errors.New(errProviderAccountInUse)
			}
			return err
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	return user.ID, nil
}

func generateUsernameFromEmail(email string) string {
	// Extract username from email
	parts := strings.Split(email, "@")
	username := parts[0]

	// Sanitize username
	username = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '.' {
			return r
		}
		return -1
	}, username)

	// "deleted_<number>" is the anonymized namespace self-service deletion
	// writes; a live account may not occupy it or its deletion would collide.
	// Prefix before the uniqueness loop, otherwise the numeric suffix could
	// itself land on a reserved name (deleted_5 → deleted_51).
	if auth.IsReservedUsername(username) {
		username = "u_" + username
	}

	// Check if username exists, append random suffix if needed
	baseUsername := username
	counter := 1
	for {
		var count int64
		db.DB.Model(&models.AuthUser{}).Where("username = ?", username).Count(&count)
		if count == 0 {
			break
		}
		username = fmt.Sprintf("%s%d", baseUsername, counter)
		counter++
	}

	return username
}
