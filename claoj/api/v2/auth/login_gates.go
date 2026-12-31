package auth

import (
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
)

// RejectInactive writes a 403 and returns true when the account may not sign
// in (unverified, banned or deactivated). Every login door must call it before
// issuing tokens: password, OAuth and passkey.
func RejectInactive(c *gin.Context, user models.AuthUser) bool {
	if user.IsActive {
		return false
	}
	if pending, _ := OneTimeTokens.HasOutstanding(tokenstore.KindEmailVerify, user.ID); !pending {
		var profile models.Profile
		if err := db.DB.Where("user_id = ?", user.ID).First(&profile).Error; err == nil && profile.BanReason != nil && *profile.BanReason != "" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":        "account_banned",
				"message":      "Your account has been banned.",
				"ban_reason":   *profile.BanReason,
				"ban_ends_at":  banEndsAt(profile.ID),
			})
			return true
		}
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error":                       "email not verified",
		"message":                     "Please verify your email address before logging in. Check your inbox for the verification link.",
		"requires_email_verification": true,
	})
	return true
}

// banEndsAt is the end of the profile's active `full` restriction: null when
// any active full is permanent (a permanent ban wins over a timed one), else
// the latest timed end.
func banEndsAt(profileID uint) *time.Time {
	rows, err := restriction.ActiveAll(db.DB, profileID, time.Now())
	if err != nil {
		return nil
	}
	var latest *time.Time
	for i := range rows {
		if rows[i].Kind != restriction.KindFull {
			continue
		}
		if rows[i].EndsAt == nil {
			return nil
		}
		if latest == nil || rows[i].EndsAt.After(*latest) {
			latest = rows[i].EndsAt
		}
	}
	return latest
}

// SecondFactorGate returns true after answering the request when a first-factor
// login (password or OAuth) must not mint a session yet: admin accounts without TOTP are
// refused when admins require it, and TOTP users get a challenge instead.
func SecondFactorGate(c *gin.Context, user models.AuthUser) bool {
	if config.C.App.RequireTotpForAdmins && !auth.TOTPRequired(user.ID) && auth.IsAdminAccount(user) {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "TOTP required for admin accounts",
			"message": "Administrator accounts must enable two-factor authentication. Please contact the system administrator.",
		})
		return true
	}
	if auth.TOTPRequired(user.ID) {
		c.JSON(http.StatusOK, gin.H{
			"requires_totp": true,
			"totp_token":    auth.TOTPChallenge(user.ID),
			"username":      user.Username,
			"message":       "Please enter your TOTP code",
		})
		return true
	}
	return false
}
