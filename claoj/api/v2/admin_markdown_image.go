package v2

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/CLAOJ/claoj/media"
	"github.com/gin-gonic/gin"
)

// Shared markdown image upload (blog posts + license text). The media package keeps
// the files; without a bucket MarkdownMediaServe serves them.

// Cap on the whole multipart body, so FormFile never buffers a huge upload.
// The slack covers the multipart envelope of a legal 2 MiB image; anything
// bigger is rejected before the file-size check runs.
const maxMarkdownUploadBytes = media.MaxBytes + (64 << 10)

// Files are named by the server (<16 hex>.<ext>), so the serve route can
// require exactly that shape - anything else (".", "..", slashes) is a 404.
var markdownMediaName = regexp.MustCompile(`^[0-9a-f]{16}\.(png|jpg|gif|webp)$`)

var markdownMediaContentTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
}

// AdminMarkdownImageUpload - POST /api/admin/markdown/image
// Accepts multipart field "image" and returns the public URL of the saved file.
func AdminMarkdownImageUpload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxMarkdownUploadBytes)
	file, err := c.FormFile("image")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, apiUserError("image must be at most 2 MB"))
			return
		}
		c.JSON(http.StatusBadRequest, apiUserError("no image uploaded"))
		return
	}
	opened, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	defer opened.Close()
	url, _, err := media.Store(c.Request.Context(), opened)
	switch {
	case errors.Is(err, media.ErrTooBig), errors.Is(err, media.ErrNotPicture):
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	case errors.Is(err, media.ErrStorage):
		c.JSON(http.StatusBadGateway, apiUserError(media.ErrStorage.Error()))
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	recordUserImage(c, url, file.Filename)
	c.JSON(http.StatusOK, gin.H{"url": url})
}

// MarkdownMediaServe - GET /api/media/:name
// Public read-only serving of uploaded markdown images.
func MarkdownMediaServe(c *gin.Context) {
	name := c.Param("name")
	if !markdownMediaName.MatchString(name) {
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}

	path := filepath.Join(media.Dir, name)
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
		return
	}

	c.Header("Content-Type", markdownMediaContentTypes[filepath.Ext(name)])
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(path)
}
