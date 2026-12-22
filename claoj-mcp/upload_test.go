package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uploadFolderFiles is the test folder every upload test uploads: subtask 1 is
// one case worth 30 points, subtask 2 is a pretest worth 70 points with two
// cases. One input has CRLF line endings, so the upload must fix them.
var uploadFolderFiles = map[string]string{
	"s1-01.in":  "1\r\n",
	"s1-01.out": "one\n",
	"s2-01.in":  "2\n",
	"s2-01.out": "two\n",
	"s2-02.in":  "3\n",
	"s2-02.out": "three\n",
}

// problemSite is a fake CLAOJ problem: it keeps one problem's test rows in the
// real JSON shape, answers the data endpoints the way the server does, and
// records every request in order, with the form fields of a multipart request.
type problemSite struct {
	mu       sync.Mutex
	requests []string
	rows     []Row
	files    map[string][]byte // keyed by the file name a row uses
	chunks   map[string]map[int][]byte

	isPublic        bool
	manuallyManaged bool
	timeLimit       float64
	archive         []byte // nil means CLAOJ has no archive, which answers 404

	// profileJSON answers the problem read with exactly this body, so a test can
	// take a field away the way a changed API would.
	profileJSON string
	// omitTestCases answers the data read without the test_cases field.
	omitTestCases bool

	// answer returns the status and JSON body of one batch upload. A nil answer
	// is the normal one: 200 with judge_synced true.
	answer func(number int, fields map[string]string) (int, string)

	// chunkStatus answers every chunk request with this status, 0 being the
	// normal one.
	chunkStatus int

	// downloadStatus answers the archive download with this status, 0 being the
	// normal one.
	downloadStatus int

	// hook runs before every request and after runs once its answer is out, both
	// with the request number, so a test can stop the call at a chosen point.
	hook  func(number int)
	after func(number int)
}

// oldRows is what a problem has before an upload: a batch of two cases worth 10
// points, a second batch of one case worth 5 points that depends on the first,
// and a case with no points at all.
func oldRows() []Row {
	points := func(n int) *int { return &n }
	return []Row{
		{ID: 1, Order: 1, Type: "S", Points: points(10)},
		{ID: 2, Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
		{ID: 3, Order: 3, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
		{ID: 4, Order: 4, Type: "E"},
		{ID: 5, Order: 5, Type: "S", Points: points(5), BatchDependencies: "1"},
		{ID: 6, Order: 6, Type: "C", InputFile: "3.in", OutputFile: "3.out"},
		{ID: 7, Order: 7, Type: "E"},
		{ID: 8, Order: 8, Type: "C", InputFile: "4.in", OutputFile: "4.out"},
	}
}

// oldFiles is what the archive holds, by the file name a row uses.
func oldFiles() map[string]string {
	return map[string]string{
		"1.in": "1\n", "1.out": "one\n",
		"2.in": "2\n", "2.out": "two\n",
		"3.in": "3\n", "3.out": "three\n",
		"4.in": "4\n", "4.out": "four\n",
		"notes.txt": "no row uses this file\n",
	}
}

// oldArchive is the archive CLAOJ serves for oldRows.
func oldArchive() []byte { return archiveOf(oldFiles()) }

// looseRows is an older problem's layout: six cases with no S or E rows at all,
// each with its own points and one of them a pretest.
func looseRows() []Row {
	return []Row{
		{ID: 1, Order: 1, Type: "C", Points: ptrInt(10), InputFile: "1.in", OutputFile: "1.out"},
		{ID: 2, Order: 2, Type: "C", Points: ptrInt(20), InputFile: "2.in", OutputFile: "2.out"},
		{ID: 3, Order: 3, Type: "C", Points: ptrInt(5), IsPretest: true, InputFile: "3.in", OutputFile: "3.out"},
		{ID: 4, Order: 4, Type: "C", Points: ptrInt(70), InputFile: "4.in", OutputFile: "4.out"},
		{ID: 5, Order: 5, Type: "C", InputFile: "5.in", OutputFile: "5.out"},
		{ID: 6, Order: 6, Type: "C", Points: ptrInt(3), InputFile: "6.in", OutputFile: "6.out"},
	}
}

// looseFiles is the archive of looseRows: one entry per file name a row uses.
func looseFiles() map[string]string {
	return map[string]string{
		"1.in": "1\n", "1.out": "one\n",
		"2.in": "2\n", "2.out": "two\n",
		"3.in": "3\n", "3.out": "three\n",
		"4.in": "4\n", "4.out": "four\n",
		"5.in": "5\n", "5.out": "five\n",
		"6.in": "6\n", "6.out": "six\n",
	}
}

func looseArchive() []byte { return archiveOf(looseFiles()) }

// withFileContents stores the archive's contents as the files the rows name, so a
// snapshot can be taken before any upload.
func (s *problemSite) withFileContents(files map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files = make(map[string][]byte, len(files))
	for name, content := range files {
		s.files[name] = []byte(content)
	}
}

// archiveOf builds a zip with the given entries.
func archiveOf(entries map[string]string) []byte {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, name := range sortedKeys(entries) {
		part, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: zipModTime})
		if err != nil {
			panic(err)
		}
		if _, err := part.Write([]byte(entries[name])); err != nil {
			panic(err)
		}
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func (s *problemSite) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		fields, uploads := readForm(req)
		number := len(s.requests) + 1
		if s.hook != nil {
			s.hook(number)
		}
		if s.after != nil {
			defer s.after(number)
		}
		// The problem code may come back in another letter case, so the problem
		// segment is matched without case.
		rest := ""
		if segments := strings.SplitN(strings.TrimPrefix(req.URL.Path, "/api/admin/problem/"), "/", 2); len(segments) > 1 {
			rest = "/" + segments[1]
		}

		s.mu.Lock()
		s.requests = append(s.requests, logEntry(req.Method, req.URL.RequestURI(), fields))
		s.mu.Unlock()

		switch {
		case req.Method == http.MethodGet && rest == "":
			if s.profileJSON != "" {
				respond(w, http.StatusOK, "application/json", s.profileJSON)
				return
			}
			writeJSON(w, s.profile())
		case req.Method == http.MethodGet && rest == "/data":
			if s.omitTestCases {
				respond(w, http.StatusOK, "application/json", `{"problem":"A","has_data":true,"test_case_count":0}`)
				return
			}
			writeJSON(w, s.data())
		case req.Method == http.MethodGet && rest == "/data/download":
			s.mu.Lock()
			archive := s.archive
			s.mu.Unlock()
			if s.downloadStatus != 0 {
				respond(w, s.downloadStatus, "application/json", `{"error":"the site is busy"}`)
				return
			}
			if len(archive) == 0 {
				respond(w, http.StatusNotFound, "application/json", `{"error":"no test data"}`)
				return
			}
			w.Header().Set("Content-Type", "application/zip")
			w.WriteHeader(http.StatusOK)
			w.Write(archive)
		case req.Method == http.MethodPost && rest == "/data/chunk":
			if s.chunkStatus != 0 {
				respond(w, s.chunkStatus, "application/json", `{"error":"the proxy timed out waiting for the answer"}`)
				return
			}
			s.chunk(fields, uploads, w)
		case req.Method == http.MethodPost && rest == "/data":
			s.batch(fields, w)
		case req.Method == http.MethodDelete && rest == "/data/testcases":
			s.mu.Lock()
			deleted := len(s.rows)
			s.rows, s.files = nil, map[string][]byte{}
			s.mu.Unlock()
			// The delete leaves no tests to sync, so judge_synced is false.
			respond(w, http.StatusOK, "application/json",
				fmt.Sprintf(`{"message":"test cases deleted","deleted":%d,"judge_synced":false}`, deleted))
		default:
			respond(w, http.StatusNotFound, "application/json",
				fmt.Sprintf(`{"error":"the fake CLAOJ has no answer for %s %s"}`, req.Method, req.URL.Path))
		}
	}
}

// profile answers GET /api/admin/problem/{code} with the shape ProblemProfile in
// claoj/service/problem sends: flat snake case, and every field a problem may not
// have is present as null.
func (s *problemSite) profile() map[string]any {
	return map[string]any{
		"id": 7, "code": "A", "name": "a problem", "source": "", "description": "", "pdf_url": "",
		"group_id": 1, "group_name": "Luyện tập", "time_limit": s.timeLimit, "memory_limit": 256,
		"short_circuit": true, "points": 100, "partial": true,
		"is_public": s.isPublic, "is_manually_managed": s.manuallyManaged, "date": nil,
		"license_id": nil, "og_image": "", "summary": "", "user_count": 3, "ac_rate": 0.5,
		"is_full_markup": true, "submission_source_visibility_mode": "admin",
		"testcase_visibility_mode": "public", "is_organization_private": false, "suggester_id": nil,
		"author_ids": []uint{}, "curator_ids": []uint{}, "tester_ids": []uint{}, "type_ids": []uint{},
	}
}

func (s *problemSite) data() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := append([]Row(nil), s.rows...)
	if rows == nil {
		rows = []Row{}
	}
	return map[string]any{"problem": "A", "has_data": len(s.archive) > 0, "test_cases": rows, "test_case_count": len(rows)}
}

