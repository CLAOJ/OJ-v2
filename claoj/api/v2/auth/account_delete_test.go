package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupAccountDeleteDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.Organization{}, &models.AuthUser{}, &models.Profile{}, &models.WebAuthnCredential{},
		&models.TotpDevice{}, &models.BackupCode{}, &models.Submission{},
		&models.ProfileAvatar{}, &OAuthUserLink{},
		&models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthGroup{}, &models.AuthGroupPermission{}, &models.AuthUserGroup{}, &models.AuthUserPermission{},
	))
	db.DB = database

	RefreshStore = tokenstore.NewMemoryStore()
	OneTimeTokens = tokenstore.NewMemoryOneTime()

	// Deletion writes an audit entry; keep it in memory instead of dropping it
	// (and logging) into whatever the surrounding test left behind.
	prevAudit := auditlog.Default
	auditlog.Default = auditlog.NewMemoryStore()
	t.Cleanup(func() { auditlog.Default = prevAudit })
	return database
}

// accountDeleteUser builds a fully populated account: hashed password, profile
// with every scrubbed field set, an uploaded avatar, a WebAuthn credential, a
// TOTP device with backup codes, an OAuth link and one submission.
func accountDeleteUser(t *testing.T, database *gorm.DB, username, password string) (models.AuthUser, models.Profile) {
	t.Helper()
	hashed, err := auth.HashPassword(password)
	require.NoError(t, err)

	user := models.AuthUser{
		Username:   username,
		Email:      username + "@example.com",
		Password:   hashed,
		FirstName:  "Test",
		LastName:   "User",
		IsActive:   true,
		DateJoined: time.Now(),
	}
	require.NoError(t, database.Create(&user).Error)

	about := "about me"
	notes := "mod notes"
	token := username + "-api-token"
	totpKey := "totp-secret"
	scratch := "scratch-codes"
	ip := "203.0.113.7"
	profile := models.Profile{
		UserID:                  user.ID,
		About:                   &about,
		Notes:                   &notes,
		Timezone:                "UTC",
		LanguageID:              1,
		LastAccess:              time.Now(),
		IP:                      &ip,
		DisplayRank:             "user",
		AceTheme:                "auto",
		SiteTheme:               "auto",
		MathEngine:              "TeX",
		IsTotpEnabled:           true,
		TotpKey:                 &totpKey,
		ScratchCodes:            &scratch,
		ApiToken:                &token,
		IsWebauthnEnabled:       true,
		UsernameDisplayOverride: "Display " + username,
		UserScript:              "console.log(1)",
	}
	require.NoError(t, database.Create(&profile).Error)

	require.NoError(t, database.Create(&models.WebAuthnCredential{
		UserID: profile.ID, Name: "key", CredID: username + "-cred", PublicKey: "pk",
	}).Error)
	// The uploaded avatar is served publicly in preference to the Gravatar
	// identicon, so it is part of what closing the account has to take back.
	require.NoError(t, database.Create(&models.ProfileAvatar{
		ProfileID: profile.ID, URL: "https://cdn.example.com/avatars/" + itoa(profile.ID) + "-duck.png",
		UpdatedAt: time.Now(),
	}).Error)
	require.NoError(t, database.Create(&models.TotpDevice{
		UserID: user.ID, Secret: "enc-secret", Confirmed: true, CreatedAt: time.Now(),
	}).Error)
	require.NoError(t, database.Create(&models.BackupCode{
		UserID: user.ID, Code: "hashed-code", Used: false,
	}).Error)
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "google", ProviderID: username + "-gid",
		Email: username + "@example.com", CreatedAt: time.Now(),
	}).Error)
	require.NoError(t, database.Create(&models.Submission{
		UserID: user.ID, ProblemID: 1, Date: time.Now(), LanguageID: 1, Status: "AC",
	}).Error)

	return user, profile
}

