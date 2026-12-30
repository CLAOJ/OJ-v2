package v2

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CurrentUser retrieves the detailed profile of the authenticated user
func CurrentUser(c *gin.Context) {
	// The UserID is guaranteed to be set if the RequiredMiddleware allowed this route
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user ID missing from context"})
		return
	}

	var authUser models.AuthUser
	if err := db.DB.First(&authUser, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	var profile models.Profile
	if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// The navbar shows the caller's avatar: an uploaded one, else Gravatar
	// (getAvatarURL reads the email from profile.User).
	profile.User = authUser
	avatarURL := getAvatarURL(&profile)

	// can_organization_admin gates the organization admin/slots/open fields in
	// the FE form, matching the judge.organization_admin check on the API.
	// LoadUserAccess resolves superuser-as-all-perms itself, so no gin context
	// dependency.
	access, err := auth.LoadUserAccess(profile.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Everyone gets their own effective Django permission codenames (direct
	// plus group grants, never the whole catalogue) so permission-gated public
	// controls - e.g. the suggest link - work for non-staff holders too.
	// Superusers are still told apart by is_superuser.
	perms := append([]string{}, access.PermList...)
	sort.Strings(perms)

	// An impersonated session keeps the *target's* permissions (that is what
	// the UI must reflect); the banner only needs to know who is driving it.
	impersonatorID := c.GetUint("impersonator_id")
	impersonatorUsername := ""
	if impersonatorID != 0 {
		var impersonator models.AuthUser
		if err := db.DB.Select("username").First(&impersonator, impersonatorID).Error; err == nil {
			impersonatorUsername = impersonator.Username
		}
	}

	// Kept for older clients; organizations tells more.
	type adminOrg struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	adminOf := make([]adminOrg, 0)
	db.DB.Table("judge_organization o").
		Select("o.id, o.name, o.slug").
		Joins("JOIN judge_organization_admins oa ON oa.organization_id = o.id").
		Where("oa.profile_id = ?", profile.ID).
		Order("o.name ASC").
		Scan(&adminOf)

	organizations, err := myOrganizations(c, profile.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Active restrictions the user must be able to see and appeal. `warning` is
	// a quiet notice, so it stays out of the banner.
	activeRestrictions := make([]gin.H, 0)
	rows, err := restriction.ActiveAll(db.DB, profile.ID, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	for _, r := range rows {
		if r.Kind == restriction.KindWarning {
			continue
		}
		activeRestrictions = append(activeRestrictions, gin.H{
			"id": r.ID, "kind": r.Kind, "reason": r.Reason, "ends_at": r.EndsAt,
		})
	}

	// Only a look: a failed read must not sign the user out of the page.
	occasions, err := vietnameseOccasions(profile.ID)
	if err != nil {
		log.Printf("user/me: preferences of profile %d: %v", profile.ID, err)
	} else {
		syncOccasionsCookie(c, occasions)
	}

	// We don't expose sensitive info like Password or TOTP keys.
	// is_staff and is_admin drive the frontend admin surface: the admin gate
	// (AdminAccessWrapper / AdminSidebar) hides all admin UI unless is_staff is
	// truthy, and reads is_admin for the super-admin label. is_admin mirrors the
	// login response (is_admin = IsSuperuser).
	c.JSON(http.StatusOK, gin.H{
		"id":           authUser.ID,
		"username":     authUser.Username,
		"email":        authUser.Email,
		"is_active":    authUser.IsActive,
		"is_staff":     authUser.IsStaff,
		"is_admin":     authUser.IsSuperuser,
		"is_superuser": authUser.IsSuperuser,
		"date_joined":  authUser.DateJoined,
		"avatar_url":   avatarURL,
		"profile": gin.H{
			"id":                   profile.ID, // judge_profile id: what author pickers store
			"points":               profile.Points,
			"rating":               profile.Rating,
			"about":                profile.About,
			"timezone":             profile.Timezone,
			"language_id":          profile.LanguageID,
			"ace_theme":            profile.AceTheme,
			"site_theme":           profile.SiteTheme,
			"problem_count":        profile.ProblemCount,
			"vietnamese_occasions": occasions,
		},
		"can_organization_admin": access.HasPerm("judge.organization_admin"),
		"permissions":            perms,
		"admin_pages":            auth.AdminPagesOf(access),
		"admin_of":               adminOf,
		"organizations":          organizations,
		"is_impersonating":       impersonatorID != 0,
		"impersonator_username":  impersonatorUsername,
		"restrictions":           activeRestrictions,
	})
}

// GetAPIToken returns the current user's API token info (without exposing the token itself if already generated)
func GetAPIToken(c *gin.Context) {
	userID := c.GetUint("user_id")

	var profile models.Profile
	if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if profile.ApiToken == nil {
		c.JSON(http.StatusOK, gin.H{
			"has_token":  false,
			"token":      "",
			"created_at": nil,
		})
		return
	}

	// Token exists - for security, we only return whether it exists, not the actual token
	// User needs to regenerate to get a new token
	c.JSON(http.StatusOK, gin.H{
		"has_token": true,
		"token":     "", // Don't expose existing token
		"message":   "API token exists. Generate a new token to get the value.",
	})
}

// GenerateAPIToken creates or regenerates an API token for the current user
func GenerateAPIToken(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Generate random token (32 bytes = 64 hex characters)
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	token := hex.EncodeToString(tokenBytes)

	// Update profile with new token
	if err := db.DB.Model(&models.Profile{}).Where("user_id = ?", userID).Update("api_token", token).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save token"})
		return
	}

	// Update data_last_downloaded to track when token was generated (for GDPR tracking)
	db.DB.Model(&models.Profile{}).Where("user_id = ?", userID).Update("data_last_downloaded", time.Now())

	c.JSON(http.StatusOK, gin.H{
		"token":   token,
		"message": "API token generated successfully. Store it securely - it won't be shown again.",
		"warning": "This token grants full access to your account. Do not share it with anyone.",
	})
}

// RevokeAPIToken deletes the current user's API token
func RevokeAPIToken(c *gin.Context) {
	userID := c.GetUint("user_id")

	if err := db.DB.Model(&models.Profile{}).Where("user_id = ?", userID).Update("api_token", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to revoke token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "API token revoked successfully",
	})
}
