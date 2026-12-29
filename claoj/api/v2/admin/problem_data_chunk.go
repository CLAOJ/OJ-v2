package admin

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/utils"
	"github.com/gin-gonic/gin"
)

// Chunked test-data upload: a big .zip goes up as slices to
// POST .../data/chunk, then the usual type=batch upload names upload_id,
// chunks and filename instead of a file. Each request stays small, so a slow
// path (Cloudflare -> WAF) cannot hit the 100 s proxy timeout on one body.
const (
	maxChunkBytes = 8 << 20
	maxChunks     = 128 // 1 GiB at 8 MiB
)

// What the suggester of a draft may upload: anyone with a cyan rating can become one.
const (
	draftChunks    = 64        // the data page sends 4 MiB in each
	draftZipBytes  = 256 << 20 // as for a suggestion
	draftUploads   = 2         // in progress for one problem
	draftFormBytes = 64 << 20  // tests sent without slices
	draftTestBytes = 512 << 20 // all tests of the problem, unpacked
)

var uploadIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

func chunkRoot() string { return filepath.Join("data", "uploads") }

func chunkDir(code, id string) string { return filepath.Join(chunkRoot(), code+"_"+id) }

// AdminProblemDataChunk stores one slice: form fields upload_id, index, chunk (file).
func AdminProblemDataChunk(c *gin.Context) {
	code := c.Param("code")
	if _, err := GetProblemByCode(code); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}
	if auth.DraftSuggesterOnly(c) {
		SaveChunk(c, code, draftChunks, draftUploads)
		return
	}
	saveChunk(c, code)
}

// saveChunk stores the slice of the request under owner, a problem code or a user.
func saveChunk(c *gin.Context, owner string) { SaveChunk(c, owner, maxChunks, 0) }

// SaveChunk is saveChunk with limits for people the site does not know well: the
// slices of one upload, and the uploads in progress (0 for no limit).
func SaveChunk(c *gin.Context, owner string, slices, uploads int) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxChunkBytes+1<<20)
	id := c.PostForm("upload_id")
	idx, err := strconv.Atoi(c.PostForm("index"))
	if !uploadIDRe.MatchString(id) || err != nil || idx < 0 || idx >= maxChunks {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload_id or index"})
		return
	}
	if idx >= slices {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the file is too large"})
		return
	}
	fh, err := c.FormFile("chunk")
	if err != nil || fh.Size > maxChunkBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chunk missing or larger than 8 MiB"})
		return
	}
	dir := chunkDir(owner, id)
	if uploads > 0 {
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			if open, _ := filepath.Glob(chunkDir(owner, strings.Repeat("[0-9a-f]", 32))); len(open) >= uploads {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many uploads in progress; try again tomorrow or use a link", "code": "too_many_uploads"})
				return
			}
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := c.SaveUploadedFile(fh, filepath.Join(dir, strconv.Itoa(idx))); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	cleanStaleChunks()
	c.JSON(http.StatusOK, gin.H{"received": idx})
}

// archiveFromChunks joins slices 0..chunks-1 and extracts the zip. The slices
// are removed either way; a missing slice means uploading again.
func archiveFromChunks(code, id, chunks, filename string) (*utils.ProblemDataArchive, error) {
	n, err := strconv.Atoi(chunks)
	if !uploadIDRe.MatchString(id) || err != nil || n < 1 || n > maxChunks {
		return nil, errors.New("invalid chunked upload")
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".zip") {
		return nil, errors.New("a chunked upload must be one .zip")
	}
	dir := chunkDir(code, id)
	defer os.RemoveAll(dir)
	var buf bytes.Buffer
	for i := 0; i < n; i++ {
		b, err := os.ReadFile(filepath.Join(dir, strconv.Itoa(i)))
		if err != nil {
			return nil, fmt.Errorf("upload chunk %d is missing, upload the file again", i)
		}
		buf.Write(b)
	}
	return utils.ExtractZIP(buf.Bytes())
}

var errUploadMissing = errors.New("the upload is missing or not complete, upload the file again")

// joinChunks joins slices 0..n-1 on disk. The file is alone in a temporary folder,
// which the caller removes; the slices stay.
func joinChunks(owner, id string, n int) (path string, err error) {
	if !uploadIDRe.MatchString(id) || n < 1 || n > maxChunks {
		return "", errUploadMissing
	}
	if err := os.MkdirAll(chunkRoot(), 0o700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(chunkRoot(), "polygon-")
	if err != nil {
		return "", err
	}
	defer func() {
		if path == "" {
			os.RemoveAll(tmp)
		}
	}()
	out, err := os.Create(filepath.Join(tmp, "package.zip"))
	if err != nil {
		return "", err
	}
	defer out.Close()
	for i := range n {
		if err := appendFile(out, filepath.Join(chunkDir(owner, id), strconv.Itoa(i))); errors.Is(err, os.ErrNotExist) {
			return "", errUploadMissing
		} else if err != nil {
			return "", err
		}
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	return out.Name(), nil
}

// JoinUpload joins the slices of a finished upload into one file and drops them.
// The caller calls cleanup when the file is moved or no longer needed.
func JoinUpload(owner, id string, n int) (path string, cleanup func(), err error) {
	path, err = joinChunks(owner, id, n)
	if err != nil {
		return "", nil, err
	}
	os.RemoveAll(chunkDir(owner, id))
	return path, func() { os.RemoveAll(filepath.Dir(path)) }, nil
}

func appendFile(out io.Writer, name string) error {
	in, err := os.Open(name)
	if err != nil {
		return err
	}
	defer in.Close()
	_, err = io.Copy(out, in)
	return err
}

// cleanStaleChunks drops uploads abandoned for a day.
func cleanStaleChunks() {
	entries, _ := os.ReadDir(chunkRoot())
	for _, e := range entries {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.RemoveAll(filepath.Join(chunkRoot(), e.Name()))
		}
	}
}
