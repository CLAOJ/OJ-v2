package jobs

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestOldPDF(t *testing.T) {
	t.Chdir(t.TempDir())
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.Problem{}))
	db.DB = database
	add := func(code, pdf string) uint {
		p := models.Problem{Code: code, Name: code, PdfURL: pdf}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		return p.ID
	}
	file := func(code, name string) string {
		path := filepath.Join("data", "problems", code, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, nil, 0o644))
		return path
	}
	run := func(id uint, code, name string) error {
		raw, _ := json.Marshal(oldPDFPayload{id, code, name})
		return HandleOldPDFTask(context.Background(), asynq.NewTask(TypeOldPDF, raw))
	}

	p := add("sum", "new.pdf")
	old, now := file("sum", "old.pdf"), file("sum", "new.pdf")
	require.NoError(t, run(p, "sum", "old.pdf"))
	require.NoFileExists(t, old)
	require.NoError(t, run(p, "sum", "new.pdf"))
	require.FileExists(t, now, "the problem uses it again")
	require.NoError(t, run(p, "sum", "old.pdf"), "gone already")

	renamed := add("later", "")
	moved := file("later", "old.pdf")
	require.NoError(t, run(renamed, "before", "old.pdf"))
	require.NoFileExists(t, moved)
	require.ErrorIs(t, run(p, "../x", "old.pdf"), asynq.SkipRetry)

	redis := asynq.RedisClientOpt{Addr: miniredis.RunT(t).Addr()}
	oldClient := Client
	Client = asynq.NewClient(redis)
	t.Cleanup(func() { Client = oldClient })
	for _, name := range []string{"", "/pdf/v1.pdf", "../x", "statement.pdf"} {
		DropOldPDF(p, "sum", name)
	}
	waiting, err := asynq.NewInspector(redis).ListScheduledTasks("low")
	require.NoError(t, err)
	require.Len(t, waiting, 1, "only a file of this site")
}