// deleteAccountRequest posts to the handler with user_id already in context,
// as the auth middleware would set it.
func deleteAccountRequest(t *testing.T, userID uint, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth/account/delete", func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	}, DeleteAccount)

	req := httptest.NewRequest(http.MethodPost, "/auth/account/delete", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, resp
}

func TestDeleteAccount_WrongConfirmIsRejected(t *testing.T) {
	database := setupAccountDeleteDB(t)
	user, _ := accountDeleteUser(t, database, "alice", "password123")

	for _, confirm := range []string{"Alice", "alice ", ""} {
		w, resp := deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"`+confirm+`"}`)
		assert.Equal(t, http.StatusBadRequest, w.Code, "confirm=%q", confirm)
		assert.NotEmpty(t, resp["error"])
	}

	var after models.AuthUser
	require.NoError(t, database.First(&after, user.ID).Error)
	assert.True(t, after.IsActive)
	assert.Equal(t, "alice", after.Username)
}

func TestDeleteAccount_WrongOrMissingPasswordIsRejected(t *testing.T) {
	database := setupAccountDeleteDB(t)
	user, _ := accountDeleteUser(t, database, "alice", "password123")

	for _, body := range []string{
		`{"password":"wrong-password","confirm":"alice"}`,
		`{"confirm":"alice"}`,
		`{"password":"","confirm":"alice"}`,
	} {
		w, resp := deleteAccountRequest(t, user.ID, body)
		assert.Equal(t, http.StatusUnauthorized, w.Code, "body=%s", body)
		assert.Equal(t, "current password is incorrect", resp["error"])
	}

	var after models.AuthUser
	require.NoError(t, database.First(&after, user.ID).Error)
	assert.True(t, after.IsActive)
}

func TestDeleteAccount_StaffAndSuperuserAreRefused(t *testing.T) {
	for name, flags := range map[string]struct{ staff, super bool }{
		"staff":     {staff: true},
		"superuser": {super: true},
	} {
		t.Run(name, func(t *testing.T) {
			database := setupAccountDeleteDB(t)
			user, _ := accountDeleteUser(t, database, "admin", "password123")
			require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", user.ID).
				Updates(map[string]any{"is_staff": flags.staff, "is_superuser": flags.super}).Error)

			w, _ := deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"admin"}`)
			assert.Equal(t, http.StatusForbidden, w.Code)

			var after models.AuthUser
			require.NoError(t, database.First(&after, user.ID).Error)
			assert.True(t, after.IsActive)
			assert.Equal(t, "admin", after.Username)
			assert.Equal(t, "admin@example.com", after.Email)
		})
	}
}

// An OAuth-created account has no usable password, so the confirm field alone
// authorizes the deletion.
func TestDeleteAccount_OAuthOnlyUserNeedsNoPassword(t *testing.T) {
	database := setupAccountDeleteDB(t)
	user, _ := accountDeleteUser(t, database, "oauthuser", "placeholder")
	// Create() with a not-null column ignores "" only for defaults; set the
	// empty password explicitly, the way the OAuth signup path does.
	require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", user.ID).
		Update("password", "").Error)

	w, resp := deleteAccountRequest(t, user.ID, `{"confirm":"oauthuser"}`)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "account deleted", resp["message"])
}

