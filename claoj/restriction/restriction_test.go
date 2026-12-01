package restriction

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var base = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

// newProfile inserts an active, unremarkable profile and returns its
// judge_profile id plus auth_user id.
func newProfile(t *testing.T, database *gorm.DB, username string) (uint, uint) {
	t.Helper()
	user := models.AuthUser{Username: username, Password: "x", IsActive: true, DateJoined: base}
	require.NoError(t, database.Create(&user).Error)
	p := models.Profile{
		UserID: user.ID, Timezone: "UTC", LanguageID: 1,
		DisplayRank: "user", LastAccess: base, UserScript: "",
		MathEngine: "sympy", AceTheme: "auto", SiteTheme: "auto",
	}
	require.NoError(t, database.Create(&p).Error)
	return p.ID, user.ID
}

func loadProfile(t *testing.T, database *gorm.DB, profileID uint) (models.Profile, models.AuthUser) {
	t.Helper()
	var p models.Profile
	require.NoError(t, database.First(&p, profileID).Error)
	var u models.AuthUser
	require.NoError(t, database.First(&u, p.UserID).Error)
	return p, u
}

func countNotifications(t *testing.T, database *gorm.DB, userID uint, key string) int64 {
	t.Helper()
	var n int64
	require.NoError(t, database.Model(&models.Notification{}).
		Where("user_id = ? AND title = ?", userID, "@"+key).Count(&n).Error)
	return n
}

func mustIssue(t *testing.T, database *gorm.DB, in IssueInput, now time.Time) models.UserRestriction {
	t.Helper()
	row, err := Issue(database, in, now)
	require.NoError(t, err)
	return row
}

func TestIssue_PermanentFullBansLikeToday(t *testing.T) {
	database := setupTestDB(t)
	profileID, userID := newProfile(t, database, "banned")
	token := "abc"
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", profileID).
		Update("api_token", token).Error)

	row := mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindFull, Reason: "bulk AI pastes"}, base)

	p, u := loadProfile(t, database, profileID)
	require.False(t, u.IsActive)
	require.True(t, p.IsUnlisted)
	require.True(t, p.Mute)
	require.NotNil(t, p.BanReason)
	require.Equal(t, "bulk AI pastes", *p.BanReason)
	require.Equal(t, "banned", p.DisplayRank)
	require.Nil(t, p.ApiToken)
	require.Equal(t, int64(1), countNotifications(t, database, userID, "restrictionIssued"))
	require.Equal(t, KindFull, row.Kind)
}

func TestIssue_TimedFullKeepsLogin(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "timed")

	ends := base.Add(72 * time.Hour)
	mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindFull, Reason: "cool down", EndsAt: &ends}, base)

	p, u := loadProfile(t, database, profileID)
	require.True(t, u.IsActive, "a timed full keeps the account usable")
	require.True(t, p.IsUnlisted)
	require.True(t, p.Mute)
	require.Equal(t, "banned", p.DisplayRank)
	require.Nil(t, p.BanReason)
}

func TestIssue_RejectsBadKindAndEmptyReason(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "bad")

	_, err := Issue(database, IssueInput{ProfileID: profileID, Kind: "ban", Reason: "x"}, base)
	require.Error(t, err)
	_, err = Issue(database, IssueInput{ProfileID: profileID, Kind: KindSubmit, Reason: "  "}, base)
	require.Error(t, err)

	var n int64
	require.NoError(t, database.Model(&models.UserRestriction{}).Count(&n).Error)
	require.Zero(t, n)
}

