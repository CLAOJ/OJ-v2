// Package notice tells the administrators by mail and on Discord that something
// waits for them. Messages go through the table admin_notice, so that a failure
// or a restart loses none, and the user who caused one never waits.
package notice

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/email"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notify"
	"gorm.io/gorm"
)

// Kinds of notices, besides those of a models.Suggestion.
const (
	Ticket   = "ticket"
	Cheating = "cheating"
)

const (
	// quiet is the time after a message in which others of its kind are collected.
	quiet = 10 * time.Minute
	// claimFor is how long a replica has for sending, and the wait before a retry.
	claimFor    = 5 * time.Minute
	maxAttempts = 5
	keepDone    = 30 * 24 * time.Hour
	showFailed  = 7 * 24 * time.Hour
	maxListed   = 20
)

// In Vietnamese, as the readers are.
var headings = map[string]string{
	Ticket:                     "Ticket mới",
	Cheating:                   "Báo cáo gian lận mới",
	models.SuggestProblem:      "Đề xuất bài tập mới",
	models.SuggestExam:         "Đề xuất đề thi mới",
	models.SuggestOrganization: "Yêu cầu tạo tổ chức mới",
	models.SuggestRight:        "Tổ chức xin quyền tạo bài tập",
}

// Replaced in tests.
var (
	sendMail = email.SendNotice
	sendPost = notify.PostNotice
)

// Add queues a notice. title and sender are shown as they are, link is a path on
// the site. Best effort: what it is about is saved already.
func Add(database *gorm.DB, kind, title, sender, link string) {
	row := models.AdminNotice{Kind: kind, Title: cut(title, 200), Sender: cut(sender, 150), Link: link, CreatedAt: time.Now()}
	if kind == Ticket {
		row.PostedAt = &row.CreatedAt // api/v2/ticket.go posts each ticket itself
	}
	if err := database.Create(&row).Error; err != nil {
		log.Printf("notice: %s %q: %v", kind, link, err)
	}
}

func cut(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return s
}

// Failed lists the notices that were given up in the last days.
func Failed(database *gorm.DB) ([]models.AdminNotice, error) {
	rows := []models.AdminNotice{}
	err := database.Where("done_at IS NULL AND attempts >= ? AND created_at > ?", maxAttempts, time.Now().Add(-showFailed)).Order("id DESC").Limit(20).Find(&rows).Error
	return rows, err
}

// Send sends what is due: the first notice of a kind at once, and those that
// follow within 10 minutes together. Replicas may run it at the same time.
func Send(database *gorm.DB, now time.Time) error {
	var kinds []string
	if err := database.Model(&models.AdminNotice{}).Distinct("kind").
		Where("done_at IS NULL AND attempts < ?", maxAttempts).Pluck("kind", &kinds).Error; err != nil {
		return err
	}
	for _, kind := range kinds {
		if err := sendKind(database, kind, now); err != nil {
			return err
		}
	}
	return nil
}

func sendKind(database *gorm.DB, kind string, now time.Time) error {
	var busy int64
	if err := database.Model(&models.AdminNotice{}).
		Where("kind = ? AND (done_at > ? OR (done_at IS NULL AND claimed_at > ?))", kind, now.Add(-quiet), now.Add(-claimFor)).
		Count(&busy).Error; err != nil || busy > 0 {
		return err
	}
	random := make([]byte, 8)
	_, _ = rand.Read(random)
	claim := hex.EncodeToString(random)
	if err := database.Model(&models.AdminNotice{}).
		Where("kind = ? AND done_at IS NULL AND attempts < ? AND (claimed_at IS NULL OR claimed_at <= ?)", kind, maxAttempts, now.Add(-claimFor)).
		Updates(map[string]any{"claim": claim, "claimed_at": now}).Error; err != nil {
		return err
	}
	var rows []models.AdminNotice
	if err := database.Where("claim = ?", claim).Order("id").Find(&rows).Error; err != nil || len(rows) == 0 {
		return err
	}
	site := strings.TrimRight(config.C.App.SiteFullURL, "/")

	var failures []string
	deliver := func(column string, sent func(models.AdminNotice) bool, send func(heading, link string, lines []string) error) error {
		var ids []uint
		var due []models.AdminNotice
		for _, r := range rows {
			if !sent(r) {
				ids, due = append(ids, r.ID), append(due, r)
			}
		}
		if len(due) == 0 {
			return nil
		}
		heading, link, lines := compose(kind, due, site)
		if err := send(heading, link, lines); err != nil {
			failures = append(failures, err.Error())
			return nil
		}
		return database.Model(&models.AdminNotice{}).Where("id IN ?", ids).Update(column, now).Error
	}
	if err := deliver("mailed_at", func(r models.AdminNotice) bool { return r.MailedAt != nil }, func(heading, link string, lines []string) error {
		to := strings.TrimSpace(config.C.Notify.AdminEmail)
		if !strings.Contains(to, "@") {
			return nil // turned off
		}
		return sendMail(to, heading, link, lines)
	}); err != nil {
		return err
	}
	if err := deliver("posted_at", func(r models.AdminNotice) bool { return r.PostedAt != nil }, sendPost); err != nil {
		return err
	}
	if err := database.Model(&models.AdminNotice{}).
		Where("claim = ? AND mailed_at IS NOT NULL AND posted_at IS NOT NULL", claim).Update("done_at", now).Error; err != nil {
		return err
	}
	if len(failures) == 0 {
		return nil
	}
	text := cut(strings.Join(failures, "; "), 500)
	log.Printf("notice: %s: %s", kind, text)
	return database.Model(&models.AdminNotice{}).Where("claim = ? AND done_at IS NULL", claim).
		Updates(map[string]any{"attempts": gorm.Expr("attempts + 1"), "error": text}).Error
}

// compose words one message for all rows.
func compose(kind string, rows []models.AdminNotice, site string) (heading, link string, lines []string) {
	heading = headings[kind]
	if len(rows) == 1 {
		return heading + ": " + rows[0].Title, site + rows[0].Link, []string{"Người gửi: " + rows[0].Sender}
	}
	heading = fmt.Sprintf("%s (%d)", heading, len(rows))
	for i, r := range rows {
		if i == maxListed {
			lines = append(lines, fmt.Sprintf("và %d mục khác", len(rows)-maxListed))
			break
		}
		lines = append(lines, r.Title+" - "+r.Sender)
	}
	return heading, site + "/admin", lines
}

// RunLoop sends notices, and once an hour forgets old ones.
func RunLoop(ctx context.Context, database *gorm.DB, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	var cleaned time.Time
	for {
		now := time.Now()
		if err := Send(database, now); err != nil {
			log.Printf("notice: %v", err)
		}
		if now.Sub(cleaned) > time.Hour {
			cleaned = now
			if err := database.Where("done_at < ? OR (done_at IS NULL AND attempts >= ? AND created_at < ?)", now.Add(-keepDone), maxAttempts, now.Add(-keepDone)).Delete(&models.AdminNotice{}).Error; err != nil {
				log.Printf("notice: clean up: %v", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
