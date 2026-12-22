package main

// upload_tests: preview, back up and replace or append the test data of one
// problem. Losing data or reporting a false success is the worst outcome here,
// so nothing is deleted before a backup exists, nothing is retried, and every
// answer says what is on the site now. See the '### Test tools' section of
// docs/superpowers/specs/2026-12-22-claoj-mcp-design.md.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolUploadTests = "upload_tests"
	// uploadModeReplace deletes every test row and uploads the folder's
	// subtasks. uploadModeAppend adds them after the rows that are there.
	uploadModeReplace = "replace"
	uploadModeAppend  = "append"
	// uploadIDBytes is the randomness behind one upload id, which the server
	// accepts as 32 lowercase hex characters.
	uploadIDBytes = 16
	// archiveName is the file name a chunked upload must carry.
	archiveName = "tests.zip"
)

// problemCodeRe is the set of characters a problem code may hold. The code also
// names a backup folder, so it must not look like a path.
var problemCodeRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// Row is one test row of a problem, as GET /api/admin/problem/{code}/data
// returns them (admin.TestCaseItem in claoj/api/v2/admin).
type Row struct {
	ID         uint   `json:"id"`
	Order      int    `json:"order"`
	Type       string `json:"type"`
	Points     *int   `json:"points"`
	IsPretest  bool   `json:"is_pretest"`
	InputFile  string `json:"input_file"`
	OutputFile string `json:"output_file"`
	// BatchDependencies is the raw v1 column, e.g. "1,2": the batches whose
	// output this batch consumes.
	BatchDependencies string `json:"batch_dependencies"`
}

// ProblemInfo is what an upload needs to know about a problem before it starts.
type ProblemInfo struct {
	Code            string
	IsPublic        bool
	ManuallyManaged bool
	TimeLimit       float64
	Rows            []Row
}

// source is where one case came from: the row it was read from and the file
// names the archive uses for it.
type source struct {
	Row           int // 1-based position among the rows
	Input, Output string
}

// grouping is the manifest the rows describe, with the row behind every case and
// the notes a preview must make.
type grouping struct {
	Manifest Manifest
	Sources  [][]source
	Notes    []string
	noPoints []int // the rows whose points were missing or not above zero
}

// rowsToManifest groups rows the way the judges do (admin.judgeCases in
// claoj/api/v2/admin): an S row opens a batch worth its own points, a loose C is
// a subtask of its own, and E, the next S or the end closes a batch. Zero or
// missing points count as 1, as they do on the server.
func rowsToManifest(rows []Row) (Manifest, error) {
	groups, err := groupRows(rows)
	return groups.Manifest, err
}

// groupRows does the same as rowsToManifest and keeps where every case came from.
// A loose C is a subtask of its own with its own points, and it does not join
// the batch a later S row opens, exactly as admin.judgeCases reads rows.
func groupRows(rows []Row) (grouping, error) {
	var result grouping
	open, opened, inBatch := -1, 0, false // the batch of the rows between S and E

	start := func(row Row, position int) int {
		index := len(result.Manifest.Subtasks)
		result.Manifest.Subtasks = append(result.Manifest.Subtasks, Subtask{Points: rowPoints(row), Pretest: row.IsPretest})
		result.Sources = append(result.Sources, nil)
		if row.Points == nil || *row.Points <= 0 {
			result.noPoints = append(result.noPoints, position)
		}
		return index
	}
	addCase := func(index int, row Row, position int) {
		result.Manifest.Subtasks[index].Cases = append(result.Manifest.Subtasks[index].Cases, Case{In: row.InputFile, Out: row.OutputFile})
		result.Sources[index] = append(result.Sources[index], source{Row: position, Input: row.InputFile, Output: row.OutputFile})
	}
	empty := func(row int) error {
		return fmt.Errorf("row %d closes a batch that has no cases", row)
	}

	for i, row := range rows {
		position := i + 1
		switch row.Type {
		case "S":
			if inBatch && len(result.Manifest.Subtasks[open].Cases) == 0 {
				return grouping{}, empty(position)
			}
			inBatch, open, opened = true, start(row, position), position
		case "C":
			if inBatch {
				addCase(open, row, position)
				break
			}
			index := start(row, position)
			addCase(index, row, position)
		case "E":
			if !inBatch {
				return grouping{}, fmt.Errorf("row %d ends a batch that was never started", position)
			}
			if len(result.Manifest.Subtasks[open].Cases) == 0 {
				return grouping{}, empty(position)
			}
			inBatch = false
		default:
			return grouping{}, fmt.Errorf("row %d has unknown type %q", position, row.Type)
		}
		if dependencies := strings.TrimSpace(row.BatchDependencies); dependencies != "" {
			result.Notes = append(result.Notes, fmt.Sprintf("  row %d depends on batch %s: a replace drops it, and a restored backup does not bring it back", position, dependencies))
		}
	}
	if inBatch && len(result.Manifest.Subtasks[open].Cases) == 0 {
		return grouping{}, empty(opened)
	}
	if len(result.noPoints) > 0 {
		result.Notes = append(result.Notes, noPointsNote(result.noPoints))
	}
	return result, nil
}

