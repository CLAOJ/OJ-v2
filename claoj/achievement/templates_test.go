package achievement

import (
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func itoaID(id uint) string { return strconv.FormatUint(uint64(id), 10) }

func mkCustom(t *testing.T, database *gorm.DB, name, template, params string) models.Achievement {
	t.Helper()
	a := models.Achievement{
		Key: "custom:" + name, Kind: "template", Template: template, Params: params,
		NameVi: name, NameEn: name, DescVi: name, DescEn: name,
		Icon: "Award", Colour: "#037d75", Active: true, CreatedAt: time.Now(),
	}
	require.NoError(t, database.Create(&a).Error)
	return a
}

func TestTemplate_ContestTopN_UnratedScoreboard(t *testing.T) {
	database := setupAchDB(t)
	contest := models.Contest{Key: "c1", Name: "C1", StartTime: time.Now(), EndTime: time.Now()}
	require.NoError(t, database.Omit(clause.Associations).Create(&contest).Error)

	third := mkUser(t, database, false, false)
	fourth := mkUser(t, database, false, false)
	for i, p := range []struct {
		profile models.Profile
		score   float64
	}{{mkUser(t, database, false, false), 300}, {mkUser(t, database, false, false), 200}, {third, 100}, {fourth, 50}} {
		require.NoError(t, database.Create(&models.ContestParticipation{
			ContestID: contest.ID, UserID: p.profile.ID, RealStart: time.Now(),
			Score: p.score, Cumtime: uint(i), Virtual: 0,
		}).Error)
	}
	require.NoError(t, database.Create(&models.ContestParticipation{
		ContestID: contest.ID, UserID: mkUser(t, database, false, false).ID,
		RealStart: time.Now(), Score: 999, Cumtime: 0, IsDisqualified: true,
	}).Error)

	a := mkCustom(t, database, "top3", "contest_top_n",
		`{"contest_id":`+itoaID(contest.ID)+`,"n":3}`)

	require.NoError(t, Check(database, third.ID, EventContestEnded{ContestID: contest.ID}, false))
	require.True(t, unlocked(t, database, third.ID, a.Key))
	require.NoError(t, Check(database, fourth.ID, EventContestEnded{ContestID: contest.ID}, false))
	require.False(t, unlocked(t, database, fourth.ID, a.Key),
		"disqualified and virtual runs are not ranked")
}

func TestTemplate_ContestTopN_Rated(t *testing.T) {
	database := setupAchDB(t)
	contest := models.Contest{Key: "c2", Name: "C2", StartTime: time.Now(), EndTime: time.Now(), IsRated: true}
	require.NoError(t, database.Omit(clause.Associations).Create(&contest).Error)

	second := mkUser(t, database, false, false)
	fourth := mkUser(t, database, false, false)
	require.NoError(t, database.Create(&models.Rating{
		UserID: second.ID, ContestID: contest.ID, ParticipationID: 1, Rank: 2, RatingVal: 1500,
	}).Error)
	require.NoError(t, database.Create(&models.Rating{
		UserID: fourth.ID, ContestID: contest.ID, ParticipationID: 2, Rank: 4, RatingVal: 1400,
	}).Error)

	a := mkCustom(t, database, "top3rated", "contest_top_n",
		`{"contest_id":`+itoaID(contest.ID)+`,"n":3}`)

	require.Equal(t, 1, valueOf(t, database, second.ID, a.Key))
	require.Equal(t, 0, valueOf(t, database, fourth.ID, a.Key))
}

func TestTemplate_ProblemGroupComplete(t *testing.T) {
	database := setupAchDB(t)
	group := models.ProblemGroup{Name: "g1", FullName: "Group 1"}
	require.NoError(t, database.Create(&group).Error)

	p1 := mkProblem(t, database, true, false, 50, 100)
	p2 := mkProblem(t, database, true, false, 50, 100)
	private := mkProblem(t, database, true, true, 50, 100)
	for _, p := range []*models.Problem{&p1, &p2, &private} {
		require.NoError(t, database.Model(&models.Problem{}).Where("id = ?", p.ID).
			Update("group_id", group.ID).Error)
	}

	done := mkUser(t, database, false, false)
	addResult(t, database, done.ID, p1.ID, "AC", time.Now())
	addResult(t, database, done.ID, p2.ID, "AC", time.Now())
	partial := mkUser(t, database, false, false)
	addResult(t, database, partial.ID, p1.ID, "AC", time.Now())

	a := mkCustom(t, database, "group1", "problem_group_complete",
		`{"group_id":`+itoaID(group.ID)+`}`)

	require.Equal(t, 1, valueOf(t, database, done.ID, a.Key))
	require.Equal(t, 0, valueOf(t, database, partial.ID, a.Key))
}

func TestTemplate_TypeCount(t *testing.T) {
	database := setupAchDB(t)
	pt := mkType(t, database, "graphs")
	for i := 0; i < 3; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		addProblemType(t, database, p, pt)
	}

	two := mkUser(t, database, false, false)
	// Solve the first two typed problems.
	var typed []models.Problem
	require.NoError(t, database.Joins("JOIN judge_problem_types pt ON pt.problem_id = judge_problem.id").
		Where("pt.problemtype_id = ?", pt.ID).Order("judge_problem.id ASC").Find(&typed).Error)
	addResult(t, database, two.ID, typed[0].ID, "AC", time.Now())
	addResult(t, database, two.ID, typed[1].ID, "AC", time.Now())

	one := mkUser(t, database, false, false)
	addResult(t, database, one.ID, typed[0].ID, "AC", time.Now())

	a := mkCustom(t, database, "two-graphs", "type_count",
		`{"type_id":`+itoaID(pt.ID)+`,"n":2}`)
	require.Equal(t, 1, valueOf(t, database, two.ID, a.Key))
	require.Equal(t, 0, valueOf(t, database, one.ID, a.Key))
}

