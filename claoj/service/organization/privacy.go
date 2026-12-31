package organization

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ============================================================
// THE SETTING "PRIVATE GROUP"
//
// See models/organization_private.go for what it means. Turning it on closes the
// public problems and contests that are the organization's alone, once the
// administrator has seen their list (Closing.Confirm).
// ============================================================

var (
	// ErrContestRunning refuses while contests in Privacy.Blocked hold the setting up.
	ErrContestRunning = errors.New("outsiders take part in a contest of the organization")
	// ErrConfirm refuses until the list in Privacy.Closing was seen as it is now.
	ErrConfirm = errors.New("what becomes private has to be confirmed first")
	// ErrLocked refuses to change what follows from the setting.
	ErrLocked = errors.New("this follows from the organization being private")
)

// publicSQL are the items that others can open. A contest that is only missing from
// the lists is among them.
var publicSQL = map[string]string{
	models.ClosedProblem: "judge_problem.is_public = 1 AND judge_problem.is_organization_private = 0",
	models.ClosedContest: "judge_contest.is_visible = 1 AND judge_contest.is_organization_private = 0 AND judge_contest.is_private = 0",
}

type NamedProblem struct {
	ID   uint   `json:"-"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type NamedContest struct {
	ID   uint   `json:"-"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

// BlockingContest is a public contest that runs, or that outsiders registered for.
type BlockingContest struct {
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Running   bool      `json:"running" gorm:"-"`
}

// Closing is what turning the setting on would close.
type Closing struct {
	Problems []NamedProblem `json:"problems"`
	Contests []NamedContest `json:"contests"`
	// Outsiders who are in one of the contests now, all of them over.
	VirtualRuns int64 `json:"virtual_runs"`
	// Confirm is sent back to show that this list was seen; empty if there is none.
	Confirm string `json:"confirm"`
}

// Privacy is the state of the two settings, with what changing them does.
type Privacy struct {
	IsPrivate bool `json:"is_private"`
	// The values of their own, also while private.
	RequestsPaused bool              `json:"requests_paused"`
	IsOpen         bool              `json:"is_open"`
	IsUnlisted     bool              `json:"is_unlisted"`
	Waiting        int64             `json:"waiting"` // requests to join that nobody decided or ignored
	Closing        Closing           `json:"closing"`
	Blocked        []BlockingContest `json:"blocked"`
	Reopening      struct {
		Problems int64 `json:"problems"`
		Contests int64 `json:"contests"`
	} `json:"reopening"`
}

func publicOfAlone(tx *gorm.DB, item string, orgID uint) *gorm.DB {
	return ofAlone(tx, item, orgID, true).Where(publicSQL[item])
}

// outsiderSQL tells whether the person in the column is no member of organization ?.
func outsiderSQL(column string) string {
	return "NOT EXISTS (SELECT 1 FROM judge_profile_organizations m WHERE m.organization_id = ? AND m.profile_id = " + column + ")"
}

// currentOutsiders selects the people outside who are in one of the contests now.
func currentOutsiders(tx *gorm.DB, orgID uint, contests []uint) *gorm.DB {
	return tx.Table("judge_profile p").Joins("JOIN judge_contestparticipation cp ON cp.id = p.current_contest_id").
		Where("cp.contest_id IN ?", contests).Where(outsiderSQL("p.id"), orgID)
}

// reopened selects what the setting closed and turning it off opens.
func reopened(tx *gorm.DB, item string, orgID uint) *gorm.DB {
	return tx.Table("organization_closed k").Joins("JOIN judge_"+item+" i ON i.id = k.item_id AND i.is_organization_private = ?", true).
		Where("k.kind = ? AND k.organization_id = ? AND k.stays_private = ?", item, orgID, false)
}

// PrivacyOf reads the state for the settings page.
func PrivacyOf(tx *gorm.DB, org models.Organization) (p Privacy, err error) {
	s, err := models.OrganizationSettingOf(tx, org.ID)
	if err != nil {
		return p, err
	}
	p = Privacy{IsPrivate: s.IsPrivate, RequestsPaused: s.RequestsPaused, IsOpen: org.IsOpen, IsUnlisted: org.IsUnlisted,
		Closing: Closing{Problems: []NamedProblem{}, Contests: []NamedContest{}}, Blocked: []BlockingContest{}}
	if err := tx.Model(&models.OrganizationRequest{}).Where("organization_id = ? AND state = ?", org.ID, "P").
		Where("user_id NOT IN (SELECT profile_id FROM organization_ignored WHERE organization_id = ?)", org.ID).Count(&p.Waiting).Error; err != nil {
		return p, err
	}
	if s.IsPrivate {
		p.IsOpen, p.IsUnlisted = s.KeptOpen, s.KeptUnlisted
		return p, errors.Join(
			reopened(tx, models.ClosedProblem, org.ID).Count(&p.Reopening.Problems).Error,
			reopened(tx, models.ClosedContest, org.ID).Count(&p.Reopening.Contests).Error)
	}
	now := time.Now()
	if err := errors.Join(
		publicOfAlone(tx, models.ClosedProblem, org.ID).Select("judge_problem.id, judge_problem.code, judge_problem.name").
			Order("judge_problem.code").Scan(&p.Closing.Problems).Error,
		publicOfAlone(tx, models.ClosedContest, org.ID).Select("judge_contest.id, judge_contest.key, judge_contest.name").
			Order("judge_contest.start_time DESC, judge_contest.id DESC").Scan(&p.Closing.Contests).Error,
		publicOfAlone(tx, models.ClosedContest, org.ID).
			Select("judge_contest.key, judge_contest.name, judge_contest.start_time, judge_contest.end_time").
			Where("judge_contest.end_time > ? AND (judge_contest.start_time <= ? OR EXISTS (SELECT 1 FROM contest_registration r WHERE r.contest_id = judge_contest.id AND "+
				outsiderSQL("r.profile_id")+"))", now, now, org.ID).
			Order("judge_contest.end_time, judge_contest.id").Scan(&p.Blocked).Error); err != nil {
		return p, err
	}
	for i := range p.Blocked {
		p.Blocked[i].Running = !p.Blocked[i].StartTime.After(now)
	}
	problems, contests := p.Closing.ids()
	if len(problems)+len(contests) > 0 {
		slices.Sort(problems)
		slices.Sort(contests)
		sum := sha256.Sum256(fmt.Append(nil, problems, contests))
		p.Closing.Confirm = hex.EncodeToString(sum[:16])
	}
	if len(contests) > 0 {
		err = currentOutsiders(tx, org.ID, contests).Count(&p.Closing.VirtualRuns).Error
	}
	return p, err
}

func (c Closing) ids() (problems, contests []uint) {
	for _, p := range c.Problems {
		problems = append(problems, p.ID)
	}
	for _, ct := range c.Contests {
		contests = append(contests, ct.ID)
	}
	return problems, contests
}

// saveSetting writes the columns of the organization's settings, with a row if there is none.
func saveSetting(tx *gorm.DB, s models.OrganizationSetting, columns ...string) error {
	return tx.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns(columns)}).Create(&s).Error
}