func (s *problemSite) chunk(fields map[string]string, uploads map[string][]byte, w http.ResponseWriter) {
	id := fields["upload_id"]
	index, err := strconv.Atoi(fields["index"])
	if !uploadIDRe.MatchString(id) || err != nil || index < 0 || index >= zipMaxChunks || len(uploads["chunk"]) == 0 {
		respond(w, http.StatusBadRequest, "application/json", `{"error":"invalid upload_id or index"}`)
		return
	}
	s.mu.Lock()
	if s.chunks == nil {
		s.chunks = map[string]map[int][]byte{}
	}
	if s.chunks[id] == nil {
		s.chunks[id] = map[int][]byte{}
	}
	s.chunks[id][index] = uploads["chunk"]
	s.mu.Unlock()
	respond(w, http.StatusOK, "application/json", fmt.Sprintf(`{"received":%d}`, index))
}

func (s *problemSite) batch(fields map[string]string, w http.ResponseWriter) {
	if fields["type"] != "batch" {
		respond(w, http.StatusBadRequest, "application/json", `{"error":"type must be single or batch"}`)
		return
	}
	points, err := strconv.Atoi(fields["subtask_points"])
	if err != nil || points < 1 {
		respond(w, http.StatusBadRequest, "application/json", `{"error":"subtask_points must be a positive integer"}`)
		return
	}
	id := fields["upload_id"]
	if !uploadIDRe.MatchString(id) || !strings.HasSuffix(fields["filename"], ".zip") {
		respond(w, http.StatusBadRequest, "application/json", `{"error":"invalid chunked upload"}`)
		return
	}
	count, err := strconv.Atoi(fields["chunks"])
	if err != nil || count < 1 || count > zipMaxChunks {
		respond(w, http.StatusBadRequest, "application/json", `{"error":"invalid chunked upload"}`)
		return
	}

	s.mu.Lock()
	saved := s.chunks[id]
	delete(s.chunks, id)
	s.mu.Unlock()
	var archive bytes.Buffer
	for i := 0; i < count; i++ {
		part, ok := saved[i]
		if !ok {
			respond(w, http.StatusBadRequest, "application/json",
				fmt.Sprintf(`{"error":"upload chunk %d is missing, upload the file again"}`, i))
			return
		}
		archive.Write(part)
	}

	cases, err := zipCases(archive.Bytes())
	if err != nil {
		respond(w, http.StatusBadRequest, "application/json", `{"error":`+strconv.Quote(err.Error())+`}`)
		return
	}

	s.mu.Lock()
	s.appendSubtask(points, fields["pretest"] == "true", cases)
	number := len(s.rows)
	s.mu.Unlock()

	if s.answer != nil {
		status, body := s.answer(number, fields)
		respond(w, status, "application/json", body)
		return
	}
	respond(w, http.StatusOK, "application/json",
		`{"message":"problem data updated successfully","problem":"A","judge_synced":true}`)
}

// appendSubtask copies what the server does with a type=batch upload: one S row
// worth points, one C row per case and then an E row.
func (s *problemSite) appendSubtask(points int, pretest bool, cases [][2][]byte) {
	if s.files == nil {
		s.files = map[string][]byte{}
	}
	order := len(s.rows) + 1
	row := func(r Row) {
		r.ID, r.Order = uint(len(s.rows)+1), order
		s.rows = append(s.rows, r)
	}
	row(Row{Type: "S", Points: &points, IsPretest: pretest})

	free := func(name string) bool { _, used := s.files[name]; return !used }
	number := 0
	for _, testCase := range cases {
		number++
		in, out := fmt.Sprintf("%d.in", number), fmt.Sprintf("%d.out", number)
		for !free(in) || !free(out) { // a name another row already uses
			number++
			in, out = fmt.Sprintf("%d.in", number), fmt.Sprintf("%d.out", number)
		}
		s.files[in], s.files[out] = testCase[0], testCase[1]
		row(Row{Type: "C", InputFile: in, OutputFile: out})
	}
	row(Row{Type: "E"})
}

// snapshot lists what is on the site: every subtask with its points and the
// contents of its cases' files, in order.
func (s *problemSite) snapshot(t *testing.T) string {
	t.Helper()
	s.mu.Lock()
	rows := append([]Row(nil), s.rows...)
	files := make(map[string][]byte, len(s.files))
	for name, data := range s.files {
		files[name] = append([]byte(nil), data...)
	}
	s.mu.Unlock()

	groups, err := groupRows(rows)
	require.NoError(t, err, "the rows the fake CLAOJ built must group")
	var answer strings.Builder
	for i, cases := range groups.Sources {
		subtask := groups.Manifest.Subtasks[i]
		fmt.Fprintf(&answer, "subtask %d: %d points, pretest %v, %d cases\n", i+1, subtask.Points, subtask.Pretest, len(cases))
		for _, src := range cases {
			fmt.Fprintf(&answer, "  %s=%q %s=%q\n", src.Input, files[src.Input], src.Output, files[src.Output])
		}
	}
	return answer.String()
}

func (s *problemSite) log() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

// logFrom returns the requests after the first n, so a test can look at one call.
func (s *problemSite) logFrom(n int) []string {
	requests := s.log()
	if n > len(requests) {
		return nil
	}
	return requests[n:]
}

var uploadIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

// readForm reads one multipart request body into its text fields and its files.
func readForm(req *http.Request) (map[string]string, map[string][]byte) {
	fields := map[string]string{}
	uploads := map[string][]byte{}
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "multipart/") {
		return fields, uploads
	}
	data, _ := io.ReadAll(req.Body)
	_, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil {
		return fields, uploads
	}
	reader := multipart.NewReader(bytes.NewReader(data), params["boundary"])
	for {
		part, err := reader.NextPart()
		if err != nil {
			break
		}
		content, _ := io.ReadAll(part)
		if part.FileName() != "" {
			uploads[part.FormName()] = content
			continue
		}
		fields[part.FormName()] = string(content)
	}
	return fields, uploads
}

// logEntry is one recorded request, with the sorted form fields of a multipart
// request.
func logEntry(method, uri string, fields map[string]string) string {
	entry := method + " " + uri
	if len(fields) == 0 {
		return entry
	}
	parts := make([]string, 0, len(fields))
	for _, name := range sortedKeys(fields) {
		parts = append(parts, name+"="+fields[name])
	}
	return entry + " [" + strings.Join(parts, " ") + "]"
}

func writeJSON(w http.ResponseWriter, payload map[string]any) {
	body, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	respond(w, http.StatusOK, "application/json", string(body))
}

func respond(w http.ResponseWriter, status int, contentType, body string) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	io.WriteString(w, body)
}

// zipCases pairs an archive's entries the way the server does, by the number in
// their names, and refuses a name that is not N.in or N.out.
func zipCases(data []byte) ([][2][]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("failed to extract zip: %w", err)
	}
	inputs, outputs := map[int][]byte{}, map[int][]byte{}
	for _, entry := range reader.File {
		opened, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(opened)
		opened.Close()
		if err != nil {
			return nil, err
		}
		var number int
		var kind string
		if _, err := fmt.Sscanf(entry.Name, "%d.%s", &number, &kind); err != nil ||
			fmt.Sprintf("%d.%s", number, kind) != entry.Name {
			return nil, fmt.Errorf("unsupported entry %q: use N.in and N.out", entry.Name)
		}
		switch kind {
		case "in":
			inputs[number] = content
		case "out":
			outputs[number] = content
		default:
			return nil, fmt.Errorf("unsupported entry %q: use N.in and N.out", entry.Name)
		}
	}
	cases := make([][2][]byte, 0, len(inputs))
	for number := 1; ; number++ {
		in, ok := inputs[number]
		if !ok {
			break
		}
		cases = append(cases, [2][]byte{in, outputs[number]})
	}
	return cases, nil
}

