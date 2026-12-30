package contribution

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

var quiet = &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true, Logger: logger.Default.LogMode(logger.Silent)}

type fixture struct {
	*testing.T
	db *gorm.DB
	n  int
}

func newFixture(t *testing.T, database *gorm.DB) *fixture {
	t.Helper()
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.MiscConfig{},
		&models.Comment{}, &models.BlogPost{}, &models.BlogVote{}, &models.Ticket{}, &models.Problem{},
		&models.Contest{}, &models.Solution{}, &models.Suggestion{}, &models.Exam{}))
	f := &fixture{T: t, db: database}
	// Accounts without a profile, so no profile id equals its auth_user id.
	for i := range 3 {
		require.NoError(t, database.Create(&models.AuthUser{Username: fmt.Sprintf("noprofile%d", i)}).Error)
	}
	return f
}

func onSQLite(t *testing.T) *fixture {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), quiet)
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	return newFixture(t, database)
}

// onMariaDB makes a database of its own on the server in CONTRIBUTION_TEST_DSN,
// such as root:pw@tcp(127.0.0.1:3306)/, and drops it afterwards. SQLite has no
// row locks, so it cannot show a lost update.
func onMariaDB(t *testing.T) *fixture {
	t.Helper()
	server := os.Getenv("CONTRIBUTION_TEST_DSN")
	if server == "" {
		t.Skip("CONTRIBUTION_TEST_DSN is not set")
	}
	open := func(name string) *gorm.DB {
		database, err := gorm.Open(mysql.Open(strings.TrimSuffix(server, "/")+"/"+name+"?charset=utf8mb4&parseTime=True&loc=UTC"), quiet)
		require.NoError(t, err)
		sqlDB, err := database.DB()
		require.NoError(t, err)
		sqlDB.SetMaxOpenConns(30)
		t.Cleanup(func() { sqlDB.Close() })
		return database
	}
	random := make([]byte, 6)
	_, err := rand.Read(random)
	require.NoError(t, err)
	admin, name := open(""), "contribution_test_"+hex.EncodeToString(random)
	require.NoError(t, admin.Exec("CREATE DATABASE "+name+" COLLATE utf8mb4_general_ci").Error)
	t.Cleanup(func() { admin.Exec("DROP DATABASE " + name) })
	return newFixture(t, open(name))
}

func (f *fixture) create(row any) {
	f.Helper()
	require.NoError(f, f.db.Omit(clause.Associations).Create(row).Error)
}

func (f *fixture) name() string { f.n++; return fmt.Sprintf("x%d", f.n) }

// user returns a new judge_profile id.
func (f *fixture) user() uint {
	f.Helper()
	u := models.AuthUser{Username: f.name(), IsActive: true}
	f.create(&u)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	f.create(&p)
	require.NotEqual(f, p.ID, u.ID)
	return p.ID
}

func (f *fixture) comment(author uint, score int, hidden bool) models.Comment {
	f.Helper()
	c := models.Comment{AuthorID: author, Score: score, Hidden: hidden, Time: time.Now().UTC(), Page: "p:x", Body: "x"}
	f.create(&c)
	return c
}

func (f *fixture) post(score int, change func(*models.BlogPost), authors ...uint) models.BlogPost {
	f.Helper()
	p := models.BlogPost{Title: "x", Slug: f.name(), Score: score, Visible: true, PublishOn: time.Now().UTC().Add(-time.Hour)}
	if change != nil {
		change(&p)
	}
	f.create(&p)
	for _, id := range authors {
		require.NoError(f, f.db.Exec("INSERT INTO judge_blogpost_authors (blogpost_id, profile_id) VALUES (?, ?)", p.ID, id).Error)
	}
	return p
}

func (f *fixture) ticket(user uint, contributive bool) models.Ticket {
	f.Helper()
	t := models.Ticket{Title: "x", UserID: user, Time: time.Now().UTC(), IsContributive: contributive}
	f.create(&t)
	return t
}

func (f *fixture) problem(suggester *uint, public, orgOnly bool) models.Problem {
	f.Helper()
	p := models.Problem{Code: f.name(), Name: "x", SuggesterID: suggester, IsPublic: public, IsOrganizationPrivate: orgOnly}
	f.create(&p)
	return p
}

func (f *fixture) config(value string) {
	f.Helper()
	require.NoError(f, f.db.Where("`key` = ?", ValuesKey).Delete(&models.MiscConfig{}).Error)
	f.create(&models.MiscConfig{Key: ValuesKey, Value: value})
}

func (f *fixture) setStored(id uint, points int) {
	f.Helper()
	require.NoError(f, f.db.Model(&models.Profile{}).Where("id = ?", id).UpdateColumn("contribution_points", points).Error)
}

func (f *fixture) stored(id uint) int {
	f.Helper()
	var p models.Profile
	require.NoError(f, f.db.Select("id", "contribution_points").First(&p, id).Error)
	return p.ContributionPoints
}

// give puts a profile in a role, such as give("problem", "authors", p.ID, user).
func (f *fixture) give(kind, role string, item uint, users ...uint) {
	f.Helper()
	for _, id := range users {
		require.NoError(f, f.db.Exec("INSERT INTO judge_"+kind+"_"+role+" ("+kind+"_id, profile_id) VALUES (?, ?)", item, id).Error)
	}
}

// contest is over and open to everyone unless change says otherwise.
func (f *fixture) contest(change func(*models.Contest)) models.Contest {
	f.Helper()
	c := models.Contest{Key: f.name(), Name: "x", IsVisible: true,
		StartTime: time.Now().UTC().Add(-3 * time.Hour), EndTime: time.Now().UTC().Add(-time.Hour)}
	if change != nil {
		change(&c)
	}
	f.create(&c)
	return c
}

func (f *fixture) editorial(problem uint, change func(*models.Solution), authors ...uint) {
	f.Helper()
	s := models.Solution{ProblemID: problem, IsPublic: true, Content: "x"}
	if change != nil {
		change(&s)
	}
	f.create(&s)
	f.give("solution", "authors", s.ID, authors...)
}
