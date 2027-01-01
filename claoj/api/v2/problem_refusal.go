package v2

import (
	"errors"
	"net/http"
	"strings"

	"github.com/CLAOJ/claoj/service/problem"
	"github.com/gin-gonic/gin"
)

var (
	errStatementMissing = errors.New("write a statement, or say that a PDF will follow (pdf_later)")
	errStatementPublic  = errors.New("a problem can be made public once its statement is there")
	errPublicDenied     = errors.New("you do not have permission to make this problem public")
)

// problemRefusals says for which field of the problem form an error is, and under
// which code the form finds its translation.
var problemRefusals = []struct {
	err         error
	code, field string
}{
	{problem.ErrInvalidCode, "code_invalid", "code"},
	{problem.ErrProblemCodeExists, "code_taken", "code"},
	{problem.ErrCodeFilesExist, "code_files", "code"},
	{problem.ErrProblemJudging, "code_judging", "code"},
	{problem.ErrNameTooLong, "name_long", "name"},
	{errStatementMissing, "statement_missing", "description"},
	{errStatementPublic, "statement_public", "description"},
	{problem.ErrPoints, "points", "points"},
	{problem.ErrTimeLimit, "time_limit", "time_limit"},
	{problem.ErrMemoryLimit, "memory_limit", "memory_limit"},
	{problem.ErrInvalidPdfURL, "pdf_url", "pdf_url"},
	{problem.ErrSourceTooLong, "source_long", "source"},
	{problem.ErrOgImageLong, "og_image_long", "og_image"},
	{errPublicDenied, "public_denied", "is_public"},
}

// atField adds the code and the field of err to the body of a refusal.
func atField(body gin.H, err error) gin.H {
	for _, r := range problemRefusals {
		if errors.Is(err, r.err) {
			body["code"], body["field"] = r.code, r.field
			break
		}
	}
	return body
}

// checkStatement refuses a new problem without text and PDF, unless the PDF is to
// follow; until then it stays hidden.
func checkStatement(c *gin.Context, text, pdf string, pdfLater, public bool) bool {
	if strings.TrimSpace(text) != "" || pdf != "" {
		return true
	}
	err := errStatementMissing
	if pdfLater {
		if !public {
			return true
		}
		err = errStatementPublic
	}
	c.JSON(http.StatusBadRequest, atField(apiUserError(err.Error()), err))
	return false
}