func TestRowsToManifest(t *testing.T) {
	points := func(n int) *int { return &n }

	t.Run("S, C, C, E plus a loose C with points", func(t *testing.T) {
		manifest, err := rowsToManifest([]Row{
			{Order: 1, Type: "S", Points: points(10)},
			{Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
			{Order: 3, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
			{Order: 4, Type: "E"},
			{Order: 5, Type: "C", Points: points(5), InputFile: "3.in", OutputFile: "3.out"},
		})
		require.NoError(t, err)
		require.Len(t, manifest.Subtasks, 2)
		assert.Equal(t, 10, manifest.Subtasks[0].Points)
		assert.Len(t, manifest.Subtasks[0].Cases, 2, "the cases of a batch share its points")
		assert.Equal(t, 5, manifest.Subtasks[1].Points)
		assert.Len(t, manifest.Subtasks[1].Cases, 1)
	})

	t.Run("missing points count as 1", func(t *testing.T) {
		manifest, err := rowsToManifest([]Row{
			{Order: 1, Type: "S"},
			{Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
			{Order: 3, Type: "E"},
			{Order: 4, Type: "S", Points: points(0)},
			{Order: 5, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
			{Order: 6, Type: "E"},
			{Order: 7, Type: "C", InputFile: "3.in", OutputFile: "3.out"},
		})
		require.NoError(t, err)
		require.Len(t, manifest.Subtasks, 3)
		assert.Equal(t, 1, manifest.Subtasks[0].Points, "no points at all count as 1")
		assert.Equal(t, 1, manifest.Subtasks[1].Points, "zero points count as 1")
		assert.Equal(t, 1, manifest.Subtasks[2].Points)
	})

	t.Run("a missing E is closed by the next S or the end", func(t *testing.T) {
		manifest, err := rowsToManifest([]Row{
			{Order: 1, Type: "S", Points: points(3)},
			{Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
			{Order: 3, Type: "S", Points: points(4)},
			{Order: 4, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
		})
		require.NoError(t, err)
		require.Len(t, manifest.Subtasks, 2)
		assert.Equal(t, []int{3, 4}, []int{manifest.Subtasks[0].Points, manifest.Subtasks[1].Points})
		assert.Len(t, manifest.Subtasks[0].Cases, 1)
		assert.Len(t, manifest.Subtasks[1].Cases, 1)
	})

	t.Run("the pretest comes from the S row", func(t *testing.T) {
		manifest, err := rowsToManifest([]Row{
			{Order: 1, Type: "S", Points: points(2), IsPretest: true},
			{Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
			{Order: 3, Type: "E"},
		})
		require.NoError(t, err)
		require.Len(t, manifest.Subtasks, 1)
		assert.True(t, manifest.Subtasks[0].Pretest)
	})

	t.Run("no rows is a new problem", func(t *testing.T) {
		manifest, err := rowsToManifest(nil)
		require.NoError(t, err)
		assert.Empty(t, manifest.Subtasks)
	})

	t.Run("loose cases stay apart, each with its own points", func(t *testing.T) {
		manifest, err := rowsToManifest([]Row{
			{Order: 1, Type: "C", Points: points(10), InputFile: "1.in", OutputFile: "1.out"},
			{Order: 2, Type: "C", Points: points(20), IsPretest: true, InputFile: "2.in", OutputFile: "2.out"},
			{Order: 3, Type: "C", Points: points(70), InputFile: "3.in", OutputFile: "3.out"},
		})
		require.NoError(t, err)
		require.Len(t, manifest.Subtasks, 3, "every loose case is a subtask of its own")
		assert.Equal(t, []int{10, 20, 70}, []int{manifest.Subtasks[0].Points, manifest.Subtasks[1].Points, manifest.Subtasks[2].Points})
		assert.Equal(t, []bool{false, true, false}, []bool{manifest.Subtasks[0].Pretest, manifest.Subtasks[1].Pretest, manifest.Subtasks[2].Pretest})
		for _, subtask := range manifest.Subtasks {
			assert.Len(t, subtask.Cases, 1)
		}
	})

	t.Run("loose cases before, between and after batches", func(t *testing.T) {
		manifest, err := rowsToManifest([]Row{
			{Order: 1, Type: "C", Points: points(5), InputFile: "1.in", OutputFile: "1.out"},
			{Order: 2, Type: "S", Points: points(10)},
			{Order: 3, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
			{Order: 4, Type: "C", InputFile: "3.in", OutputFile: "3.out"},
			{Order: 5, Type: "E"},
			{Order: 6, Type: "C", Points: points(7), InputFile: "4.in", OutputFile: "4.out"},
			{Order: 7, Type: "S", Points: points(3)},
			{Order: 8, Type: "C", InputFile: "5.in", OutputFile: "5.out"},
			{Order: 9, Type: "E"},
			{Order: 10, Type: "C", Points: points(2), InputFile: "6.in", OutputFile: "6.out"},
		})
		require.NoError(t, err)
		require.Len(t, manifest.Subtasks, 5)
		assert.Equal(t, []int{5, 10, 7, 3, 2}, []int{manifest.Subtasks[0].Points, manifest.Subtasks[1].Points,
			manifest.Subtasks[2].Points, manifest.Subtasks[3].Points, manifest.Subtasks[4].Points})
		assert.Len(t, manifest.Subtasks[1].Cases, 2, "the cases of a batch share it")
		assert.Len(t, manifest.Subtasks[3].Cases, 1)
	})

	for _, testCase := range []struct {
		name string
		rows []Row
		want string
	}{
		{
			name: "a case then E is an error, as on the server",
			rows: []Row{{Order: 1, Type: "C", Points: points(5), InputFile: "1.in", OutputFile: "1.out"}, {Order: 2, Type: "E"}},
			want: "row 2 ends a batch that was never started",
		},
		{
			name: "a trailing empty batch names the row that opened it",
			rows: []Row{
				{Order: 1, Type: "S", Points: points(10)},
				{Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
				{Order: 3, Type: "E"},
				{Order: 4, Type: "S", Points: points(5)},
			},
			want: "row 4 closes a batch that has no cases",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := rowsToManifest(testCase.rows)
			require.Error(t, err)
			assert.Contains(t, err.Error(), testCase.want)
		})
	}

	for _, rows := range [][]Row{
		{{Order: 1, Type: "X", InputFile: "1.in", OutputFile: "1.out"}},
		{{Order: 1, Type: "S", Points: points(3)}},
		{{Order: 1, Type: "E"}},
		{{Order: 1, Type: "S", Points: points(3)}, {Order: 2, Type: "E"}},
		{{Order: 1, Type: "S", Points: points(3)}, {Order: 2, Type: "S", Points: points(4)}},
	} {
		_, err := rowsToManifest(rows)
		require.Error(t, err, "%v", rows)
		assert.Contains(t, err.Error(), "row ")
	}
}

func TestRowsToManifestKeepsWhereEveryCaseCameFrom(t *testing.T) {
	groups, err := groupRows(oldRows())
	require.NoError(t, err)
	require.Len(t, groups.Sources, 3)
	assert.Equal(t, []source{{Row: 2, Input: "1.in", Output: "1.out"}, {Row: 3, Input: "2.in", Output: "2.out"}}, groups.Sources[0])
	assert.Equal(t, []source{{Row: 6, Input: "3.in", Output: "3.out"}}, groups.Sources[1])
	assert.Equal(t, []source{{Row: 8, Input: "4.in", Output: "4.out"}}, groups.Sources[2])
}

func TestRowsToManifestKeepsWhereEveryLooseCaseCameFrom(t *testing.T) {
	groups, err := groupRows(looseRows())
	require.NoError(t, err)
	require.Len(t, groups.Sources, 6, "every loose case keeps its own row")
	for i, cases := range groups.Sources {
		require.Len(t, cases, 1, "subtask %d", i+1)
		assert.Equal(t, looseRows()[i].Order, cases[0].Row)
	}
}

func TestUploadPreview(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive(), isPublic: true, timeLimit: 1.5}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.False(t, isError, preview)
	code := confirmCode(t, preview)
	require.NotEmpty(t, code)

	assert.Equal(t, []string{"GET /api/admin/problem/A", "GET /api/admin/problem/A/data"}, site.log(), "the preview writes nothing")
	assert.Empty(t, backupFolders(t, app), "the preview writes no backup")

	assert.Contains(t, preview, `confirm "`+code+`"`)
	assert.Contains(t, preview, "mode replace")
	assert.Contains(t, preview, "Old tests")
	assert.Contains(t, preview, "New tests")
	assert.Contains(t, preview, "subtask 1: 2 cases, 10 points")
	assert.Contains(t, preview, "subtask 2: 1 case, 5 points")
	assert.Contains(t, preview, "subtask 3: 1 case, 1 point")
	assert.Contains(t, preview, "subtask 1: 1 case, 30 points")
	assert.Contains(t, preview, "subtask 2: 2 cases, 70 points, pretest")
	assert.Contains(t, preview, "1 rows have no points and count as 1: rows 8")
	assert.Contains(t, preview, "row 5 depends on batch 1")
	assert.Contains(t, preview, "restored backup does not bring it back")
	assert.Contains(t, preview, "public")
	assert.Contains(t, preview, "scored on partial tests")
	assert.Contains(t, preview, "1 file had CRLF line endings")
	assert.Contains(t, preview, "Time limit 1.5")

	// The totals come before the lists, so a long list or a cut cannot take them.
	assert.Contains(t, preview, "Old tests: 3 subtasks, 4 cases, 16 points")
	assert.Contains(t, preview, "New tests: 2 subtasks, 3 cases, 100 points")
	assert.Less(t, strings.Index(preview, "Old tests: 3 subtasks"), strings.Index(preview, "  subtask 1: 2 cases"), "the old total is before the old list")
	assert.Less(t, strings.Index(preview, "New tests: 2 subtasks"), strings.Index(preview, "  subtask 1: 1 case, 30 points"), "the new total is before the new list")
	assert.Less(t, strings.Index(preview, "scored on partial tests"), strings.Index(preview, "Old tests: 3 subtasks"))
	assert.Less(t, strings.Index(preview, "depends on batch 1"), strings.Index(preview, "Old tests: 3 subtasks"))
}

func TestUploadPreviewOfHiddenProblemHasNoPartialWarning(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "append"})
	require.False(t, isError, preview)
	assert.NotContains(t, preview, "scored on partial tests")
}

func TestUploadPreviewIsCapped(t *testing.T) {
	var rows []Row
	for i := range 1500 {
		rows = append(rows,
			Row{Order: len(rows) + 1, Type: "S", Points: ptrInt(i + 1)},
			Row{Order: len(rows) + 2, Type: "C", InputFile: fmt.Sprintf("%d.in", i), OutputFile: fmt.Sprintf("%d.out", i)},
			Row{Order: len(rows) + 3, Type: "E"})
	}
	site := &problemSite{rows: rows, archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.False(t, isError, preview)
	assert.LessOrEqual(t, len(preview), maxResultBytes)
	assert.Contains(t, preview, "[cut", "the cut is announced")
	assert.Contains(t, preview, confirmCode(t, preview), "the code survives the cut")
	assert.Contains(t, preview, "Old tests: 1500 subtasks, 1500 cases, 1125750 points", "the totals survive the cut")
	assert.Contains(t, preview, "New tests: 2 subtasks, 3 cases, 100 points")
	assert.Contains(t, preview, "  subtask 1: 1 case, 1 points", "one short line per subtask")
}

var chunkLogRe = regexp.MustCompile(`^POST /api/admin/problem/A/data/chunk \[index=(\d+) upload_id=[0-9a-f]{32}\]$`)
var batchLogRe = regexp.MustCompile(`^POST /api/admin/problem/A/data \[chunks=(\d+) filename=tests\.zip pretest=(true|false) subtask_points=(\d+) type=batch upload_id=[0-9a-f]{32}\]$`)

func TestUploadReplace(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive(), timeLimit: 1.5}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	log := site.logFrom(2) // the confirmed call only: its own plan read, then the run
	require.Len(t, log, 12, "the plan reads, two chunk uploads, the backup download, the rows read again, the delete, two batch uploads and the read-back")
	assert.Equal(t, "GET /api/admin/problem/A", log[0], "the confirmed call checks the plan again")
	assert.Equal(t, "GET /api/admin/problem/A/data", log[1])
	assert.True(t, chunkLogRe.MatchString(log[2]), log[2])
	assert.True(t, chunkLogRe.MatchString(log[3]), log[3])
	assert.Equal(t, "GET /api/admin/problem/A/data/download", log[4], "the backup downloads the archive after the chunks")
	assert.Equal(t, "GET /api/admin/problem/A", log[5])
	assert.Equal(t, "GET /api/admin/problem/A/data", log[6], "the rows are read again before anything is deleted")
	assert.Equal(t, "DELETE /api/admin/problem/A/data/testcases", log[7])
	assert.True(t, batchLogRe.MatchString(log[8]), log[8])
	assert.True(t, batchLogRe.MatchString(log[9]), log[9])
	assert.Equal(t, "GET /api/admin/problem/A", log[10], "the upload reads its result back")
	assert.Equal(t, "GET /api/admin/problem/A/data", log[11])

	first := batchLogRe.FindStringSubmatch(log[8])
	second := batchLogRe.FindStringSubmatch(log[9])
	require.NotNil(t, first)
	require.NotNil(t, second)
	assert.Equal(t, "1", first[1], "one chunk per subtask here")
	assert.Equal(t, "false", first[2])
	assert.Equal(t, "30", first[3])
	assert.Equal(t, "true", second[2])
	assert.Equal(t, "70", second[3])
	assert.NotEqual(t, first[0], second[0], "every subtask gets its own upload_id")

	folders := backupFolders(t, app)
	require.Len(t, folders, 1, "the backup was written")
	assert.True(t, strings.HasPrefix(folders[0], "claoj-backups/A-"), folders[0])
	assert.Contains(t, done, folders[0], "the answer names the backup")
	assert.Contains(t, done, "judge_synced")

	assert.Equal(t, "subtask 1: 30 points, pretest false, 1 cases\n  1.in=\"1\\n\" 1.out=\"one\\n\"\n"+
		"subtask 2: 70 points, pretest true, 2 cases\n  2.in=\"2\\n\" 2.out=\"two\\n\"\n  3.in=\"3\\n\" 3.out=\"three\\n\"\n",
		site.snapshot(t), "the CRLF input went up as LF")
}

func TestUploadAppend(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "append"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	log := site.logFrom(2)
	require.Len(t, log, 10, "the plan reads, two chunk uploads, the rows read again, two batch uploads and the read-back")
	assert.True(t, chunkLogRe.MatchString(log[2]), log[2])
	assert.True(t, chunkLogRe.MatchString(log[3]), log[3])
	assert.Equal(t, "GET /api/admin/problem/A", log[4])
	assert.Equal(t, "GET /api/admin/problem/A/data", log[5])
	assert.True(t, batchLogRe.MatchString(log[6]), log[6])
	assert.True(t, batchLogRe.MatchString(log[7]), log[7])
	assert.Equal(t, "GET /api/admin/problem/A", log[8])
	assert.Equal(t, "GET /api/admin/problem/A/data", log[9])
	for _, entry := range log {
		assert.NotContains(t, entry, "DELETE", "append deletes nothing: "+entry)
		assert.NotContains(t, entry, "download", "append makes no backup: "+entry)
	}
	assert.Empty(t, backupFolders(t, app), "append writes no backup")

	snapshot := site.snapshot(t)
	assert.Contains(t, snapshot, "subtask 1: 10 points, pretest false, 2 cases")
	assert.Contains(t, snapshot, "subtask 2: 5 points, pretest false, 1 cases")
	assert.Contains(t, snapshot, "subtask 3: 1 points, pretest false, 1 cases")
	assert.Contains(t, snapshot, "subtask 4: 30 points, pretest false, 1 cases")
	assert.Contains(t, snapshot, "subtask 5: 70 points, pretest true, 2 cases")
}

func TestUploadChangedFiles(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	code := confirmCode(t, preview)

	require.NoError(t, os.WriteFile(filepath.Join(sandboxRoot(app), "tests", "s2-02.in"), []byte("edited\n"), 0o644))
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": code}))
	assert.True(t, isError)
	assert.Contains(t, failed, "different request")
	assert.Contains(t, failed, "new preview")
	for _, entry := range site.logFrom(2) {
		assert.False(t, writesSomething(entry), "nothing was sent: "+entry)
	}
}

func TestUploadChangedOnSite(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	code := confirmCode(t, preview)

	// Somebody adds a case on the site between the two calls.
	site.mu.Lock()
	if site.files == nil {
		site.files = map[string][]byte{}
	}
	site.rows = append(site.rows, Row{ID: 9, Order: 9, Type: "C", InputFile: "5.in", OutputFile: "5.out"})
	site.files["5.in"], site.files["5.out"] = []byte("5\n"), []byte("five\n")
	site.mu.Unlock()

	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": code}))
	assert.True(t, isError)
	assert.Contains(t, failed, "different request")
	assert.Contains(t, failed, "new preview")
	for _, entry := range site.logFrom(2) {
		assert.False(t, writesSomething(entry), "nothing was sent: "+entry)
	}
}

func TestUploadRefusesHandConfigured(t *testing.T) {
	t.Run("is_manually_managed", func(t *testing.T) {
		site := &problemSite{rows: oldRows(), archive: oldArchive(), manuallyManaged: true}
		session, app := connectTools(t, []byte(testDescription), site.handler())
		writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
		run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

		text, isError := call(t, session, toolUploadTests, run)
		assert.True(t, isError)
		assert.Contains(t, text, "is_manually_managed")

		done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": "0123456789abcdef"}))
		assert.True(t, isError)
		assert.Contains(t, done, "is_manually_managed")
		for _, entry := range site.log() {
			assert.False(t, writesSomething(entry), "nothing was sent: "+entry)
		}
		assert.Empty(t, backupFolders(t, app))
	})

	t.Run("no rows but an archive", func(t *testing.T) {
		site := &problemSite{rows: nil, archive: oldArchive()}
		session, app := connectTools(t, []byte(testDescription), site.handler())
		writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
		run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

		text, isError := call(t, session, toolUploadTests, run)
		assert.True(t, isError)
		assert.Contains(t, text, "test archive")
		for _, entry := range site.log() {
			assert.False(t, writesSomething(entry), "nothing was sent: "+entry)
		}
		assert.Empty(t, backupFolders(t, app))
	})

	t.Run("a finished backup allows that state", func(t *testing.T) {
		site := &problemSite{rows: nil, archive: oldArchive()}
		session, app := connectTools(t, []byte(testDescription), site.handler())
		writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
		require.NoError(t, writeBackupFolder(sandboxRoot(app), "A-20260101-120000", "A", twoSubtasks))
		require.NoError(t, writeBackupFolder(sandboxRoot(app), "AB-20260101-120000", "AB", twoSubtasks))

		run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}
		preview, isError := call(t, session, toolUploadTests, run)
		require.False(t, isError, preview)
		assert.Contains(t, preview, "claoj-backups/A-20260101-120000", "the newest backup of exactly this problem is named")
		assert.NotContains(t, preview, "AB-20260101", "a backup of another code is not one of these")

		done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
		require.False(t, isError, done)
		assert.Len(t, backupFolders(t, app), 2, "that state needs no new backup")
	})

	t.Run("no rows and no archive is a new problem", func(t *testing.T) {
		site := &problemSite{rows: nil, archive: nil}
		session, app := connectTools(t, []byte(testDescription), site.handler())
		writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
		run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

		preview, isError := call(t, session, toolUploadTests, run)
		require.False(t, isError, preview)
		done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
		require.False(t, isError, done)
		assert.Empty(t, backupFolders(t, app), "there is nothing to back up")
		assert.Contains(t, done, "2 subtasks uploaded")
		assert.Contains(t, site.snapshot(t), "subtask 1: 30 points")
	})
}

func TestUploadNeedsMode(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	missing, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests"})
	assert.True(t, isError)
	assert.Contains(t, missing, "replace")
	assert.Contains(t, missing, "append")
	assert.Contains(t, missing, "no default")

	unknown, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "swap"})
	assert.True(t, isError)
	assert.Contains(t, unknown, "replace")
	assert.Contains(t, unknown, "append")
	assert.Zero(t, len(site.log()), "nothing was sent for a bad mode")

	relaxed, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": " Replace "})
	require.False(t, isError, relaxed) // case and spaces are accepted
}

func TestUploadNeedsAUsableCode(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	for _, code := range []string{"", ".", "..", "a/b", "a b", "a?b", "ab%"} {
		text, isError := call(t, session, toolUploadTests, map[string]any{"problem": code, "folder": "tests", "mode": "replace"})
		assert.True(t, isError, code)
		assert.Contains(t, text, "problem code", code)
	}
	for _, arguments := range []map[string]any{
		{"problem": "A", "mode": "replace"},
		{"problem": "A", "folder": "", "mode": "replace"},
	} {
		text, isError := call(t, session, toolUploadTests, arguments)
		assert.True(t, isError, "%v", arguments)
		assert.Contains(t, text, "folder")
	}
	assert.Zero(t, len(site.log()), "nothing was sent for a bad code")
}

func TestUploadBackupFails(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: archiveOf(map[string]string{
		"1.in": "1\n", "1.out": "one\n", "2.in": "2\n", "2.out": "two\n",
		"3.in": "3\n", "3.out": "three\n", // 4.in and 4.out are missing
	})}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "4.in", "the error names the file the archive has no entry for")
	assert.Contains(t, failed, "not deleted")
	for _, entry := range site.logFrom(2) {
		assert.NotEqual(t, "DELETE /api/admin/problem/A/data/testcases", entry, "nothing was deleted")
	}
	assert.Equal(t, oldRows(), site.rows, "the old rows are still there")
	assert.Empty(t, backupFolders(t, app), "a failed backup leaves nothing behind")
}

