package jobs

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupContestStartDB(t *testing.T) *gorm.DB {
	t.Helper()
	database := setupRatingDB(t)
	require.NoError(t, database.AutoMigrate(&models.Notification{}, &models.NotificationPreference{}, &models.ExamAttempt{}, &models.ExamAttemptProblem{}))
	for _, ddl := range []string{
		"CREATE TABLE IF NOT EXISTS judge_contest_banned_users (contest_id INTEGER NOT NULL, profile_id INTEGER NOT NULL)",
		"CREATE TABLE IF NOT EXISTS judge_contest_join_organizations (contest_id INTEGER NOT NULL, organization_id INTEGER NOT NULL)",
		"CREATE TABLE IF NOT EXISTS judge_profile_organizations (profile_id INTEGER NOT NULL, organization_id INTEGER NOT NULL)",
	} {
		require.NoError(t, database.Exec(ddl).Error)
	}
	return database
}

// Registering approves joining at the start: the loop enters every registered
// user it may, and reminds the rest.
func TestNotifyContestStarts_AutoJoins(t *testing.T) {
	database := setupContestStartDB(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	alice, bob, carol := mkUser(t, database, "alice"), mkUser(t, database, "bob"), mkUser(t, database, "carol")
	dave, erin, frank := mkUser(t, database, "dave"), mkUser(t, database, "erin"), mkUser(t, database, "frank")

	open := mkContest(t, database, "open", now.Add(55*time.Minute)) // started 5 min ago
	coded := mkContest(t, database, "coded", now.Add(55*time.Minute))
	require.NoError(t, database.Model(&coded).Update("access_code", "secret").Error)
	windowed := mkContest(t, database, "windowed", now.Add(55*time.Minute))
	require.NoError(t, database.Model(&windowed).Update("time_limit", int64(3600e6)).Error)
	orgOnly := mkContest(t, database, "org-only", now.Add(55*time.Minute))
	require.NoError(t, database.Model(&orgOnly).Update("limit_join_organizations", true).Error)
	require.NoError(t, database.Exec("INSERT INTO judge_contest_join_organizations VALUES (?, 7)", orgOnly.ID).Error)
	stale := mkContest(t, database, "stale", now.Add(20*time.Minute)) // started 40 min ago
	upcoming := mkContest(t, database, "upcoming", now.Add(3*time.Hour))

	require.NoError(t, database.Exec("INSERT INTO judge_contest_banned_users VALUES (?, ?)", open.ID, dave.ID).Error)
	// Frank joined by hand before the loop ran.
	require.NoError(t, database.Create(&models.ContestParticipation{ContestID: open.ID, UserID: frank.ID, RealStart: now}).Error)
	// Bob turned the contest-start notification off.
	require.NoError(t, database.Create(&models.NotificationPreference{UserID: bob.UserID}).Error)
	require.NoError(t, database.Model(&models.NotificationPreference{}).Where("user_id = ?", bob.UserID).Update("web_on_contest_start", false).Error)

	// Bob is busy in another running contest; Erin's pointer is on an ended one.
	busy := mkContest(t, database, "busy", now.Add(2*time.Hour))
	busyPart := models.ContestParticipation{ContestID: busy.ID, UserID: bob.ID, RealStart: now}
	require.NoError(t, database.Create(&busyPart).Error)
	require.NoError(t, database.Model(&bob).Update("current_contest_id", busyPart.ID).Error)
	over := mkContest(t, database, "over", now.Add(-time.Hour))
	overPart := models.ContestParticipation{ContestID: over.ID, UserID: erin.ID, RealStart: now.Add(-2 * time.Hour)}
	require.NoError(t, database.Create(&overPart).Error)
	require.NoError(t, database.Model(&erin).Update("current_contest_id", overPart.ID).Error)

	for _, r := range []models.ContestRegistration{
		{ContestID: open.ID, ProfileID: alice.ID}, {ContestID: open.ID, ProfileID: bob.ID},
		{ContestID: open.ID, ProfileID: dave.ID}, {ContestID: open.ID, ProfileID: frank.ID},
		{ContestID: coded.ID, ProfileID: carol.ID}, {ContestID: windowed.ID, ProfileID: carol.ID},
		{ContestID: orgOnly.ID, ProfileID: erin.ID}, {ContestID: stale.ID, ProfileID: erin.ID},
		{ContestID: upcoming.ID, ProfileID: alice.ID},
	} {
		require.NoError(t, database.Create(&r).Error)
	}

	require.NoError(t, NotifyContestStarts(database, now))
	require.NoError(t, NotifyContestStarts(database, now.Add(time.Minute))) // once only

	joined := func(c models.Contest, p models.Profile) bool {
		var n int64
		require.NoError(t, database.Model(&models.ContestParticipation{}).
			Where("contest_id = ? AND user_id = ? AND virtual = 0", c.ID, p.ID).Count(&n).Error)
		require.LessOrEqual(t, n, int64(1))
		return n == 1
	}
	require.True(t, joined(open, alice))
	require.False(t, joined(open, bob), "in another contest, so not on this scoreboard")
	require.False(t, joined(open, dave), "banned after registering")
	require.False(t, joined(coded, carol), "an access code is still asked at join")
	require.False(t, joined(windowed, carol), "a personal window starts when they join")
	require.False(t, joined(orgOnly, erin), "not in a joining organization")
	require.True(t, joined(stale, erin), "joined late, no reminder")
	require.False(t, joined(upcoming, alice))

	var auto models.ContestParticipation
	require.NoError(t, database.Where("contest_id = ? AND user_id = ?", open.ID, alice.ID).First(&auto).Error)
	require.True(t, auto.RealStart.Equal(open.StartTime))
	var reg models.ContestRegistration
	require.NoError(t, database.Where("contest_id = ? AND profile_id = ?", open.ID, alice.ID).First(&reg).Error)
	require.NotNil(t, reg.ParticipationID)
	require.Equal(t, auto.ID, *reg.ParticipationID)
	// Entered and put in the contest, as v1 Join does, unless already busy in
	// another running contest; the user count follows.
	inContest := func(p models.Profile) *uint {
		var prof models.Profile
		require.NoError(t, database.First(&prof, p.ID).Error)
		return prof.CurrentContestID
	}
	require.NotNil(t, inContest(alice))
	require.Equal(t, auto.ID, *inContest(alice))
	require.Equal(t, busyPart.ID, *inContest(bob), "not pulled out of a running contest")
	require.NotNil(t, inContest(erin), "an ended contest's pointer is replaced")
	var staleEntry models.ContestParticipation
	require.NoError(t, database.Where("contest_id = ? AND user_id = ?", stale.ID, erin.ID).First(&staleEntry).Error)
	require.Equal(t, staleEntry.ID, *inContest(erin))
	var openNow models.Contest
	require.NoError(t, database.First(&openNow, open.ID).Error)
	require.Equal(t, 2, openNow.UserCount, "alice, frank")

	var franks models.ContestRegistration
	require.NoError(t, database.Where("contest_id = ? AND profile_id = ?", open.ID, frank.ID).First(&franks).Error)
	require.Nil(t, franks.ParticipationID, "a hand-made entry is not marked automatic")

	var notes []models.Notification
	require.NoError(t, database.Order("id").Find(&notes).Error)
	got := map[uint][]string{}
	for _, n := range notes {
		got[n.UserID] = append(got[n.UserID], n.Title+" "+n.Link)
	}
	require.Equal(t, map[uint][]string{
		alice.UserID: {"@contestJoined /contest/open"},
		frank.UserID: {"@contestJoined /contest/open"},
		carol.UserID: {"@contestStarted /contest/coded", "@contestStarted /contest/windowed"},
	}, got, "blocked users (dave, erin) get no reminder: they cannot join")

	var pending int64
	database.Model(&models.ContestRegistration{}).Where("notified_at IS NULL").Count(&pending)
	require.EqualValues(t, 1, pending, "only the upcoming contest's registration is left")
}

// A contest that starts during a mock exam does not pull the student into it.
func TestNotifyContestStarts_LeavesStudentsInTheirExam(t *testing.T) {
	database := setupContestStartDB(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	contest := mkContest(t, database, "open", now.Add(55*time.Minute))
	want := map[uint]string{}
	for name, ends := range map[string]time.Time{"sitting": now.Add(time.Minute), "finished": now} {
		p := mkUser(t, database, name)
		require.NoError(t, database.Create(&models.ExamAttempt{UserID: p.ID, ExamID: 1, Mode: "exam", StartedAt: now.Add(-time.Hour), EndsAt: ends}).Error)
		require.NoError(t, database.Create(&models.ContestRegistration{ContestID: contest.ID, ProfileID: p.ID}).Error)
		want[p.UserID] = map[bool]string{true: "@contestStarted", false: "@contestJoined"}[ends.After(now)]
	}
	require.NoError(t, NotifyContestStarts(database, now))

	var notes []models.Notification
	require.NoError(t, database.Find(&notes).Error)
	got := map[uint]string{}
	for _, n := range notes {
		got[n.UserID] = n.Title
	}
	require.Equal(t, want, got)
	var in []string
	require.NoError(t, database.Table("judge_profile p").Joins("JOIN auth_user u ON u.id = p.user_id").
		Where("p.current_contest_id IS NOT NULL").Pluck("u.username", &in).Error)
	require.Equal(t, []string{"finished"}, in)
	var entries int64
	require.NoError(t, database.Model(&models.ContestParticipation{}).Count(&entries).Error)
	require.EqualValues(t, 1, entries)
}

// Someone who came in by hand and left for good is not brought back.
func TestNotifyContestStarts_LeavesWhoLeft(t *testing.T) {
	database := setupContestStartDB(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	c, u := mkContest(t, database, "c", now.Add(55*time.Minute)), mkUser(t, database, "u")
	part := models.ContestParticipation{ContestID: c.ID, UserID: u.ID, RealStart: now}
	require.NoError(t, database.Create(&part).Error)
	require.NoError(t, database.Create(&models.ContestParticipationState{ParticipationID: part.ID, LeftAt: &now}).Error)
	require.NoError(t, database.Create(&models.ContestRegistration{ContestID: c.ID, ProfileID: u.ID}).Error)
	require.NoError(t, NotifyContestStarts(database, now))
	var p models.Profile
	require.NoError(t, database.First(&p, u.ID).Error)
	require.Nil(t, p.CurrentContestID)
}

// A virtual run of an ended contest keeps someone busy as well.
func TestNotifyContestStarts_BusyInVirtualRun(t *testing.T) {
	database := setupContestStartDB(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	c, old, u := mkContest(t, database, "c", now.Add(55*time.Minute)), mkContest(t, database, "old", now.Add(-24*time.Hour)), mkUser(t, database, "u")
	run := models.ContestParticipation{ContestID: old.ID, UserID: u.ID, RealStart: now.Add(-time.Minute), Virtual: 1}
	require.NoError(t, database.Create(&run).Error)
	require.NoError(t, database.Model(&u).Update("current_contest_id", run.ID).Error)
	require.NoError(t, database.Create(&models.ContestRegistration{ContestID: c.ID, ProfileID: u.ID}).Error)
	require.NoError(t, NotifyContestStarts(database, now))
	var n int64
	require.NoError(t, database.Model(&models.ContestParticipation{}).Where("contest_id = ?", c.ID).Count(&n).Error)
	require.Zero(t, n)
	var p models.Profile
	require.NoError(t, database.First(&p, u.ID).Error)
	require.Equal(t, run.ID, *p.CurrentContestID)
	var note models.Notification
	require.NoError(t, database.First(&note).Error, "reminded instead")
}
