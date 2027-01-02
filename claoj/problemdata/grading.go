package problemdata

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/CLAOJ/claoj/config"
	"gopkg.in/yaml.v3"
)

// ErrGrading marks a checker/grader setting the judge could not run.
var ErrGrading = errors.New("invalid grading config")

// Checkers and Graders are the judge_problemdata values tiervnoj can run.
// "bridged" is a custom checker: a .py module, or a compiled checker whose
// checker_args give lang (default CPP17) and type (default, testlib, coci,
// peg, themis, cms).
var (
	Checkers = []string{"standard", "floats", "floatsabs", "floatsrel", "rstripped", "sorted",
		"unordered", "identical", "linecount", "easy", "bridged"}
	Graders = []string{"standard", "interactive", "signature", "output_only", "custom_judge"}
)

// ProgramLanguage is a language that the judges can run a checker or interactor in.
type ProgramLanguage struct {
	Key        string   `json:"key"`
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
	// A .py checker runs inside the judge, which asks for no language.
	InteractorOnly bool `json:"interactor_only,omitempty"`
}

// The languages and kinds (contrib modules) of the judge image; the first language
// that fits a file is the one to propose. Java is not here: the judge keeps the compiled
// program, and fails with an internal error (an assertion) the second time it takes it.
var (
	cpp              = []string{".cpp", ".cc"}
	ProgramLanguages = []ProgramLanguage{
		{Key: "CPP17", Name: "C++17", Extensions: cpp},
		{Key: "CPP20", Name: "C++20", Extensions: cpp},
		{Key: "CPP23", Name: "C++23", Extensions: cpp},
		{Key: "CPP14", Name: "C++14", Extensions: cpp},
		{Key: "CPP11", Name: "C++11", Extensions: cpp},
		{Key: "CPP03", Name: "C++03", Extensions: cpp},
		{Key: "C11", Name: "C11", Extensions: []string{".c"}},
		{Key: "C", Name: "C", Extensions: []string{".c"}},
		{Key: "PAS", Name: "Pascal", Extensions: []string{".pas"}},
		{Key: "PY3", Name: "Python 3", Extensions: []string{".py"}, InteractorOnly: true},
	}
	ProgramKinds = []string{"testlib", "default", "themis", "cms", "coci", "peg"}
	// The other kinds say nothing about how an interactor is started.
	InteractorKinds = []string{"testlib", "default", "coci"}
)

// OptionError names an option whose new value the judges could not use.
type OptionError struct{ Option string }

func (e *OptionError) Error() string {
	return fmt.Sprintf("%v: the value of %q cannot be used", ErrGrading, e.Option)
}
func (e *OptionError) Unwrap() error { return ErrGrading }

// CheckOptions looks at the options of a checker or interactor that differ from the
// saved ones. An old value stays as it is, so that every stored problem can be saved.
func CheckOptions(raw, saved string, interactor bool) error {
	now, err := args(raw, "options")
	if err != nil {
		return err
	}
	before, _ := args(saved, "options")
	oneOf := func(v any, allowed ...string) bool {
		s, ok := v.(string)
		return ok && has(allowed, s)
	}
	kinds := ProgramKinds
	if interactor {
		kinds = InteractorKinds
	}
	var languages []string
	for _, l := range ProgramLanguages {
		if interactor || !l.InteractorOnly {
			languages = append(languages, l.Key)
		}
	}
	for option, v := range now {
		if old, set := before[option]; set && reflect.DeepEqual(old, v) {
			continue
		}
		ok := true
		switch option {
		case "lang":
			ok = oneOf(v, languages...)
		case "type":
			ok = oneOf(v, kinds...)
		case "precision":
			n, number := v.(float64)
			ok = number && n == math.Trunc(n) && n >= 0 && n <= 18
		case "split_on":
			ok = oneOf(v, "lines", "whitespace")
		case "pe_allowed", "filter_new_line":
			_, ok = v.(bool)
		}
		if !ok {
			return &OptionError{option}
		}
	}
	return nil
}

// gradingKeys are the init.yml keys SetGrading owns.
var gradingKeys = []string{"checker", "interactive", "signature_grader", "output_only", "custom_judge", "communication"}