// rowPoints is the points one row is worth: zero or nothing at all is 1, as it
// is on the server.
func rowPoints(row Row) int {
	if row.Points == nil || *row.Points <= 0 {
		return 1
	}
	return *row.Points
}

// noPointsNote is the one preview line that says how many rows were missing a
// point value. A thousand of them would push the totals past the 50 KB cut.
func noPointsNote(rows []int) string {
	shown := min(len(rows), maxNamedRows)
	line := fmt.Sprintf("  %d rows have no points and count as 1: rows %s", len(rows), listNumbers(rows[:shown]))
	if len(rows) > shown {
		line += fmt.Sprintf(", and %d more", len(rows)-shown)
	}
	return line
}

// maxNamedRows is how many row numbers one preview line names.
const maxNamedRows = 5

// uploadInput is one call of upload_tests.
type uploadInput struct {
	Problem string `json:"problem" jsonschema:"the problem code: letters, digits, underscore, dot and dash"`
	Folder  string `json:"folder" jsonschema:"the test folder inside CLAOJ_DIR, holding tests.json and the test files"`
	Mode    string `json:"mode,omitempty" jsonschema:"replace or append; there is no default, so one of them is always needed"`
	Confirm string `json:"confirm,omitempty" jsonschema:"the code the first call returned; leave it out to get the preview"`
}

// uploadPlan is one prepared upload: what the site has, what the folder holds,
// and the fingerprint a confirmation code covers.
type uploadPlan struct {
	info        ProblemInfo
	pkg         *Package
	old         grouping
	folder      string
	folderPath  string // the resolved folder, so it can be told apart from a backup
	mode        string
	fingerprint string
	note        string      // a state the preview has to say
	existing    string      // a finished backup that is already there for this problem
	marked      []backupRef // marked backups of this problem, oldest first
}

// uploadingMarked reports whether the folder being uploaded is the marked backup
// itself. In that case the original tests are already safe here, so a failed
// backup of the half-finished state on the site may be gone through.
func (p *uploadPlan) uploadingMarked() bool {
	return len(p.marked) > 0 && p.folderPath != "" && p.folderPath == p.marked[0].dir
}

