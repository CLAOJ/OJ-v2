package admin

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TestCaseItem represents a test case in the response
type TestCaseItem struct {
	ID         uint     `json:"id"`
	Order      int      `json:"order"`
	Type       string   `json:"type"`
	Points     *float64 `json:"points"`
	IsPretest  bool     `json:"is_pretest"`
	InputFile  string   `json:"input_file"`
	OutputFile string   `json:"output_file"`
	// BatchDependencies is the raw v1 column (e.g. "1,2"): the batches whose
	// output this batch consumes. The web client only echoes it.
	BatchDependencies string `json:"batch_dependencies"`
}

// AdminProblemData - GET /api/v2/admin/problem/:code/data
func AdminProblemData(c *gin.Context) {
	problemCode := c.Param("code")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	var problemData models.ProblemData
	// No row yet (new problem): answer with the same shape and empty fields.
	if err := db.DB.Where("problem_id = ?", problem.ID).First(&problemData).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Get test cases
	var testCases []models.ProblemTestCase
	// dataset_id references judge_problem.id (v1 ProblemTestCase.dataset), not judge_problemdata.id
	db.DB.Where("dataset_id = ?", problem.ID).Order("`order` ASC").Find(&testCases)

	items := make([]TestCaseItem, len(testCases))
	for i, tc := range testCases {
		items[i] = TestCaseItem{
			ID:                tc.ID,
			Order:             tc.Order,
			Type:              tc.Type,
			Points:            tc.Points,
			IsPretest:         tc.IsPretest,
			InputFile:         tc.InputFile,
			OutputFile:        tc.OutputFile,
			BatchDependencies: tc.BatchDependencies,
		}
	}

	// Rows that were broken before failures were recorded count too.
	judgeError := problemdata.SyncError(problem.Code)
	if _, err := judgeCases(testCases); judgeError == "" && err != nil {
		judgeError = err.Error()
	}

	c.JSON(http.StatusOK, gin.H{
		"judge_error":     judgeError,
		"problem":         problemCode,
		"has_data":        problemData.Zipfile != "",
		"checker":         problemData.Checker,
		"grader":          problemData.Grader,
		"generator":       problemData.Generator,
		"feedback":        problemData.Feedback,
		"checker_args":    problemData.CheckerArgs,
		"grader_args":     problemData.GraderArgs,
		"custom_checker":  problemData.CustomChecker,
		"custom_grader":   problemData.CustomGrader,
		"custom_header":   problemData.CustomHeader,
		"test_cases":      items,
		"test_case_count": len(testCases),
		"grading_options": gradingOptions(c),
	})
}

// gradingOptions are what a checker or interactor can be written in. Python is not for
// an organization's administrator, see organizationGrading.
func gradingOptions(c *gin.Context) gin.H {
	languages := problemdata.ProgramLanguages
	if auth.OrganizationOnly(c) {
		languages = slices.DeleteFunc(slices.Clone(languages), func(l problemdata.ProgramLanguage) bool { return slices.Contains(l.Extensions, ".py") })
	}
	return gin.H{"languages": languages, "kinds": problemdata.ProgramKinds, "interactor_kinds": problemdata.InteractorKinds}
}

// AdminProblemDataUploadRequest - POST /api/v2/admin/problem/:code/data
type AdminProblemDataUploadRequest struct {
	// Base64 encoded zip file containing test cases
	ZipData string `json:"zip_data"`
	// Or individual test cases
	TestCases []struct {
		Order      int      `json:"order" binding:"required"`
		Type       string   `json:"type"`        // C=case, S=batch start, E=batch end
		InputData  string   `json:"input_data"`  // base64
		OutputData string   `json:"output_data"` // base64
		Points     *float64 `json:"points"`
		IsPretest  bool     `json:"is_pretest"`
	} `json:"test_cases"`
	// Custom file uploads (base64)
	CustomCheckerData string `json:"custom_checker_data"`
	CustomGraderData  string `json:"custom_grader_data"`
	CustomHeaderData  string `json:"custom_header_data"`

	Checker     string `json:"checker"`
	Grader      string `json:"grader"`
	Generator   string `json:"generator"`
	Feedback    string `json:"feedback"`
	CheckerArgs string `json:"checker_args"`
	GraderArgs  string `json:"grader_args"`
}

