package organization

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ============================================================
// DISSOLVING AN ORGANIZATION
//
// Members, authors and testers of a hidden problem or contest still see it, so
// dissolving takes these people off and keeps them in the dissolution, from where
// Restore puts them back. After DissolvedLife, erase.go removes everything.
//
// "Own" problems and contests are those private to this organization and to no other.
// ============================================================

// DissolvedLife is how long a dissolved organization can be restored.
const DissolvedLife = 30 * 24 * time.Hour

var (
	ErrNotLastAdmin = errors.New("another administrator remains")
	ErrWrongName    = errors.New("the name does not match")
	ErrNotDissolved = errors.New("this organization is not dissolved")
	ErrErasing      = errors.New("this organization is being erased")
)

type pair struct{ A, B uint }

type keptMember struct {
	Profile uint
	Sort    int
}

// kept is OrganizationDissolution.Kept.
type kept struct {
	Open, Unlisted bool
	Members        []keptMember
	Admins         []uint
	Deputies       []models.OrganizationDeputy
	// What was open to others, by id.
	Problems, Contests, Posts []uint
	// Rows of peopleTables: problem or contest, and person.
	People map[string][]pair
}

// peopleTables hold who sees a problem or contest although it is hidden.
var peopleTables = []struct{ table, item, parent string }{
	{"judge_problem_authors", "problem_id", "judge_problem"},
	{"judge_problem_curators", "problem_id", "judge_problem"},
	{"judge_problem_testers", "problem_id", "judge_problem"},
	{"judge_contest_authors", "contest_id", "judge_contest"},
	{"judge_contest_curators", "contest_id", "judge_contest"},
	{"judge_contest_testers", "contest_id", "judge_contest"},
	{"judge_contest_view_contest_scoreboard", "contest_id", "judge_contest"},
	{"judge_contest_view_contest_submissions", "contest_id", "judge_contest"},
}

// own selects the ids of what is private to this organization alone. live leaves
// other organizations that are dissolved out of account.
func own(tx *gorm.DB, item string, orgID uint, live bool) *gorm.DB {
	return ofAlone(tx, item, orgID, live).Where("judge_"+item+".is_organization_private = ?", true)
}

// ofAlone selects what belongs to this organization and to no other, private or not.
func ofAlone(tx *gorm.DB, item string, orgID uint, live bool) *gorm.DB {
	links, column := "judge_"+item+"_organizations", item+"_id"
	other := ""
	if live {
		other = " AND x.organization_id NOT IN (SELECT organization_id FROM organization_dissolution)"
	}
	return tx.Table("judge_"+item).Select("judge_"+item+".id").
		Joins("JOIN "+links+" l ON l."+column+" = judge_"+item+".id AND l.organization_id = ?", orgID).
		Where("NOT EXISTS (SELECT 1 FROM "+links+" x WHERE x."+column+" = judge_"+item+".id AND x.organization_id <> ?"+other+")", orgID)
}

// Loss is what dissolving takes away.
type Loss struct {
	Problems int64 `json:"problems"`
	Contests int64 `json:"contests"`
	Members  int64 `json:"members"`
	Posts    int64 `json:"posts"`
	Running  int64 `json:"running"` // contests that run now
}

// LossOf counts what dissolving the organization would take away.
func LossOf(tx *gorm.DB, orgID uint) (l Loss, err error) {
	now := time.Now()
	err = errors.Join(
		own(tx, "problem", orgID, true).Count(&l.Problems).Error,
		own(tx, "contest", orgID, true).Count(&l.Contests).Error,
		tx.Table("judge_profile_organizations").Where("organization_id = ?", orgID).Count(&l.Members).Error,
		tx.Model(&models.BlogPost{}).Where("organization_id = ? AND visible = ?", orgID, true).Count(&l.Posts).Error,
		own(tx, "contest", orgID, true).Where("is_visible = ? AND start_time <= ? AND end_time > ?", true, now, now).Count(&l.Running).Error)
	return l, err
}

