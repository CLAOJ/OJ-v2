package admin

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/relations"
	"github.com/gin-gonic/gin"
)

// polygonPlaces limits the packages unpacked at once, which each take disk and memory.
var polygonPlaces = make(chan struct{}, 2)

var errBusy = errors.New("other packages are being imported right now, try again in a minute")

type polygonUploadInput struct {
	UploadID string `json:"upload_id"`
	Chunks   int    `json:"chunks"`
}

type polygonPreviewSubtask struct {
	Points float64 `json:"points"`
	Tests  int     `json:"tests"`
	Needs  []int   `json:"needs"`
}

// polygonSingleTests sums up the tests that stand on their own. Each is what one of them
// is worth, or null when they differ.
type polygonSingleTests struct {
	Count  int      `json:"count"`
	Points float64  `json:"points"`
	Each   *float64 `json:"each"`
}

// previewEntries splits what gives points into subtasks and the other tests.
func previewEntries(entries []polygon.Entry) (single polygonSingleTests, subtasks []polygonPreviewSubtask) {
	subtasks = []polygonPreviewSubtask{}
	same := true
	for _, entry := range entries {
		if !entry.Single {
			subtasks = append(subtasks, polygonPreviewSubtask{Points: entry.Points, Tests: len(entry.Tests), Needs: entry.Needs})
			continue
		}
		if single.Count == 0 {
			single.Each = &entry.Points
		}
		same = same && *single.Each == entry.Points
		single.Count++
		single.Points += entry.Points
	}
	single.Points = math.Round(single.Points*1e9) / 1e9
	if !same {
		single.Each = nil
	}
	return single, subtasks
}

// polygonOwner holds a "~", which no problem code can, so an import's slices never
// mix with those of a problem's test data.
func polygonOwner(c *gin.Context) string {
	return fmt.Sprintf("polygon~%d", c.GetUint("user_id"))
}

// AdminPolygonChunk stores one slice of a package, like AdminProblemDataChunk.
func AdminPolygonChunk(c *gin.Context) {
	saveChunk(c, polygonOwner(c))
}

// AdminPolygonPreview shows what an import of the uploaded package would make.
func AdminPolygonPreview(c *gin.Context) {
	var input polygonUploadInput
	if err := c.ShouldBindJSON(&input); err != nil {
		polygonRefuse(c, http.StatusBadRequest, "bad_options", "the request cannot be read", nil)
		return
	}
	err := withPolygonPackage(c, input, func(dir string, pkg *polygon.Package) error {
		plan, err := pkg.Plan()
		if err != nil {
			return err
		}
		// The code is not chosen yet: the shortest one refuses only a name no code can save.
		if _, err := packageGrading("x", pkg); err != nil {
			return err
		}
		st, err := openStatement(dir, pkg)
		if err != nil {
			return err
		}
		if st.pdf != nil {
			st.pdf.Close()
		}
		single, subtasks := previewEntries(plan.Entries)
		checker := "standard"
		if pkg.Interactor != "" && pkg.Checker != "" {
			checker = "interactive_testlib"
		} else if pkg.Interactor != "" {
			checker = "interactive"
		} else if pkg.Checker != "" {
			checker = "testlib"
		}
		kind := "none"
		statement, ok := pkg.Statement()
		if ok {
			kind = "latex"
			if statement.PDF {
				kind = "pdf"
			}
		}
		seconds, kilobytes := float64(pkg.TimeLimitMS)/1000, (pkg.MemoryLimitBytes+1023)/1024
		c.JSON(http.StatusOK, gin.H{
			"short_name":   pkg.ShortName,
			"name":         polygonName(pkg.Names),
			"time_limit":   seconds,
			"memory_limit": kilobytes,
			"limits_ok": gin.H{"time": problem.CheckTimeLimit(seconds) == nil,
				"memory": problem.CheckMemoryLimit(kilobytes) == nil},
			"tests":          len(pkg.Tests),
			"single_tests":   single,
			"subtasks":       subtasks,
			"choose_scoring": plan.Choose,
			"checker":        checker,
			"statement":      gin.H{"kind": kind, "language": statement.Language},
			"notes":          append(append(append([]polygon.Message{}, pkg.Notes...), plan.Notes...), st.notes...),
		})
		return nil
	})
	if err != nil {
		polygonError(c, err)
	}
}