func TestTemplate_OrgMemberSolves(t *testing.T) {
	database := setupAchDB(t)
	org := models.Organization{Name: "Org", Slug: "org", ShortName: "org"}
	require.NoError(t, database.Create(&org).Error)

	member := mkUser(t, database, false, false)
	require.NoError(t, database.Exec(
		"INSERT INTO judge_profile_organizations (profile_id, organization_id) VALUES (?, ?)",
		member.ID, org.ID).Error)
	for i := 0; i < 3; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, member.ID, p.ID, "AC", time.Now())
	}
	outsider := mkUser(t, database, false, false)
	p := mkProblem(t, database, true, false, 50, 100)
	addResult(t, database, outsider.ID, p.ID, "AC", time.Now())

	a := mkCustom(t, database, "org3", "org_member_solves",
		`{"org_id":`+itoaID(org.ID)+`,"n":2}`)
	require.Equal(t, 1, valueOf(t, database, member.ID, a.Key))
	require.Equal(t, 0, valueOf(t, database, outsider.ID, a.Key))
}

func TestManual_AwardRevoke(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)
	admin := mkUser(t, database, false, false)

	manual := models.Achievement{
		Key: "custom:manual", Kind: "manual", NameVi: "Tự chọn", NameEn: "Manual",
		Active: true, CreatedAt: time.Now(),
	}
	require.NoError(t, database.Create(&manual).Error)

	require.NoError(t, Award(database, manual.ID, profile.ID, admin.ID))
	var ua models.UserAchievement
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", profile.ID, manual.ID).
		First(&ua).Error)
	require.Equal(t, 1, ua.Level)
	require.NotNil(t, ua.AwardedBy)
	require.Equal(t, admin.ID, *ua.AwardedBy)

	require.NoError(t, database.Create(&models.FeaturedAchievement{
		UserID: profile.ID, AchievementID: manual.ID, Position: 1,
	}).Error)

	var builtin models.Achievement
	require.NoError(t, database.Where("`key` = ?", "solver").First(&builtin).Error)
	require.Error(t, Revoke(database, builtin.ID, profile.ID))

	require.NoError(t, Revoke(database, manual.ID, profile.ID))
	var n int64
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Where("user_id = ? AND achievement_id = ?", profile.ID, manual.ID).Count(&n).Error)
	require.Zero(t, n)
	require.NoError(t, database.Model(&models.FeaturedAchievement{}).
		Where("user_id = ? AND achievement_id = ?", profile.ID, manual.ID).Count(&n).Error)
	require.Zero(t, n, "revoking removes the badge from the featured row too")
}