// uploadTests previews an upload, or runs it with a confirmation code. One
// mutex is held over the whole confirmed call, planning included, so a second
// confirmed call cannot run into the first: it sees the changed rows and its code
// no longer fits.
func (app *App) uploadTests(ctx context.Context, req *mcp.CallToolRequest, in uploadInput) (*mcp.CallToolResult, any, error) {
	code := strings.TrimSpace(in.Confirm)
	if code == "" {
		plan, err := app.uploadPlan(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		// The action, the code and the instructions come before the details, so
		// a long preview is the only part the cut can reach.
		preamble := fmt.Sprintf("%s of %s from %s, mode %s, is ready to run.\n"+
			"Run upload_tests again with confirm %q to send it. The code works once, for this exact request, and lasts %s. "+
			"It also covers the contents of the test files: edit one and ask for a new preview.",
			toolUploadTests, plan.info.Code, plan.folder, plan.mode, app.Confirm.Issue(plan.fingerprint), confirmationLifetime)
		return app.text(preamble + "\n" + plan.preview()), nil, nil
	}

	app.UploadMu.Lock()
	defer app.UploadMu.Unlock()

	plan, err := app.uploadPlan(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	if err := app.Confirm.Use(code, plan.fingerprint); err != nil {
		return nil, nil, err
	}

	state := &uploadState{code: plan.info.Code, mode: plan.mode, marked: plan.marked}
	answer, err := app.runUpload(ctx, plan, state)
	if err != nil {
		return nil, nil, state.stopped(err)
	}
	return app.text(answer), nil, nil
}

// uploadPlan loads the folder and the site, refuses what may not be uploaded and
// fixes the fingerprint. Both calls run it, so the second call checks the same
// facts again and then uses exactly the package it loaded.
func (app *App) uploadPlan(ctx context.Context, in uploadInput) (*uploadPlan, error) {
	code, err := checkedCode(toolUploadTests, in.Problem)
	if err != nil {
		return nil, err
	}
	mode, err := uploadMode(in.Mode)
	if err != nil {
		return nil, err
	}
	folder := strings.TrimSpace(in.Folder)
	if folder == "" {
		return nil, fmt.Errorf("%s needs the folder that holds tests.json and the test files", toolUploadTests)
	}
	folderPath, err := app.Files.Resolve(folder)
	if err != nil {
		return nil, fmt.Errorf("test folder %q: %w", folder, err)
	}
	pkg, err := LoadPackage(app.Files, folder)
	if err != nil {
		return nil, err
	}
	info, err := app.problemInfo(ctx, code)
	if err != nil {
		return nil, err
	}
	old, err := groupRows(info.Rows)
	if err != nil {
		return nil, fmt.Errorf("the tests %s has now: %w", code, err)
	}
	site, err := app.checkSite(ctx, info)
	if err != nil {
		return nil, err
	}
	return &uploadPlan{
		info:        info,
		pkg:         pkg,
		old:         old,
		folder:      folder,
		folderPath:  folderPath,
		mode:        mode,
		fingerprint: fingerprint(code, folder, mode, pkg.Hash, info.Rows),
		note:        site.note,
		existing:    site.backup,
		marked:      site.marked,
	}, nil
}

// checkedCode checks a problem code, which also names a backup folder. The tool
// name is only for the error text.
func checkedCode(tool, raw string) (string, error) {
	code := strings.TrimSpace(raw)
	if code == "" {
		return "", fmt.Errorf("%s needs the problem code", tool)
	}
	if code == "." || code == ".." || !problemCodeRe.MatchString(code) {
		return "", fmt.Errorf("the problem code %q is not usable: use letters, digits, underscore, dot and dash", raw)
	}
	return code, nil
}

// uploadMode reads the mode. There is no default: a missing or unknown mode is
// an error that lists both.
func uploadMode(raw string) (string, error) {
	switch mode := strings.ToLower(strings.TrimSpace(raw)); mode {
	case uploadModeReplace:
		return uploadModeReplace, nil
	case uploadModeAppend:
		return uploadModeAppend, nil
	case "":
		return "", fmt.Errorf("%s needs a mode: replace or append; there is no default", toolUploadTests)
	default:
		return "", fmt.Errorf("the mode %q is not one of replace or append; there is no default, so nothing was sent", raw)
	}
}

// problemPath builds the path of one problem, with the code escaped. The code
// may only hold safe characters, so the escaped form is one segment.
func problemPath(code string) string {
	return "/api/admin/problem/" + url.PathEscape(code)
}

// problemInfo reads a problem's settings and its test rows.
func (app *App) problemInfo(ctx context.Context, code string) (ProblemInfo, error) {
	path := problemPath(code)
	info := ProblemInfo{Code: code}

	resp, err := app.Client.JSON(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return ProblemInfo{}, fmt.Errorf("loading problem %s: %w", code, err)
	}
	var profile struct {
		Code              *string `json:"code"`
		IsPublic          *bool   `json:"is_public"`
		IsManuallyManaged *bool   `json:"is_manually_managed"`
		TimeLimit         float64 `json:"time_limit"`
	}
	if err := json.Unmarshal(resp.Body, &profile); err != nil {
		return ProblemInfo{}, fmt.Errorf("loading problem %s: the answer is not readable: %w", code, err)
	}
	// Both flags decide whether an upload is safe, so a missing one is refused
	// instead of read as false.
	var missing []string
	if profile.IsPublic == nil {
		missing = append(missing, "is_public")
	}
	if profile.IsManuallyManaged == nil {
		missing = append(missing, "is_manually_managed")
	}
	if len(missing) > 0 {
		return ProblemInfo{}, fmt.Errorf("loading problem %s: the answer had no %s, so a safe upload cannot be told apart from a risky one; upload nothing until the site says", code, strings.Join(missing, " and "))
	}
	info.IsPublic, info.ManuallyManaged, info.TimeLimit = *profile.IsPublic, *profile.IsManuallyManaged, profile.TimeLimit

	// Every later path uses the code the server returned: the database ignores
	// letter case, but the chunk folder and the backup folder do not.
	returned := ""
	if profile.Code != nil {
		returned = strings.TrimSpace(*profile.Code)
	}
	if returned == "" {
		return ProblemInfo{}, fmt.Errorf("loading problem %s: the answer had no code, so the name of a chunk folder cannot be checked", code)
	}
	if _, err := checkedCode("the problem read", returned); err != nil {
		return ProblemInfo{}, fmt.Errorf("loading problem %s: CLAOJ answered the code %q, which is not usable: %w", code, returned, err)
	}
	info.Code = returned

	data, err := app.Client.JSON(ctx, http.MethodGet, path+"/data", nil, nil)
	if err != nil {
		return ProblemInfo{}, fmt.Errorf("loading the tests of %s: %w", code, err)
	}
	var payload struct {
		TestCases *[]Row `json:"test_cases"`
	}
	if err := json.Unmarshal(data.Body, &payload); err != nil {
		return ProblemInfo{}, fmt.Errorf("loading the tests of %s: the answer is not readable: %w", code, err)
	}
	if payload.TestCases == nil {
		return ProblemInfo{}, fmt.Errorf("loading the tests of %s: the answer had no test_cases, so it cannot be said what is there", code)
	}
	info.Rows = *payload.TestCases
	return info, nil
}

// siteState is what the check of the site found: the note a preview has to make,
// a finished backup that is already there, and the marked backups.
type siteState struct {
	note   string
	backup string
	marked []backupRef
}

// checkSite refuses what an upload may not touch and returns what a preview has
// to make. Deleting every row leaves the old archive on the server, so rows with
// an archive behind them are refused, unless a finished backup of exactly this
// problem is already there: that state means a replace failed, and the backup
// that is there is the one to name. A marked backup is one whose replace did not
// finish, so it is named in every preview and report.
func (app *App) checkSite(ctx context.Context, info ProblemInfo) (siteState, error) {
	if info.ManuallyManaged {
		return siteState{}, fmt.Errorf("%s is marked is_manually_managed: its tests were set up by hand, so a preview and a backup would be incomplete; set them on the site", info.Code)
	}
	marked, err := markedBackups(app.Files, info.Code)
	if err != nil {
		return siteState{}, err
	}
	if len(info.Rows) > 0 {
		if len(marked) == 0 {
			return siteState{}, nil
		}
		return siteState{marked: marked, note: markedNote(info.Code, marked)}, nil
	}
	hasArchive, err := app.hasArchive(ctx, info.Code)
	if err != nil {
		return siteState{}, err
	}
	if !hasArchive {
		return siteState{}, nil // a new problem: nothing is there to lose
	}
	if len(marked) > 0 {
		return siteState{marked: marked, note: markedNote(info.Code, marked)}, nil
	}
	if backup, ok := newestBackup(app.Files, info.Code); ok {
		return siteState{
			backup: backup,
			note:   fmt.Sprintf("CLAOJ has no test rows but still has the old test archive, and a finished backup of %s is already at %s. That is the state a failed replace leaves, so nothing new is backed up.", info.Code, backup),
		}, nil
	}
	return siteState{}, fmt.Errorf("%s has no test rows, but CLAOJ still has a test archive: its tests were set up by hand, or a replace failed and left the archive behind. Nothing is deleted before that is settled", info.Code)
}

// markedNote says that an earlier replace did not finish, names the folder that
// holds the tests from before it (the oldest marked one) and says what a setter who
// has fixed the tests since then has to do. The marker can be stale, so nothing here
// claims what the site holds now.
func markedNote(code string, marked []backupRef) string {
	var answer strings.Builder
	fmt.Fprintf(&answer, "An earlier replace of %s did not finish, so the tests CLAOJ has may not be the ones you expect. ", code)
	fmt.Fprintf(&answer, "The tests from before that replace are in %s. ", marked[0].path)
	answer.WriteString("If you have fixed the tests on the site since then, delete UNFINISHED.txt from that folder first.")
	for _, other := range marked[1:] {
		fmt.Fprintf(&answer, " %s is marked too, and holds the tests from before a later unfinished replace.", other.path)
	}
	return answer.String()
}

// hasArchive reports whether CLAOJ has a test archive for a problem. It
// downloads it to a temporary file and removes it, because the API has no cheaper
// answer than the download itself.
func (app *App) hasArchive(ctx context.Context, code string) (bool, error) {
	dest := filepath.Join(app.Files.root, "."+code+".probe.zip")
	os.Remove(dest) // a leftover of an interrupted run
	_, err := app.Client.Download(ctx, problemPath(code)+"/data/download", dest)
	os.Remove(dest)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
			return false, nil
		}
		return false, fmt.Errorf("checking whether %s has a test archive: %w", code, err)
	}
	return true, nil
}