// AdminProblemDataUpload - POST /api/v2/admin/problem/:code/data
func AdminProblemDataUpload(c *gin.Context) {
	problemCode := c.Param("code")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if strings.HasPrefix(c.ContentType(), "multipart/") {
		adminProblemDataUploadForm(c, problem)
		return
	}
	// The JSON form also names checkers and graders, which run on the judges.
	if auth.LimitedAuthor(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only site staff may change the grading of this problem"})
		return
	}

	var req AdminProblemDataUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, tc := range req.TestCases {
		if tc.Points != nil && !(*tc.Points >= 0 && *tc.Points <= maxTestPoints) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "points must be 0 to 1000000"})
			return
		}
	}

	var archive *utils.ProblemDataArchive
	if req.ZipData != "" {
		zipBytes, err := base64.StdEncoding.DecodeString(req.ZipData)
		if err == nil {
			archive, err = utils.ExtractZIP(zipBytes)
		}
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// Upsert problem data
		problemData := models.ProblemData{
			ProblemID:     problem.ID,
			Checker:       req.Checker,
			Grader:        req.Grader,
			Generator:     req.Generator,
			Feedback:      req.Feedback,
			CheckerArgs:   req.CheckerArgs,
			GraderArgs:    req.GraderArgs,
			CustomChecker: req.CustomCheckerData,
			CustomGrader:  req.CustomGraderData,
			CustomHeader:  req.CustomHeaderData,
		}

		// Check if exists
		var existing models.ProblemData
		if err := tx.Where("problem_id = ?", problem.ID).First(&existing).Error; err == nil {
			// Update existing
			if err := tx.Model(&existing).Updates(problemData).Error; err != nil {
				return err
			}
			problemData.ID = existing.ID
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new
			if err := tx.Create(&problemData).Error; err != nil {
				return err
			}
		} else {
			return err
		}

		// Data directory
		dataDir := filepath.Join("data", "problems", problemCode)
		testCaseDir := filepath.Join(dataDir, "testcase")
		if err := os.MkdirAll(testCaseDir, 0755); err != nil {
			return err
		}

		// Handle ZIP upload
		if archive != nil {
			if err := saveArchive(tx, archive, testCaseDir, problem.ID, req.Checker, req.CheckerArgs, dataDir, req.Grader, req.GraderArgs); err != nil {
				return err
			}
		}

		// Handle individual test cases (only if no ZIP)
		if req.ZipData == "" && len(req.TestCases) > 0 {
			if err := handleIndividualTestCases(tx, req.TestCases, testCaseDir, problem.ID, req.Checker, req.CheckerArgs); err != nil {
				return err
			}
		}

		// Handle custom file uploads
		handleCustomFileUploads(req.CustomCheckerData, req.CustomGraderData, req.CustomHeaderData, dataDir)

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := judgeSync(problem)
	resp["message"], resp["problem"] = "problem data updated successfully", problemCode
	c.JSON(http.StatusOK, resp)
}