// CheckLocked refuses to open or list a private organization. org is locked and as it
// is stored.
func CheckLocked(tx *gorm.DB, org models.Organization, open, unlisted *bool) error {
	if (open == nil || *open == org.IsOpen) && (unlisted == nil || *unlisted == org.IsUnlisted) {
		return nil
	}
	s, err := models.OrganizationSettingOf(tx, org.ID)
	if err == nil && s.IsPrivate {
		err = ErrLocked
	}
	return err
}

// MakePrivate turns the setting on. The caller has locked the organization. problems
// are those it closed, for RefreshAuthors.
func MakePrivate(tx *gorm.DB, org models.Organization, confirm string) (problems []uint, err error) {
	p, err := PrivacyOf(tx, org)
	if err != nil || p.IsPrivate {
		return nil, err
	}
	if len(p.Blocked) > 0 {
		return nil, ErrContestRunning
	}
	if confirm != p.Closing.Confirm {
		return nil, ErrConfirm
	}
	now := time.Now()
	problems, contests := p.Closing.ids()
	var out []uint
	if len(contests) > 0 {
		if err := currentOutsiders(tx, org.ID, contests).Pluck("p.id", &out).Error; err != nil {
			return nil, err
		}
	}
	for item, ids := range map[string][]uint{models.ClosedProblem: problems, models.ClosedContest: contests} {
		for batch := range slices.Chunk(ids, idBatch) {
			notes := make([]models.OrganizationClosed, len(batch))
			for i, id := range batch {
				notes[i] = models.OrganizationClosed{Kind: item, ItemID: id, OrganizationID: org.ID, ClosedAt: now}
			}
			if err := errors.Join(
				tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&notes).Error,
				tx.Table("judge_"+item).Where("id IN ?", batch).Update("is_organization_private", true).Error); err != nil {
				return nil, err
			}
		}
	}
	for batch := range slices.Chunk(out, idBatch) {
		if err := tx.Model(&models.Profile{}).Where("id IN ?", batch).Update("current_contest_id", nil).Error; err != nil {
			return nil, err
		}
	}
	return problems, errors.Join(
		saveSetting(tx, models.OrganizationSetting{OrganizationID: org.ID, IsPrivate: true, KeptOpen: org.IsOpen, KeptUnlisted: org.IsUnlisted},
			"is_private", "kept_open", "kept_unlisted"),
		tx.Model(&models.Organization{}).Where("id = ?", org.ID).Updates(map[string]any{"is_open": false, "is_unlisted": true}).Error,
		quietRequests(tx, org.ID))
}