func TestUploadBackupNamesTheBlankInput(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: archiveOf(map[string]string{
		"1.in": "1\n", "1.out": "one\n", "2.in": "  \n", "2.out": "two\n",
		"3.in": "3\n", "3.out": "three\n", "4.in": "4\n", "4.out": "four\n",
	})}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "empty", "LoadPackage refuses a blank input")
	assert.Contains(t, failed, "2.in", "the error says which test it was")
	assert.Contains(t, failed, "row 3")
	assert.Contains(t, failed, "not deleted")
	assert.Empty(t, backupFolders(t, app))
}

func TestUploadFailsMidway(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			return http.StatusInternalServerError, `{"error":"database is down"}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "subtask 2")
	assert.Contains(t, failed, "Subtasks uploaded: 1")
	assert.Contains(t, failed, "database is down", "the server's message is kept")
	assert.Contains(t, failed, "Old tests: deleted")

	folders := backupFolders(t, app)
	require.Len(t, folders, 1)
	assert.Contains(t, failed, "folder "+folders[0])
	assert.Contains(t, failed, "mode replace", "the error says how to restore")

	// No retry: every chunk and every batch went once.
	chunks, batches := 0, 0
	for _, entry := range site.logFrom(2) {
		if chunkLogRe.MatchString(entry) {
			chunks++
		}
		if batchLogRe.MatchString(entry) {
			batches++
		}
	}
	assert.Equal(t, 2, chunks, "one chunk per subtask, each sent once")
	assert.Equal(t, 2, batches, "one batch per subtask, each sent once")
}

func TestUploadNotSynced(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	// The delete answers judge_synced false, which is fine: no tests are left.
	// The first batch answer says the judges did not get them.
	site.answer = func(number int, fields map[string]string) (int, string) {
		return http.StatusOK, `{"message":"problem data updated successfully","judge_synced":false,"judge_sync_error":"the data root is full"}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "judge_sync_error")
	assert.Contains(t, failed, "the data root is full", "the server's message is kept")
	assert.Contains(t, failed, "subtask 1")
	assert.Contains(t, failed, "Old tests: deleted")
	assert.Contains(t, failed, "Subtasks uploaded: none")
}

