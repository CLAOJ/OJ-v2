package admin

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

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
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxChunkBytes+1<<20)
	id := c.PostForm("upload_id")
	idx, err := strconv.Atoi(c.PostForm("index"))
	if !uploadIDRe.MatchString(id) || err != nil || idx < 0 || idx >= maxChunks {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid upload_id or index"})
		return
	}
	fh, err := c.FormFile("chunk")
	if err != nil || fh.Size > maxChunkBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chunk missing or larger than 8 MiB"})
		return
	}
	dir := chunkDir(code, id)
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

// cleanStaleChunks drops uploads abandoned for a day.
func cleanStaleChunks() {
	entries, _ := os.ReadDir(chunkRoot())
	for _, e := range entries {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.RemoveAll(filepath.Join(chunkRoot(), e.Name()))
		}
	}
}
