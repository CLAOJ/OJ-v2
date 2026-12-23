package main

// Local program runner: compiles and runs the setter's own generators and
// solutions on this computer, with the setter's own rights. A program is run
// only after a valid confirm code, its output is bounded, and every stop kills
// the whole process tree, so a looping generator cannot outlive a call. See
// docs/superpowers/specs/2026-12-22-claoj-mcp-generate-polygon-design.md.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	// maxChildOutput is how much standard output one program may produce.
	maxChildOutput = 256 << 20 // 256 MiB
	// stderrKeepBytes is how much standard error is kept for a report.
	stderrKeepBytes = 4 << 10
	// compileLimit is how long one C++ compile may take; the compiler's log
	// is capped by maxCompileLogBytes, from solutions.go.
	compileLimit = 60 * time.Second
	// waitDelay bounds the wait for pipes a child left open after it exited.
	waitDelay = 2 * time.Second
	// pythonProbeTimeout bounds one "<python> --version" check.
	pythonProbeTimeout = 5 * time.Second
	// treeKillTimeout bounds one taskkill call on Windows.
	treeKillTimeout = 5 * time.Second
)

// Program is one local source file, ready to run after Build.
type Program struct {
	Source string   // the resolved source path
	argv   []string // the command that runs it: a binary, or the interpreter and the source
	cpp    bool     // true for compiled C++, false for Python
}

// Runner compiles and runs programs in workDir. A source is compiled once per
// Runner, so a caller must use a new Runner for every tool call. It is safe
// for concurrent use.
type Runner struct {
	workDir   string
	limit     time.Duration
	maxOutput int64

	mu     sync.Mutex
	builds map[string]*Program // compiled and checked programs, by absolute source path
	python map[string]bool     // "<name> --version" answers, by interpreter name
	seq    int                 // counter behind the unique binary names
}

// NewRunner returns a runner that works in workDir and gives every program
// limit to run.
func NewRunner(workDir string, limit time.Duration) *Runner {
	return &Runner{workDir: workDir, limit: limit, maxOutput: maxChildOutput, builds: map[string]*Program{}, python: map[string]bool{}}
}

// Missing lists the tools the sources need that are not installed here, for
// the preview. Every tool is listed once, however many sources need it.
func (r *Runner) Missing(sources []string) []string {
	var missing []string
	add := func(tool string) {
		for _, seen := range missing {
			if seen == tool {
				return
			}
		}
		missing = append(missing, tool)
	}
	for _, source := range sources {
		switch languageOf(source) {
		case langCpp:
			if _, err := findCXX(); err != nil {
				add(err.Error())
			}
		case langPython:
			if _, ok := r.pickPython(); !ok {
				add("python3 or python")
			}
		}
	}
	return missing
}

// Build checks one source and returns the program that runs it. C++ is
// compiled once per source; the binary lands in workDir under a unique name.
// A Python program is checked by running its interpreter, which is found
// through python3, then python.
func (r *Runner) Build(ctx context.Context, source string) (*Program, error) {
	abs, err := filepath.Abs(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", source, err)
	}

	r.mu.Lock()
	cached, ok := r.builds[abs]
	r.mu.Unlock()
	if ok {
		return cached, nil
	}

	var prog *Program
	switch languageOf(abs) {
	case langPython:
		py, ok := r.pickPython()
		if !ok {
			return nil, errors.New("no working Python interpreter: install python3 or python")
		}
		prog = &Program{Source: abs, argv: []string{py, abs}}
	case langCpp:
		cxx, err := findCXX()
		if err != nil {
			return nil, err
		}
		prog, err = r.compile(ctx, cxx, abs)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("%s is not a program the runner can use: keep it as .cpp, .cc, .cxx or .py", source)
	}

	r.mu.Lock()
	if previous, ok := r.builds[abs]; ok {
		// Another call compiled it while this one was running; both results
		// are equal, and the first one stays the cached program.
		prog = previous
	} else {
		r.builds[abs] = prog
	}
	r.mu.Unlock()
	return prog, nil
}

