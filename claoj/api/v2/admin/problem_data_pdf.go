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
	"github.com/CLAOJ/claoj/jobs"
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "only PDF files are allowed", "code": "not_pdf"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read upload"})
		return
	}
	defer f.Close()
	if file.Size > storage.MaxPDFBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the PDF is larger than 20 MB", "code": "pdf_too_large"})
		return
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	if http.DetectContentType(head[:n]) != "application/pdf" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only PDF files are allowed", "code": "not_pdf"})
		return
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read upload"})
		return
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
	}
	jobs.DropOldPDF(problem.ID, problemCode, old)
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

// storePDF stores the problem's statement under a name of its own, in the bucket or
// else in the problem's data folder, and sets pdf_url in the row and in problem. A
// failed one leaves no new file, and the old file is never touched: jobs.DropOldPDF.
func storePDF(ctx context.Context, problem *models.Problem, f io.ReadSeeker) error {
	random := make([]byte, 8)
	_, _ = rand.Read(random)
	name := "statement-" + hex.EncodeToString(random) + ".pdf"
	var undo func()
	if storage.PDFEnabled() {
		key := storage.PDFKey(name, problem.Code)
		undo = func() { _ = storage.DeletePDF(context.WithoutCancel(ctx), key) }
		if err := storage.PutPDF(ctx, key, f); err != nil {
			undo() // A request cancelled at the end can still have stored the object.
			return &pdfError{http.StatusBadGateway, "failed to store PDF", err}
		}
	} else {
		dataDir := filepath.Join("data", "problems", problem.Code)
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return &pdfError{http.StatusInternalServerError, "failed to create data directory", err}
		}
		path := filepath.Join(dataDir, name)
		undo = func() { _ = os.Remove(path) }
		out, err := os.Create(path)
		if err == nil {
			_, err = io.Copy(out, f)
			err = errors.Join(err, out.Close())
		}
		if err != nil {
			undo()
			return &pdfError{http.StatusInternalServerError, "failed to save PDF file", err}
		}
	}
	if err := db.DB.Model(&models.Problem{}).Where("id = ?", problem.ID).Update("pdf_url", name).Error; err != nil {
		undo()
		return &pdfError{http.StatusInternalServerError, "failed to update problem", err}
	}
	problem.PdfURL = name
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

	// The row first: a file that is left does no harm, and a problem without its file does.
	old := problem.PdfURL
	if err := db.DB.Model(&problem).Update("pdf_url", "").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update problem"})
		return
	}
	jobs.DropOldPDF(problem.ID, problemCode, old)

	c.JSON(http.StatusOK, gin.H{"message": "PDF deleted successfully"})
}