// saveArchive replaces the problem's test cases with the archive's.
func saveArchive(tx *gorm.DB, archive *utils.ProblemDataArchive, testCaseDir string, problemID uint, checker, checkerArgs, dataDir, grader, graderArgs string) error {
	// Delete existing test cases
	if err := tx.Where("dataset_id = ?", problemID).Delete(&models.ProblemTestCase{}).Error; err != nil {
		return err
	}

	// Save test cases from ZIP
	for i, tc := range archive.TestCases {
		inputFileName := filepath.Join(testCaseDir, fmt.Sprintf("%d.in", i))
		outputFileName := filepath.Join(testCaseDir, fmt.Sprintf("%d.out", i))

		if err := os.WriteFile(inputFileName, tc.InputData, 0600); err != nil {
			return err
		}
		if err := os.WriteFile(outputFileName, tc.OutputData, 0600); err != nil {
			return err
		}

		points := 1.0 // v1 refuses a case without points; 0 would score nothing
		testCase := models.ProblemTestCase{
			DatasetID:   problemID,
			Order:       i,
			Type:        "C",
			Points:      &points,
			IsPretest:   false,
			InputFile:   fmt.Sprintf("%d.in", i),
			OutputFile:  fmt.Sprintf("%d.out", i),
			Checker:     checker,
			CheckerArgs: checkerArgs,
		}
		if err := tx.Create(&testCase).Error; err != nil {
			return err
		}
	}

	// Save special files
	if len(archive.Checker) > 0 {
		os.WriteFile(filepath.Join(dataDir, "checker.cpp"), archive.Checker, 0600)
	}
	if len(archive.Grader) > 0 {
		os.WriteFile(filepath.Join(dataDir, "grader.cpp"), archive.Grader, 0600)
	}
	if len(archive.Header) > 0 {
		os.WriteFile(filepath.Join(dataDir, "header.h"), archive.Header, 0600)
	}
	if len(archive.InitYML) > 0 {
		os.WriteFile(filepath.Join(dataDir, "init.yml"), archive.InitYML, 0600)
	} else {
		// Generate init.yml
		initYML := utils.GenerateInitYML(checker, checkerArgs, grader, graderArgs)
		os.WriteFile(filepath.Join(dataDir, "init.yml"), initYML, 0600)
	}

	return nil
}

func handleIndividualTestCases(tx *gorm.DB, testCases []struct {
	Order      int      `json:"order" binding:"required"`
	Type       string   `json:"type"`
	InputData  string   `json:"input_data"`
	OutputData string   `json:"output_data"`
	Points     *float64 `json:"points"`
	IsPretest  bool     `json:"is_pretest"`
}, testCaseDir string, problemID uint, checker, checkerArgs string) error {
	// Delete existing test cases
	if err := tx.Where("dataset_id = ?", problemID).Delete(&models.ProblemTestCase{}).Error; err != nil {
		return err
	}

	// Create test case files and records
	for i, tc := range testCases {
		inputFileName := filepath.Join(testCaseDir, fmt.Sprintf("%d.in", i))
		outputFileName := filepath.Join(testCaseDir, fmt.Sprintf("%d.out", i))

		// Decode and save input
		inputBytes, err := base64.StdEncoding.DecodeString(tc.InputData)
		if err != nil {
			return err
		}
		if err := os.WriteFile(inputFileName, inputBytes, 0600); err != nil {
			return err
		}

		// Decode and save output
		outputBytes, err := base64.StdEncoding.DecodeString(tc.OutputData)
		if err != nil {
			return err
		}
		if err := os.WriteFile(outputFileName, outputBytes, 0600); err != nil {
			return err
		}

		// Create database record
		testCase := models.ProblemTestCase{
			DatasetID:   problemID,
			Order:       tc.Order,
			Type:        tc.Type,
			Points:      tc.Points,
			IsPretest:   tc.IsPretest,
			InputFile:   fmt.Sprintf("%d.in", i),
			OutputFile:  fmt.Sprintf("%d.out", i),
			Checker:     checker,
			CheckerArgs: checkerArgs,
		}
		if err := tx.Create(&testCase).Error; err != nil {
			return err
		}
	}

	return nil
}

func handleCustomFileUploads(customCheckerData, customGraderData, customHeaderData, dataDir string) {
	if customCheckerData != "" {
		data, err := base64.StdEncoding.DecodeString(customCheckerData)
		if err == nil {
			os.WriteFile(filepath.Join(dataDir, "custom_checker.cpp"), data, 0600)
		}
	}
	if customGraderData != "" {
		data, err := base64.StdEncoding.DecodeString(customGraderData)
		if err == nil {
			os.WriteFile(filepath.Join(dataDir, "custom_grader.cpp"), data, 0600)
		}
	}
	if customHeaderData != "" {
		data, err := base64.StdEncoding.DecodeString(customHeaderData)
		if err == nil {
			os.WriteFile(filepath.Join(dataDir, "custom_header.h"), data, 0600)
		}
	}
}

