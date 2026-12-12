// Command recompute-problem-stats backfills judge_problem.user_count and
// judge_problem.ac_rate for every problem, the values the judge path now keeps
// up to date (scoring.UpdateProblemStats). One-off maintenance job:
//
//	cd claoj && go run ./cmd/recompute-problem-stats -dsn "root@tcp(127.0.0.1:3306)/claoj?parseTime=true"
//
// Flags: -dsn (MySQL DSN, required), -verbose (print every problem it touches).
// It writes user_count / ac_rate only; nothing else in the row is touched.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	gomysql "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := flag.String("dsn", "", `MySQL DSN, e.g. root@tcp(127.0.0.1:3306)/claoj?parseTime=true`)
	verbose := flag.Bool("verbose", false, "print one line per problem")
	flag.Parse()
	if *dsn == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dsn, *verbose); err != nil {
		fmt.Fprintln(os.Stderr, "recompute-problem-stats:", err)
		os.Exit(1)
	}
}

func run(dsn string, verbose bool) error {
	cfg, err := gomysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("bad -dsn: %w", err)
	}
	cfg.ParseTime = true
	db, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{})
	if err != nil {
		return err
	}

	var ids []uint
	if err := db.Model(&models.Problem{}).Pluck("id", &ids).Error; err != nil {
		return err
	}

	changed := 0
	for _, id := range ids {
		var before models.Problem
		if err := db.Select("id", "code", "user_count", "ac_rate").First(&before, id).Error; err != nil {
			return fmt.Errorf("problem %d: %w", id, err)
		}
		if err := scoring.UpdateProblemStats(db, id); err != nil {
			return fmt.Errorf("problem %d: %w", id, err)
		}
		var after models.Problem
		if err := db.Select("id", "user_count", "ac_rate").First(&after, id).Error; err != nil {
			return fmt.Errorf("problem %d: %w", id, err)
		}
		if before.UserCount != after.UserCount || before.AcRate != after.AcRate {
			changed++
			if verbose {
				fmt.Printf("problem %d (%s): user_count %d -> %d, ac_rate %.2f -> %.2f\n",
					id, before.Code, before.UserCount, after.UserCount, before.AcRate, after.AcRate)
			}
		}
	}

	fmt.Printf("recomputed %d problems, %d rows changed\n", len(ids), changed)
	return nil
}