func TestSync_OverlapKeepsMuteUntilLastEnds(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "overlap")

	seven := base.Add(7 * 24 * time.Hour)
	three := base.Add(3 * 24 * time.Hour)
	comment := mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindComment, Reason: "spam", EndsAt: &seven}, base)
	full := mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindFull, Reason: "worse", EndsAt: &three}, base)
	require.NotZero(t, comment.ID)
	require.NotZero(t, full.ID)

	n, err := ExpireDue(database, base.Add(4*24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, n)
	p, _ := loadProfile(t, database, profileID)
	require.True(t, p.Mute, "the comment restriction still needs mute")
	require.False(t, p.IsUnlisted, "the full restriction restored is_unlisted")
	require.Equal(t, "restricted", p.DisplayRank)

	n, err = ExpireDue(database, base.Add(8*24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, n)
	p, _ = loadProfile(t, database, profileID)
	require.False(t, p.Mute)
	require.Equal(t, "user", p.DisplayRank)
}

func TestSync_SubmitOnlyDoesNotMute(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "submitter")

	mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindSubmit, Reason: "AI pastes"}, base)

	p, u := loadProfile(t, database, profileID)
	require.False(t, p.Mute, "a submit restriction blocks submissions, not comments")
	require.True(t, u.IsActive)
	require.Equal(t, "restricted", p.DisplayRank)
}

func TestSync_PostOnlyDoesNotMute(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "poster")

	mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindPost, Reason: "spam posts"}, base)

	p, u := loadProfile(t, database, profileID)
	require.False(t, p.Mute, "a post restriction blocks post creation, not comments")
	require.True(t, u.IsActive)
	require.Equal(t, "restricted", p.DisplayRank)
}

func TestSync_LeavesUnownedFlagsAlone(t *testing.T) {
	database := setupTestDB(t)
	profileID, userID := newProfile(t, database, "deleted")
	// A soft-deleted account: not a restriction's doing.
	require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", userID).Update("is_active", false).Error)
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", profileID).Update("is_unlisted", true).Error)

	row := mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindComment, Reason: "spam"}, base)
	require.NoError(t, Lift(database, row.ID, nil, base.Add(time.Hour)))

	p, u := loadProfile(t, database, profileID)
	require.False(t, u.IsActive)
	require.True(t, p.IsUnlisted)
	require.False(t, p.Mute)
}

func TestSync_RestoresDisplayRank(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "teacher")
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", profileID).
		Update("display_rank", "teacher").Error)

	row := mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindSubmit, Reason: "AI pastes"}, base)
	p, _ := loadProfile(t, database, profileID)
	require.Equal(t, "restricted", p.DisplayRank)

	require.NoError(t, Lift(database, row.ID, nil, base.Add(time.Hour)))
	p, _ = loadProfile(t, database, profileID)
	require.Equal(t, "teacher", p.DisplayRank)
}

func TestActive_Window(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "window")

	starts := base.Add(time.Hour)
	ends := base.Add(3 * time.Hour)
	row := models.UserRestriction{
		UserID: profileID, Kind: KindSubmit, Reason: "x",
		StartsAt: starts, EndsAt: &ends, Source: "manual", CreatedAt: base,
	}
	require.NoError(t, database.Create(&row).Error)

	got, err := Active(database, profileID, KindSubmit, base)
	require.NoError(t, err)
	require.Nil(t, got, "not active before starts_at")

	got, err = Active(database, profileID, KindSubmit, base.Add(2*time.Hour))
	require.NoError(t, err)
	require.NotNil(t, got)

	got, err = Active(database, profileID, KindSubmit, ends)
	require.NoError(t, err)
	require.Nil(t, got, "not active once the end is reached")

	require.NoError(t, Lift(database, row.ID, nil, base.Add(90*time.Minute)))
	got, err = Active(database, profileID, KindSubmit, base.Add(2*time.Hour))
	require.NoError(t, err)
	require.Nil(t, got, "not active once lifted")
}

func TestIssue_PermanentFullRevokesSessions(t *testing.T) {
	database := setupTestDB(t)
	profileID, userID := newProfile(t, database, "sessioned")
	var revoked []uint
	OnPermanentFull = func(authUserID uint) { revoked = append(revoked, authUserID) }
	t.Cleanup(func() { OnPermanentFull = nil })

	mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindFull, Reason: "permanent"}, base)
	require.Equal(t, []uint{userID}, revoked, "a permanent full ends every session")

	ends := base.Add(24 * time.Hour)
	mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindFull, Reason: "cool down", EndsAt: &ends}, base)
	require.Len(t, revoked, 1, "a timed full keeps the session")
}