func TestUploadUnsyncedAnswerWithoutAMessage(t *testing.T) {
	site := &problemSite{rows: nil, archive: nil}
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			return http.StatusOK, `{"judge_synced":false}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "append"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "judge_sync_error")
	assert.Contains(t, failed, "subtask 2")
}

func TestUploadSavedButNotSyncedIsNamed(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			return http.StatusOK, `{"judge_synced":false,"judge_sync_error":"the data root is full"}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "Subtasks uploaded: 1", "the first subtask went through")
	assert.Contains(t, failed, "Subtask 2 is saved on the site but was not sent to the judges")
	assert.Contains(t, failed, "judge_sync_error")
	assert.Contains(t, failed, "the data root is full")
	assert.Contains(t, site.snapshot(t), "subtask 2: 70 points", "the second subtask is on the site")
}

func TestUploadFinalCheckFails(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	// Every upload is accepted, but the last batch's rows disappear before the
	// read-back, so the site does not match what was asked for.
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			site.rows = site.rows[:len(site.rows)-4]
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "Subtasks uploaded: 1, 2", "both subtasks were accepted")
	assert.Contains(t, failed, "Every subtask was accepted; only the final check failed.")
	assert.Contains(t, failed, "the upload asked for 2", "the reason the check failed is given")
}

func TestProblemInfoNeedsTheSafetyFields(t *testing.T) {
	tests := []struct {
		name        string
		profileJSON string
		omitRows    bool
		want        string
	}{
		{
			name:        "no is_public",
			profileJSON: `{"code":"A","is_manually_managed":false,"time_limit":1}`,
			want:        "is_public",
		},
		{
			name:        "no is_manually_managed",
			profileJSON: `{"code":"A","is_public":false,"time_limit":1}`,
			want:        "is_manually_managed",
		},
		{
			name:     "no test_cases",
			omitRows: true,
			want:     "test_cases",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			site := &problemSite{rows: oldRows(), archive: oldArchive(), profileJSON: tc.profileJSON, omitTestCases: tc.omitRows}
			session, app := connectTools(t, []byte(testDescription), site.handler())
			writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

			text, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
			require.True(t, isError)
			assert.Contains(t, text, tc.want, "a field that is missing is named")
			for _, entry := range site.log() {
				assert.False(t, writesSomething(entry), "nothing was sent: "+entry)
			}
			assert.Empty(t, backupFolders(t, app))
		})
	}
}

func TestNewestBackupSkipsUnfinishedFolders(t *testing.T) {
	sb := newSandbox(t)

	// A temporary folder of an interrupted run holds the marker too, so only its
	// name says it is not a finished backup.
	require.NoError(t, writeBackupFolder(sb.root, ".backup-1", "A", twoSubtasks))
	_, ok := newestBackup(sb, "A")
	assert.False(t, ok, "an unfinished folder is not a backup")

	require.NoError(t, writeBackupFolder(sb.root, "A-20260101-120000", "A", twoSubtasks))
	folder, ok := newestBackup(sb, "A")
	require.True(t, ok)
	assert.Equal(t, "claoj-backups/A-20260101-120000", folder)

	// The unfinished folder is newer, so it must not win.
	require.NoError(t, writeBackupFolder(sb.root, ".backup-2", "A", twoSubtasks))
	folder, ok = newestBackup(sb, "A")
	require.True(t, ok)
	assert.Equal(t, "claoj-backups/A-20260101-120000", folder)
}

func TestBackupHoldsOnlyTheTestFiles(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	folders := backupFolders(t, app)
	require.Len(t, folders, 1)
	entries, err := os.ReadDir(filepath.Join(sandboxRoot(app), folders[0]))
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.Equal(t, []string{
		"problem.txt", "s1-01.in", "s1-01.out", "s1-02.in", "s1-02.out",
		"s2-01.in", "s2-01.out", "s3-01.in", "s3-01.out", "tests.json",
	}, names, "the downloaded archive is not left in the backup")
}