// The password gate fails closed: a stored value that is not Django's unusable
// marker but that no hasher here can verify still needs a password, and since
// nothing can verify it, the account cannot be deleted by the confirm string
// alone. A genuinely unusable value skips the check.
func TestDeleteAccount_UnverifiableHashFailsClosed(t *testing.T) {
	cases := map[string]struct {
		stored   string
		wantCode int
	}{
		// Argon2: 6 "$"-parts, so auth.CheckPassword rejects the stored value.
		"unknown_hash_format": {stored: "argon2$argon2id$v=19$m=65536,t=3,p=4$c2FsdA$ZGFuaA", wantCode: http.StatusUnauthorized},
		// 4 "$"-parts but a non-pbkdf2 algorithm: ErrUnsupportedHash.
		"unsupported_algorithm": {stored: "bcrypt$sha256$c2FsdA$ZGFuaA", wantCode: http.StatusUnauthorized},
		// Django's unusable marker: no password exists to check.
		"unusable_marker": {stored: "!" + strings.Repeat("a", 40), wantCode: http.StatusOK},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			database := setupAccountDeleteDB(t)
			user, _ := accountDeleteUser(t, database, "legacy", "placeholder")
			require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", user.ID).
				Update("password", tc.stored).Error)

			// Even with the right confirm string, an unverifiable hash is not
			// something we can wave through.
			w, resp := deleteAccountRequest(t, user.ID, `{"password":"anything","confirm":"legacy"}`)
			assert.Equal(t, tc.wantCode, w.Code, w.Body.String())

			var after models.AuthUser
			require.NoError(t, database.First(&after, user.ID).Error)
			if tc.wantCode == http.StatusOK {
				assert.Equal(t, "deleted_"+itoa(user.ID), after.Username)
				assert.False(t, after.IsActive)
				return
			}
			assert.Equal(t, "current password is incorrect", resp["error"])
			assert.True(t, after.IsActive, "account was destroyed without a password check")
			assert.Equal(t, "legacy", after.Username)
		})
	}
}

func TestDeleteAccount_ScrubsAccountAndKeepsHistory(t *testing.T) {
	database := setupAccountDeleteDB(t)
	user, profile := accountDeleteUser(t, database, "alice", "password123")
	other, otherProfile := accountDeleteUser(t, database, "bob", "password456")

	// A live session for the account being deleted.
	RefreshStore.Save("alice-refresh", tokenstore.Entry{
		UserID: user.ID, FamilyID: "f1", ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	})
	RefreshStore.Save("bob-refresh", tokenstore.Entry{
		UserID: other.ID, FamilyID: "f2", ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	})

	store := auditlog.Default

	w, resp := deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"alice"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "account deleted", resp["message"])

	var after models.AuthUser
	require.NoError(t, database.First(&after, user.ID).Error)
	expectedUsername := "deleted_" + itoa(user.ID)
	assert.Equal(t, expectedUsername, after.Username)
	assert.False(t, after.IsActive)
	assert.Equal(t, "", after.Email)
	assert.Equal(t, "", after.FirstName)
	assert.Equal(t, "", after.LastName)
	// Everything the scrub does not name must survive: the join date is the only
	// other identity-bearing timestamp on auth_user.
	assert.Equal(t, user.DateJoined.Unix(), after.DateJoined.Unix())
	assert.True(t, len(after.Password) > 1 && after.Password[0] == '!', "password not unusable: %q", after.Password)
	if _, err := auth.CheckPassword("password123", after.Password); err == nil {
		t.Fatal("the old password still verifies against the scrubbed hash")
	}

	var afterProfile models.Profile
	require.NoError(t, database.First(&afterProfile, profile.ID).Error)
	assert.Nil(t, afterProfile.About)
	assert.Nil(t, afterProfile.Notes)
	assert.Nil(t, afterProfile.ApiToken)
	assert.False(t, afterProfile.IsTotpEnabled)
	assert.Nil(t, afterProfile.TotpKey)
	assert.Nil(t, afterProfile.ScratchCodes)
	assert.False(t, afterProfile.IsWebauthnEnabled)
	assert.Equal(t, "", afterProfile.UsernameDisplayOverride)
	assert.Equal(t, "", afterProfile.UserScript)
	assert.Nil(t, afterProfile.IP)
	assert.True(t, afterProfile.IsUnlisted)
	// Kept: the profile row itself, so submissions/ratings still resolve.
	assert.Equal(t, user.ID, afterProfile.UserID)
	assert.Equal(t, "UTC", afterProfile.Timezone)

	// judge_webauthncredential.user_id is a judge_profile.id FK; the rest use
	// auth_user.id.
	for _, scoped := range []struct {
		model any
		id    uint
	}{
		{&models.WebAuthnCredential{}, profile.ID},
		{&models.TotpDevice{}, user.ID},
		{&models.BackupCode{}, user.ID},
		{&OAuthUserLink{}, user.ID},
	} {
		var count int64
		require.NoError(t, database.Model(scoped.model).Where("user_id = ?", scoped.id).Count(&count).Error)
		require.Zero(t, count, "%T rows survived", scoped.model)
	}

	// profile_avatar keys on profile_id and is public, so a surviving row would
	// keep showing the closed account's picture instead of a Gravatar.
	var avatars int64
	require.NoError(t, database.Model(&models.ProfileAvatar{}).Where("profile_id = ?", profile.ID).Count(&avatars).Error)
	assert.Zero(t, avatars, "the deleted account's avatar survived")
	require.NoError(t, database.Model(&models.ProfileAvatar{}).Where("profile_id = ?", otherProfile.ID).Count(&avatars).Error)
	assert.EqualValues(t, 1, avatars, "another account's avatar was deleted")

	// Submissions (ratings, contest history) stay.
	var submissions int64
	require.NoError(t, database.Model(&models.Submission{}).Where("user_id = ?", user.ID).Count(&submissions).Error)
	assert.Equal(t, int64(1), submissions, "submission lost")

	// Only this account's sessions die.
	entry, found, err := RefreshStore.Get("alice-refresh")
	require.NoError(t, err)
	assert.True(t, found && entry.Revoked, "the deleted account's session survived")
	entry, found, err = RefreshStore.Get("bob-refresh")
	require.NoError(t, err)
	assert.True(t, found && !entry.Revoked, "another user's session was revoked")

	// Another user is untouched.
	var otherAfter models.AuthUser
	require.NoError(t, database.First(&otherAfter, other.ID).Error)
	assert.Equal(t, "bob", otherAfter.Username)
	assert.True(t, otherAfter.IsActive)
	assert.Equal(t, other.Password, otherAfter.Password)
	var otherAfterProfile models.Profile
	require.NoError(t, database.First(&otherAfterProfile, otherProfile.ID).Error)
	assert.NotNil(t, otherAfterProfile.ApiToken)
	assert.False(t, otherAfterProfile.IsUnlisted)

	// The deletion is in the audit trail with the pre-deletion identity.
	entries, _, err := store.List(auditlog.Filters{Action: "DELETE"}, 1, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "alice", entries[0].Username)
	assert.Equal(t, "User", entries[0].Resource)
	assert.Equal(t, itoa(user.ID), entries[0].ResourceID)
}

