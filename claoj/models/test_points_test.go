package models

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// The server in EXAM_TEST_DSN, such as root:pw@tcp(127.0.0.1:3306)/, gets a
// database of its own, dropped afterwards.
func TestWidenTestPointsOnMariaDB(t *testing.T) {
	server := os.Getenv("EXAM_TEST_DSN")
	if server == "" {
		t.Skip("EXAM_TEST_DSN is not set")
	}
	open := func(name string) *gorm.DB {
		database, err := gorm.Open(mysql.Open(strings.TrimSuffix(server, "/")+"/"+name+"?charset=utf8mb4&parseTime=True"),
			&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		require.NoError(t, err)
		sqlDB, err := database.DB()
		require.NoError(t, err)
		t.Cleanup(func() { sqlDB.Close() })
		return database
	}
	random := make([]byte, 6)
	_, _ = rand.Read(random)
	admin, name := open(""), "test_points_"+hex.EncodeToString(random)
	require.NoError(t, admin.Exec("CREATE DATABASE "+name).Error)
	t.Cleanup(func() { admin.Exec("DROP DATABASE " + name) })
	database, ctx := open(name), context.Background()

	require.NoError(t, WidenTestPoints(ctx, database), "no table yet")
	require.NoError(t, database.Exec("CREATE TABLE judge_problemtestcase (id INT PRIMARY KEY AUTO_INCREMENT, points INT NULL) AS SELECT 1 AS id").Error)
	require.NoError(t, database.Exec("ALTER TABLE judge_problemtestcase MODIFY points BIGINT NULL").Error)
	require.NoError(t, database.Exec("INSERT INTO judge_problemtestcase (points) VALUES (0), (5), (123456789012), (-1)").Error)

	// Two servers of a release start together.
	servers := make(chan error, 2)
	for range cap(servers) {
		go func() { servers <- WidenTestPoints(ctx, database) }()
	}
	for range cap(servers) {
		require.NoError(t, <-servers)
	}
	require.NoError(t, WidenTestPoints(ctx, database), "a second start")
	require.NoError(t, database.Exec("INSERT INTO judge_problemtestcase (points) VALUES (2.5)").Error)

	var points []string
	require.NoError(t, database.Raw("SELECT COALESCE(FORMAT(points, 1, 'en_US'), 'none') FROM judge_problemtestcase ORDER BY id").Scan(&points).Error)
	assert.Equal(t, []string{"none", "0.0", "5.0", "123,456,789,012.0", "-1.0", "2.5"}, points)

	// A failure is told, so the server does not start.
	require.NoError(t, database.Exec("ALTER TABLE judge_problemtestcase MODIFY points BIGINT NULL").Error)
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	assert.Error(t, WidenTestPoints(stopped, database))
	require.NoError(t, database.Exec("RENAME TABLE judge_problemtestcase TO real_table").Error)
	require.NoError(t, database.Exec("CREATE VIEW judge_problemtestcase AS SELECT * FROM real_table").Error)
	assert.Error(t, WidenTestPoints(ctx, database), "a column that cannot be changed")
}

func TestWidenTestPointsOnSQLite(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	assert.NoError(t, WidenTestPoints(context.Background(), database))
}