// Dissolve hides the organization with all it owns. The caller has locked it.
func Dissolve(tx *gorm.DB, org models.Organization, by uint, name string) error {
	if others, err := models.OtherAdmins(tx, org.ID, by); err != nil {
		return err
	} else if others > 0 {
		return ErrNotLastAdmin
	}
	if name != org.Name {
		return ErrWrongName
	}
	now := time.Now()
	k := kept{Open: org.IsOpen, Unlisted: org.IsUnlisted, People: map[string][]pair{}}
	var problems, contests []uint
	err := errors.Join(
		own(tx, "problem", org.ID, true).Pluck("judge_problem.id", &problems).Error,
		own(tx, "contest", org.ID, true).Pluck("judge_contest.id", &contests).Error,
		tx.Table("judge_profile_organizations").Select("profile_id AS profile, sort_value AS sort").Where("organization_id = ?", org.ID).Scan(&k.Members).Error,
		tx.Table("judge_organization_admins").Where("organization_id = ?", org.ID).Pluck("profile_id", &k.Admins).Error,
		tx.Where("organization_id = ?", org.ID).Find(&k.Deputies).Error,
		tx.Model(&models.Problem{}).Where("id IN ? AND is_public = ?", problems, true).Pluck("id", &k.Problems).Error,
		tx.Model(&models.Contest{}).Where("id IN ? AND is_visible = ?", contests, true).Pluck("id", &k.Contests).Error,
		tx.Model(&models.BlogPost{}).Where("organization_id = ? AND visible = ?", org.ID, true).Pluck("id", &k.Posts).Error)
	if err != nil {
		return err
	}
	for _, t := range peopleTables {
		ids := problems
		if t.parent == "judge_contest" {
			ids = contests
		}
		var rows []pair
		if err := tx.Table(t.table).Select(t.item+" AS a, profile_id AS b").Where(t.item+" IN ?", ids).Scan(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			continue
		}
		k.People[t.table] = rows
		if err := tx.Exec("DELETE FROM "+t.table+" WHERE "+t.item+" IN ?", ids).Error; err != nil {
			return err
		}
	}
	body, err := json.Marshal(k)
	if err != nil {
		return err
	}
	runs, err := participationsOf(tx, contests)
	if err != nil {
		return err
	}
	n := models.TemplatedNotification(0, "organization", "organizationDissolved", map[string]any{"organization": org.Name}, "/organizations", now)
	return errors.Join(
		tx.Exec("INSERT INTO notification (user_id, type, title, message, link, `read`, created_at) SELECT p.user_id, ?, ?, ?, ?, 0, ? "+
			"FROM judge_profile_organizations m JOIN judge_profile p ON p.id = m.profile_id WHERE m.organization_id = ? AND p.id <> ?",
			n.Type, n.Title, n.Message, n.Link, n.CreatedAt, org.ID, by).Error,
		tx.Create(&models.OrganizationDissolution{OrganizationID: org.ID, DissolvedBy: by, DissolvedAt: now, EraseAt: now.Add(DissolvedLife), Kept: string(body)}).Error,
		tx.Exec("DELETE FROM judge_organization_admins WHERE organization_id = ?", org.ID).Error,
		tx.Exec("DELETE FROM organization_deputy WHERE organization_id = ?", org.ID).Error,
		tx.Exec("DELETE FROM judge_profile_organizations WHERE organization_id = ?", org.ID).Error,
		tx.Model(&models.Problem{}).Where("id IN ?", k.Problems).Update("is_public", false).Error,
		tx.Model(&models.Contest{}).Where("id IN ?", k.Contests).Update("is_visible", false).Error,
		tx.Model(&models.BlogPost{}).Where("id IN ?", k.Posts).Update("visible", false).Error,
		leaveContest(tx, runs),
		tx.Model(&models.Organization{}).Where("id = ?", org.ID).Updates(map[string]any{"is_open": false, "is_unlisted": true}).Error,
		membersChanged(tx, org.ID))
}

