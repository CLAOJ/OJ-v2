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
	{problem.ErrStatementMissing, "statement_missing", "description"},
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
// follow.
func checkStatement(c *gin.Context, text, pdf string, pdfLater bool) bool {
	if strings.TrimSpace(text) != "" || pdf != "" || pdfLater {
		return true
	}
	c.JSON(http.StatusBadRequest, atField(apiUserError(errStatementMissing.Error()), errStatementMissing))
	return false
}

// answerNotReady refuses to publish what nobody could solve, naming all it lacks. False
// for any other error.
func answerNotReady(c *gin.Context, err error) bool {
	var notReady *problem.NotReadyError
	if !errors.As(err, &notReady) {
		return false
	}
	body := apiUserError(err.Error())
	body["code"], body["missing"] = "not_ready", notReady.Missing
	c.JSON(http.StatusConflict, body)
	return true
}

// answerLanguageLimit names the language whose own limit cannot be stored.
func answerLanguageLimit(c *gin.Context, err error) bool {
	var refused *problem.LanguageLimitError
	if !errors.As(err, &refused) {
		return false
	}
	body := apiClientError(err)
	body["code"], body["field"], body["language_id"] = "language_limit", "language_limits", refused.LanguageID
	c.JSON(http.StatusBadRequest, body)
	return true
}
