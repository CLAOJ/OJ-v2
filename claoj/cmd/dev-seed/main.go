// Command dev-seed fills an empty LOCAL database with the schema and mock data
// for testing (docs/local-testing.md). scripts/dev.sh runs it.
//
// It breaks the rule that v2 never creates a Django-era table, which is why it
// refuses every database that is not named claoj_dev on this machine.
//
// Flags: -reset (drop the database first and start over).
package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"slices"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	gomysql "github.com/go-sql-driver/mysql"
)

const (
	devDatabase = "claoj_dev"
	// doneKey is written last, so a run that failed half-way is noticed.
	doneKey = "dev_seed_done"
)

func main() {
	reset := flag.Bool("reset", false, "drop the local database and start over")
	flag.Parse()
	log.SetFlags(0)
	config.Load()
	if err := run(config.C.Database.DSN, *reset); err != nil {
		log.Fatalf("dev-seed: %v", err)
	}
}

func run(dsn string, reset bool) error {
	if err := checkLocal(dsn); err != nil {
		return err
	}
	if reset {
		if err := recreate(dsn); err != nil {
			return err
		}
	}

	db.Connect()
	tables, err := db.DB.Migrator().GetTables()
	if err != nil {
		return err
	}
	if len(tables) > 0 {
		var done int64
		if slices.Contains(tables, models.MiscConfig{}.TableName()) {
			if err := db.DB.Model(&models.MiscConfig{}).Where("`key` = ?", doneKey).Count(&done).Error; err != nil {
				return err
			}
		}
		if done == 0 {
			return errors.New("the database is not empty and was not filled by a finished dev-seed; run scripts/dev.sh reset")
		}
		log.Print("dev-seed: already seeded, nothing to do")
		return nil
	}

	if err := createSchema(dsn); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	if err := seed(db.DB); err != nil {
		return fmt.Errorf("mock data: %w", err)
	}
	return db.DB.Create(&models.MiscConfig{Key: doneKey, Value: "1"}).Error
}

// checkLocal accepts only the local testing database.
func checkLocal(dsn string) error {
	cfg, err := gomysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("bad DATABASE_DSN: %w", err)
	}
	host := cfg.Addr
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			host = host[:i]
			break
		}
	}
	// "db" is the compose service.
	if cfg.Net != "tcp" || !slices.Contains([]string{"db", "localhost", "127.0.0.1", "[::1]"}, host) || cfg.DBName != devDatabase {
		return fmt.Errorf("refusing database %q on %q: only %s on this machine", cfg.DBName, cfg.Addr, devDatabase)
	}
	return nil
}

func recreate(dsn string) error {
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer conn.Close()
	// DMOJ's collation. It is also the connection's: comparing a CAST with a
	// utf8mb4_unicode_ci column fails with "illegal mix of collations".
	for _, q := range []string{
		"DROP DATABASE IF EXISTS " + devDatabase,
		"CREATE DATABASE " + devDatabase + " CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
	} {
		if _, err := conn.Exec(q); err != nil {
			return err
		}
	}
	return nil
}