// preview shows what is on the site and what the upload would put there. The
// short lines come first: a warning, the notes and both totals. Everything the
// caller has to act on stays inside the cap even when the lists are cut.
func (p *uploadPlan) preview() string {
	var answer strings.Builder
	if p.info.IsPublic {
		fmt.Fprintf(&answer, "Problem %s is public: submissions judged midway may be scored on partial tests.\n", p.info.Code)
	} else {
		fmt.Fprintf(&answer, "Problem %s is hidden.\n", p.info.Code)
	}
	if p.info.TimeLimit > 0 {
		fmt.Fprintf(&answer, "Time limit %s seconds.\n", seconds(p.info.TimeLimit))
	}
	if p.note != "" {
		answer.WriteString(p.note + "\n")
	}
	for _, note := range p.old.Notes {
		answer.WriteString(note + "\n")
	}
	oldSubtasks, oldCases, oldPoints := sumManifest(p.old.Manifest.Subtasks)
	fmt.Fprintf(&answer, "\nOld tests: %s, %s, %d points.\n", subtasksWord(oldSubtasks), casesWord(oldCases), oldPoints)
	newSubtasks, newCases, newPoints := sumPackage(p.pkg.Subtasks)
	fmt.Fprintf(&answer, "New tests: %s, %s, %d points.\n", subtasksWord(newSubtasks), casesWord(newCases), newPoints)

	answer.WriteString("\nOld tests, as CLAOJ has them now:\n")
	if len(p.old.Manifest.Subtasks) == 0 {
		answer.WriteString("  none\n")
	}
	for i, subtask := range p.old.Manifest.Subtasks {
		answer.WriteString(subtaskLine(i+1, subtask.Points, subtask.Pretest, len(subtask.Cases)) + "\n")
	}

	answer.WriteString("\nNew tests, from " + p.folder + ":\n")
	for i, packed := range p.pkg.Subtasks {
		answer.WriteString(subtaskLine(i+1, packed.Points, packed.Pretest, packed.Cases) + "\n")
	}
	if p.pkg.FixedCRLF > 0 {
		fmt.Fprintf(&answer, "  %s had CRLF line endings and go up as LF, in the upload only.\n", filesWord(p.pkg.FixedCRLF))
	}
	if p.mode == uploadModeAppend {
		answer.WriteString("  Append keeps the rows above and adds these after them.\n")
	} else if len(p.info.Rows) == 0 {
		answer.WriteString("  There are no rows to back up.\n")
	} else if p.uploadingMarked() {
		// The backup of the half-finished state may itself fail on a missing file,
		// and then it is gone through, so the delete is not promised a backup.
		answer.WriteString("  Replace deletes every row above first.\n")
		answer.WriteString("  If any test file is missing from CLAOJ's archive, ALL tests now on CLAOJ are deleted without a backup.\n")
	} else {
		answer.WriteString("  Replace deletes every row above first, and the rows are backed up to claoj-backups/ before that.\n")
	}
	return answer.String()
}