// adminProblemDataUploadForm handles the admin data page's multipart uploads:
// type=single appends one test case from the input/output fields; type=batch
// replaces all test cases with those in a .zip or in loose .in/.inp/.out/.ans files.
func adminProblemDataUploadForm(c *gin.Context, problem models.Problem) {
	draftOnly := auth.LimitedAuthor(c) // also an organization's administrator
	if draftOnly {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, draftFormBytes)
	}
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid form: " + err.Error()})
		return
	}
	var pd models.ProblemData
	if err := db.DB.Where("problem_id = ?", problem.ID).First(&pd).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		pd = models.ProblemData{ProblemID: problem.ID, Checker: "standard", Grader: "standard"}
		if err := db.DB.Create(&pd).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	dataDir := filepath.Join("data", "problems", problem.Code)
	testCaseDir := filepath.Join(dataDir, "testcase")
	if err := os.MkdirAll(testCaseDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	switch c.PostForm("type") {
	case "config":
		if auth.DraftSuggesterOnly(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "only site staff may change the grading of this problem"})
			return
		}
		if auth.OrganizationOnly(c) {
			if refusal := organizationGrading(c, form, pd); refusal != "" {
				c.JSON(http.StatusForbidden, gin.H{"error": refusal})
				return
			}
		}
		saveGradingForm(c, form, pd, problem.Code)
		return
	case "single":
		// Browsers submit form text with CRLF line breaks; judges expect LF.
		crlf := strings.NewReplacer("\r\n", "\n")
		input, output := crlf.Replace(c.PostForm("input")), crlf.Replace(c.PostForm("output"))
		if input == "" && output == "" { // one of them may be empty
			c.JSON(http.StatusBadRequest, gin.H{"error": "the input and the output are both empty"})
			return
		}
		if draftOnly && folderSize(testCaseDir)+int64(len(input)+len(output)) > draftTestBytes {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": errDraftFull})
			return
		}
		err = db.DB.Transaction(func(tx *gorm.DB) error {
			var maxOrder int
			tx.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", problem.ID).Select("COALESCE(MAX(`order`), 0)").Scan(&maxOrder)
			n := maxOrder + 1
			for ; ; n++ { // skip names already on disk
				if _, err := os.Stat(filepath.Join(testCaseDir, fmt.Sprintf("%d.in", n))); os.IsNotExist(err) {
					break
				}
			}
			in, out := fmt.Sprintf("%d.in", n), fmt.Sprintf("%d.out", n)
			if err := os.WriteFile(filepath.Join(testCaseDir, in), []byte(input), 0600); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(testCaseDir, out), []byte(output), 0600); err != nil {
				return err
			}
			points := 1.0 // v1 refuses a case without points; 0 would score nothing
			return tx.Create(&models.ProblemTestCase{
				DatasetID: problem.ID, Order: maxOrder + 1, Type: "C", Points: &points,
				InputFile: in, OutputFile: out, Checker: pd.Checker, CheckerArgs: pd.CheckerArgs,
			}).Error
		})
	case "batch":
		var archive *utils.ProblemDataArchive
		if draftOnly {
			leave, err := TakePlace()
			if err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
				return
			}
			defer leave()
			if id := c.PostForm("upload_id"); uploadIDRe.MatchString(id) && folderSize(chunkDir(problem.Code, id)) > draftZipBytes {
				os.RemoveAll(chunkDir(problem.Code, id))
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": errDraftFull})
				return
			}
		}
		if id := c.PostForm("upload_id"); id != "" {
			archive, err = archiveFromChunks(problem.Code, id, c.PostForm("chunks"), c.PostForm("filename"))
		} else {
			archive, err = archiveFromForm(form)
		}
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if draftOnly {
			// Grading is not taken from an archive: a reviewer sets it, or the
			// organization in the form for it.
			archive.Checker, archive.Grader, archive.Header, archive.InitYML = nil, nil, nil, nil
			var size int64
			if c.PostForm("subtask_points") != "" { // added to the tests there are
				size = folderSize(testCaseDir)
			}
			for _, tc := range archive.TestCases {
				size += int64(len(tc.InputData) + len(tc.OutputData))
			}
			if size > draftTestBytes {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": errDraftFull})
				return
			}
		}
		// subtask_points > 0 appends the files as one new batch (subtask)
		// instead of replacing every test case.
		if sp := c.PostForm("subtask_points"); sp != "" {
			points, perr := strconv.ParseFloat(sp, 64)
			if perr != nil || !(points > 0 && points <= maxTestPoints) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "subtask_points must be a number above 0 and at most 1000000"})
				return
			}
			err = db.DB.Transaction(func(tx *gorm.DB) error {
				return appendSubtask(tx, archive, testCaseDir, problem.ID, points, c.PostForm("pretest") == "true")
			})
			break
		}
		err = db.DB.Transaction(func(tx *gorm.DB) error {
			return saveArchive(tx, archive, testCaseDir, problem.ID, pd.Checker, pd.CheckerArgs, dataDir, pd.Grader, pd.GraderArgs)
		})
		if err == nil && draftOnly {
			dropOtherTests(testCaseDir, len(archive.TestCases)) // they would count against the limit
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "type must be single or batch"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resp := judgeSync(problem)
	resp["message"], resp["problem"] = "problem data updated successfully", problem.Code
	c.JSON(http.StatusOK, resp)
}