// Deactivating the account must also close the login doors: the old username no
// longer resolves, and even if it did, is_active=false is refused at login.
func TestDeleteAccount_OldCredentialsNoLongerLogIn(t *testing.T) {
	database := setupAccountDeleteDB(t)
	config.C.App.JwtSecretKey = "test-secret-key-for-jwt-tokens-generation-minimum-32-characters"
	user, _ := accountDeleteUser(t, database, "alice", "password123")

	w, _ := deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"alice"}`)
	require.Equal(t, http.StatusOK, w.Code)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth/login", Login)

	login := func(username, password string) *httptest.ResponseRecorder {
		body, err := json.Marshal(map[string]string{"username": username, "password": password})
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	old := login("alice", "password123")
	assert.Equal(t, http.StatusUnauthorized, old.Code, "old username still logs in: %s", old.Body.String())

	// The renamed account cannot log in either: is_active=false is refused.
	renamed := login("deleted_"+itoa(user.ID), "password123")
	assert.Equal(t, http.StatusForbidden, renamed.Code, "deactivated account logged in: %s", renamed.Body.String())
}

// is_active=false alone must be refused, independent of the deletion path.
func TestDeleteAccount_DeactivatedUserIsRefusedAtLogin(t *testing.T) {
	database := setupAccountDeleteDB(t)
	config.C.App.JwtSecretKey = "test-secret-key-for-jwt-tokens-generation-minimum-32-characters"
	user, _ := accountDeleteUser(t, database, "inactive", "password123")
	require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", user.ID).
		Update("is_active", false).Error)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth/login", Login)

	body, err := json.Marshal(map[string]string{"username": "inactive", "password": "password123"})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
}

// The credential tables do not share a key space: judge_webauthncredential keys on
// judge_profile.id, totp_device / backup_code on auth_user.id. In production the
// two ids differ (profiles were created after their auth_user), so a delete keyed
// by the wrong one removes another account's 2FA rows and leaves the deleting
// account's in place. The fixtures above happen to have profile.id == user.id,
// which hid exactly that.
func TestDeleteAccount_CredentialDeletesUseTheRightKey(t *testing.T) {
	database := setupAccountDeleteDB(t)

	// The victim's profile id equals the bystander's auth_user id, so a delete
	// keyed by the profile id lands on the bystander's rows.
	bystander := models.AuthUser{ID: 3, Username: "bystander", Email: "b@example.com", IsActive: true, DateJoined: time.Now()}
	bystanderProfile := models.Profile{ID: 9, UserID: bystander.ID, Timezone: "UTC", DisplayRank: "user"}
	require.NoError(t, database.Create(&bystander).Error)
	require.NoError(t, database.Create(&bystanderProfile).Error)

	hashed, err := auth.HashPassword("password123")
	require.NoError(t, err)
	victim := models.AuthUser{ID: 7, Username: "victim", Email: "v@example.com", Password: hashed, IsActive: true, DateJoined: time.Now()}
	victimProfile := models.Profile{ID: 3, UserID: victim.ID, Timezone: "UTC", DisplayRank: "user"}
	require.NoError(t, database.Create(&victim).Error)
	require.NoError(t, database.Create(&victimProfile).Error)

	// auth_user.id keys: the bystander owns auth_user.id 3, the victim 7.
	require.NoError(t, database.Create(&models.TotpDevice{UserID: bystander.ID, Secret: "bystander-secret", Confirmed: true, CreatedAt: time.Now()}).Error)
	require.NoError(t, database.Create(&models.BackupCode{UserID: bystander.ID, Code: "bystander-code"}).Error)
	require.NoError(t, database.Create(&models.TotpDevice{UserID: victim.ID, Secret: "victim-secret", Confirmed: true, CreatedAt: time.Now()}).Error)
	require.NoError(t, database.Create(&models.BackupCode{UserID: victim.ID, Code: "victim-code"}).Error)
	// judge_profile.id keys: the victim owns profile 3, the bystander profile 9.
	require.NoError(t, database.Create(&models.WebAuthnCredential{UserID: victimProfile.ID, Name: "victim-key", CredID: "victim-cred", PublicKey: "pk"}).Error)
	require.NoError(t, database.Create(&models.WebAuthnCredential{UserID: bystanderProfile.ID, Name: "bystander-key", CredID: "bystander-cred", PublicKey: "pk"}).Error)
	// judge_profile.id keys: same for the public avatar row.
	require.NoError(t, database.Create(&models.ProfileAvatar{ProfileID: victimProfile.ID, URL: "https://cdn.example.com/avatars/victim.png", UpdatedAt: time.Now()}).Error)
	require.NoError(t, database.Create(&models.ProfileAvatar{ProfileID: bystanderProfile.ID, URL: "https://cdn.example.com/avatars/bystander.png", UpdatedAt: time.Now()}).Error)

	w, _ := deleteAccountRequest(t, victim.ID, `{"password":"password123","confirm":"victim"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// The victim's own credentials are gone...
	var n int64
	require.NoError(t, database.Model(&models.TotpDevice{}).Where("user_id = ?", victim.ID).Count(&n).Error)
	assert.Zero(t, n, "the deleted account's TOTP device survived")
	require.NoError(t, database.Model(&models.BackupCode{}).Where("user_id = ?", victim.ID).Count(&n).Error)
	assert.Zero(t, n, "the deleted account's backup codes survived")
	require.NoError(t, database.Model(&models.WebAuthnCredential{}).Where("user_id = ?", victimProfile.ID).Count(&n).Error)
	assert.Zero(t, n, "the deleted account's WebAuthn credential survived")
	require.NoError(t, database.Model(&models.ProfileAvatar{}).Where("profile_id = ?", victimProfile.ID).Count(&n).Error)
	assert.Zero(t, n, "the deleted account's avatar survived")

	// ...and the account whose auth_user.id matches that profile id keeps all
	// of its own.
	require.NoError(t, database.Model(&models.TotpDevice{}).Where("user_id = ?", bystander.ID).Count(&n).Error)
	assert.EqualValues(t, 1, n, "a bystander's TOTP device was deleted")
	require.NoError(t, database.Model(&models.BackupCode{}).Where("user_id = ?", bystander.ID).Count(&n).Error)
	assert.EqualValues(t, 1, n, "a bystander's backup code was deleted")
	require.NoError(t, database.Model(&models.WebAuthnCredential{}).Where("user_id = ?", bystanderProfile.ID).Count(&n).Error)
	assert.EqualValues(t, 1, n, "a bystander's WebAuthn credential was deleted")
	require.NoError(t, database.Model(&models.ProfileAvatar{}).Where("profile_id = ?", bystanderProfile.ID).Count(&n).Error)
	assert.EqualValues(t, 1, n, "a bystander's avatar was deleted")

	var bystanderAfter models.AuthUser
	require.NoError(t, database.First(&bystanderAfter, bystander.ID).Error)
	assert.Equal(t, "bystander", bystanderAfter.Username)
	assert.True(t, bystanderAfter.IsActive)

	// The victim's anonymized name is the id-based one the reserved namespace
	// protects.
	var victimAfter models.AuthUser
	require.NoError(t, database.First(&victimAfter, victim.ID).Error)
	assert.Equal(t, "deleted_7", victimAfter.Username)
}