// MakePublic turns the setting off and opens again what it closed. The caller has
// locked the organization.
func MakePublic(tx *gorm.DB, org models.Organization) (problems []uint, err error) {
	s, err := models.OrganizationSettingOf(tx, org.ID)
	if err != nil || !s.IsPrivate {
		return nil, err
	}
	for _, item := range []string{models.ClosedProblem, models.ClosedContest} {
		var ids []uint
		if err := reopened(tx, item, org.ID).Order("k.item_id").Pluck("k.item_id", &ids).Error; err != nil {
			return nil, err
		}
		for batch := range slices.Chunk(ids, idBatch) {
			if err := tx.Table("judge_"+item).Where("id IN ?", batch).Update("is_organization_private", false).Error; err != nil {
				return nil, err
			}
		}
		if item == models.ClosedProblem {
			problems = ids
		}
	}
	return problems, errors.Join(
		tx.Where("organization_id = ? AND stays_private = ?", org.ID, false).Delete(&models.OrganizationClosed{}).Error,
		saveSetting(tx, models.OrganizationSetting{OrganizationID: org.ID}, "is_private", "kept_open", "kept_unlisted"),
		tx.Model(&models.Organization{}).Where("id = ?", org.ID).Updates(map[string]any{"is_open": s.KeptOpen, "is_unlisted": s.KeptUnlisted}).Error)
}

// PauseRequests turns "Do not accept requests to join" on or off. The requests that
// wait stay as they are; badges leave them out by the setting.
func PauseRequests(tx *gorm.DB, orgID uint, paused bool) error {
	err := saveSetting(tx, models.OrganizationSetting{OrganizationID: orgID, RequestsPaused: paused}, "requests_paused")
	if err == nil && paused {
		err = quietRequests(tx, orgID)
	}
	return err
}

// quietRequests marks the notifications "asks to join" read, which nobody has to act on now.
func quietRequests(tx *gorm.DB, orgID uint) error {
	// Read first: with a subquery the update would lock the whole table (see idBatch).
	staff, err := models.OrganizationStaffUsers(tx, orgID)
	if err != nil || len(staff) == 0 {
		return err
	}
	return tx.Exec("UPDATE notification SET `read` = 1 WHERE `read` = 0 AND title = ? AND link = ? AND user_id IN ?",
		"@organizationJoinRequest", fmt.Sprintf("/organization/%d/manage", orgID), staff).Error
}

// RefreshAuthors recalculates the contribution points of who made the problems.
func RefreshAuthors(database *gorm.DB, problems []uint) error {
	var people []uint
	for batch := range slices.Chunk(problems, idBatch) {
		ids, err := contribution.ProblemPeople(database, batch...)
		if err != nil {
			return err
		}
		people = append(people, ids...)
	}
	slices.Sort(people)
	contribution.Refresh(database, slices.Compact(people)...)
	return nil
}