// Grading is the checker/grader part of a judge_problemdata row. Custom* hold
// file names inside the problem's judge directory.
type Grading struct {
	Checker, CheckerArgs, CustomChecker            string
	Grader, GraderArgs, CustomGrader, CustomHeader string
}

func has(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func args(raw, field string) (map[string]any, error) {
	m := map[string]any{}
	if strings.TrimSpace(raw) == "" {
		return m, nil
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("%w: %s must be a JSON object", ErrGrading, field)
	}
	if m == nil { // null
		m = map[string]any{}
	}
	return m, nil
}

// keys builds the init.yml entries the way v1's ProblemDataCompiler did.
func (g Grading) keys() (map[string]any, error) {
	out := map[string]any{}
	if g.Checker == "" {
		g.Checker = "standard"
	}
	if g.Grader == "" {
		g.Grader = "standard"
	}
	if !has(Checkers, g.Checker) {
		return nil, fmt.Errorf("%w: unknown checker %q", ErrGrading, g.Checker)
	}
	if !has(Graders, g.Grader) {
		return nil, fmt.Errorf("%w: unknown grader %q", ErrGrading, g.Grader)
	}
	need := func(file, what string) error {
		if file == "" {
			return fmt.Errorf("%w: %s needs a %s file", ErrGrading, g.Grader, what)
		}
		return nil
	}

	ca, err := args(g.CheckerArgs, "checker_args")
	if err != nil {
		return nil, err
	}
	switch {
	case g.Checker == "bridged" && g.CustomChecker == "":
		return nil, fmt.Errorf("%w: custom checker needs a checker file", ErrGrading)
	case g.Checker == "bridged" && strings.HasSuffix(g.CustomChecker, ".py"):
		g.Checker = g.CustomChecker // tiervnoj loads a .py checker as a module
	case g.Checker == "bridged":
		ca["files"] = g.CustomChecker
		if ca["lang"] == nil {
			ca["lang"] = "CPP17"
		}
	}
	if len(ca) == 0 {
		out["checker"] = g.Checker
	} else {
		out["checker"] = map[string]any{"name": g.Checker, "args": ca}
	}

	switch g.Grader {
	case "interactive":
		if err := need(g.CustomGrader, "interactor"); err != nil {
			return nil, err
		}
		ga, err := args(g.GraderArgs, "grader_args")
		if err != nil {
			return nil, err
		}
		ga["files"] = g.CustomGrader
		if ga["lang"] == nil {
			ga["lang"] = "CPP17"
			if strings.HasSuffix(g.CustomGrader, ".py") {
				ga["lang"] = "PY3"
			}
		}
		out["interactive"] = ga
	case "signature":
		if err := need(g.CustomGrader, "grader"); err != nil {
			return nil, err
		}
		if err := need(g.CustomHeader, "header"); err != nil {
			return nil, err
		}
		out["signature_grader"] = map[string]any{"entry": g.CustomGrader, "header": g.CustomHeader}
	case "output_only":
		out["output_only"] = true
	case "custom_judge":
		if err := need(g.CustomGrader, "judge"); err != nil {
			return nil, err
		}
		out["custom_judge"] = g.CustomGrader
	}
	return out, nil
}

func problemDir(code string) (string, error) {
	root := config.C.App.ProblemDataRoot
	if root == "" || code == "" || filepath.Base(code) != code {
		return "", errors.New("problem data root not configured")
	}
	return filepath.Join(root, code), nil
}

// Claim makes the problem's judge directory. One that is already there is an
// error matching os.ErrExist, so files left by a deleted problem stay as they are.
func Claim(code string) error {
	dir, err := problemDir(code)
	if err != nil {
		return err
	}
	return os.Mkdir(dir, 0755)
}

// Remove takes the problem's judge directory away, with everything in it.
func Remove(code string) error {
	dir, err := problemDir(code)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// Exists reports whether files are stored under the code, in the judge directory
// or the API's own folder. A deleted problem leaves its tests there.
func Exists(code string) (bool, error) {
	dirs := []string{filepath.Join("data", "problems", code)}
	if config.C.App.ProblemDataRoot != "" {
		dir, err := problemDir(code)
		if err != nil {
			return false, err
		}
		dirs = append(dirs, dir)
	}
	for _, dir := range dirs {
		if _, err := os.Lstat(dir); err == nil {
			return true, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}

// Rename moves the files of problem old to a new code: the judge directory and
// the API's own data/problems folder. Files already under the new code (left by
// a deleted problem) are an error matching os.ErrExist. Nothing moves on error.
func Rename(old, code string) error {
	dirs := [][2]string{{filepath.Join("data", "problems", old), filepath.Join("data", "problems", code)}}
	if config.C.App.ProblemDataRoot != "" {
		from, err := problemDir(old)
		if err != nil {
			return err
		}
		to, err := problemDir(code)
		if err != nil {
			return err
		}
		dirs = append(dirs, [2]string{from, to})
	}
	for _, d := range dirs {
		target, err := os.Stat(d[1])
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		// A change of case only finds itself on a case-insensitive disk.
		if source, err := os.Stat(d[0]); err != nil || !os.SameFile(source, target) {
			return fmt.Errorf("%s: %w", d[1], os.ErrExist)
		}
	}
	for i, d := range dirs {
		if err := os.Rename(d[0], d[1]); err != nil && !errors.Is(err, os.ErrNotExist) {
			for _, done := range dirs[:i] {
				_ = os.Rename(done[1], done[0])
			}
			return err
		}
	}
	return nil
}

// SaveFile writes a checker/grader/header file into the problem's judge
// directory. name must be a plain file name.
func SaveFile(code, name string, data []byte) error {
	dir, err := problemDir(code)
	if err != nil {
		return err
	}
	if name == "" || filepath.Base(name) != name || name == "init.yml" || strings.HasPrefix(name, ".") {
		return fmt.Errorf("%w: bad file name %q", ErrGrading, name)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, name), data)
}

// RemoveFile deletes one checker/grader file from the problem's judge directory.
// One that is not there is fine.
func RemoveFile(code, name string) error {
	dir, err := problemDir(code)
	if err != nil {
		return err
	}
	if name == "" || filepath.Base(name) != name || name == "init.yml" || strings.HasPrefix(name, ".") {
		return fmt.Errorf("%w: bad file name %q", ErrGrading, name)
	}
	if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// SetGrading replaces the checker/grader keys of the problem's judge init.yml,
// keeping the archive and test case lists.
func SetGrading(code string, g Grading) error {
	k, err := g.keys()
	if err != nil {
		return err
	}
	dir, err := problemDir(code)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	init := map[string]any{}
	if raw, err := os.ReadFile(filepath.Join(dir, "init.yml")); err == nil {
		if err := yaml.Unmarshal(raw, &init); err != nil {
			return fmt.Errorf("existing init.yml: %w", err)
		}
	}
	for _, key := range gradingKeys {
		delete(init, key)
	}
	for key, v := range k {
		init[key] = v
	}
	// v1 ProblemDataCompiler: grader_args io_method "file" becomes file_io. Only
	// an explicit io_method changes it, so init.yml files that carry file_io
	// without it in grader_args keep theirs.
	if io, set := fileIO(g.GraderArgs); set {
		delete(init, "file_io")
		if io != nil {
			init["file_io"] = io
		}
	}
	raw, err := yaml.Marshal(init)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, "init.yml"), raw)
}

// fileIO reads io_method from grader_args: set is false when it is absent (or
// the args are not JSON), io is nil when it is anything but "file".
func fileIO(graderArgs string) (io map[string]any, set bool) {
	var ga struct {
		IOMethod *string `json:"io_method"`
		Input    string  `json:"io_input_file"`
		Output   string  `json:"io_output_file"`
	}
	if json.Unmarshal([]byte(graderArgs), &ga) != nil || ga.IOMethod == nil {
		return nil, false
	}
	if *ga.IOMethod != "file" {
		return nil, true
	}
	// A way without a name stays standard input or output.
	for key, name := range map[string]string{"input": ga.Input, "output": ga.Output} {
		if name == "" {
			continue
		}
		if io == nil {
			io = map[string]any{}
		}
		io[key] = name
	}
	return io, true
}