// profile_avatar is a runtime table (scripts/v2_runtime_tables.sql), not an
// AutoMigrated v2 model, so an environment can legitimately not have it. The
// avatar cleanup happens after the commit and is best-effort: a missing table
// must not turn an already completed deletion into a 500.
func TestDeleteAccount_MissingAvatarTableDoesNotFail(t *testing.T) {
	database := setupAccountDeleteDB(t)
	user, _ := accountDeleteUser(t, database, "alice", "password123")
	require.NoError(t, database.Migrator().DropTable(&models.ProfileAvatar{}), "fixture should drop the table")

	w, resp := deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"alice"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "account deleted", resp["message"])

	var after models.AuthUser
	require.NoError(t, database.First(&after, user.ID).Error)
	assert.False(t, after.IsActive)
}

// The last administrator of an organization hands it over first.
func TestDeleteAccount_LastAdministrator(t *testing.T) {
	database := setupAccountDeleteDB(t)
	require.NoError(t, database.AutoMigrate(&models.ProfileOrganization{}))
	user, profile := accountDeleteUser(t, database, "alice", "password123")
	_, other := accountDeleteUser(t, database, "bob", "password123")
	org := models.Organization{Name: "Lop A", Slug: "lop-a", ShortName: "lop-a"}
	require.NoError(t, database.Create(&org).Error)
	for _, id := range []uint{profile.ID, other.ID} {
		require.NoError(t, database.Create(&models.ProfileOrganization{ProfileID: id, OrganizationID: org.ID}).Error)
	}
	admin := func(id uint) {
		require.NoError(t, database.Table("judge_organization_admins").Create(map[string]any{"organization_id": org.ID, "profile_id": id}).Error)
	}
	admin(profile.ID)
	w, resp := deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"alice"}`)
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	assert.Equal(t, "last_admin", resp["code"])
	assert.Equal(t, "Lop A", resp["organizations"].([]any)[0].(map[string]any)["name"])
	var after models.AuthUser
	require.NoError(t, database.First(&after, user.ID).Error)
	assert.Equal(t, "alice", after.Username, "nothing was changed")

	admin(other.ID)
	w, _ = deleteAccountRequest(t, user.ID, `{"password":"password123","confirm":"alice"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	role, err := models.OrganizationRoleOf(database, org.ID, profile.ID)
	require.NoError(t, err)
	assert.NotEqual(t, models.OrgRoleAdmin, role)
}

func itoa(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}