// subtasksWord is the count of subtasks as a preview says it.
func subtasksWord(n int) string {
	if n == 1 {
		return "1 subtask"
	}
	return fmt.Sprintf("%d subtasks", n)
}

// sumManifest totals what a manifest holds: subtasks, cases and points.
func sumManifest(subtasks []Subtask) (count, cases, points int) {
	for _, subtask := range subtasks {
		cases += len(subtask.Cases)
		points += subtask.Points
	}
	return len(subtasks), cases, points
}

// sumPackage totals what a package holds, the same way.
func sumPackage(subtasks []Packed) (count, cases, points int) {
	for _, packed := range subtasks {
		cases += packed.Cases
		points += packed.Points
	}
	return len(subtasks), cases, points
}

// subtaskLine is one short line describing one subtask.
func subtaskLine(number, points int, pretest bool, cases int) string {
	line := fmt.Sprintf("  subtask %d: %s, %d points", number, casesWord(cases), points)
	if pretest {
		line += ", pretest"
	}
	return line
}

func casesWord(n int) string {
	if n == 1 {
		return "1 case"
	}
	return fmt.Sprintf("%d cases", n)
}

// seconds writes a time limit as it was given.
func seconds(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// expectedManifest is what the site should hold once the upload is done: the
// folder's subtasks, and for append the old ones unchanged before them.
func (p *uploadPlan) expectedManifest() []Subtask {
	fresh := make([]Subtask, 0, len(p.pkg.Subtasks))
	for _, packed := range p.pkg.Subtasks {
		fresh = append(fresh, Subtask{Points: packed.Points, Pretest: packed.Pretest, Cases: make([]Case, packed.Cases)})
	}
	if p.mode != uploadModeAppend {
		return fresh
	}
	return append(append([]Subtask{}, p.old.Manifest.Subtasks...), fresh...)
}

// uploadState is what an upload has done so far, so that a failure can say
// exactly what is on the site now.
type uploadState struct {
	code, mode string
	backup     string      // the backup this run made
	marked     []backupRef // the marked backups that were there, oldest first
	marker     string      // the folder this run marked, "" when it marked none
	note       string      // something the report has to say
	deleted    string      // "", "yes", "no" or "unclear"
	uploaded   []int
	unclear    []int
	saved      []int // saved on the site, but the judges did not get them
	checking   bool  // the final read-back is what failed
}

// runUpload sends the tests, and for a replace backs the old ones up first.
// Everything that makes no row comes before the first change, so a failure there
// says plainly that nothing on the site changed:
//
//	a. every chunk of every subtask, each with its own upload id
//	b. the backup, for a replace of a problem with rows
//	c. the rows are read again, and the run stops when they are not the plan's
//	d. the run stops when the call was cancelled
//	e. the marker, then the delete, for a replace
//	f. the type=batch call of every subtask, in order — the only call that makes
//	   rows, so it is the only one whose failure may be unclear
//	g. the result is read back and compared
//
// From (e) on a cancelled call may not stop the run midway, so those requests run
// on a context that keeps its own time limit.
func (app *App) runUpload(ctx context.Context, plan *uploadPlan, state *uploadState) (string, error) {
	code := plan.info.Code
	replacing := plan.mode == uploadModeReplace
	backing := replacing && len(plan.info.Rows) > 0
	// The backup that is already there is named in every report, whether a new one
	// is made or not.
	state.backup = plan.existing

	// (a) every chunk of every subtask. A chunk fills the server's temporary
	// folder and makes no row, so a failed chunk changes nothing.
	ids := make([]string, len(plan.pkg.Subtasks))
	counts := make([]int, len(plan.pkg.Subtasks))
	for i, packed := range plan.pkg.Subtasks {
		id, chunks, err := app.sendChunks(ctx, code, i+1, packed)
		if err != nil {
			return "", fmt.Errorf("subtask %d did not go through: %w", i+1, err)
		}
		ids[i], counts[i] = id, chunks
	}

	// (b) the backup of the tests that are there now.
	if backing {
		folder, note, err := app.backupForReplace(ctx, plan)
		if err != nil {
			return "", err
		}
		state.backup, state.note = folder, note
	}

	// (c) the rows are read again, so nothing is deleted behind a plan made
	// minutes ago while the site moved on.
	if err := app.rowsStillMatch(ctx, plan); err != nil {
		return "", err
	}
	// (d) a cancelled call stops before the first change.
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("the call stopped before the first change: %w; nothing on the site changed, so run it again", err)
	}
	live := context.WithoutCancel(ctx)

	// (e) the marker says the replace did not finish, and only the type=batch call
	// of (f) may create rows, so it is written before the delete goes out. A
	// second marker must not hide a marked backup that is already there.
	if backing && len(plan.marked) == 0 {
		if err := markUnfinished(app.Files, state.backup); err != nil {
			return "", err
		}
		state.marker = state.backup
	}
	if replacing {
		if err := app.deleteRows(live, code); err != nil {
			if mayHaveApplied(err) {
				state.deleted = "unclear"
			} else {
				state.deleted = "no"
				if state.marker != "" {
					unmark(app.Files, state.marker) // the delete was certainly refused
					state.marker, state.marked = "", nil
				}
			}
			return "", fmt.Errorf("deleting the old tests went wrong: %w", err)
		}
		state.deleted = "yes"
	}

	// (f) the batch call of every subtask, in order.
	for i, packed := range plan.pkg.Subtasks {
		number := i + 1
		if err := app.sendBatch(live, code, number, packed, ids[i], counts[i]); err != nil {
			var notSynced *notSyncedError
			switch {
			case errors.As(err, &notSynced):
				state.saved = append(state.saved, number)
			case mayHaveApplied(err):
				state.unclear = append(state.unclear, number)
			}
			return "", fmt.Errorf("subtask %d did not go through: %w", number, err)
		}
		state.uploaded = append(state.uploaded, number)
	}

	// (g) read the result back, and only then take the markers away. An append
	// leaves them alone: the marked backup still holds the original tests.
	state.checking = true
	if err := app.compareAfterUpload(live, plan); err != nil {
		return "", err
	}
	state.checking = false
	if replacing {
		if err := clearMarkers(app.Files, code); err != nil {
			state.marker = ""
			state.note = "The upload finished and passed its final check; only the marker file is left to remove by hand."
			return doneText(state, plan), fmt.Errorf("the upload finished: %w", err)
		}
	}
	// The folders stay named in the report even once their markers are gone: they
	// are still the backups to restore from.
	return doneText(state, plan), nil
}