// Run runs one built program with arguments and standard input, working in
// workDir. It stops at r.limit, at r.maxOutput bytes of output, and when ctx
// is cancelled, killing the whole process tree. A cancelled ctx returns
// ctx.Err(); the other stops are a *RunError.
func (r *Runner) Run(ctx context.Context, p *Program, args []string, stdin []byte) ([]byte, error) {
	if p == nil || len(p.argv) == 0 {
		return nil, errors.New("no program to run")
	}
	if err := os.MkdirAll(r.workDir, 0o755); err != nil {
		return nil, fmt.Errorf("the work folder %s: %w", r.workDir, err)
	}

	runCtx := ctx
	if r.limit > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, r.limit)
		defer cancel()
	}

	argv := make([]string, 0, len(p.argv)+len(args))
	argv = append(argv, p.argv...)
	argv = append(argv, args...)
	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	setProcAttrs(cmd)
	// One stop, one kill: cancel kills the whole tree, not just the direct
	// child, so no child can outlive the call.
	cmd.Cancel = func() error { killTree(cmd.Process); return nil }
	cmd.Dir = r.workDir
	cmd.Env = childEnv()
	cmd.WaitDelay = waitDelay

	out := &cappedOutput{limit: r.maxOutput, onFull: func() { killTree(cmd.Process) }}
	errs := &cappedStderr{limit: stderrKeepBytes}
	cmd.Stdout = out
	cmd.Stderr = errs

	inPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("running %s: %w", filepath.Base(p.Source), err)
	}

	// A program that reads nothing just leaves the pipe; the write ends with
	// a broken pipe, which is not an error.
	data := stdin
	if p.cpp && runtime.GOOS == "windows" {
		// testlib validators expect CRLF line endings on Windows.
		data = toCRLF(data)
	}
	go func() {
		_, _ = inPipe.Write(data)
		_ = inPipe.Close()
	}()

	waitErr := cmd.Wait()

	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	name := filepath.Base(p.Source)
	stderrText := errs.text()

	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case runCtx.Err() == context.DeadlineExceeded:
		return nil, &RunError{Program: name, TimedOut: true, ExitCode: code, Stderr: stderrText}
	case out.overflow:
		return nil, &RunError{Program: name, TooMuchOutput: true, ExitCode: code, Stderr: stderrText}
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			return nil, &RunError{Program: name, ExitCode: exitErr.ExitCode(), Stderr: stderrText}
		}
		return nil, fmt.Errorf("running %s: %w", name, waitErr)
	}
	return out.buf.Bytes(), nil
}

// RunError is one program's failure. Program names the program by its base
// name; the flags say which stop happened; Stderr is the start of what the
// program printed there.
type RunError struct {
	Program       string
	TimedOut      bool
	TooMuchOutput bool
	ExitCode      int
	Stderr        string
}

func (e *RunError) Error() string {
	var head string
	switch {
	case e.TimedOut:
		head = e.Program + ": ran out of time"
	case e.TooMuchOutput:
		head = e.Program + ": printed more output than allowed"
	case e.ExitCode < 0:
		head = e.Program + ": crashed (killed by a signal)"
	default:
		head = fmt.Sprintf("%s: exited with code %d", e.Program, e.ExitCode)
	}
	if text := strings.TrimSpace(e.Stderr); text != "" {
		head += ": " + text
	}
	return head
}

// compile runs the C++ compiler once for one source and returns the program
// of the binary. The compiler's log is kept to maxCompileLogBytes.
func (r *Runner) compile(ctx context.Context, cxx, source string) (*Program, error) {
	if err := os.MkdirAll(r.workDir, 0o755); err != nil {
		return nil, fmt.Errorf("the work folder %s: %w", r.workDir, err)
	}
	bin := filepath.Join(r.workDir, r.binaryName(source))

	log := &cappedStderr{limit: maxCompileLogBytes}
	compileCtx, cancel := context.WithTimeout(ctx, compileLimit)
	defer cancel()

	cmd := exec.CommandContext(compileCtx, cxx, "-O2", "-std=c++17", "-I", filepath.Dir(source), "-o", bin, source)
	setProcAttrs(cmd)
	cmd.Cancel = func() error { killTree(cmd.Process); return nil }
	cmd.Dir = r.workDir
	cmd.Env = childEnv()
	cmd.WaitDelay = waitDelay
	cmd.Stdout = log
	cmd.Stderr = log

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("compiling %s: %w", source, err)
	}

	if err := cmd.Wait(); err != nil {
		os.Remove(bin)
		switch {
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case compileCtx.Err() == context.DeadlineExceeded:
			return nil, fmt.Errorf("compiling %s ran out of time after %s", source, compileLimit)
		}
		if text := strings.TrimSpace(log.text()); text != "" {
			return nil, fmt.Errorf("compiling %s failed:\n%s", source, text)
		}
		return nil, fmt.Errorf("compiling %s failed: %w", source, err)
	}
	return &Program{Source: source, argv: []string{bin}, cpp: true}, nil
}

// pickPython returns the first interpreter that runs Python, or none. The
// Microsoft Store alias on Windows answers python3 --version without running
// Python, so a candidate counts only when the check succeeds. Answers are
// cached per name.
func (r *Runner) pickPython() (string, bool) {
	for _, name := range []string{"python3", "python"} {
		if r.pythonWorks(name) {
			return name, true
		}
	}
	return "", false
}

func (r *Runner) pythonWorks(name string) bool {
	r.mu.Lock()
	if ok, cached := r.python[name]; cached {
		r.mu.Unlock()
		return ok
	}
	r.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), pythonProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, "--version")
	cmd.Env = childEnv()
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	ok := cmd.Run() == nil

	r.mu.Lock()
	r.python[name] = ok
	r.mu.Unlock()
	return ok
}

