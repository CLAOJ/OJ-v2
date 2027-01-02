package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/storage"
	"github.com/hibiken/asynq"
)

// TypeOldPDF deletes a statement that a problem no longer uses.
const TypeOldPDF = "pdf:old"

// oldPDFDelay is longer than a signed link to the file lives.
const oldPDFDelay = 10 * time.Minute

type oldPDFPayload struct {
	ProblemID uint   `json:"problem_id"`
	Code      string `json:"code"` // when the file was replaced
	File      string `json:"file"`
}

// DropOldPDF deletes the file of a statement in ten minutes: a reader may have just
// asked for it. Files from the old site stay, as it may still name them. Without Redis
// the file stays too, which harms nobody.
func DropOldPDF(problemID uint, code, file string) {
	if Client == nil || file == "" || strings.HasPrefix(file, "/") || !storage.ValidPDFURL(file) {
		return
	}
	raw, err := json.Marshal(oldPDFPayload{problemID, code, file})
	if err == nil {
		_, err = Client.Enqueue(asynq.NewTask(TypeOldPDF, raw), asynq.Queue("low"), asynq.MaxRetry(5), asynq.ProcessIn(oldPDFDelay))
	}
	if err != nil {
		log.Printf("old statement %s of problem %s stays: %v", file, code, err)
	}
}

// HandleOldPDFTask deletes the file unless a problem uses it by now.
func HandleOldPDFTask(ctx context.Context, t *asynq.Task) error {
	var p oldPDFPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("%w: %w", asynq.SkipRetry, err)
	}
	codes := []string{p.Code}
	var now []string
	if err := db.DB.Model(&models.Problem{}).Where("id = ?", p.ProblemID).Pluck("code", &now).Error; err != nil {
		return err
	}
	if len(now) > 0 && now[0] != p.Code {
		codes = append(codes, now[0]) // renamed meanwhile, and its folder with it
	}
	for _, code := range codes {
		if code == "" || strings.HasPrefix(code, ".") || filepath.Base(code) != code {
			return fmt.Errorf("%w: bad problem code %q", asynq.SkipRetry, code)
		}
		var used int64
		if err := db.DB.Model(&models.Problem{}).Where("code = ? AND pdf_url = ?", code, p.File).Count(&used).Error; err != nil {
			return err
		}
		if used > 0 {
			continue
		}
		if err := os.Remove(filepath.Join("data", "problems", code, p.File)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := storage.DeletePDF(ctx, storage.PDFKey(p.File, code)); err != nil {
			return err
		}
	}
	return nil
}