// gradingFileExts are the custom checker/grader/header files tiervnoj can use.
var gradingFileExts = map[string]bool{".cpp": true, ".cc": true, ".c": true, ".h": true, ".hpp": true, ".py": true, ".pas": true, ".java": true}

// organizationArgs are the checker and interactor arguments that an organization's
// administrators may set: no compiler flags, and no limits of the judge.
var organizationArgs = map[string]bool{"lang": true, "type": true, "precision": true, "error_mode": true, "split_on": true,
	"filter_new_line": true, "pe_allowed": true, "treat_checker_points_as_percentage": true}

// organizationGrading says why an organization's administrator may not save this
// grading form. Compiled programs run in the judge's sandbox like a submission. A
// .py checker and a custom_judge file do not: the judge runs them in its own
// process, where they could read the tests of every problem and the judge's keys.
func organizationGrading(c *gin.Context, form *multipart.Form, pd models.ProblemData) string {
	const python = "Python checkers and custom_judge run outside the sandbox of the judges; only site staff may set them"
	isPython := func(name string) bool { return strings.EqualFold(filepath.Ext(name), ".py") }
	// Nor may they replace such a file that staff set, by whatever field.
	if pd.Grader == "custom_judge" || c.PostForm("grader") == "custom_judge" {
		return python
	}
	if c.PostForm("checker") == "bridged" && isPython(pd.CustomChecker) {
		return python
	}
	for _, field := range form.Value["remove"] {
		if file := gradingFile(&pd, field); file != nil && isPython(*file) {
			return python
		}
	}
	for field, files := range form.File {
		if file := gradingFile(&pd, field); file != nil && isPython(*file) {
			return python // the new file would take its place
		}
		for _, fh := range files {
			if isPython(fh.Filename) {
				return python
			}
		}
	}
	for field, saved := range map[string]string{"checker_args": pd.CheckerArgs, "grader_args": pd.GraderArgs} {
		raw := c.PostForm(field)
		if raw == saved || strings.TrimSpace(raw) == "" {
			continue
		}
		var args map[string]any
		if json.Unmarshal([]byte(raw), &args) != nil {
			return field + " must be a JSON object"
		}
		for key := range args {
			if !organizationArgs[key] {
				return fmt.Sprintf("%s: only site staff may set %q", field, key)
			}
		}
	}
	return ""
}

// gradingFile is the column of an uploaded file, by the name of its form field.
func gradingFile(pd *models.ProblemData, field string) *string {
	switch field {
	case "custom_checker":
		return &pd.CustomChecker
	case "custom_grader":
		return &pd.CustomGrader
	case "custom_header":
		return &pd.CustomHeader
	}
	return nil
}

// dropGradingFiles deletes the files of old that now no longer names, removed or
// replaced by one with another name.
func dropGradingFiles(code string, old, now models.ProblemData) error {
	kept := []string{now.CustomChecker, now.CustomGrader, now.CustomHeader, now.Generator}
	for _, file := range []string{old.CustomChecker, old.CustomGrader, old.CustomHeader} {
		name, ours := strings.CutPrefix(file, code+"/")
		if !ours || slices.Contains(kept, file) {
			continue
		}
		if err := problemdata.RemoveFile(code, name); err != nil {
			return err
		}
	}
	return nil
}