// backupForReplace makes the backup of the tests that are there now. A marked
// backup means an earlier replace did not finish, so the state on the site is the
// half-finished one and the marked folder holds the original tests.
func (app *App) backupForReplace(ctx context.Context, plan *uploadPlan) (folder, note string, err error) {
	made, err := app.backup(ctx, plan.info)
	switch {
	case err == nil:
		return made, "", nil
	case len(plan.marked) == 0:
		return "", "", fmt.Errorf("the backup failed: %w", err)
	case !plan.uploadingMarked():
		// A stale marker must not allow an unbacked delete of the site.
		return "", "", fmt.Errorf("the backup failed: %w; the tests from before the unfinished replace are in %s, so restore that folder first", err, plan.marked[0].path)
	case isMissingFromArchive(err):
		// The folder being uploaded is the marked backup and the only thing missing
		// is a test file CLAOJ's archive does not hold, so the tests in that folder
		// are safe here: the state on the site may go without a backup of its own.
		return "", "The tests that were on CLAOJ just before this run were not saved: " + err.Error(), nil
	default:
		// A 503, a full disk or anything else is not a half-finished state: the tests
		// on the site may exist nowhere else, so nothing is deleted.
		return "", "", fmt.Errorf("the backup failed: %w; only a test file missing from CLAOJ's archive is gone through, so nothing changed", err)
	}
}

// rowsStillMatch reads the rows again and reports whether they are still the rows
// the plan covered.
func (app *App) rowsStillMatch(ctx context.Context, plan *uploadPlan) error {
	info, err := app.problemInfo(ctx, plan.info.Code)
	if err != nil {
		return fmt.Errorf("reading the tests again: %w", err)
	}
	if !sameRows(plan.info.Rows, info.Rows) {
		return fmt.Errorf("the tests of %s changed while the upload was prepared: nothing on the site changed, so ask for a new preview", plan.info.Code)
	}
	return nil
}

