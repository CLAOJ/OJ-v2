package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cookie"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/CLAOJ/claoj/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DeleteAccount - POST /api/v2/auth/account/delete
//
// Self-service deactivation: the user closes their own account. The account is
// not removed from the database - submissions, contest participations, ratings
// and organization memberships stay, so rankings and problem stats do not
// shift - it is deactivated and anonymized instead (the "delete account"
// button on the settings page).
//
// Three things authorize the request: a valid session (the route is behind the
// auth middleware), the exact username typed into the confirm field, and the
// current password when the account has one. Accounts with a usable password
// must prove it, so a stolen access token cannot destroy the account; accounts
// created through OAuth have no usable password and only need the confirm
// field.
func DeleteAccount(c *gin.Context) {
	rawUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID, ok := rawUserID.(uint)
	if !ok || userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		Password string `json:"password"`
		Confirm  string `json:"confirm" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.AuthUser
	if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Typing the username is what makes this a deliberate action rather than a
	// stray click.
	if req.Confirm != user.Username {
		c.JSON(http.StatusBadRequest, gin.H{"error": "confirm must match your username exactly"})
		return
	}

	// An admin who deletes themselves can lock the site out (or at least lose
	// the only person who can demote anyone). Demotion by another admin first
	// is the way out.
	if user.IsSuperuser || user.IsStaff {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "admin accounts cannot be deleted",
			"message": "This account is a staff or superuser account. Ask another administrator to demote it before deleting it.",
		})
		return
	}

	// A usable password must be confirmed. Only a password Django itself marks
	// as unusable skips the check: the "!" marker written by this handler's own
	// re-scrub, or the empty password the OAuth signup path stores. Every other
	// stored value is treated as usable, and an unrecognised hash format
	// therefore fails closed (wrong password) instead of letting the account be
	// destroyed with the confirm string alone.
	if hasUsablePassword(user.Password) {
		valid, err := auth.CheckPassword(req.Password, user.Password)
		if err != nil || !valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
			return
		}
	}

	profileID, err := deleteAccountTx(user.ID)
	var stuck *lastAdminError
	if errors.As(err, &stuck) {
		names := make([]gin.H, len(stuck.organizations))
		for i, o := range stuck.organizations {
			names[i] = gin.H{"id": o.ID, "name": o.Name}
		}
		c.JSON(http.StatusConflict, gin.H{"error": stuck.Error(), "code": "last_admin", "organizations": names})
		return
	}
	if err != nil {
		// The one branch where a partial scrub or a constraint violation (a real
		// "deleted_<id>" username) can happen is the branch that would leave
		// nothing behind. Keep the client answer generic, keep the cause here.
		log.Printf("account delete: user %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete account"})
		return
	}

	// The uploaded avatar is public: getAvatarURL (api/v2/helpers.go) prefers the
	// profile_avatar row over the Gravatar identicon, so a surviving row would
	// keep the closed account's picture on every page. Best-effort, after the
	// commit - see dropAvatar.
	dropAvatar(c.Request.Context(), profileID)

	// End every session: a deactivated account must not be able to refresh
	// its way back in. Best-effort, as in PasswordChange - the cookies are
	// cleared below, so a failed revocation can only leave a session alive
	// until its refresh token expires.
	if RefreshStore != nil {
		if err := RefreshStore.RevokeAllForUser(userID); err != nil {
			log.Printf("account delete: user %d: session revocation failed: %v", userID, err)
		}
	}
	cookie.Helper().ClearAuthTokens(c)

	// The account is gone from the user's point of view, so this entry is the
	// only place the old identity survives - write it before replying.
	writeAccountDeletionAudit(c, user)

	c.JSON(http.StatusOK, gin.H{"message": "account deleted"})
}

// hasUsablePassword reports whether the stored value can be verified as a
// password: Django's unusable marker ("!" + 40 chars) and the empty value the
// OAuth signup path writes cannot be, anything else has to be treated as a real
// password and confirmed. Shared by the OAuth paths, which must decide the same
// way: whether an account may be linked silently (oauth_helpers.go) and whether
// its last provider link may be removed (oauth.go).
func hasUsablePassword(stored string) bool {
	return stored != "" && !strings.HasPrefix(stored, "!")
}

// lastAdminError: these organizations would have no administrator any more.
type lastAdminError struct{ organizations []models.Organization }

func (*lastAdminError) Error() string {
	return "you are the last administrator of an organization; appoint another one or dissolve it first"
}

// deleteAccountTx deactivates and anonymizes the account in one transaction so
// a failure cannot leave a half-scrubbed account behind. It returns the id of
// the scrubbed judge_profile row (0 when the account has none) so the caller
// can clean up what is keyed on it.
func deleteAccountTx(userID uint) (uint, error) {
	unusable, err := unusablePassword()
	if err != nil {
		return 0, err
	}

	profileID := uint(0)
	// Again after a deadlock: two administrators may close their accounts at once.
	err = db.InTx(db.DB, func(tx *gorm.DB) error {
		if err := tx.Model(&models.AuthUser{}).Where("id = ?", userID).Updates(map[string]any{
			"is_active":  false,
			"username":   auth.DeletedUsername(userID),
			"email":      "",
			"first_name": "",
			"last_name":  "",
			"password":   unusable,
		}).Error; err != nil {
			return err
		}

		var profile models.Profile
		err := tx.Where("user_id = ?", userID).First(&profile).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No profile row (shouldn't happen, but don't fail the deletion).
			return tx.Where("user_id = ?", userID).Delete(&OAuthUserLink{}).Error
		}
		if err != nil {
			return err
		}

		stuck, err := organization.DropRoles(tx, profile.ID)
		if err != nil {
			return err
		}
		if len(stuck) > 0 {
			return &lastAdminError{stuck}
		}

		if err := tx.Model(&models.Profile{}).Where("id = ?", profile.ID).Updates(map[string]any{
			"about":                     nil,
			"notes":                     nil,
			"api_token":                 nil,
			"is_totp_enabled":           false,
			"totp_key":                  nil,
			"scratch_codes":             nil,
			"is_webauthn_enabled":       false,
			"username_display_override": "",
			"user_script":               "",
			"ip":                        nil,
			"is_unlisted":               true,
		}).Error; err != nil {
			return err
		}

		// Credentials are deleted rather than neutralized: judge_webauthncredential
		// and judge_profile.is_webauthn_enabled are the same secret kept twice,
		// and a TOTP secret left behind is a live credential for a "deleted"
		// account. Note the key columns: judge_webauthncredential.user_id is a
		// judge_profile.id FK (Django parity), while totp_device, backup_code and
		// oauth_user_link key on auth_user.id. Mixing the two deletes another
		// account's credentials whenever profile.id != user.id.
		if err := tx.Where("user_id = ?", profile.ID).Delete(&models.WebAuthnCredential{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&models.TotpDevice{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&models.BackupCode{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&OAuthUserLink{}).Error; err != nil {
			return err
		}
		// The caller cleans up what is keyed on judge_profile.id.
		profileID = profile.ID
		return nil
	})
	if err != nil {
		return 0, err
	}
	return profileID, nil
}

// avatarKeyPrefix is where uploaded avatars live in the public bucket: the
// "avatars/" purpose prefix of api/v2 upload.go, repeated here because that
// package imports this one, so the constant cannot cross the import cycle.
const avatarKeyPrefix = "avatars/"

// dropAvatar deletes the account's uploaded avatar row and its stored object.
//
// profile_avatar is a runtime table (scripts/v2_runtime_tables.sql), not one of
// the AutoMigrated v2 models, so it can be missing in an environment - the same
// reason api/v2/helpers.go reads an avatar lookup error as "no avatar". It is
// best-effort and runs after the account transaction: a missing table or a
// storage hiccup must not turn an already completed deletion into a 500.
// Row first, then the object, like api/v2 AvatarDelete; storage.Delete is a
// no-op when the public bucket is not configured.
func dropAvatar(ctx context.Context, profileID uint) {
	if profileID == 0 {
		return
	}

	var rows []models.ProfileAvatar
	if err := db.DB.Where("profile_id = ?", profileID).Find(&rows).Error; err != nil {
		log.Printf("account delete: profile %d avatar lookup failed: %v", profileID, err)
		return
	}
	if len(rows) == 0 {
		return
	}

	if err := db.DB.Where("profile_id = ?", profileID).Delete(&models.ProfileAvatar{}).Error; err != nil {
		// The row still points at a live object, so the object stays too.
		log.Printf("account delete: profile %d avatar row delete failed: %v", profileID, err)
		return
	}
	for _, row := range rows {
		deleteAvatarObject(ctx, row.URL)
	}
}

// deleteAvatarObject removes one public-bucket object behind an avatar URL, if
// the URL points into this site's avatar prefix.
func deleteAvatarObject(ctx context.Context, url string) {
	key, found := strings.CutPrefix(url, storage.PublicURL(""))
	if !found || !strings.HasPrefix(key, avatarKeyPrefix) {
		return
	}
	if err := storage.Delete(ctx, storage.Public, key); err != nil {
		log.Printf("account delete: avatar object %s delete failed: %v", key, err)
	}
}

// unusablePassword returns Django's unusable-password marker: "!" followed by
// 40 random alphanumerics. No hasher accepts it (the format has no "$"
// separators), so the account can never be signed into with a password again.
func unusablePassword() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	suffix := make([]byte, 40)
	for i := range suffix {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		suffix[i] = alphabet[n.Int64()]
	}
	return "!" + string(suffix), nil
}

// writeAccountDeletionAudit records the deletion explicitly. The admin audit
// middleware is mounted only on the admin group, so a self-service deletion
// would otherwise leave no trace once the row is anonymized.
func writeAccountDeletionAudit(c *gin.Context, user models.AuthUser) {
	store := auditlog.Default
	if store == nil {
		log.Printf("account delete: audit store unavailable, dropping entry for user %d", user.ID)
		return
	}
	entry := auditlog.Entry{
		UserID:     user.ID,
		Username:   user.Username,
		Action:     "DELETE",
		Resource:   "User",
		ResourceID: strconv.FormatUint(uint64(user.ID), 10),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    `{"reason":"self-service account deletion"}`,
		Status:     "success",
		CreatedAt:  time.Now(),
	}
	if err := store.Write(entry); err != nil {
		log.Printf("account delete: audit write failed for user %d: %v", user.ID, err)
	}
}