// saveGradingForm (type=config) sets the checker and grader: optional files
// custom_checker / custom_grader / custom_header go to the judge directory,
// the row keeps "<code>/<file>" as v1 did, and the judge init.yml is rewritten.
// remove names the fields whose file goes away; one still in use is refused.
func saveGradingForm(c *gin.Context, form *multipart.Form, pd models.ProblemData, code string) {
	old := pd
	pd.Checker, pd.Grader = c.PostForm("checker"), c.PostForm("grader")
	pd.CheckerArgs, pd.GraderArgs = c.PostForm("checker_args"), c.PostForm("grader_args")
	for _, err := range []error{problemdata.CheckOptions(pd.CheckerArgs, old.CheckerArgs, false), problemdata.CheckOptions(pd.GraderArgs, old.GraderArgs, true)} {
		var bad *problemdata.OptionError
		if errors.As(err, &bad) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "bad_option", "option": bad.Option})
			return
		}
	}
	for _, field := range form.Value["remove"] {
		file := gradingFile(&pd, field)
		if file == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "remove must be custom_checker, custom_grader or custom_header"})
			return
		}
		*file = ""
	}
	for _, field := range []string{"custom_checker", "custom_grader", "custom_header"} {
		dst := gradingFile(&pd, field)
		fhs := form.File[field]
		if len(fhs) == 0 {
			continue
		}
		fh := fhs[0]
		name := filepath.Base(fh.Filename)
		if !gradingFileExts[strings.ToLower(filepath.Ext(name))] || len(code)+1+len(name) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s: use a .cpp/.c/.h/.py/.pas/.java file with a short name", field)})
			return
		}
		if fh.Size > 4<<20 {
			c.JSON(http.StatusBadRequest, gin.H{"error": field + ": file over 4 MB"})
			return
		}
		f, err := fh.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := problemdata.SaveFile(code, name, data); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, problemdata.ErrGrading) {
				status = http.StatusBadRequest
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}
		*dst = code + "/" + name
	}

	base := func(p string) string {
		if p == "" {
			return ""
		}
		return filepath.Base(p)
	}
	err := problemdata.SetGrading(code, problemdata.Grading{
		Checker: pd.Checker, CheckerArgs: pd.CheckerArgs, CustomChecker: base(pd.CustomChecker),
		Grader: pd.Grader, GraderArgs: pd.GraderArgs, CustomGrader: base(pd.CustomGrader), CustomHeader: base(pd.CustomHeader),
	})
	if errors.Is(err, problemdata.ErrGrading) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := db.DB.Model(&models.ProblemData{}).Where("id = ?", pd.ID).Updates(map[string]any{
		"checker": pd.Checker, "checker_args": pd.CheckerArgs, "custom_checker": pd.CustomChecker,
		"grader": pd.Grader, "grader_args": pd.GraderArgs, "custom_grader": pd.CustomGrader, "custom_header": pd.CustomHeader,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if err := dropGradingFiles(code, old, pd); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "grading updated", "problem": code})
}

// maxTestPoints limits what one test or subtask is worth.
const maxTestPoints = 1e6

// appendSubtask adds the archive's cases after the existing rows, wrapped in
// S/E rows so the judge scores them as one batch worth points.
func appendSubtask(tx *gorm.DB, archive *utils.ProblemDataArchive, testCaseDir string, problemID uint, points float64, pretest bool) error {
	var order int
	if err := tx.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", problemID).
		Select("COALESCE(MAX(`order`), 0)").Scan(&order).Error; err != nil {
		return err
	}
	var rows []models.ProblemTestCase
	if err := tx.Select("input_file", "output_file").Where("dataset_id = ?", problemID).Find(&rows).Error; err != nil {
		return err
	}
	free := freeTestNames(rows, testCaseDir)
	row := func(r models.ProblemTestCase) error {
		order++
		r.DatasetID, r.Order, r.IsPretest = problemID, order, pretest
		return tx.Create(&r).Error
	}
	if err := row(models.ProblemTestCase{Type: "S", Points: &points}); err != nil {
		return err
	}
	for _, tc := range archive.TestCases {
		in, out := free()
		if err := os.WriteFile(filepath.Join(testCaseDir, in), tc.InputData, 0600); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(testCaseDir, out), tc.OutputData, 0600); err != nil {
			return err
		}
		if err := row(models.ProblemTestCase{Type: "C", InputFile: in, OutputFile: out}); err != nil {
			return err
		}
	}
	return row(models.ProblemTestCase{Type: "E"})
}