// sameRows compares two lists of rows by their JSON, which keeps the point values
// and the file names it has to compare.
func sameRows(want, got []Row) bool {
	if len(want) != len(got) {
		return false
	}
	left, err := json.Marshal(want)
	if err != nil {
		return false
	}
	right, err := json.Marshal(got)
	return err == nil && bytes.Equal(left, right)
}

// deleteRows removes every test row. The answer's judge_synced is ignored: after
// the delete there are no tests left to sync.
func (app *App) deleteRows(ctx context.Context, code string) error {
	_, err := app.Client.JSON(ctx, http.MethodDelete, problemPath(code)+"/data/testcases", nil, nil)
	return err
}

// sendChunks sends one subtask's zip in 8 MiB slices, before anything on the site
// changes, and returns the upload id the batch call has to name. A chunk makes no
// row, so a chunk that died on the way is certain, not "may have gone through".
func (app *App) sendChunks(ctx context.Context, code string, number int, packed Packed) (string, int, error) {
	uploadID, err := newUploadID()
	if err != nil {
		return "", 0, err
	}
	chunks := splitBytes(packed.Zip, zipChunkSize)
	for index, chunk := range chunks {
		if _, err := app.Client.Multipart(ctx, http.MethodPost, problemPath(code)+"/data/chunk",
			map[string]string{"upload_id": uploadID, "index": strconv.Itoa(index)},
			map[string]File{"chunk": {Name: "chunk", Data: chunk}}); err != nil {
			return "", 0, fmt.Errorf("chunk %d of subtask %d: %w", index, number,
				certainError(http.MethodPost, problemPath(code)+"/data/chunk", err))
		}
	}
	return uploadID, len(chunks), nil
}

// sendBatch is the type=batch call of one subtask. It is the only call that makes
// rows, so it is the only upload whose failure can be unclear.
func (app *App) sendBatch(ctx context.Context, code string, number int, packed Packed, uploadID string, chunks int) error {
	fields := map[string]string{
		"type":           "batch",
		"upload_id":      uploadID,
		"chunks":         strconv.Itoa(chunks),
		"filename":       archiveName,
		"subtask_points": strconv.Itoa(packed.Points),
		"pretest":        strconv.FormatBool(packed.Pretest),
	}
	resp, err := app.Client.Multipart(ctx, http.MethodPost, problemPath(code)+"/data", fields, map[string]File{})
	if err != nil {
		return err
	}
	return syncError(number, resp.Body)
}

