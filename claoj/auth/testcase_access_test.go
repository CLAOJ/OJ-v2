package auth

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// Mode-C test data is hidden while the viewer is in a contest. Leaving the
// contest only clears the profile pointer; the live participation in a running
// contest still counts (audit finding ContestLeave-current-contest-id-drives-mode-C-testdata-gate).
func TestCanViewTestcases_ModeCIgnoresLeftPointer(t *testing.T) {
	setupPermsDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ContestParticipation{}))
	u := models.AuthUser{Username: "u", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	prob := models.Problem{Code: "p", Name: "P", TestcaseVisibilityMode: "C"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&prob).Error)

	c := ginContextForUser(u.ID)
	require.True(t, CanViewTestcases(c, &prob), "outside any contest mode C is visible")

	now := time.Now()
	live := models.Contest{Key: "live", Name: "L", StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&live).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestParticipation{ContestID: live.ID, UserID: p.ID, RealStart: now}).Error)
	// current_contest_id stays NULL, as after ContestLeave.
	require.False(t, CanViewTestcases(ginContextForUser(u.ID), &prob), "left the pointer but still in a running contest")

	require.NoError(t, db.DB.Model(&live).Update("end_time", now.Add(-time.Minute)).Error)
	require.True(t, CanViewTestcases(ginContextForUser(u.ID), &prob), "contest over: visible again")
}

// v1 Problem.is_accessible_by: a private problem opens to a contestant while
// it is in their current, running contest, and only then.
func TestCanViewProblem_PrivateProblemInCurrentContest(t *testing.T) {
	setupPermsDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ContestParticipation{}))
	u := models.AuthUser{Username: "u", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	prob := models.Problem{Code: "priv", Name: "Private", IsPublic: false}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&prob).Error)

	now := time.Now()
	ct := models.Contest{Key: "c", Name: "C", StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_contestproblem (contest_id, problem_id) VALUES (?, ?)", ct.ID, prob.ID).Error)

	require.False(t, CanViewProblem(ginContextAnonymous(), &prob), "guest")
	require.False(t, CanViewProblem(ginContextForUser(u.ID), &prob), "not in the contest")

	part := models.ContestParticipation{ContestID: ct.ID, UserID: p.ID, RealStart: now}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&part).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", p.ID).Update("current_contest_id", part.ID).Error)
	require.True(t, CanViewProblem(ginContextForUser(u.ID), &prob), "in the running contest")
	require.True(t, InThisContest(ginContextForUser(u.ID), ct.ID))

	require.NoError(t, db.DB.Model(&ct).Update("end_time", now.Add(-time.Minute)).Error)
	require.False(t, CanViewProblem(ginContextForUser(u.ID), &prob), "contest over")
}