func TestUploadRecoveryNamesTheExistingBackup(t *testing.T) {
	site := &problemSite{rows: nil, archive: oldArchive()}
	site.answer = func(number int, fields map[string]string) (int, string) {
		return http.StatusInternalServerError, `{"error":"database is down"}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	require.NoError(t, writeBackupFolder(sandboxRoot(app), "A-20260101-120000", "A", twoSubtasks))
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	assert.Contains(t, preview, "claoj-backups/A-20260101-120000")

	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "Backup: claoj-backups/A-20260101-120000")
	assert.Contains(t, failed, "folder claoj-backups/A-20260101-120000", "the recovery says how to restore")
	assert.Len(t, backupFolders(t, app), 1, "no new backup is made in that state")
}

func TestUploadRecoverySaysWhichBackupIsThere(t *testing.T) {
	site := &problemSite{rows: nil, archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	require.NoError(t, writeBackupFolder(sandboxRoot(app), "A-20260101-120000", "A", twoSubtasks))
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)
	assert.Contains(t, done, "claoj-backups/A-20260101-120000", "the answer names the backup that is there")
}

func TestBackupRestoresLooseCases(t *testing.T) {
	site := &problemSite{rows: looseRows(), archive: looseArchive(), timeLimit: 2}
	site.withFileContents(looseFiles())
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	original := site.snapshot(t)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	// The preview shows one subtask per loose case, each with its own points.
	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	assert.Contains(t, preview, "Old tests: 6 subtasks, 6 cases, 109 points")
	for _, points := range []int{10, 20, 5, 70, 1, 3} {
		assert.Contains(t, preview, fmt.Sprintf("%d points", points))
	}

	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)
	folders := backupFolders(t, app)
	require.Len(t, folders, 1)

	restore := map[string]any{"problem": "A", "folder": folders[0], "mode": "replace"}
	preview, isError = call(t, session, toolUploadTests, restore)
	require.False(t, isError, preview)
	restored, isError := call(t, session, toolUploadTests, arguments(restore, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, restored)

	assert.Equal(t, original, site.snapshot(t), "the points of every case and the file contents survive the restore")
	assert.Contains(t, site.snapshot(t), "subtask 3: 5 points, pretest true, 1 cases")

	manifest, err := readManifestAt(app, folders[0])
	require.NoError(t, err)
	require.Len(t, manifest.Subtasks, 6)
	assert.Equal(t, []int{10, 20, 5, 70, 1, 3}, []int{manifest.Subtasks[0].Points, manifest.Subtasks[1].Points,
		manifest.Subtasks[2].Points, manifest.Subtasks[3].Points, manifest.Subtasks[4].Points, manifest.Subtasks[5].Points})
	assert.True(t, manifest.Subtasks[2].Pretest)
}

func TestBackupRestores(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive(), timeLimit: 1.5}
	site.withFileContents(oldFiles())
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	original := site.snapshot(t) // the tests that are there before the upload
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	folders := backupFolders(t, app)
	require.Len(t, folders, 1)
	replaced := site.snapshot(t)
	require.NotEqual(t, original, replaced, "the replace changed the tests")

	restore := map[string]any{"problem": "A", "folder": folders[0], "mode": "replace"}
	preview, isError = call(t, session, toolUploadTests, restore)
	require.False(t, isError, preview)
	restored, isError := call(t, session, toolUploadTests, arguments(restore, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, restored)

	assert.Equal(t, original, site.snapshot(t), "restoring gives the same points and the same file contents")

	// The backup holds the old tests, as the site had them.
	manifest, err := readManifestAt(app, folders[0])
	require.NoError(t, err)
	require.Len(t, manifest.Subtasks, 3)
	assert.Equal(t, []int{10, 5, 1}, []int{manifest.Subtasks[0].Points, manifest.Subtasks[1].Points, manifest.Subtasks[2].Points})
	assert.Len(t, manifest.Subtasks[0].Cases, 2)
	assert.Len(t, manifest.Subtasks[2].Cases, 1)
	assert.Equal(t, "s1-01.in", manifest.Subtasks[0].Cases[0].In, "the backup names files by position")
}

// readManifestAt reads the tests.json of a backup folder.
func readManifestAt(app *App, folder string) (*Manifest, error) {
	data, err := os.ReadFile(filepath.Join(sandboxRoot(app), filepath.FromSlash(folder), "tests.json"))
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var manifest Manifest
	if err := dec.Decode(&manifest); err != nil {
		return nil, err
	}
	return &manifest, nil
}

// backupFolders lists the backup folders inside CLAOJ_DIR.
func backupFolders(t *testing.T, app *App) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(sandboxRoot(app), backupFolder))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, filepath.ToSlash(filepath.Join(backupFolder, entry.Name())))
		}
	}
	sort.Strings(names)
	return names
}

// writeBackupFolder makes a finished-looking backup folder, as a real backup
// leaves it: a folder with the problem's name in it and a tests.json.
func writeBackupFolder(root, name, code, testsJSON string) error {
	dir := filepath.Join(root, backupFolder, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, problemMarker), []byte(code+"\n"), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "tests.json"), []byte(testsJSON), 0o644)
}

// sandboxRoot is the folder every path in a tool argument is resolved against.
func sandboxRoot(app *App) string { return app.Files.root }

// writesSomething reports whether one recorded request changed anything.
func writesSomething(entry string) bool {
	return strings.HasPrefix(entry, "POST") || strings.HasPrefix(entry, "DELETE")
}

func ptrInt(n int) *int { return &n }

// markerFolders lists the backup folders that carry the unfinished marker.
func markerFolders(t *testing.T, app *App) []string {
	t.Helper()
	root := filepath.Join(sandboxRoot(app), backupFolder)
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	var found []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, entry.Name(), unfinishedMarker)); err == nil {
			found = append(found, filepath.ToSlash(filepath.Join(backupFolder, entry.Name())))
		}
	}
	sort.Strings(found)
	return found
}

// writeMarkedBackup makes a finished-looking backup folder that carries the
// unfinished marker, as a stopped replace leaves it.
func writeMarkedBackup(root, name, code string) error {
	return writeMarkedBackupWithFiles(root, name, code)
}

// writeMarkedBackupWithFiles makes such a folder with the files its tests.json
// names, so it can be uploaded again.
func writeMarkedBackupWithFiles(root, name, code string) error {
	dir := filepath.Join(root, backupFolder, name)
	if err := writeBackupFolder(root, name, code, twoSubtasks); err != nil {
		return err
	}
	for file, content := range backupFiles {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, unfinishedMarker), []byte(unfinishedText), 0o644)
}

// planFor prepares one upload, as the confirmed call does.
func planFor(t *testing.T, app *App, folder, mode string) *uploadPlan {
	t.Helper()
	plan, err := app.uploadPlan(context.Background(), uploadInput{Problem: "A", Folder: folder, Mode: mode})
	require.NoError(t, err)
	return plan
}

// The chunks go up before anything else, so a failure there changes nothing.
func TestUploadSendsEveryChunkBeforeTheDelete(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	// The two subtasks are on the site with their own upload ids, and both chunks
	// were sent before the delete.
	log := site.logFrom(2)
	require.Len(t, log, 12)
	first := batchLogRe.FindStringSubmatch(log[8])
	second := batchLogRe.FindStringSubmatch(log[9])
	require.NotNil(t, first)
	require.NotNil(t, second)
	assert.NotEqual(t, first[2], second[2], "every subtask has its own upload id")
}

// A failed chunk makes no row, so it is never "may have gone through".
func TestFailedChunkIsNotReportedAsUncertain(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive(), chunkStatus: http.StatusBadGateway}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "502", "the answer's status is kept")
	assert.NotContains(t, failed, "may have gone through", "a chunk creates no row")
	assert.Contains(t, failed, "Nothing on the site changed")
	assert.Contains(t, failed, "Old tests: not deleted")
	assert.Equal(t, oldRows(), site.rows, "the rows are untouched")
}

// The rows are read again before the delete, so a site that moved on stops the run.
func TestRowsThatChangedAfterTheChunksStopTheRun(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	// The rows change while the chunks are on the way.
	site.hook = func(number int) {
		if number == 5 { // during the chunks of the confirmed call
			site.mu.Lock()
			site.rows = append(site.rows, Row{ID: 99, Order: 99, Type: "C", InputFile: "9.in", OutputFile: "9.out"})
			site.mu.Unlock()
		}
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "changed while the upload was prepared")
	assert.Contains(t, failed, "Nothing on the site changed")
	for _, entry := range site.logFrom(2) {
		assert.False(t, writesSomething(entry) && strings.Contains(entry, "testcases"), "nothing was deleted: "+entry)
	}
}

// A cancelled call stops before the first change, and nothing on the site moves.
func TestCancelledCallStopsBeforeTheFirstChange(t *testing.T) {
	t.Run("cancelled during the last read of the plan", func(t *testing.T) {
		site := &problemSite{rows: oldRows(), archive: oldArchive()}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		site.after = func(number int) {
			if number == 7 { // the rows read again is answered
				cancel()
			}
		}
		_, app := connectTools(t, []byte(testDescription), site.handler())
		writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

		plan := planFor(t, app, "tests", uploadModeReplace)
		state := &uploadState{code: plan.info.Code, mode: plan.mode, marked: plan.marked}
		_, err := app.runUpload(ctx, plan, state)
		require.Error(t, err)
		assertStopped(t, state, site)
	})

	t.Run("already cancelled", func(t *testing.T) {
		site := &problemSite{rows: oldRows(), archive: oldArchive()}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, app := connectTools(t, []byte(testDescription), site.handler())
		writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

		plan := planFor(t, app, "tests", uploadModeReplace)
		state := &uploadState{code: plan.info.Code, mode: plan.mode, marked: plan.marked}
		_, err := app.runUpload(ctx, plan, state)
		require.Error(t, err)
		assertStopped(t, state, site)
	})
}

// assertStopped says what a run that stopped before the first change left behind.
func assertStopped(t *testing.T, state *uploadState, site *problemSite) {
	assert.Empty(t, state.uploaded, "no subtask was sent")
	assert.Empty(t, state.saved)
	assert.Empty(t, state.unclear)
	assert.Equal(t, "", state.deleted, "the delete was never sent")
	assert.Equal(t, oldRows(), site.rows, "the rows are untouched")
	for _, entry := range site.log() {
		assert.NotContains(t, entry, "DELETE", "nothing was deleted: "+entry)
	}
}

// From the delete on, a cancelled call may not stop the run midway.
func TestCancelledCallDoesNotStopTheRunAfterTheDelete(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	site.hook = func(number int) {
		if number == 9 { // before the first batch call
			cancel()
		}
	}
	_, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	plan := planFor(t, app, "tests", uploadModeReplace)
	state := &uploadState{code: plan.info.Code, mode: plan.mode, marked: plan.marked}
	answer, err := app.runUpload(ctx, plan, state)
	require.NoError(t, err, "a cancelled call may not stop the run after the delete")
	assert.Len(t, state.uploaded, 2, "both subtasks were sent")
	assert.Contains(t, answer, "2 subtasks uploaded")
	snapshot := site.snapshot(t)
	assert.Contains(t, snapshot, "subtask 1: 30 points")
	assert.Contains(t, snapshot, "subtask 2: 70 points", "the second subtask is on the site")
}

// Two confirmed calls run one at a time, so the second sees the changed rows.
func TestTwoConfirmedAppendsRunOneAtATime(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "append"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	code := confirmCode(t, preview)
	second, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, second)

	type result struct {
		text   string
		failed bool
	}
	first, rest := make(chan result, 2), make(chan result, 2)
	go func() {
		text, failed := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": code}))
		first <- result{text, failed}
	}()
	go func() {
		text, failed := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, second)}))
		rest <- result{text, failed}
	}()
	one, two := <-first, <-rest

	assert.True(t, one.failed != two.failed, "one of them ran: %q / %q", one.text, two.text)
	refused := one
	if !one.failed {
		refused = two
	}
	assert.Contains(t, refused.text, "new preview", "the other call's code no longer fits")

	snapshot := site.snapshot(t)
	assert.Contains(t, snapshot, "subtask 3: 1 points", "the old rows are there once")
	assert.Contains(t, snapshot, "subtask 4: 30 points")
	assert.Contains(t, snapshot, "subtask 5: 70 points")
	assert.NotContains(t, snapshot, "subtask 6:", "the second call uploaded nothing")
}

// Every code the server returns is used, because the database ignores letter
// case and the chunk folder does not.
func TestTheCodeTheServerReturnsIsUsedEverywhere(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.profileJSON = `{"code":"a","is_public":false,"is_manually_managed":false,"time_limit":1}`
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	folders := backupFolders(t, app)
	require.Len(t, folders, 1)
	marker, err := os.ReadFile(filepath.Join(sandboxRoot(app), folders[0], problemMarker))
	require.NoError(t, err)
	assert.Equal(t, "a\n", string(marker), "the backup is named by the code the site has")

	for _, entry := range site.log() {
		if entry == "GET /api/admin/problem/A" || entry == "GET /api/admin/problem/A/data" {
			continue // the two plan reads use the code the caller typed
		}
		assert.Contains(t, entry, "/api/admin/problem/a", "every later path uses the code the site returned: "+entry)
	}
}

// A code the server returns that is not usable is refused.
func TestAReturnedCodeThatIsNotUsableIsRefused(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.profileJSON = `{"code":"a b","is_public":false,"is_manually_managed":false,"time_limit":1}`
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	text, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.True(t, isError)
	assert.Contains(t, text, "not usable")
	for _, entry := range site.log() {
		assert.False(t, writesSomething(entry), "nothing was sent: "+entry)
	}
	assert.Empty(t, backupFolders(t, app), "no backup is made")
}

// A preview promises a backup only when the problem has rows.
func TestPreviewPromisesABackupOnlyWhenThereAreRows(t *testing.T) {
	empty := &problemSite{rows: nil, archive: nil}
	session, app := connectTools(t, []byte(testDescription), empty.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "There are no rows to back up.")
	assert.NotContains(t, preview, "are backed up")
	assert.Empty(t, backupFolders(t, app))

	full := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app = connectTools(t, []byte(testDescription), full.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	preview, isError = call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "the rows are backed up to claoj-backups/")
}

// The rows without points are one line, with a count and the first row numbers.
func TestPointsNotesAreOneLine(t *testing.T) {
	rows := []Row{}
	for i := range 30 {
		rows = append(rows,
			Row{Order: len(rows) + 1, Type: "S"},
			Row{Order: len(rows) + 2, Type: "C", InputFile: fmt.Sprintf("%d.in", i), OutputFile: fmt.Sprintf("%d.out", i)},
			Row{Order: len(rows) + 3, Type: "E"})
	}
	site := &problemSite{rows: rows, archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "30 rows have no points and count as 1: rows 1, 4, 7, 10, 13, and 25 more")
	assert.Equal(t, 1, strings.Count(preview, "no points"), "one line only")
}

// The marker is written before the delete and taken away only after a check.
func TestUnfinishedMarkerIsWrittenAndRemoved(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.withFileContents(oldFiles())
	unsynced := func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			return http.StatusOK, `{"judge_synced":false,"judge_sync_error":"the data root is full"}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	site.answer = unsynced
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)

	marked := markerFolders(t, app)
	require.Len(t, marked, 1, "a stopped replace leaves the marker")
	body, err := os.ReadFile(filepath.Join(sandboxRoot(app), marked[0], unfinishedMarker))
	require.NoError(t, err)
	assert.Contains(t, string(body), "did not finish", "the marker says what it means")
	assert.Contains(t, failed, "Restore it with: "+toolUploadTests+" problem A, folder "+marked[0]+", mode replace")

	// The marker is gone once a replace finishes and its check passes.
	site.answer = nil
	folders := backupFolders(t, app)
	require.Len(t, folders, 1)
	restore := map[string]any{"problem": "A", "folder": folders[0], "mode": "replace"}
	preview, isError = call(t, session, toolUploadTests, restore)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(restore, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)
	assert.Empty(t, markerFolders(t, app), "a replace that finished leaves no marker")
	assert.Contains(t, site.snapshot(t), "subtask 1: 10 points", "the original tests are back")
}