// freeTestNames gives names for the files of new tests that no row and no file has yet.
// The names of old rows may live only in a v1 archive, not on disk.
func freeTestNames(rows []models.ProblemTestCase, dir string) (next func() (in, out string)) {
	used := map[string]bool{}
	for _, r := range rows {
		used[r.InputFile], used[r.OutputFile] = true, true
	}
	free := func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return !used[name] && os.IsNotExist(err)
	}
	n := 0
	return func() (string, string) {
		for {
			n++
			in, out := fmt.Sprintf("%d.in", n), fmt.Sprintf("%d.out", n)
			if free(in) && free(out) {
				return in, out
			}
		}
	}
}

const errDraftFull = "this problem may have 256 MB of tests in one zip and 512 MB unpacked; ask site staff to add more"

// dropOtherTests removes the files of a test folder that saveArchive did not write.
func dropOtherTests(dir string, tests int) {
	written := map[string]bool{}
	for i := range tests {
		written[fmt.Sprintf("%d.in", i)], written[fmt.Sprintf("%d.out", i)] = true, true
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && !written[e.Name()] {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// folderSize sums the files right in a folder.
func folderSize(dir string) (size int64) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			size += info.Size()
		}
	}
	return size
}

// archiveFromForm reads a batch upload: one .zip, or loose test files.
func archiveFromForm(form *multipart.Form) (*utils.ProblemDataArchive, error) {
	loose := map[string][]byte{}
	for _, headers := range form.File {
		for _, fh := range headers {
			f, err := fh.Open()
			if err != nil {
				return nil, err
			}
			data, err := io.ReadAll(f)
			f.Close()
			if err != nil {
				return nil, err
			}
			name := strings.ToLower(filepath.Base(fh.Filename))
			switch {
			case strings.HasSuffix(name, ".zip"):
				if len(form.File) > 1 {
					return nil, errors.New("upload one .zip on its own, not with other files")
				}
				return utils.ExtractZIP(data)
			case !utils.IsTestInput(name) && !utils.IsTestOutput(name):
				return nil, fmt.Errorf("unsupported file %q: use .zip, .in/.inp, .out or .ans", fh.Filename)
			}
			loose[name] = data
		}
	}
	cases, err := utils.PairTestCases(loose)
	if err != nil {
		return nil, err
	}
	return &utils.ProblemDataArchive{TestCases: cases}, nil
}

// syncJudgeData publishes the problem's test cases to the judges' data root
// (archive + init.yml, as v1 does) and records the archive in
// judge_problemdata.zipfile. Files come from v2's data dir, falling back to
// the problem's current archive for cases that came from v1.
func syncJudgeData(problem models.Problem) error {
	var rows []models.ProblemTestCase
	if err := db.DB.Where("dataset_id = ?", problem.ID).Order("`order` ASC").Find(&rows).Error; err != nil {
		return err
	}
	cases, err := judgeCases(rows)
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return nil // nothing a judge could run; leave the old data in place
	}

	old, _ := problemdata.Open(problem.Code)
	if old != nil {
		defer old.Close()
	}
	localDir := filepath.Clean(filepath.Join("data", "problems", problem.Code, "testcase"))
	read := func(name string) ([]byte, error) {
		if p := filepath.Join(localDir, name); strings.HasPrefix(p, localDir+string(os.PathSeparator)) {
			if data, err := os.ReadFile(p); err == nil {
				return data, nil
			}
		}
		if old != nil {
			return old.Bytes(name)
		}
		return nil, os.ErrNotExist
	}
	archive, err := problemdata.Write(problem.Code, cases, read)
	if err != nil {
		return err
	}
	return db.DB.Model(&models.ProblemData{}).Where("problem_id = ?", problem.ID).
		Update("zipfile", problem.Code+"/"+archive).Error
}

