package notice

import (
	"errors"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type sent struct {
	heading, link string
	lines         []string
}

func setup(t *testing.T) (database *gorm.DB, mails, posts *[]sent, fail *error) {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AdminNotice{}))
	oldMail, oldPost, oldConfig := sendMail, sendPost, config.C
	t.Cleanup(func() { sendMail, sendPost, config.C = oldMail, oldPost, oldConfig })
	config.C.Notify.AdminEmail, config.C.App.SiteFullURL = "admins@example.com", "https://site.example/"
	mails, posts, fail = &[]sent{}, &[]sent{}, new(error)
	sendMail = func(to, heading, link string, lines []string) error {
		require.Equal(t, "admins@example.com", to)
		if *fail == nil {
			*mails = append(*mails, sent{heading, link, lines})
		}
		return *fail
	}
	sendPost = func(heading, link string, lines []string) error {
		*posts = append(*posts, sent{heading, link, lines})
		return nil
	}
	return database, mails, posts, fail
}

func TestSendCollects(t *testing.T) {
	database, mails, posts, _ := setup(t)
	now := time.Now()
	Add(database, models.SuggestProblem, "Bài 1", "ann", "/admin/suggestions/1")
	require.NoError(t, Send(database, now))
	require.Equal(t, []sent{{"Đề xuất bài tập mới: Bài 1", "https://site.example/admin/suggestions/1", []string{"Người gửi: ann"}}}, *mails)
	require.Equal(t, *mails, *posts)

	Add(database, models.SuggestProblem, "Bài 2", "ann", "/2")
	Add(database, models.SuggestProblem, "Bài 3", "bob", "/3")
	Add(database, Cheating, "eve", "hệ thống", "/f")
	require.NoError(t, Send(database, now.Add(9*time.Minute)))
	require.Len(t, *mails, 2, "another kind does not wait")
	require.NoError(t, Send(database, now.Add(20*time.Minute)))
	require.Len(t, *mails, 3)
	require.Equal(t, sent{"Đề xuất bài tập mới (2)", "https://site.example/admin", []string{"Bài 2 - ann", "Bài 3 - bob"}}, (*mails)[2])
	require.NoError(t, Send(database, now.Add(time.Hour)))
	require.Len(t, *mails, 3)
	require.Len(t, *posts, 3)
}

func TestSendRetriesOnlyWhatFailed(t *testing.T) {
	database, mails, posts, fail := setup(t)
	now := time.Now()
	*fail = errors.New("mailbox full")
	Add(database, Cheating, "eve", "hệ thống", "/f")
	for i := range 2 * maxAttempts {
		require.NoError(t, Send(database, now.Add(time.Duration(i)*6*time.Minute)))
	}
	require.Len(t, *posts, 1, "Discord got it the first time")
	failed, err := Failed(database)
	require.NoError(t, err)
	require.Len(t, failed, 1)
	require.Equal(t, maxAttempts, failed[0].Attempts)
	require.Equal(t, "mailbox full", failed[0].Error)
	require.Empty(t, *mails)

	require.NoError(t, database.Model(&models.AdminNotice{}).Where("1 = 1").Update("created_at", now.Add(-8*24*time.Hour)).Error)
	failed, err = Failed(database)
	require.NoError(t, err)
	require.Empty(t, failed, "the warning goes away")
}

func TestSendAfterFailure(t *testing.T) {
	database, mails, _, fail := setup(t)
	now := time.Now()
	*fail = errors.New("down")
	Add(database, Cheating, "eve", "hệ thống", "/f")
	require.NoError(t, Send(database, now))
	*fail = nil
	require.NoError(t, Send(database, now.Add(time.Minute)))
	require.Empty(t, *mails, "it waits before trying again")
	require.NoError(t, Send(database, now.Add(6*time.Minute)))
	require.Len(t, *mails, 1)
}

func TestTicketsAreOnlyMailed(t *testing.T) {
	database, mails, posts, _ := setup(t)
	Add(database, Ticket, "Lỗi", "ann", "/admin/tickets/1")
	require.NoError(t, Send(database, time.Now()))
	require.Len(t, *mails, 1)
	require.Empty(t, *posts)
}

func TestMailOff(t *testing.T) {
	database, mails, posts, _ := setup(t)
	config.C.Notify.AdminEmail = "off"
	Add(database, Cheating, "eve", "hệ thống", "/f")
	require.NoError(t, Send(database, time.Now()))
	require.Empty(t, *mails)
	require.Len(t, *posts, 1)
	var open int64
	require.NoError(t, database.Model(&models.AdminNotice{}).Where("done_at IS NULL").Count(&open).Error)
	require.Zero(t, open)
}