// A marked backup must not be hidden by a second marker: the backup made of a
// half-finished state is not marked, and the report names the original.
func TestTheRestoreNamesTheOriginalWhenAHalfFinishedBackupIsMade(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.withFileContents(oldFiles())
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			return http.StatusOK, `{"judge_synced":false,"judge_sync_error":"the data root is full"}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	_, isError = call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	marked := markerFolders(t, app)
	require.Len(t, marked, 1)

	// The names the half-finished state uses are also in the archive, so the
	// backup of that state succeeds. The original is still what a report names.
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "5" { // the second subtask of the old rows
			return http.StatusOK, `{"judge_synced":false,"judge_sync_error":"the data root is full"}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	restore := map[string]any{"problem": "A", "folder": marked[0], "mode": "replace"}
	preview, isError = call(t, session, toolUploadTests, restore)
	require.False(t, isError, preview)
	stopped, isError := call(t, session, toolUploadTests, arguments(restore, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, stopped, "Restore it with: "+toolUploadTests+" problem A, folder "+marked[0]+", mode replace")
	assert.Contains(t, stopped, "the tests that were on CLAOJ just before this run")
	assert.Contains(t, stopped, "To undo this run, restore the second.")
	assert.Len(t, markerFolders(t, app), 1, "the second backup is not marked")
	assert.Equal(t, marked, markerFolders(t, app))
}

// Restoring the marked backup itself goes on when the half-finished tests on the
// site cannot be backed up.
func TestRestoreOfTheMarkedBackupGoesOnWhenTheBackupFails(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.withFileContents(oldFiles())
	site.answer = func(number int, fields map[string]string) (int, string) {
		if fields["subtask_points"] == "70" {
			return http.StatusOK, `{"judge_synced":false,"judge_sync_error":"the data root is full"}`
		}
		return http.StatusOK, `{"judge_synced":true}`
	}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	stopped, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, stopped, "Restore it with: "+toolUploadTests+" problem A, folder ")
	marked := markerFolders(t, app)
	require.Len(t, marked, 1)

	// The archive no longer holds the names of the half-finished state.
	site.mu.Lock()
	site.archive = archiveOf(map[string]string{"9.in": "9\n", "9.out": "9\n"})
	site.answer = nil
	site.mu.Unlock()

	restore := map[string]any{"problem": "A", "folder": marked[0], "mode": "replace"}
	preview, isError = call(t, session, toolUploadTests, restore)
	require.False(t, isError, preview)
	assert.Contains(t, preview, "ALL tests now on CLAOJ are deleted without a backup")
	done, isError := call(t, session, toolUploadTests, arguments(restore, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)
	assert.Contains(t, done, "The tests that were on CLAOJ just before this run were not saved")
	assert.Empty(t, markerFolders(t, app), "the replace finished, so the marker is gone")
	snapshot := site.snapshot(t)
	assert.Contains(t, snapshot, "subtask 1: 10 points, pretest false, 2 cases", "the original tests are back")
	assert.Contains(t, snapshot, "subtask 3: 1 points, pretest false, 1 cases")
	assert.Contains(t, snapshot, `1.in="1\n"`, "the original file contents are back")
}

// A stale marker with another folder and a failing backup refuses the replace.
func TestMarkedBackupMustBeRestoredFirstWhenTheBackupFails(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: archiveOf(map[string]string{
		"1.in": "1\n", "1.out": "one\n", "2.in": "2\n", "2.out": "two\n",
		"3.in": "3\n", "3.out": "three\n", // 4.in and 4.out are missing
	})}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	require.NoError(t, writeMarkedBackup(sandboxRoot(app), "A-20260101-120000", "A"))
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	assert.Contains(t, preview, "did not finish")
	assert.Contains(t, preview, "claoj-backups/A-20260101-120000")

	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)
	assert.Contains(t, failed, "restore that folder first")
	assert.Contains(t, failed, "claoj-backups/A-20260101-120000")
	assert.Contains(t, failed, "Old tests: not deleted")
	assert.Equal(t, oldRows(), site.rows, "nothing was deleted")
	for _, entry := range site.logFrom(2) {
		assert.NotEqual(t, "DELETE /api/admin/problem/A/data/testcases", entry, "nothing was deleted")
	}
}

