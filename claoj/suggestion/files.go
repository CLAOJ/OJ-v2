package suggestion

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
	"gorm.io/gorm"
)

// Kinds of a SuggestionFile.
const (
	FilePDF     = "pdf"
	FileArchive = "archive" // tests, or a Polygon package
	FileProof   = "proof"   // photo
)

// MaxBytes is the size limit of each kind.
var MaxBytes = map[string]int64{FilePDF: 20 << 20, FileArchive: 256 << 20, FileProof: 5 << 20}

// MaxPersonBytes limits all files of one person's undecided suggestions.
const MaxPersonBytes = int64(1) << 30

const (
	keepUnused   = 24 * time.Hour
	keepProof    = 30 * 24 * time.Hour
	keepDeclined = 90 * 24 * time.Hour
)

var fileIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

func root() string { return filepath.Join("data", "suggestions") }

// Path is where the file is stored. The id must come from the table.
func Path(id string) string { return filepath.Join(root(), id) }

// contentTypes are the types http.DetectContentType gives the allowed files.
var contentTypes = map[string][]string{
	FilePDF:     {"application/pdf"},
	FileArchive: {"application/zip"},
	FileProof:   {"image/jpeg", "image/png", "image/webp"},
}

// ContentType is the type of a stored file, by its content.
func ContentType(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	return http.DetectContentType(head[:n]), nil
}

