package admin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/storage"
	"github.com/gin-gonic/gin"
)

// AdminProblemPdfUpload - POST /api/v2/admin/problem/:code/pdf
// Upload a PDF file for the problem statement
func AdminProblemPdfUpload(c *gin.Context) {
	problemCode := c.Param("code")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	// Get the uploaded file
	file, err := c.FormFile("pdf_file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no PDF file uploaded"})
		return
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only PDF files are allowed"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read upload"})
		return
	}
	defer f.Close()
	if storage.PDFEnabled() {
		head := make([]byte, 512)
		n, _ := io.ReadFull(f, head)
		if http.DetectContentType(head[:n]) != "application/pdf" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "only PDF files are allowed"})
			return
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read upload"})
			return
		}
	}

	old := problem.PdfURL      // storePDF changes the struct
	problem.Code = problemCode // files go by the code as the URL spells it, as every reader does
	if err := storePDF(c.Request.Context(), &problem, f); err != nil {
		status, message := http.StatusInternalServerError, "failed to store PDF"
		var failed *pdfError
		if errors.As(err, &failed) {
			status, message = failed.status, failed.message
		}
		c.JSON(status, gin.H{"error": message})
		return
	}
	resp := gin.H{"message": "PDF uploaded successfully", "pdf_url": problem.PdfURL}
	if !storage.PDFEnabled() {
		resp["pdf_path"] = filepath.Join("data", "problems", problemCode, problem.PdfURL)
	} else if old != "" && !strings.HasPrefix(old, "/") {
		_ = storage.DeletePDF(c.Request.Context(), storage.PDFKey(old, problemCode))
	}
	c.JSON(http.StatusOK, resp)
}

// pdfError is a failed storePDF, as the upload endpoint answers it.
type pdfError struct {
	status  int
	message string
	err     error
}

func (e *pdfError) Error() string { return e.message + ": " + e.err.Error() }
func (e *pdfError) Unwrap() error { return e.err }

// storePDF stores the problem's statement, in the bucket or else in the problem's
// data folder, and sets pdf_url in the row and in problem. A failed update leaves
// no new file.
func storePDF(ctx context.Context, problem *models.Problem, f io.ReadSeeker) error {
	if storage.PDFEnabled() {
		random := make([]byte, 8)
		_, _ = rand.Read(random)
		name := "statement-" + hex.EncodeToString(random) + ".pdf"
		key := storage.PDFKey(name, problem.Code)
		if err := storage.PutPDF(ctx, key, f); err != nil {
			// A request cancelled at the end can still have stored the object.
			_ = storage.DeletePDF(context.WithoutCancel(ctx), key)
			return &pdfError{http.StatusBadGateway, "failed to store PDF", err}
		}
		if err := db.DB.Model(problem).Update("pdf_url", name).Error; err != nil {
			_ = storage.DeletePDF(context.WithoutCancel(ctx), key)
			return &pdfError{http.StatusInternalServerError, "failed to update problem", err}
		}
		return nil
	}

	dataDir := filepath.Join("data", "problems", problem.Code)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return &pdfError{http.StatusInternalServerError, "failed to create data directory", err}
	}
	name := "statement.pdf"
	path := filepath.Join(dataDir, name)
	out, err := os.Create(path)
	if err == nil {
		_, err = io.Copy(out, f)
		err = errors.Join(err, out.Close())
	}
	if err != nil {
		return &pdfError{http.StatusInternalServerError, "failed to save PDF file", err}
	}
	if err := db.DB.Model(problem).Update("pdf_url", name).Error; err != nil {
		os.Remove(path)
		return &pdfError{http.StatusInternalServerError, "failed to update problem", err}
	}
	return nil
}

// AdminProblemPdfDelete - DELETE /api/v2/admin/problem/:code/pdf
// Delete the PDF statement file for a problem
func AdminProblemPdfDelete(c *gin.Context) {
	problemCode := c.Param("code")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	// Get the current pdf_url
	if problem.PdfURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no PDF configured"})
		return
	}
	if !storage.ValidPDFURL(problem.PdfURL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid stored pdf_url"})
		return
	}

	// v2-native files live in the problem's data directory; v1 media paths are
	// on the read-only v1 mount and only exist in object storage here.
	if !strings.HasPrefix(problem.PdfURL, "/") {
		pdfPath := filepath.Join("data", "problems", problemCode, problem.PdfURL)
		if err := os.Remove(pdfPath); err != nil && !os.IsNotExist(err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete PDF file"})
			return
		}
	}

	if err := storage.DeletePDF(c.Request.Context(), storage.PDFKey(problem.PdfURL, problemCode)); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to delete stored PDF"})
		return
	}

	// Clear the pdf_url field
	if err := db.DB.Model(&problem).Update("pdf_url", "").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update problem"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PDF deleted successfully"})
}
