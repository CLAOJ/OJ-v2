// Package announce tells people about contests, posts, updates of the site and
// invitations. A sweep compares what there is with what was told, so whatever makes
// a contest or a post visible needs to do nothing.
package announce

import (
	"errors"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Events that many people are told once.
const (
	kindBaseline     = "baseline"
	kindRated        = "rated_contest"
	kindOrgContest   = "organization_contest"
	kindReminder     = "contest_reminder"
	kindOfficialPost = "official_post"
	kindOrgPost      = "organization_post"
	kindUpdate       = "site_update"
	kindInvitation   = "invitation_reminder"
)

var batch = 1000 // a variable for the tests

// message is what an event tells. where and args choose the people: a condition on
// judge_profile p.
type message struct {
	title, typ, link string
	params           map[string]any
	pref             string
	about            string
	where            string
	args             []any
}

var (
	errNotNow = errors.New("cannot be opened at the moment")
	errOver   = errors.New("no longer of interest")
)

const memberOf = "EXISTS (SELECT 1 FROM judge_profile_organizations po WHERE po.profile_id = p.id AND po.organization_id = ?)"

// mayTakePart is the condition on p for joining a visible contest.
func mayTakePart(c models.Contest) (string, []any) {
	where, args := "NOT EXISTS (SELECT 1 FROM judge_contest_banned_users x WHERE x.contest_id = ? AND x.profile_id = p.id)", []any{c.ID}
	if c.IsPrivate {
		where += " AND EXISTS (SELECT 1 FROM judge_contest_private_contestants x WHERE x.contest_id = ? AND x.profile_id = p.id)"
		args = append(args, c.ID)
	}
	for table, on := range map[string]bool{"judge_contest_organizations": c.IsOrganizationPrivate, "judge_contest_join_organizations": c.LimitJoinOrganizations} {
		if on {
			where += " AND " + inOrganizationOf(table)
			args = append(args, c.ID)
		}
	}
	return where, args
}

func inOrganizationOf(table string) string {
	return "EXISTS (SELECT 1 FROM " + table + " x JOIN judge_profile_organizations po ON po.organization_id = x.organization_id WHERE x.contest_id = ? AND po.profile_id = p.id)"
}

// notItsStaff leaves out who made the contest or tests it.
func notItsStaff(c models.Contest) (where string, args []any) {
	for _, table := range []string{"authors", "curators", "testers"} {
		where += " AND NOT EXISTS (SELECT 1 FROM judge_contest_" + table + " x WHERE x.contest_id = ? AND x.profile_id = p.id)"
		args = append(args, c.ID)
	}
	return where, args
}

func contestMessage(db *gorm.DB, e models.NotificationEvent, now time.Time) (message, error) {
	var c models.Contest
	if err := db.First(&c, e.SubjectID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return message{}, errOver
	} else if err != nil {
		return message{}, err
	}
	if !c.EndTime.After(now) || e.Kind == kindReminder && (!c.StartTime.After(now) || e.Version != startVersion(c.StartTime)) {
		return message{}, errOver
	}
	if !c.IsVisible {
		return message{}, errNotNow
	}
	where, args := mayTakePart(c)
	m := message{typ: "contest", link: "/contest/" + c.Key, about: models.SubjectContest,
		params: map[string]any{"name": c.Name, "start": c.StartTime, "end": c.EndTime, "limit": models.PersonalLimit(c)}}
	if e.Kind == kindReminder {
		m.title, m.pref = "contestReminder", "web_on_contest_reminder"
		m.where = where + " AND EXISTS (SELECT 1 FROM contest_registration r WHERE r.contest_id = ? AND r.profile_id = p.id AND r.created_at <= ?)"
		m.args = append(args, c.ID, c.StartTime.Add(-reminderBefore))
		return m, nil
	}
	staff, staffArgs := notItsStaff(c)
	m.where, m.args = where+staff, append(args, staffArgs...)
	m.title, m.pref = "ratedContest", "web_on_rated_contest"
	if e.Kind == kindOrgContest {
		m.title, m.pref = "organizationContest", "web_on_organization_contest"
		m.where += " AND " + inOrganizationOf("judge_contest_organizations")
		m.args = append(m.args, c.ID)
	}
	return m, nil
}

func postMessage(db *gorm.DB, e models.NotificationEvent, now time.Time) (message, error) {
	var post models.BlogPost
	if err := db.Preload("Organization").First(&post, e.SubjectID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return message{}, errOver
	} else if err != nil {
		return message{}, err
	}
	if !post.Visible || post.PublishOn.After(now) {
		return message{}, errNotNow
	}
	m := message{title: "officialPost", typ: "post", link: "/post/" + uintText(post.ID), about: models.SubjectPost, pref: "web_on_official_post",
		params: map[string]any{"name": post.Title},
		where:  "NOT EXISTS (SELECT 1 FROM judge_blogpost_authors a WHERE a.blogpost_id = ? AND a.profile_id = p.id)", args: []any{post.ID}}
	if e.Kind == kindOrgPost {
		if post.OrganizationID == nil || post.Organization == nil {
			return message{}, errOver
		}
		m.title, m.pref = "organizationPost", "web_on_organization_post"
		m.params["organization"] = post.Organization.Name
		m.where += " AND " + memberOf
		m.args = append(m.args, *post.OrganizationID)
	} else if post.OrganizationID != nil || !post.GlobalPost {
		return message{}, errNotNow
	}
	return m, nil
}

func updateMessage(db *gorm.DB, e models.NotificationEvent) (message, error) {
	var u models.SiteUpdate
	if err := db.First(&u, e.SubjectID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return message{}, errOver
	} else if err != nil {
		return message{}, err
	}
	if u.PublishedAt == nil {
		return message{}, errNotNow
	}
	return message{title: "siteUpdate", typ: "update", link: "/updates/" + uintText(u.ID), about: models.SubjectUpdate, pref: "web_on_site_update",
		params: map[string]any{"nameVi": u.TitleVi, "nameEn": u.TitleEn}, where: "p.id <> ?", args: []any{u.AuthorID}}, nil
}

func invitationMessage(db *gorm.DB, e models.NotificationEvent, now time.Time) (message, error) {
	var row struct {
		models.OrganizationInvitation
		Name, Slug string
	}
	err := db.Table("organization_invitation i").Select("i.*, o.name, o.slug").Joins("JOIN judge_organization o ON o.id = i.organization_id").
		Where("i.id = ?", e.SubjectID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && row.StateAt(now) != models.InvitationWaiting {
		return message{}, errOver
	} else if err != nil {
		return message{}, err
	}
	return message{title: "invitationExpires", typ: "organization", link: "/organization/" + uintText(row.OrganizationID), about: models.SubjectInvitation,
		pref: "web_on_invitation_reminder", params: map[string]any{"organization": row.Name, "expires": row.ExpiresAt}, where: "p.id = ?", args: []any{row.ProfileID}}, nil
}

func messageOf(db *gorm.DB, e models.NotificationEvent, now time.Time) (message, error) {
	switch e.Kind {
	case kindRated, kindOrgContest, kindReminder:
		return contestMessage(db, e, now)
	case kindOfficialPost, kindOrgPost:
		return postMessage(db, e, now)
	case kindUpdate:
		return updateMessage(db, e)
	case kindInvitation:
		return invitationMessage(db, e, now)
	}
	return message{}, errOver
}

type person struct{ ID, UserID uint }

// people selects accounts in use that want this kind of notification.
func people(db *gorm.DB, pref string) *gorm.DB {
	q := db.Table("judge_profile p").Select("p.id, p.user_id").Joins("JOIN auth_user u ON u.id = p.user_id").Where("u.is_active = ?", true)
	if pref != "" {
		none := models.DefaultNotificationPreference(0)
		q = q.Joins("LEFT JOIN notification_preference np ON np.user_id = p.user_id").Where("COALESCE(np."+pref+", ?) = ?", *none.Switches()[pref], true)
	}
	return q
}

// deliver tells an event to the people who were not told yet, batch by batch. Each
// batch is saved together with the last person reached, so that another replica or a
// restart goes on from there.
func deliver(db *gorm.DB, e models.NotificationEvent, now time.Time) error {
	row := func(tx *gorm.DB) *gorm.DB {
		return tx.Model(&models.NotificationEvent{}).Where("kind = ? AND subject_id = ? AND version = ? AND done_at IS NULL", e.Kind, e.SubjectID, e.Version)
	}
	for {
		m, err := messageOf(db, e, now)
		if errors.Is(err, errNotNow) && now.Sub(e.CreatedAt) < models.AnnouncementLife {
			return nil
		}
		if errors.Is(err, errNotNow) || errors.Is(err, errOver) {
			return row(db).Update("done_at", now).Error
		}
		if err != nil {
			return err
		}
		var some []person
		if err := people(db, m.pref).Where("p.id > ? AND u.date_joined <= ?", e.Reached, e.CreatedAt).Where("("+m.where+")", m.args...).
			Order("p.id").Limit(batch).Scan(&some).Error; err != nil {
			return err
		}
		change := map[string]any{}
		reached := e.Reached
		if len(some) > 0 {
			reached = some[len(some)-1].ID
			change["reached"] = reached
		}
		if len(some) < batch {
			change["done_at"] = now
		}
		mine := false
		err = db.Transaction(func(tx *gorm.DB) error {
			res := row(tx).Where("reached = ?", e.Reached).Updates(change)
			if res.Error != nil || res.RowsAffected == 0 {
				return res.Error
			}
			mine = true
			rows := make([]models.NotificationAbout, len(some))
			for i, p := range some {
				rows[i] = models.NotificationAbout{Notification: models.TemplatedNotification(p.UserID, m.typ, m.title, m.params, m.link, now), Kind: m.about, SubjectID: e.SubjectID}
			}
			return models.SaveNotifications(tx, rows)
		})
		if err != nil || !mine || len(some) < batch {
			return err
		}
		e.Reached = reached
		time.Sleep(pause)
	}
}