// newUploadID makes one upload id: 16 random bytes as hex, new for every
// subtask, in the form the server accepts.
func newUploadID() (string, error) {
	buf := make([]byte, uploadIDBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("an upload id could not be made: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// splitBytes cuts data into slices of at most size bytes.
func splitBytes(data []byte, size int64) [][]byte {
	var chunks [][]byte
	for len(data) > 0 {
		end := min(len(data), int(size))
		chunks = append(chunks, data[:end])
		data = data[end:]
	}
	return chunks
}

// syncError checks one batch answer: judge_synced must be exactly true, and the
// server's message is kept when it is not. A failure of this kind means the
// subtask was saved but did not reach the judges, so it is a notSyncedError.
func syncError(number int, body []byte) error {
	var answer struct {
		JudgeSynced    *bool  `json:"judge_synced"`
		JudgeSyncError string `json:"judge_sync_error"`
	}
	_ = json.Unmarshal(body, &answer) // a body that is not JSON means nothing was reported
	if answer.JudgeSynced != nil && *answer.JudgeSynced {
		return nil
	}
	reason := strings.TrimSpace(answer.JudgeSyncError)
	if reason == "" {
		reason = strings.TrimSpace(apiErrorMessage(body))
	}
	if reason == "" {
		reason = "the answer did not say"
	}
	if answer.JudgeSynced == nil {
		return &notSyncedError{message: fmt.Sprintf("subtask %d is saved, but the answer had no judge_synced: true; judge_sync_error: %s", number, reason)}
	}
	return &notSyncedError{message: fmt.Sprintf("subtask %d is saved, but the judges did not get the tests; judge_sync_error: %s", number, reason)}
}

// notSyncedError is a batch answer that saved the subtask on the site but did not
// send it to the judges. The tests are there, so it is reported differently from
// a subtask that never went up.
type notSyncedError struct{ message string }

func (e *notSyncedError) Error() string { return e.message }

// compareAfterUpload reads the site back and compares it with what the upload
// asked for.
func (app *App) compareAfterUpload(ctx context.Context, plan *uploadPlan) error {
	info, err := app.problemInfo(ctx, plan.info.Code)
	if err != nil {
		return err
	}
	groups, err := groupRows(info.Rows)
	if err != nil {
		return fmt.Errorf("the tests CLAOJ has now: %w", err)
	}
	want := plan.expectedManifest()
	got := groups.Manifest.Subtasks
	if len(want) != len(got) {
		return fmt.Errorf("CLAOJ has %d subtasks, the upload asked for %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Points != want[i].Points {
			return fmt.Errorf("subtask %d: CLAOJ has %d points, the upload asked for %d", i+1, got[i].Points, want[i].Points)
		}
		if got[i].Pretest != want[i].Pretest {
			return fmt.Errorf("subtask %d: CLAOJ has pretest %v, the upload asked for %v", i+1, got[i].Pretest, want[i].Pretest)
		}
		if len(got[i].Cases) != len(want[i].Cases) {
			return fmt.Errorf("subtask %d: CLAOJ has %d cases, the upload asked for %d", i+1, len(got[i].Cases), len(want[i].Cases))
		}
	}
	return nil
}

// stopped builds the report of an upload that did not finish: whether the old
// tests were deleted, which subtasks are up, where the backup is and how to
// restore it. The folder it names is the original tests: the oldest marked backup
// when one is there, and never a backup made of a half-finished state.
func (s *uploadState) stopped(cause error) error {
	var answer strings.Builder
	fmt.Fprintf(&answer, "%s of %s, mode %s, stopped: %v\n", toolUploadTests, s.code, s.mode, cause)
	if s.deleted == "" && len(s.uploaded) == 0 && len(s.saved) == 0 && len(s.unclear) == 0 {
		answer.WriteString("  Nothing on the site changed: no test row was made.\n")
	}
	switch s.deleted {
	case "yes":
		answer.WriteString("  Old tests: deleted.\n")
	case "unclear":
		answer.WriteString("  Old tests: deleted or not; the DELETE never answered.\n")
	default:
		answer.WriteString("  Old tests: not deleted.\n")
	}
	fmt.Fprintf(&answer, "  Subtasks uploaded: %s.\n", listNumbers(s.uploaded))
	if len(s.saved) > 0 {
		fmt.Fprintf(&answer, "  Subtask %s is saved on the site but was not sent to the judges.\n", listNumbers(s.saved))
	}
	if len(s.unclear) > 0 {
		fmt.Fprintf(&answer, "  Subtask %s may have gone through: check the tests on the site before uploading again.\n", listNumbers(s.unclear))
	}
	if s.checking {
		fmt.Fprintf(&answer, "  Every subtask was accepted; only the final check failed.\n")
	}
	if s.note != "" {
		answer.WriteString("  " + s.note + "\n")
	}
	for _, line := range s.restoreLines("  ") {
		answer.WriteString(line + "\n")
	}
	return errors.New(answer.String())
}

// restoreLines names the backup folders a report has to explain, and says what each
// one holds as a fact: the oldest marked folder holds the tests from before the
// replace that did not finish, and a folder this run made holds the tests that were
// on CLAOJ just before it. Both get a way back. indent is the report's indent.
func (s *uploadState) restoreLines(indent string) []string {
	restore := func(folder string) string {
		return fmt.Sprintf("%sRestore it with: %s problem %s, folder %s, mode replace.", indent, toolUploadTests, s.code, folder)
	}
	if len(s.marked) == 0 {
		if s.backup == "" {
			return nil
		}
		return []string{indent + "Backup: " + s.backup, restore(s.backup)}
	}

	marked := s.marked[0].path
	lines := []string{fmt.Sprintf("%s%s: the tests from before the replace that did not finish.", indent, marked)}
	fresh := s.backup != "" && s.backup != marked
	if fresh {
		lines = append(lines, fmt.Sprintf("%s%s: the tests that were on CLAOJ just before this run.", indent, s.backup))
		lines = append(lines, indent+"To undo this run, restore the second. To go back to before the unfinished replace, restore the first.")
	}
	lines = append(lines, restore(marked))
	if fresh {
		lines = append(lines, restore(s.backup))
	}
	return lines
}

// doneText is the answer of an upload that finished.
func doneText(state *uploadState, plan *uploadPlan) string {
	var answer strings.Builder
	fmt.Fprintf(&answer, "%s of %s: %d subtasks uploaded (%s), and every answer said judge_synced: true.\n",
		toolUploadTests, state.code, len(state.uploaded), state.mode)
	if plan.pkg.FixedCRLF > 0 {
		fmt.Fprintf(&answer, "%s had CRLF line endings and went up as LF, in the upload only.\n", filesWord(plan.pkg.FixedCRLF))
	}
	if state.note != "" {
		answer.WriteString(state.note + "\n")
	}
	for _, line := range state.restoreLines("") {
		answer.WriteString(line + "\n")
	}
	if plan.info.IsPublic {
		answer.WriteString("The problem is public, so submissions judged midway may have been scored on partial tests.\n")
	}
	return answer.String()
}

// listNumbers names a list of subtask numbers.
func listNumbers(list []int) string {
	if len(list) == 0 {
		return "none"
	}
	texts := make([]string, 0, len(list))
	for _, number := range list {
		texts = append(texts, strconv.Itoa(number))
	}
	return strings.Join(texts, ", ")
}

func filesWord(n int) string {
	if n == 1 {
		return "1 file"
	}
	return fmt.Sprintf("%d files", n)
}
