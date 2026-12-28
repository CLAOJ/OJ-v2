// Command contribution-report lists the users whose contribution points a
// recalculation would change, as CSV, largest change first. It only reads:
//
//	cd claoj && go run ./cmd/contribution-report -dsn "user:pw@tcp(127.0.0.1:3306)/claoj" > report.csv
package main

import (
	"cmp"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"

	"github.com/CLAOJ/claoj/contribution"
	gomysql "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := flag.String("dsn", "", `MySQL DSN, e.g. "user:pw@tcp(127.0.0.1:3306)/claoj"`)
	flag.Parse()
	if *dsn == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dsn, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "contribution-report:", err)
		os.Exit(1)
	}
}

func run(dsn string, out io.Writer) error {
	cfg, err := gomysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("bad -dsn: %w", err)
	}
	cfg.ParseTime = true
	database, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{})
	if err != nil {
		return err
	}
	return report(database, out)
}

func report(database *gorm.DB, out io.Writer) error {
	rows, err := contribution.Differences(database)
	if err != nil {
		return err
	}
	change := func(d contribution.Difference) int { return max(d.New-d.Stored, d.Stored-d.New) }
	slices.SortStableFunc(rows, func(a, b contribution.Difference) int { return cmp.Compare(change(b), change(a)) })

	var users []struct {
		ID       uint
		Username string
	}
	if err := database.Table("judge_profile p").Joins("JOIN auth_user u ON u.id = p.user_id").
		Select("p.id, u.username").Scan(&users).Error; err != nil {
		return err
	}
	names := make(map[uint]string, len(users))
	for _, u := range users {
		names[u.ID] = u.Username
	}

	w := csv.NewWriter(out)
	w.Write([]string{"username", "stored", "new", "difference"})
	for _, d := range rows {
		w.Write([]string{names[d.ProfileID], strconv.Itoa(d.Stored), strconv.Itoa(d.New), strconv.Itoa(d.New - d.Stored)})
	}
	w.Flush()
	return w.Error()
}
