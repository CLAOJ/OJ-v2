package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// runtimeSQL is relative to claoj/, where every command in the docs runs.
const runtimeSQL = "../scripts/v2_runtime_tables.sql"

// djangoModels are the tables Django's migrations made. The v2-only tables come
// from runtimeSQL and models.MigrateV2Owned, as in production.
var djangoModels = []any{
	&models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthGroup{}, &models.AuthUser{},
	&models.AuthUserGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{},
	&models.FlatPage{}, &models.FlatPageSite{}, &models.Redirect{},
	&models.Language{}, &models.Judge{}, &models.RuntimeVersion{},
	&models.Organization{}, &models.Class{}, &models.Profile{}, &models.OrganizationRequest{}, &models.WebAuthnCredential{},
	&models.ProblemGroup{}, &models.ProblemType{}, &models.License{}, &models.Problem{},
	&models.ProblemTranslation{}, &models.ProblemClarification{}, &models.LanguageLimit{}, &models.Solution{},
	&models.ProblemData{}, &models.ProblemTestCase{},
	&models.ContestTag{}, &models.Contest{}, &models.ContestAnnouncement{}, &models.ContestParticipation{},
	&models.ContestProblem{}, &models.Submission{}, &models.SubmissionSource{}, &models.SubmissionTestCase{},
	&models.ContestSubmission{}, &models.Rating{}, &models.ContestMoss{},
	&models.Comment{}, &models.CommentVote{}, &models.CommentLock{},
	&models.GeneralIssue{}, &models.Ticket{}, &models.TicketMessage{},
	&models.BlogPost{}, &models.BlogVote{}, &models.MiscConfig{}, &models.NavigationBar{},
}

// createSchema builds production's tables as closely as the models allow. Known
// differences: no foreign keys, and only the indexes the models declare.
func createSchema(dsn string) error {
	conn, err := gorm.Open(mysql.Open(dsn+"&multiStatements=true"), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Error),
		DisableForeignKeyConstraintWhenMigrating: true,
		IgnoreRelationshipsWhenMigrating:         true,
	})
	if err != nil {
		return err
	}
	if pool, err := conn.DB(); err == nil {
		defer pool.Close()
	}

	if err := conn.AutoMigrate(djangoModels...); err != nil {
		return err
	}
	if err := createJoinTables(conn); err != nil {
		return err
	}
	if err := dropDefaults(conn); err != nil {
		return err
	}

	script, err := os.ReadFile(runtimeSQL)
	if err != nil {
		return err
	}
	if err := conn.Exec(string(script)).Error; err != nil {
		return fmt.Errorf("%s: %w", runtimeSQL, err)
	}
	return models.MigrateV2Owned(conn)
}

// createJoinTables makes the many2many tables the way Django does, with an id
// and a unique pair, plus the tables only raw SQL knows.
func createJoinTables(conn *gorm.DB) error {
	made := map[string]bool{}
	join := func(table, left, right, extra string) error {
		if made[table] || conn.Migrator().HasTable(table) {
			return nil
		}
		made[table] = true
		return conn.Exec(fmt.Sprintf("CREATE TABLE `%s` (id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY, "+
			"`%s` BIGINT UNSIGNED NOT NULL, `%s` BIGINT UNSIGNED NOT NULL, %sUNIQUE KEY (`%s`, `%s`), KEY (`%s`))", table, left, right, extra, left, right, right)).Error
	}

	// v1's sortedm2m table orders a user's organizations.
	if err := join("judge_profile_organizations", "profile_id", "organization_id", "sort_value INT NOT NULL, "); err != nil {
		return err
	}
	cache := &sync.Map{}
	for _, m := range djangoModels {
		s, err := schema.Parse(m, cache, conn.NamingStrategy)
		if err != nil {
			return err
		}
		for _, rel := range s.Relationships.Many2Many {
			if len(rel.References) != 2 {
				return fmt.Errorf("%s.%s: want 2 join columns", s.Name, rel.Name)
			}
			if err := join(rel.JoinTable.Table, rel.References[0].ForeignKey.DBName, rel.References[1].ForeignKey.DBName, ""); err != nil {
				return err
			}
		}
	}
	for _, table := range []string{"judge_contest_rate_exclude", "judge_contest_view_contest_submissions"} {
		if err := join(table, "contest_id", "profile_id", ""); err != nil {
			return err
		}
	}
	return join("judge_problempointsvote", "problem_id", "voter_id", "points INT NOT NULL, ")
}

// dropDefaults removes the column defaults the models declare: Django keeps
// defaults in Python, so in production an INSERT that leaves out such a column
// fails. It must fail here too.
func dropDefaults(conn *gorm.DB) error {
	var cols []struct{ TableName, ColumnName string }
	if err := conn.Raw(`SELECT table_name AS table_name, column_name AS column_name FROM information_schema.columns
WHERE table_schema = DATABASE() AND column_default IS NOT NULL AND column_default <> 'NULL'`).Scan(&cols).Error; err != nil {
		return err
	}
	for _, c := range cols {
		// v2_runtime_tables.sql gives these two a default.
		if c.TableName == "judge_solution" && (c.ColumnName == "is_official" || c.ColumnName == "language") {
			continue
		}
		if err := conn.Exec(fmt.Sprintf("ALTER TABLE `%s` ALTER COLUMN `%s` DROP DEFAULT", c.TableName, c.ColumnName)).Error; err != nil {
			return err
		}
	}
	return nil
}