func TestExpireDue_ContinuesPastFailingRow(t *testing.T) {
	database := setupTestDB(t)
	unliftableID, _ := newProfile(t, database, "unliftable")
	unnotifiedID, unnotifiedUser := newProfile(t, database, "unnotified")
	okID, okUser := newProfile(t, database, "healthy")

	ends := base.Add(time.Hour)
	mustIssue(t, database, IssueInput{ProfileID: unliftableID, Kind: KindComment, Reason: "spam", EndsAt: &ends}, base)
	mustIssue(t, database, IssueInput{ProfileID: unnotifiedID, Kind: KindComment, Reason: "spam", EndsAt: &ends}, base)
	mustIssue(t, database, IssueInput{ProfileID: okID, Kind: KindComment, Reason: "spam", EndsAt: &ends}, base)

	// Row 1 cannot be lifted, so its transaction fails; row 2 lifts but its
	// ending notification cannot be written; row 3 is healthy.
	require.NoError(t, database.Exec(
		"CREATE TRIGGER fail_lift BEFORE UPDATE ON user_restriction WHEN OLD.id = 1 BEGIN SELECT RAISE(ABORT, 'boom'); END").Error)
	require.NoError(t, database.Exec(fmt.Sprintf(
		"CREATE TRIGGER fail_notify BEFORE INSERT ON notification WHEN NEW.user_id = %d BEGIN SELECT RAISE(ABORT, 'boom'); END",
		unnotifiedUser)).Error)

	n, err := ExpireDue(database, ends)
	require.NoError(t, err, "a failing row must not stop the sweep")
	require.Equal(t, 2, n, "two rows ended")

	var rows []models.UserRestriction
	require.NoError(t, database.Order("id ASC").Find(&rows).Error)
	require.Len(t, rows, 3)
	require.Nil(t, rows[0].LiftedAt, "the failing transaction rolled back")
	require.NotNil(t, rows[1].LiftedAt)
	require.NotNil(t, rows[2].LiftedAt)

	p, _ := loadProfile(t, database, unliftableID)
	require.True(t, p.Mute, "the row that could not end keeps its flags")
	for _, id := range []uint{unnotifiedID, okID} {
		p, _ := loadProfile(t, database, id)
		require.False(t, p.Mute, "flags are restored before the notification")
	}
	require.Equal(t, int64(1), countNotifications(t, database, okUser, "restrictionEnded"))
	require.Zero(t, countNotifications(t, database, unnotifiedUser, "restrictionEnded"))
}

func TestExpireDue_NotifiesAndCounts(t *testing.T) {
	database := setupTestDB(t)
	profileID, userID := newProfile(t, database, "expiring")

	ends := base.Add(time.Hour)
	mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindComment, Reason: "spam", EndsAt: &ends}, base)

	n, err := ExpireDue(database, ends)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, int64(1), countNotifications(t, database, userID, "restrictionEnded"))

	n, err = ExpireDue(database, ends)
	require.NoError(t, err)
	require.Zero(t, n)
}

func TestLift_Idempotent(t *testing.T) {
	database := setupTestDB(t)
	profileID, userID := newProfile(t, database, "lifted")
	row := mustIssue(t, database, IssueInput{ProfileID: profileID, Kind: KindSubmit, Reason: "x"}, base)
	require.Equal(t, int64(1), countNotifications(t, database, userID, "restrictionIssued"))

	require.NoError(t, Lift(database, row.ID, nil, base.Add(time.Hour)))
	require.NoError(t, Lift(database, row.ID, nil, base.Add(2*time.Hour)))
	require.Equal(t, int64(1), countNotifications(t, database, userID, "restrictionLifted"))
}