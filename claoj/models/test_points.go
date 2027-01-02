package models

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"
)

const testPointsType = `SELECT COALESCE(MAX(data_type), '') FROM information_schema.columns
	WHERE table_schema = DATABASE() AND table_name = 'judge_problemtestcase' AND column_name = 'points'`

// WidenTestPoints lets a test be worth a decimal number of points: the v1 column
// holds whole numbers only. It is the one Django-era column v2 alters (see
// specs/019-polygon-import/plan.md). Once done it only reads the type, and servers
// that start together wait for the first. SQLite keeps decimals in any column.
func WidenTestPoints(ctx context.Context, db *gorm.DB) (err error) {
	if db.Dialector.Name() != "mysql" {
		return nil
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	// The lock and the setting belong to one connection.
	conn, err := pool.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// done also when there is no such table: nothing here makes it with whole numbers.
	done := func() (bool, error) {
		var kind string
		err := conn.QueryRowContext(ctx, testPointsType).Scan(&kind)
		return kind == "double" || kind == "", err
	}
	if ok, err := done(); ok || err != nil {
		return err
	}

	const lock = "'claoj_widen_test_points'"
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK("+lock+", 60)").Scan(&got); err != nil {
		return err
	}
	if got.Int64 != 1 {
		return errors.New("another server has been changing the points of tests for a minute")
	}
	defer func() {
		_, free := conn.ExecContext(context.WithoutCancel(ctx), "DO RELEASE_LOCK("+lock+")")
		_, reset := conn.ExecContext(context.WithoutCancel(ctx), "SET SESSION lock_wait_timeout = DEFAULT")
		err = errors.Join(err, free, reset)
	}()
	if ok, err := done(); ok || err != nil {
		return err
	}
	// A long reader must not make the whole site wait behind this.
	if _, err := conn.ExecContext(ctx, "SET SESSION lock_wait_timeout = 30"); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "ALTER TABLE judge_problemtestcase MODIFY points DOUBLE NULL"); err != nil {
		return err
	}
	if ok, err := done(); err != nil {
		return err
	} else if !ok {
		return errors.New("judge_problemtestcase.points still holds whole numbers only")
	}
	return nil
}