// AdminPolygonImport makes a hidden problem out of the uploaded package.
func AdminPolygonImport(c *gin.Context) {
	var input struct {
		polygonUploadInput
		Code           string   `json:"code"`
		Name           string   `json:"name"`
		Points         float64  `json:"points"`
		GroupID        uint     `json:"group_id"`
		AllowedLangIDs []uint   `json:"allowed_lang_ids"`
		Partial        *bool    `json:"partial"`
		TimeLimit      *float64 `json:"time_limit"`   // seconds
		MemoryLimit    *uint    `json:"memory_limit"` // KB
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		polygonRefuse(c, http.StatusBadRequest, "bad_options", "the request cannot be read", nil)
		return
	}
	// Not auth.CurrentProfileID, which hides a database error. No profile is id 0.
	var author models.Profile
	if err := db.DB.Select("id").Where("user_id = ?", c.GetUint("user_id")).Limit(1).Find(&author).Error; err != nil {
		polygonError(c, err)
		return
	}
	var notes []polygon.Message
	err := withPolygonPackage(c, input.polygonUploadInput, func(dir string, pkg *polygon.Package) (err error) {
		notes, err = importPolygon(c.Request.Context(), dir, pkg, importOptions{
			Code:           input.Code,
			Name:           input.Name,
			Points:         input.Points,
			GroupID:        input.GroupID,
			AllowedLangIDs: input.AllowedLangIDs,
			AuthorID:       author.ID,
			Partial:        input.Partial,
			TimeLimit:      input.TimeLimit,
			MemoryLimit:    input.MemoryLimit,
		})
		return err
	})
	if err != nil {
		polygonError(c, err)
		return
	}
	if err := os.RemoveAll(chunkDir(polygonOwner(c), input.UploadID)); err != nil {
		log.Printf("polygon import %s: the upload stays: %v", input.Code, err)
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "problem": gin.H{"code": input.Code}, "notes": notes})
}

// TakePlace takes one of the places for unpacking archives, without waiting.
func TakePlace() (leave func(), err error) {
	select {
	case polygonPlaces <- struct{}{}:
		return func() { <-polygonPlaces }, nil
	default:
		return nil, errBusy
	}
}

// withPolygonPackage unpacks the caller's upload for as long as use runs. It does not
// wait for a place, and a caller who has left stops it between two steps.
func withPolygonPackage(c *gin.Context, input polygonUploadInput, use func(dir string, pkg *polygon.Package) error) error {
	leave, err := TakePlace()
	if err != nil {
		return err
	}
	defer leave()
	ctx := c.Request.Context()
	zipPath, err := joinChunks(polygonOwner(c), input.UploadID, input.Chunks)
	if err != nil {
		return err
	}
	tmp := filepath.Dir(zipPath)
	defer os.RemoveAll(tmp)
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Join(tmp, "package")
	if err := polygon.Unpack(ctx, zipPath, dir); err != nil {
		return err
	}
	if err := os.Remove(zipPath); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	pkg, err := polygon.Read(dir)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return use(dir, pkg)
}

// polygonName prefers the languages Package.Statement prefers.
func polygonName(names map[string]string) string {
	for _, language := range append([]string{"vietnamese", "english"}, slices.Sorted(maps.Keys(names))...) {
		if names[language] != "" {
			return names[language]
		}
	}
	return ""
}

func polygonRefuse(c *gin.Context, status int, code, text string, args map[string]string) {
	if args == nil {
		args = map[string]string{}
	}
	c.JSON(status, gin.H{"error": text, "code": code, "args": args})
}

func polygonError(c *gin.Context, err error) {
	if status, code, text, args := DraftRefusal(err); code != "" {
		polygonRefuse(c, status, code, text, args)
		return
	}
	log.Printf("polygon import: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "the package could not be imported, try again later"})
}

// DraftRefusal is how to answer an error of a problem draft that the caller can do
// something about. code is empty for any other error.
func DraftRefusal(err error) (status int, code, text string, args map[string]string) {
	var refusal *polygon.Refusal
	switch {
	case errors.As(err, &refusal):
		return http.StatusBadRequest, refusal.Code, refusal.Text, refusal.Args
	case errors.Is(err, errBusy):
		return http.StatusServiceUnavailable, "busy", err.Error(), nil
	case errors.Is(err, errUploadMissing):
		return http.StatusBadRequest, "upload_missing", err.Error(), nil
	case errors.Is(err, errCodeTaken):
		return http.StatusConflict, "code_taken", err.Error(), nil
	case errors.Is(err, errFilesExist):
		return http.StatusConflict, "files_exist", err.Error(), nil
	case errors.Is(err, errBadCode):
		return http.StatusBadRequest, "bad_code", err.Error(), nil
	case errors.Is(err, errNoLanguage):
		return http.StatusBadRequest, "no_language", err.Error(), nil
	case errors.Is(err, problem.ErrInvalidLimits):
		return http.StatusBadRequest, "bad_limits", "the limits must be 0.001 to 60 seconds and at least 1 MB, and the points not negative", nil
	case errors.Is(err, errBadOptions), errors.Is(err, problem.ErrInvalidGroup), errors.Is(err, relations.ErrUnknownID):
		return http.StatusBadRequest, "bad_options", errBadOptions.Error(), nil
	}
	return 0, "", "", nil
}