// judgeCases groups rows the way v1's ProblemDataCompiler does: S opens a
// batch worth its points, C rows inside it share them, E (or the next S, or
// the end) closes it. A batch's pretest flag applies to all its cases.
func judgeCases(rows []models.ProblemTestCase) ([]problemdata.Case, error) {
	cases := make([]problemdata.Case, 0, len(rows))
	var batch *problemdata.Case
	batches := 0
	end := func() error {
		if len(batch.Batched) == 0 {
			return fmt.Errorf("batch %d is empty", batches)
		}
		cases = append(cases, *batch)
		batch = nil
		return nil
	}
	points := func(r models.ProblemTestCase) float64 {
		if r.Points != nil && *r.Points > 0 {
			return *r.Points
		}
		return 1
	}
	for i, r := range rows {
		switch r.Type {
		case "C":
			c := problemdata.Case{In: r.InputFile, Out: r.OutputFile}
			if batch != nil {
				batch.Batched = append(batch.Batched, c)
				continue
			}
			c.Points, c.Pretest = points(r), r.IsPretest
			cases = append(cases, c)
		case "S":
			if batch != nil {
				if err := end(); err != nil {
					return nil, err
				}
			}
			batches++
			batch = &problemdata.Case{Points: points(r), Pretest: r.IsPretest, Batched: []problemdata.Case{}}
			for _, d := range strings.Split(r.BatchDependencies, ",") {
				if d = strings.TrimSpace(d); d == "" {
					continue
				}
				n, err := strconv.Atoi(d)
				if err != nil || n < 1 || n >= batches {
					return nil, fmt.Errorf("batch %d: dependencies must be earlier batch numbers", batches)
				}
				batch.Dependencies = append(batch.Dependencies, n)
			}
		case "E":
			if batch == nil {
				return nil, fmt.Errorf("test case #%d ends a batch that was never started", i+1)
			}
			if err := end(); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("test case #%d has unknown type %q", i+1, r.Type)
		}
	}
	if batch != nil {
		if err := end(); err != nil {
			return nil, err
		}
	}
	return cases, nil
}

// judgeSync gives the judges the tests as they are now and reports the outcome in the
// response fields: test data changes are saved either way. Until it works, the test
// data page shows the reason to every setter.
func judgeSync(problem models.Problem) gin.H { return passOn(problem, false) }

// judgeSyncDeleted is judgeSync after tests were deleted: with none left, the judges
// must not keep grading with the old ones.
func judgeSyncDeleted(problem models.Problem) gin.H { return passOn(problem, true) }

// clearPending starts the reason of a failed sync after a deletion. Only then may a
// later sync without tests empty the judges' files: a problem of the old site can
// have tests there and none in the database.
const clearPending = "after deleting tests: "

func passOn(problem models.Problem, deleted bool) gin.H {
	deleted = deleted || strings.HasPrefix(problemdata.SyncError(problem.Code), clearPending)
	err := func() error {
		var left int64
		if err := db.DB.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", problem.ID).Count(&left).Error; err != nil {
			return err
		}
		if left > 0 || !deleted || problem.IsManuallyManaged {
			return syncJudgeData(problem)
		}
		if err := problemdata.Clear(problem.Code); err != nil {
			return err
		}
		return db.DB.Model(&models.ProblemData{}).Where("problem_id = ?", problem.ID).Update("zipfile", "").Error
	}()
	reason := ""
	if err != nil {
		reason = err.Error()
		if deleted {
			reason = clearPending + reason
		}
	}
	if err := problemdata.SetSyncError(problem.Code, reason); err != nil {
		slog.Error("record state of the judges' tests", "problem", problem.Code, "error", err)
	}
	if reason != "" {
		return gin.H{"judge_synced": false, "judge_sync_error": reason}
	}
	return gin.H{"judge_synced": true}
}

// AdminProblemDataSync - POST /api/v2/admin/problem/:code/data/sync
// Tries again to give the judges the tests, after a change that could not be passed on.
func AdminProblemDataSync(c *gin.Context) {
	problem, err := GetProblemByCode(c.Param("code"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}
	c.JSON(http.StatusOK, judgeSync(problem))
}
