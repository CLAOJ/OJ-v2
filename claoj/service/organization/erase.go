package organization

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/submission"
	"gorm.io/gorm"
)

// eraseClaim is how long a claim holds without a sign of life, after which another
// replica goes on. Every step looks for what is left, so it can be done again.
const eraseClaim = time.Hour

var errClaimLost = errors.New("another replica erases it")

// RunEraseLoop erases organizations whose time to be restored is over, now and then
// every interval until ctx is done.
func RunEraseLoop(ctx context.Context, db *gorm.DB, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("organization: erase: panic: %v", r)
				}
			}()
			if err := EraseDue(db, time.Now()); err != nil {
				log.Printf("organization: erase: %v", err)
			}
		}()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// EraseDue erases the dissolved organizations that are due.
func EraseDue(db *gorm.DB, now time.Time) error {
	var due []uint
	if err := db.Model(&models.OrganizationDissolution{}).Where("erase_at <= ? AND (erasing_at IS NULL OR erasing_at < ?)", now, now.Add(-eraseClaim)).
		Order("erase_at").Pluck("organization_id", &due).Error; err != nil {
		return err
	}
	var errs []error
	for _, id := range due {
		if err := erase(db, id, now); err != nil && !errors.Is(err, errClaimLost) {
			errs = append(errs, fmt.Errorf("organization %d: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

func erase(db *gorm.DB, orgID uint, now time.Time) error {
	// MariaDB keeps whole milliseconds at most; compare what it stores.
	mine := now.UTC().Truncate(time.Second)
	res := db.Model(&models.OrganizationDissolution{}).
		Where("organization_id = ? AND erase_at <= ? AND (erasing_at IS NULL OR erasing_at < ?)", orgID, now, now.Add(-eraseClaim)).Update("erasing_at", mine)
	if res.Error != nil || res.RowsAffected == 0 {
		return cmpErr(res.Error, errClaimLost)
	}
	alive := func() error {
		next := time.Now().UTC().Truncate(time.Second)
		if !next.After(mine) {
			return nil
		}
		res := db.Model(&models.OrganizationDissolution{}).Where("organization_id = ? AND erasing_at = ?", orgID, mine).Update("erasing_at", next)
		if res.Error == nil && res.RowsAffected == 0 {
			return errClaimLost
		}
		mine = next
		return res.Error
	}
	var org models.Organization
	if err := db.Where("id = ?", orgID).Take(&org).Error; err != nil {
		return err
	}

	// People's ratings rest on rated contests, so those stay, hidden. So does what was
	// public until the organization became private: others have points for it.
	const closed = "NOT EXISTS (SELECT 1 FROM organization_closed k WHERE k.kind = ? AND k.item_id = judge_"
	contests := []struct {
		ID  uint
		Key string
	}{}
	if err := own(db, "contest", orgID, false).Select("judge_contest.id, judge_contest.key").Where("judge_contest.is_rated = ?", false).
		Where(closed+"contest.id)", models.ClosedContest).
		Where("NOT EXISTS (SELECT 1 FROM judge_rating r WHERE r.contest_id = judge_contest.id)").
		Where("NOT EXISTS (SELECT 1 FROM rating_decay d WHERE d.contest_id = judge_contest.id)").Scan(&contests).Error; err != nil {
		return err
	}
	for _, c := range contests {
		err := alive()
		if err == nil {
			err = db.Transaction(func(tx *gorm.DB) error { return eraseContest(tx, c.ID, c.Key) })
		}
		if err != nil {
			return fmt.Errorf("contest %s: %w", c.Key, err)
		}
	}

	// A problem that a remaining contest uses stays too.
	problems := []struct {
		ID   uint
		Code string
	}{}
	if err := own(db, "problem", orgID, false).Select("judge_problem.id, judge_problem.code").
		Where(closed+"problem.id)", models.ClosedProblem).
		Where("NOT EXISTS (SELECT 1 FROM judge_contestproblem cp WHERE cp.problem_id = judge_problem.id)").Scan(&problems).Error; err != nil {
		return err
	}
	for _, p := range problems {
		err := submission.DeleteOfProblem(p.ID, alive)
		if err == nil {
			err = problem.NewProblemService().DeleteProblem(problem.DeleteProblemRequest{ProblemCode: p.Code})
		}
		if err != nil {
			return fmt.Errorf("problem %s: %w", p.Code, err)
		}
	}
	if err := alive(); err != nil {
		return err
	}
	if err := db.Transaction(func(tx *gorm.DB) error { return eraseRest(tx, orgID) }); err != nil {
		return err
	}
	log.Printf("organization: erased %d with %d problems and %d contests", orgID, len(problems), len(contests))
	if auditlog.Default != nil {
		if err := auditlog.Default.Write(auditlog.Entry{Username: "system", Action: "ERASE", Resource: "Organization", ResourceID: strconv.FormatUint(uint64(orgID), 10),
			Details: fmt.Sprintf("%q: %d problems, %d contests", org.Name, len(problems), len(contests)), Status: "success", CreatedAt: time.Now()}); err != nil {
			log.Printf("organization %d: audit: %v", orgID, err)
		}
	}
	return nil
}

func cmpErr(first, second error) error {
	if first != nil {
		return first
	}
	return second
}

// idBatch is how many ids one statement names. MariaDB 10 scans, and locks, the whole
// table for a DELETE or UPDATE with a subquery, so ids are read first.
const idBatch = 500

func participationsOf(tx *gorm.DB, contests []uint) (runs []uint, err error) {
	err = tx.Model(&models.ContestParticipation{}).Where("contest_id IN ?", contests).Pluck("id", &runs).Error
	return runs, err
}

// leaveContest takes the people out of contests that they are in right now.
func leaveContest(tx *gorm.DB, runs []uint) error {
	for batch := range slices.Chunk(runs, idBatch) {
		if err := tx.Exec("UPDATE judge_profile SET current_contest_id = NULL WHERE current_contest_id IN ?", batch).Error; err != nil {
			return err
		}
	}
	return nil
}

func execAll(tx *gorm.DB, id any, statements ...string) error {
	for _, s := range statements {
		if err := tx.Exec(s, id).Error; err != nil {
			return err
		}
	}
	return nil
}

func eraseContest(tx *gorm.DB, id uint, key string) error {
	runs, err := participationsOf(tx, []uint{id})
	if err != nil {
		return err
	}
	// A result that was still held back can never be shown: no contest releases it.
	for batch := range slices.Chunk(runs, idBatch) {
		var held []uint
		if err := tx.Model(&models.ExamHeldSubmission{}).Where("participation_id IN ?", batch).Pluck("submission_id", &held).Error; err != nil {
			return err
		}
		for ids := range slices.Chunk(held, idBatch) {
			if err := execAll(tx, ids, "DELETE FROM judge_submissiontestcase WHERE submission_id IN ?", "DELETE FROM judge_submissionsource WHERE submission_id IN ?",
				"DELETE FROM judge_contestsubmission WHERE submission_id IN ?", "DELETE FROM exam_held_submission WHERE submission_id IN ?",
				"DELETE FROM judge_submission WHERE id IN ?"); err != nil {
				return err
			}
		}
		if err := execAll(tx, batch, "DELETE FROM judge_contestsubmission WHERE participation_id IN ?", "DELETE FROM contest_participation_state WHERE participation_id IN ?"); err != nil {
			return err
		}
	}
	if err := leaveContest(tx, runs); err != nil {
		return err
	}
	statements := []string{
		"DELETE FROM contest_registration WHERE contest_id = ?",
		"UPDATE judge_submission SET contest_object_id = NULL WHERE contest_object_id = ?",
		"DELETE FROM judge_contestparticipation WHERE contest_id = ?",
	}
	for _, table := range []string{"judge_contestproblem", "judge_contestannouncement", "judge_contestclarification", "judge_contestmoss", "plagiarism_result",
		"contest_judge", "contest_mode", "judge_contest_authors", "judge_contest_curators", "judge_contest_testers", "judge_contest_banned_users",
		"judge_contest_classes", "judge_contest_join_organizations", "judge_contest_organizations", "judge_contest_private_contestants",
		"judge_contest_rate_exclude", "judge_contest_tags", "judge_contest_view_contest_scoreboard", "judge_contest_view_contest_submissions"} {
		statements = append(statements, "DELETE FROM "+table+" WHERE contest_id = ?")
	}
	if err := execAll(tx, id, statements...); err != nil {
		return err
	}
	if err := models.DeleteCommentPages(tx, "c:"+key); err != nil {
		return err
	}
	return tx.Exec("DELETE FROM judge_contest WHERE id = ?", id).Error
}

// eraseRest removes the posts, classes and the organization itself.
func eraseRest(tx *gorm.DB, orgID uint) error {
	var posts []uint
	if err := tx.Model(&models.BlogPost{}).Where("organization_id = ?", orgID).Pluck("id", &posts).Error; err != nil {
		return err
	}
	pages := make([]string, len(posts))
	for i, id := range posts {
		pages[i] = fmt.Sprintf("b:%d", id)
	}
	if len(pages) > 0 {
		if err := models.DeleteCommentPages(tx, pages...); err != nil {
			return err
		}
	}
	var classes []uint
	if err := tx.Model(&models.Class{}).Where("organization_id = ?", orgID).Pluck("id", &classes).Error; err != nil {
		return err
	}
	for ids := range slices.Chunk(posts, idBatch) {
		if err := execAll(tx, ids, "DELETE FROM judge_blogvote WHERE blog_id IN ?", "DELETE FROM judge_blogpost_authors WHERE blogpost_id IN ?"); err != nil {
			return err
		}
	}
	for ids := range slices.Chunk(classes, idBatch) {
		if err := execAll(tx, ids, "DELETE FROM judge_contest_classes WHERE class_id IN ?", "DELETE FROM judge_class_admins WHERE class_id IN ?", "DELETE FROM judge_class_members WHERE class_id IN ?"); err != nil {
			return err
		}
	}
	statements := []string{}
	for _, table := range []string{"judge_blogpost", "judge_class", "judge_contest_organizations", "judge_contest_join_organizations", "judge_problem_organizations",
		"judge_organizationrequest", "judge_organization_admins", "judge_profile_organizations", "organization_right", "organization_deputy",
		"organization_setting", "organization_post_ban", "organization_ignored", "organization_invitation", "organization_dissolution"} {
		statements = append(statements, "DELETE FROM "+table+" WHERE organization_id = ?")
	}
	return execAll(tx, orgID, append(statements, "DELETE FROM judge_organization WHERE id = ?")...)
}