// Restore undoes Dissolve. What site staff changed or deleted meanwhile stays so.
func Restore(tx *gorm.DB, orgID uint) error {
	var d models.OrganizationDissolution
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("organization_id = ?", orgID).Take(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotDissolved
	}
	if err != nil {
		return err
	}
	if d.ErasingAt != nil {
		return ErrErasing
	}
	var k kept
	if err := json.Unmarshal([]byte(d.Kept), &k); err != nil {
		return err
	}
	// Who closed their account meanwhile does not come back.
	people := make([]uint, 0, len(k.Members)+len(k.Admins))
	for _, m := range k.Members {
		people = append(people, m.Profile)
	}
	closed, err := closedAccounts(tx, append(people, k.Admins...))
	if err != nil {
		return err
	}
	k.Members = slices.DeleteFunc(k.Members, func(m keptMember) bool { return closed[m.Profile] })
	k.Admins = slices.DeleteFunc(k.Admins, func(id uint) bool { return closed[id] })
	k.Deputies = slices.DeleteFunc(k.Deputies, func(d models.OrganizationDeputy) bool { return closed[d.ProfileID] })
	members := make([]models.ProfileOrganization, len(k.Members))
	for i, m := range k.Members {
		members[i] = models.ProfileOrganization{ProfileID: m.Profile, OrganizationID: orgID, SortValue: m.Sort}
	}
	admins := make([]map[string]any, len(k.Admins))
	for i, id := range k.Admins {
		admins[i] = map[string]any{"organization_id": orgID, "profile_id": id}
	}
	// Somebody may have been made a member or administrator by site staff meanwhile.
	err = errors.Join(
		tx.Exec("DELETE FROM judge_organization_admins WHERE organization_id = ?", orgID).Error,
		tx.Exec("DELETE FROM organization_deputy WHERE organization_id = ?", orgID).Error,
		tx.Exec("DELETE FROM judge_profile_organizations WHERE organization_id = ?", orgID).Error,
		tx.Delete(&d).Error,
		tx.Model(&models.Organization{}).Where("id = ?", orgID).Updates(map[string]any{"is_open": k.Open, "is_unlisted": k.Unlisted}).Error,
		tx.Model(&models.Problem{}).Where("id IN ?", k.Problems).Update("is_public", true).Error,
		tx.Model(&models.Contest{}).Where("id IN ?", k.Contests).Update("is_visible", true).Error,
		tx.Model(&models.BlogPost{}).Where("id IN ?", k.Posts).Update("visible", true).Error)
	if err == nil && len(members) > 0 {
		err = tx.CreateInBatches(&members, 500).Error
	}
	if err == nil && len(admins) > 0 {
		err = tx.Table("judge_organization_admins").Create(admins).Error
	}
	if err == nil && len(k.Deputies) > 0 {
		err = tx.Create(&k.Deputies).Error
	}
	for _, t := range peopleTables {
		if err == nil {
			err = putBack(tx, t.table, t.item, t.parent, k.People[t.table])
		}
	}
	if err != nil {
		return err
	}
	return membersChanged(tx, orgID)
}

// closedAccounts are those of the people whose account was deleted. A banned person's
// account is inactive too, but keeps its name.
func closedAccounts(tx *gorm.DB, profiles []uint) (map[uint]bool, error) {
	closed := map[uint]bool{}
	for batch := range slices.Chunk(profiles, idBatch) {
		var found []struct {
			ID       uint
			Username string
		}
		if err := tx.Table("judge_profile p").Select("p.id, u.username").Joins("JOIN auth_user u ON u.id = p.user_id").
			Where("p.id IN ? AND u.is_active = ?", batch, false).Scan(&found).Error; err != nil {
			return nil, err
		}
		for _, p := range found {
			closed[p.ID] = auth.IsReservedUsername(p.Username)
		}
	}
	return closed, nil
}

// putBack adds the rows whose problem or contest still exists and that are missing.
func putBack(tx *gorm.DB, table, item, parent string, rows []pair) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]uint, len(rows))
	for i, r := range rows {
		ids[i] = r.A
	}
	var there []uint
	var present []pair
	if err := errors.Join(
		tx.Table(parent).Where("id IN ?", ids).Pluck("id", &there).Error,
		tx.Table(table).Select(item+" AS a, profile_id AS b").Where(item+" IN ?", ids).Scan(&present).Error); err != nil {
		return err
	}
	exists, taken := map[uint]bool{}, map[pair]bool{}
	for _, id := range there {
		exists[id] = true
	}
	for _, r := range present {
		taken[r] = true
	}
	missing := []map[string]any{}
	for _, r := range rows {
		if exists[r.A] && !taken[r] {
			missing = append(missing, map[string]any{item: r.A, "profile_id": r.B})
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return tx.Table(table).CreateInBatches(missing, 500).Error
}