// The preview names the OLDEST marked backup as the original tests.
func TestPreviewNamesTheOldestMarkedBackup(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	require.NoError(t, writeMarkedBackup(sandboxRoot(app), "A-20260102-120000", "A"))
	require.NoError(t, writeMarkedBackup(sandboxRoot(app), "A-20260101-120000", "A"))

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "tests", "mode": "replace"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "An earlier replace of A did not finish")
	assert.Contains(t, preview, "The tests from before that replace are in claoj-backups/A-20260101-120000")
	assert.Contains(t, preview, "claoj-backups/A-20260102-120000 is marked too")
	assert.Less(t, strings.Index(preview, "A-20260101-120000"), strings.Index(preview, "A-20260102-120000 is marked too"))
	assert.Len(t, backupFolders(t, app), 2, "the preview writes no backup")
}

// An append leaves the markers alone: the marked backup still holds the original
// tests, and the next preview still names it.
func TestAppendLeavesTheUnfinishedMarker(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.withFileContents(oldFiles())
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	require.NoError(t, writeMarkedBackup(sandboxRoot(app), "A-20260101-120000", "A"))
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "append"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	assert.Contains(t, preview, "An earlier replace of A did not finish")
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)

	assert.Equal(t, []string{"claoj-backups/A-20260101-120000"}, markerFolders(t, app),
		"an append finished, but the earlier replace did not")
	next, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, next)
	assert.Contains(t, next, "The tests from before that replace are in claoj-backups/A-20260101-120000")
	assert.Contains(t, site.snapshot(t), "subtask 4: 30 points", "the append ran")
}

// A marker that cannot be removed after a good upload is reported as finished:
// the tests are up and passed their check, and only the file is left.
func TestMarkerThatStaysBehindIsReportedAsFinished(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	site.withFileContents(oldFiles())
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, uploadFolderFiles)
	// A marker that is a folder holding a file cannot be removed.
	require.NoError(t, writeBackupFolder(sandboxRoot(app), "A-20260101-120000", "A", twoSubtasks))
	require.NoError(t, os.MkdirAll(filepath.Join(sandboxRoot(app), backupFolder, "A-20260101-120000", unfinishedMarker, "inside"), 0o755))
	run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)

	assert.Contains(t, done, "Subtasks uploaded: 1, 2", "the upload ran")
	assert.Contains(t, done, "passed its final check")
	assert.NotContains(t, done, "only the final check failed")
	assert.Contains(t, done, "claoj-backups/A-20260101-120000", "the marker that stayed is named")
	assert.Contains(t, done, "Old tests: deleted")
}

// backupFiles is what a marked backup folder holds, so it can be uploaded again.
var backupFiles = map[string]string{
	"s1-01.in": "1\n", "s1-01.out": "one\n",
	"s2-01.in": "2\n", "s2-01.out": "two\n",
	"s2-02.in": "3\n", "s2-02.out": "three\n",
}

// A 503 on the archive download is not what a half-finished state produces, so even
// a restore of the marked backup stops before the marker and the delete.
func TestStaleMarkerWithAFailedDownloadDeletesNothing(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive(), downloadStatus: http.StatusServiceUnavailable}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))
	run := map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)

	assert.Contains(t, failed, "Nothing on the site changed")
	assert.Contains(t, failed, "Old tests: not deleted")
	for _, entry := range site.logFrom(2) {
		assert.NotContains(t, entry, "DELETE", "nothing was deleted: "+entry)
		assert.NotContains(t, entry, "type=batch", "nothing was uploaded: "+entry)
	}
	assert.Equal(t, oldRows(), site.rows, "the rows are untouched")
	assert.Equal(t, []string{"claoj-backups/A-20260101-120000"}, markerFolders(t, app), "the marker stays")
}

// A row with no input file is not a half-finished state either: the run stops.
func TestStaleMarkerWithARowWithNoInputFileStops(t *testing.T) {
	rows := append(oldRows(), Row{ID: 9, Order: 9, Type: "C", InputFile: "", OutputFile: "9.out"})
	site := &problemSite{rows: rows, archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))
	run := map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)

	assert.Contains(t, failed, "no input file")
	assert.Contains(t, failed, "Nothing on the site changed")
	assert.Equal(t, rows, site.rows, "the rows are untouched")
	assert.Equal(t, []string{"claoj-backups/A-20260101-120000"}, markerFolders(t, app))
}

// A missing file in the archive is what a half-finished state really produces, so a
// restore of the marked folder goes on.
func TestRestoreOfTheMarkedBackupGoesOnWhenAFileIsMissing(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: archiveOf(map[string]string{"9.in": "9\n", "9.out": "9\n"})}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))
	run := map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	done, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.False(t, isError, done)
	assert.Contains(t, done, "were not saved", "the report says the tests were not saved")
	assert.Contains(t, site.snapshot(t), "subtask 1: 30 points", "the marked tests are back")
}

// Both reports name both folders: the marked one and the one this run made.
func TestReportsNameBothFoldersWhenAMarkerIsStale(t *testing.T) {
	tests := []struct {
		name string
		fail bool
	}{{"succeeds", false}, {"fails", true}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			site := &problemSite{rows: oldRows(), archive: oldArchive()}
			site.withFileContents(oldFiles())
			if tc.fail {
				site.answer = func(number int, fields map[string]string) (int, string) {
					if fields["subtask_points"] == "70" {
						return http.StatusOK, `{"judge_synced":false,"judge_sync_error":"the data root is full"}`
					}
					return http.StatusOK, `{"judge_synced":true}`
				}
			}
			session, app := connectTools(t, []byte(testDescription), site.handler())
			writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
			require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))
			run := map[string]any{"problem": "A", "folder": "tests", "mode": "replace"}

			preview, isError := call(t, session, toolUploadTests, run)
			require.False(t, isError, preview)
			answer, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))

			folders := backupFolders(t, app)
			require.Len(t, folders, 2, "the marked folder and the one this run made")
			require.NotEqual(t, "claoj-backups/A-20260101-120000", folders[1])

			assert.Contains(t, answer, "claoj-backups/A-20260101-120000: the tests from before the replace that did not finish.")
			assert.Contains(t, answer, folders[1]+": the tests that were on CLAOJ just before this run.")
			assert.NotContains(t, answer, "half-finished state")
			if tc.fail {
				assert.True(t, isError)
			} else {
				assert.False(t, isError, answer)
			}
			assert.Contains(t, answer, "Restore it with: "+toolUploadTests+" problem A, folder claoj-backups/A-20260101-120000, mode replace.")
			assert.Contains(t, answer, "Restore it with: "+toolUploadTests+" problem A, folder "+folders[1]+", mode replace.")
		})
	}
}

// The preview says what a stale marker means and what a restore of it will do.
func TestPreviewOfAMarkedFolderWarns(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "replace"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "An earlier replace of A did not finish")
	assert.Contains(t, preview, "delete UNFINISHED.txt from that folder first")
	assert.Contains(t, preview, "ALL tests now on CLAOJ are deleted without a backup")
}

// A row later in the list can fail in a way that is not a missing file, so the run
// stops even though an earlier row's file is already missing from the archive.
func TestStaleMarkerStopsOnAnotherFailureAfterAMissingFile(t *testing.T) {
	rows := append(oldRows(), Row{ID: 9, Order: 9, Type: "C", InputFile: "", OutputFile: "9.out"})
	site := &problemSite{rows: rows, archive: archiveOf(map[string]string{
		"1.in": "1\n", "2.in": "2\n", "2.out": "two\n",
		"3.in": "3\n", "3.out": "three\n", "4.in": "4\n", "4.out": "four\n",
	})} // 1.out is missing, so the first failure found is a missing file
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))
	run := map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "replace"}

	preview, isError := call(t, session, toolUploadTests, run)
	require.False(t, isError, preview)
	failed, isError := call(t, session, toolUploadTests, arguments(run, map[string]any{"confirm": confirmCode(t, preview)}))
	require.True(t, isError)

	assert.Contains(t, failed, "no input file")
	assert.Contains(t, failed, "Nothing on the site changed")
	assert.Contains(t, failed, "Old tests: not deleted")
	for _, entry := range site.logFrom(2) {
		assert.NotContains(t, entry, "DELETE", "nothing was deleted: "+entry)
		assert.NotContains(t, entry, "type=batch", "nothing was uploaded: "+entry)
	}
	assert.Equal(t, rows, site.rows, "the rows are untouched")
	assert.Equal(t, []string{"claoj-backups/A-20260101-120000"}, markerFolders(t, app), "the marker stays")
}

// The preview of a stale marker says every test may go without a backup, instead
// of promising a backup the run may then skip.
func TestStaleMarkerPreviewSaysAllTestsMayBeLost(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "replace"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "ALL tests now on CLAOJ are deleted without a backup")
	assert.NotContains(t, preview, "the rows are backed up to claoj-backups/ before that")
}

// An append deletes nothing, so a stale marker brings no warning of a delete.
func TestAppendingTheMarkedFolderHasNoDeleteWarning(t *testing.T) {
	site := &problemSite{rows: oldRows(), archive: oldArchive()}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	writeTestFolder(t, sandboxRoot(app), "tests", twoSubtasks, backupFiles)
	require.NoError(t, writeMarkedBackupWithFiles(sandboxRoot(app), "A-20260101-120000", "A"))

	preview, isError := call(t, session, toolUploadTests, map[string]any{"problem": "A", "folder": "claoj-backups/A-20260101-120000", "mode": "append"})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "An earlier replace of A did not finish")
	assert.NotContains(t, preview, "without a backup")
}