// binaryName makes a name for one compiled program that cannot collide: the
// source's base name plus a counter. Windows needs the .exe suffix.
func (r *Runner) binaryName(source string) string {
	r.mu.Lock()
	r.seq++
	n := r.seq
	r.mu.Unlock()

	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	name := fmt.Sprintf("%s-%d", base, n)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

// findCXX returns the C++ compiler to use: CLAOJ_CXX, a path or a name of one
// compiler (never a command line), then g++, then clang++. A configured
// CLAOJ_CXX that is not found is an error naming it with its value, so the
// preview and the build say what is wrong instead of guessing.
func findCXX() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("CLAOJ_CXX")); configured != "" {
		if strings.ContainsAny(configured, `/\`) {
			// The compiler runs in workDir, so a relative path must be absolute.
			abs, err := filepath.Abs(configured)
			if err != nil {
				return "", fmt.Errorf("CLAOJ_CXX %s: %w", configured, err)
			}
			if info, err := os.Stat(abs); err == nil && !info.IsDir() {
				return abs, nil
			}
			return "", fmt.Errorf("CLAOJ_CXX %s does not name a C++ compiler", configured)
		}
		if path, err := exec.LookPath(configured); err == nil {
			return path, nil
		}
		return "", fmt.Errorf("CLAOJ_CXX %s does not name a C++ compiler", configured)
	}
	for _, name := range []string{"g++", "clang++"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", errors.New("no C++ compiler: install g++ or clang++, or set CLAOJ_CXX")
}

// childEnv is os.Environ() without CLAOJ_TOKEN. The name is matched without
// regard to case, because Windows variable names ignore case. Python on Windows
// reads and writes the system code page unless told to use UTF-8, which would
// silently spoil tests with accents; and it must leave no __pycache__ behind.
func childEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env))
	for _, entry := range env {
		if name, _, _ := strings.Cut(entry, "="); strings.EqualFold(name, "CLAOJ_TOKEN") ||
			strings.EqualFold(name, "PYTHONUTF8") || strings.EqualFold(name, "PYTHONIOENCODING") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "PYTHONUTF8=1", "PYTHONDONTWRITEBYTECODE=1")
}

// toCRLF gives every line a \r\n ending, leaving endings already there alone,
// so an existing \r\n does not become \r\r\n.
func toCRLF(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(b, []byte("\n"), []byte("\r\n"))
}

// splitCommand splits one command line into arguments, on spaces and inside
// "double quotes". There is no shell: a quote that is never closed is an error.
func splitCommand(cmd string) ([]string, error) {
	var parts []string
	var current strings.Builder
	started := false
	quoted := false

	flush := func() {
		if started {
			parts = append(parts, current.String())
			current.Reset()
			started = false
		}
	}
	for _, r := range cmd {
		switch {
		case r == '"':
			quoted = !quoted
			started = true
		case quoted || !unicode.IsSpace(r):
			current.WriteRune(r)
			started = true
		default:
			flush()
		}
	}
	if quoted {
		return nil, fmt.Errorf("the command %q has a quote that is never closed", cmd)
	}
	flush()
	return parts, nil
}

type lang int

const (
	langOther lang = iota
	langCpp
	langPython
)

// languageOf reports what kind of program a source file is, by its extension.
func languageOf(source string) lang {
	switch strings.ToLower(filepath.Ext(source)) {
	case ".cpp", ".cc", ".cxx":
		return langCpp
	case ".py":
		return langPython
	default:
		return langOther
	}
}

// cappedOutput collects standard output up to limit bytes. Past the limit it
// reports the overflow once and calls onFull, which stops the program.
type cappedOutput struct {
	limit    int64
	written  int64
	buf      bytes.Buffer
	overflow bool
	onFull   func()
}

// Write is called from one goroutine only, so it needs no lock.
func (w *cappedOutput) Write(p []byte) (int, error) {
	room := w.limit - w.written
	if room <= 0 {
		w.overflow = true
		w.onFull()
		return 0, errTooMuchOutput
	}
	n := min(len(p), int(room))
	w.buf.Write(p[:n])
	w.written += int64(n)
	if n < len(p) {
		w.overflow = true
		w.onFull()
		return n, errTooMuchOutput
	}
	return n, nil
}

var errTooMuchOutput = errors.New("more output than allowed")

// cappedStderr keeps the first limit bytes of text and drops the rest. It is
// an io.Writer, so it can take both streams of one command.
type cappedStderr struct {
	mu    sync.Mutex
	limit int
	buf   bytes.Buffer
}

func (w *cappedStderr) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	room := w.limit - w.buf.Len()
	if room > 0 {
		w.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (w *cappedStderr) text() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}