// Store checks an upload by its content and moves it from the path source into
// the store, for its owner to name in a suggestion.
func Store(database *gorm.DB, ownerID uint, kind, name, source string) (*models.SuggestionFile, error) {
	limit, known := MaxBytes[kind]
	if !known {
		return nil, refuse("", "invalid", "unknown kind of file")
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, err
	}
	if info.Size() > limit {
		return nil, &Refusal{Code: "file_too_big", Text: fmt.Sprintf("the file is larger than %d MB", limit>>20), Args: map[string]any{"max": limit >> 20}}
	}
	mime, err := ContentType(source)
	if err != nil {
		return nil, err
	}
	allowed := false
	for _, t := range contentTypes[kind] {
		allowed = allowed || t == mime
	}
	if !allowed {
		return nil, refuse("", "bad_file_"+kind, "this file is not of the expected type")
	}
	if kind == FilePDF {
		if whole, err := endsLikePDF(source); err != nil {
			return nil, err
		} else if !whole {
			return nil, refuse("", "bad_file_pdf", "this PDF is broken or cut off")
		}
	}
	row := models.SuggestionFile{OwnerID: ownerID, Kind: kind, Name: cleanName(name), Size: info.Size(), CreatedAt: time.Now(), Report: "{}"}
	if kind == FileArchive {
		report, err := readReport(source)
		var bad *polygon.Refusal
		if errors.As(err, &bad) {
			return nil, refuse("", "bad_file_archive", "this zip cannot be read")
		}
		if err != nil {
			return nil, err
		}
		row.Report = JSON(report)
	}
	if row.SHA256, err = hashFile(source); err != nil {
		return nil, err
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	row.ID = hex.EncodeToString(random)
	if err := os.MkdirAll(root(), 0o700); err != nil {
		return nil, err
	}
	if err := os.Rename(source, Path(row.ID)); err != nil {
		return nil, err
	}
	err = database.Transaction(func(tx *gorm.DB) error {
		if err := LockPerson(tx, ownerID); err != nil {
			return err
		}
		var used int64
		if err := tx.Model(&models.SuggestionFile{}).Where("owner_id = ? AND (suggestion_id IS NULL OR suggestion_id IN (?))", ownerID,
			tx.Model(&models.Suggestion{}).Select("id").Where("author_id = ? AND state IN ?", ownerID, append([]string{models.SuggestionChanges}, waitingStates...))).
			Select("COALESCE(SUM(size), 0)").Scan(&used).Error; err != nil {
			return err
		}
		if used+row.Size > MaxPersonBytes {
			return &Refusal{Code: "storage_full", Text: "the files of your waiting suggestions take too much space; use a link instead", Args: map[string]any{"max": MaxPersonBytes >> 30}}
		}
		return tx.Create(&row).Error
	})
	if err != nil {
		os.Remove(Path(row.ID))
		return nil, err
	}
	return &row, nil
}

// endsLikePDF finds the mark at the end of a PDF, which a file that was cut off or
// only starts like one does not have. The content is not unpacked here: that takes
// far more memory than the file, and a reviewer is told when it cannot be read.
func endsLikePDF(file string) (bool, error) {
	f, err := os.Open(file)
	if err != nil {
		return false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	tail, err := io.ReadAll(io.NewSectionReader(f, max(0, info.Size()-4096), 4096))
	return bytes.Contains(tail, []byte("%%EOF")), err
}

func hashFile(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// cleanName keeps a file name for display and download.
func cleanName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f || r == '"' || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(name, ""))
	if runes := []rune(name); len(runes) > 150 {
		name = string(runes[len(runes)-150:]) // the end has the extension
	}
	if name == "" || name == "." || name == "/" {
		return "file"
	}
	return name
}

// Attach gives the files a saved suggestion names to it, and lets go of those it
// no longer names. Each must be the author's own, of the right kind, and in no
// other suggestion.
func Attach(tx *gorm.DB, s *models.Suggestion, content *Content) error {
	wanted := content.Files()
	ids := make([]string, 0, len(wanted))
	for id := range wanted {
		if !fileIDRe.MatchString(id) {
			return refuse("", "file_gone", "a file is no longer there; choose it again")
		}
		ids = append(ids, id)
	}
	var files []models.SuggestionFile
	if len(ids) > 0 {
		if err := tx.Where("id IN ? AND owner_id = ? AND (suggestion_id IS NULL OR suggestion_id = ?)", ids, s.AuthorID, s.ID).Find(&files).Error; err != nil {
			return err
		}
	}
	if len(files) != len(ids) {
		return refuse("", "file_gone", "a file is no longer there; choose it again")
	}
	for _, f := range files {
		if f.Kind != wanted[f.ID] {
			return refuse("", "file_gone", "a file is in the wrong place; choose it again")
		}
		if f.Kind == FileProof {
			continue
		}
		// The same file in another waiting suggestion is most likely the same suggestion.
		var other []uint
		if err := tx.Model(&models.SuggestionFile{}).Joins("JOIN suggestion s ON s.id = suggestion_file.suggestion_id").
			Where("suggestion_file.owner_id = ? AND suggestion_file.sha256 = ? AND s.id <> ? AND s.state IN ?", s.AuthorID, f.SHA256, s.ID, waitingStates).
			Limit(1).Pluck("s.id", &other).Error; err != nil {
			return err
		}
		if len(other) > 0 {
			return &Refusal{Code: "duplicate", Text: "you already sent this file in a suggestion that is still waiting",
				Args: map[string]any{"id": other[0], "file": f.Name}}
		}
	}
	if err := Release(tx, s.ID, ids); err != nil || len(ids) == 0 {
		return err
	}
	return tx.Model(&models.SuggestionFile{}).Where("id IN ?", ids).Update("suggestion_id", s.ID).Error
}

// Release lets go of the files of a suggestion but those to keep. They count as
// unused from then on, for the space of their owner and for the clean-up.
func Release(tx *gorm.DB, suggestionID uint, keep []string) error {
	free := tx.Model(&models.SuggestionFile{}).Where("suggestion_id = ?", suggestionID)
	if len(keep) > 0 {
		free = free.Where("id NOT IN ?", keep)
	}
	return free.Update("suggestion_id", nil).Error
}

// CleanFiles deletes files whose time is over: unused ones after a day, proofs 30
// days after the decision, and the rest 90 days after declining. Withdrawing releases them at once.
func CleanFiles(database *gorm.DB, now time.Time) error {
	decided := func(states []string, before time.Time) *gorm.DB {
		return database.Model(&models.Suggestion{}).Select("id").Where("state IN ? AND decided_at < ?", states, before)
	}
	dropped := []string{models.SuggestionDeclined, models.SuggestionWithdrawn}
	var files []models.SuggestionFile
	if err := database.Select("id", "suggestion_id", "kind").
		Where("suggestion_id IS NULL AND created_at < ?", now.Add(-keepUnused)).
		Or("kind = ? AND suggestion_id IN (?)", FileProof, decided(append([]string{models.SuggestionAccepted}, dropped...), now.Add(-keepProof))).
		Or("suggestion_id IN (?)", decided(dropped, now.Add(-keepDeclined))).
		Find(&files).Error; err != nil {
		return err
	}
	for _, f := range files {
		// The row first, and only as it was read: a suggestion may be naming an
		// unused file right now.
		gone := database.Where("id = ?", f.ID)
		if f.SuggestionID == nil {
			gone = gone.Where("suggestion_id IS NULL")
		}
		res := gone.Delete(&models.SuggestionFile{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue
		}
		if err := os.Remove(Path(f.ID)); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("suggestion: file %s stays on disk: %v", f.ID, err)
		}
		if f.SuggestionID != nil {
			if err := database.Model(&models.Suggestion{}).Where("id = ?", *f.SuggestionID).UpdateColumn("files_deleted_at", now).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// RunCleanLoop runs CleanFiles. Several replicas may run it at once.
func RunCleanLoop(ctx context.Context, database *gorm.DB, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := CleanFiles(database, time.Now()); err != nil {
			log.Printf("suggestion: clean files: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
