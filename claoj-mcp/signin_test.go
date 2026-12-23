package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeProvider is a CLAOJ whose sign-in replaces both tokens at every refresh and
// takes each of them once, as the real one does.
type fakeProvider struct {
	*httptest.Server
	mu        sync.Mutex
	number    int
	refreshes int
	revoked   []string
	challenge string
	dropped   int  // this many refreshes work, but their answer is lost
	down      bool // the token address answers like a broken proxy
	removed   bool // the user removed the app
	apiCalls  int
	apiAnswer func(token string) (int, string)
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()
	p := &fakeProvider{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/oauth/token", p.token)
	mux.HandleFunc("POST /api/oauth/revoke", func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.down {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.FormValue("client_id") == "claoj-mcp" {
			p.revoked = append(p.revoked, r.FormValue("token"))
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.apiCalls++
		w.Header().Set("Content-Type", "application/json")
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if p.apiAnswer != nil {
			status, body := p.apiAnswer(token)
			w.WriteHeader(status)
			io.WriteString(w, body)
			return
		}
		io.WriteString(w, `{"ok":true}`)
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

func (p *fakeProvider) token(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	refuse := func(code string) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"error":%q}`, code)
	}
	if p.down {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	if r.FormValue("client_id") != "claoj-mcp" {
		refuse("invalid_client")
		return
	}
	switch r.FormValue("grant_type") {
	case "authorization_code":
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if r.FormValue("code") != "good-code" || base64.RawURLEncoding.EncodeToString(sum[:]) != p.challenge {
			refuse("invalid_grant")
			return
		}
	case "refresh_token":
		p.refreshes++
		if p.dropped > 0 {
			p.dropped--
			panic(http.ErrAbortHandler) // the real one takes the old token again for a minute
		}
		if p.removed || r.FormValue("refresh_token") != fmt.Sprintf("refresh-secret-%d", p.number) {
			refuse("invalid_grant")
			return
		}
	default:
		refuse("unsupported_grant_type")
		return
	}
	p.number++
	fmt.Fprintf(w, `{"access_token":"access-secret-%d","refresh_token":"refresh-secret-%d","token_type":"Bearer","expires_in":3600}`, p.number, p.number)
}

func (p *fakeProvider) refreshCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.refreshes
}

// signIn returns a saved sign-in in dir whose access token has the given time left.
func (p *fakeProvider) signIn(t *testing.T, dir string, left time.Duration) *savedSignIn {
	t.Helper()
	s := newSavedSignIn(Config{BaseURL: p.URL, SignInDir: dir})
	p.mu.Lock()
	defer p.mu.Unlock()
	p.number++
	require.NoError(t, s.save(savedTokens{
		Access: fmt.Sprintf("access-secret-%d", p.number), Refresh: fmt.Sprintf("refresh-secret-%d", p.number),
		ExpiresAt: time.Now().Add(left),
	}))
	return s
}

// answerInBrowser does what the browser does after Allow, with some values changed.
func (p *fakeProvider) answerInBrowser(t *testing.T, signInURL string, change map[string]string) string {
	t.Helper()
	u, err := url.Parse(signInURL)
	require.NoError(t, err)
	query := u.Query()
	p.mu.Lock()
	p.challenge = query.Get("code_challenge")
	p.mu.Unlock()
	answer := url.Values{"code": {"good-code"}, "state": {query.Get("state")}}
	for name, value := range change {
		answer.Set(name, value)
	}
	resp, err := http.Get(query.Get("redirect_uri") + "?" + answer.Encode())
	require.NoError(t, err)
	defer resp.Body.Close()
	page, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(page)
}

func waitFor(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the sign-in did not finish")
		return nil
	}
}

func noBrowser(string) error { return nil }

func TestAPIKeyWins(t *testing.T) {
	p := newFakeProvider(t)
	dir := t.TempDir()
	p.signIn(t, dir, time.Hour)
	var used string
	p.apiAnswer = func(token string) (int, string) { used = token; return 200, `{}` }

	client := NewClient(Config{Token: testToken, BaseURL: p.URL, SignInDir: dir})
	_, err := client.JSON(context.Background(), "GET", "/api/x", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, testToken, used)
}

func TestSignIn(t *testing.T) {
	p := newFakeProvider(t)
	s := newSavedSignIn(Config{BaseURL: p.URL, SignInDir: filepath.Join(t.TempDir(), "new")})
	_, err := s.Token(context.Background())
	require.ErrorIs(t, err, errNotSignedIn)
	assert.Equal(t, `not signed in to CLAOJ: use the sign_in tool, run "claoj-mcp login", or set CLAOJ_TOKEN`, err.Error())

	var opened string
	signInURL, done, err := s.Start(func(u string) error { opened = u; return nil })
	require.NoError(t, err)
	assert.Equal(t, signInURL, opened)
	u, err := url.Parse(signInURL)
	require.NoError(t, err)
	assert.Equal(t, p.URL+"/api/oauth/authorize", u.Scheme+"://"+u.Host+u.Path)
	assert.Equal(t, "claoj-mcp", u.Query().Get("client_id"))
	assert.Equal(t, "openid claoj:full offline_access", u.Query().Get("scope"))
	assert.Equal(t, "S256", u.Query().Get("code_challenge_method"))
	assert.Regexp(t, `^http://127\.0\.0\.1:\d+/callback$`, u.Query().Get("redirect_uri"))

	again, _, err := s.Start(noBrowser)
	require.NoError(t, err)
	assert.Equal(t, signInURL, again, "an open sign-in is used again")

	page := p.answerInBrowser(t, signInURL, nil)
	require.NoError(t, waitFor(t, done))
	assert.Contains(t, page, "You are signed in")
	assert.NotContains(t, page, "secret")
	token, err := s.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "access-secret-1", token)

	next, _, err := s.Start(noBrowser)
	require.NoError(t, err)
	assert.NotEqual(t, signInURL, next, "a finished sign-in is not used again")
}

func TestWrongStateIsIgnored(t *testing.T) {
	p := newFakeProvider(t)
	s := newSavedSignIn(Config{BaseURL: p.URL, SignInDir: t.TempDir()})
	signInURL, done, err := s.Start(noBrowser)
	require.NoError(t, err)
	p.answerInBrowser(t, signInURL, map[string]string{"state": "someone-else"})
	p.answerInBrowser(t, signInURL, map[string]string{"state": ""})
	_, err = s.Token(context.Background())
	require.ErrorIs(t, err, errNotSignedIn)

	p.answerInBrowser(t, signInURL, nil)
	require.NoError(t, waitFor(t, done))
}

func TestSignInRefused(t *testing.T) {
	p := newFakeProvider(t)
	s := newSavedSignIn(Config{BaseURL: p.URL, SignInDir: t.TempDir()})
	for _, change := range []map[string]string{{"code": "", "error": "access_denied"}, {"code": "bad"}} {
		signInURL, done, err := s.Start(noBrowser)
		require.NoError(t, err)
		page := p.answerInBrowser(t, signInURL, change)
		assert.Contains(t, page, "did not work")
		require.Error(t, waitFor(t, done))
		_, err = s.Token(context.Background())
		require.ErrorIs(t, err, errNotSignedIn)
	}
}

func TestRefreshOnceForTwoProcesses(t *testing.T) {
	p := newFakeProvider(t)
	dir := t.TempDir()
	first := p.signIn(t, dir, 30*time.Second)
	second := newSavedSignIn(Config{BaseURL: p.URL, SignInDir: dir})

	var wait sync.WaitGroup
	for i := range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			token, err := []*savedSignIn{first, second}[i%2].Token(context.Background())
			assert.NoError(t, err)
			assert.Equal(t, "access-secret-2", token)
		}()
	}
	wait.Wait()
	assert.Equal(t, 1, p.refreshCount())
	leftovers, err := filepath.Glob(filepath.Join(dir, "*"))
	require.NoError(t, err)
	assert.Equal(t, []string{first.path}, leftovers, "no lock or temporary file is left")
}

func TestStaleLock(t *testing.T) {
	p := newFakeProvider(t)
	s := p.signIn(t, t.TempDir(), 0)
	lock := s.path + ".lock"
	require.NoError(t, os.WriteFile(lock, nil, 0o600))
	old := time.Now().Add(-time.Minute)
	require.NoError(t, os.Chtimes(lock, old, old))
	_, err := s.Token(context.Background())
	require.NoError(t, err)

	// A fresh lock belongs to someone, so the call waits for it.
	require.NoError(t, os.WriteFile(lock, nil, 0o600))
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_, err = s.Token(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Equal(t, 1, p.refreshCount())
}

func TestNetworkErrorKeepsTheSignIn(t *testing.T) {
	p := newFakeProvider(t)
	s := p.signIn(t, t.TempDir(), 0)
	p.down = true
	_, err := s.Token(context.Background())
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sign_in", "signing in again would not help")
	p.down = false
	token, err := s.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "access-secret-2", token)
}

func TestRemovedAccessAsksToSignIn(t *testing.T) {
	p := newFakeProvider(t)
	dir := t.TempDir()
	s := p.signIn(t, dir, time.Hour)
	p.apiAnswer = func(string) (int, string) { return 401, `{"error":"invalid token"}` }
	client := NewClient(Config{BaseURL: p.URL, SignInDir: dir})
	_, err := client.JSON(context.Background(), "GET", "/api/x", nil, nil)
	require.ErrorContains(t, err, "sign_in")

	p.removed = true
	s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_, err = s.Token(context.Background())
	require.ErrorContains(t, err, "sign_in")
	assert.FileExists(t, s.path, "CLAOJ says the same during an outage")
}

func TestWriteIsNotRepeatedAfter401(t *testing.T) {
	p := newFakeProvider(t)
	dir := t.TempDir()
	p.signIn(t, dir, time.Hour)
	p.apiAnswer = func(string) (int, string) { return 401, `{"error":"invalid token"}` }
	client := NewClient(Config{BaseURL: p.URL, SignInDir: dir})
	_, err := client.JSON(context.Background(), "POST", "/api/x", nil, map[string]any{"a": 1})
	require.Error(t, err)
	assert.False(t, mayHaveApplied(err))
	assert.Equal(t, 1, p.apiCalls)
	assert.Zero(t, p.refreshCount())
}

func TestNothingIsSentWithoutASignIn(t *testing.T) {
	p := newFakeProvider(t)
	dir := t.TempDir()
	client := NewClient(Config{BaseURL: p.URL, SignInDir: dir})
	_, err := client.JSON(context.Background(), "POST", "/api/x", nil, nil)
	require.ErrorIs(t, err, errNotSignedIn)
	assert.False(t, mayHaveApplied(err))
	_, err = client.Download(context.Background(), "/api/x", filepath.Join(dir, "x"))
	require.ErrorIs(t, err, errNotSignedIn)
	assert.Zero(t, p.apiCalls)
}

func TestTokensNeverInAnswers(t *testing.T) {
	p := newFakeProvider(t)
	dir := t.TempDir()
	p.signIn(t, dir, 0) // the first call replaces both tokens
	p.apiAnswer = func(string) (int, string) {
		return 200, `{"a":"access-secret-1","b":"refresh-secret-1","c":"access-secret-2","d":"refresh-secret-2"}`
	}
	session := connectSignedOut(t, p, dir, noBrowser)
	text, isError := call(t, session, toolRead, map[string]any{"action": "adminProblemData", "path_params": map[string]string{"code": "A"}})
	require.False(t, isError, text)
	assert.NotContains(t, text, "secret")
	assert.Equal(t, 4, strings.Count(text, "[token]"))
}

func TestLogout(t *testing.T) {
	p := newFakeProvider(t)
	s := p.signIn(t, t.TempDir(), time.Hour)
	require.NoError(t, s.Logout(context.Background()))
	assert.Equal(t, []string{"refresh-secret-1"}, p.revoked)
	assert.NoFileExists(t, s.path)
	require.ErrorIs(t, s.Logout(context.Background()), errNotSignedIn)

	s = p.signIn(t, t.TempDir(), time.Hour)
	p.down = true
	require.ErrorContains(t, s.Logout(context.Background()), "Connected apps")
	assert.NoFileExists(t, s.path)
}

func TestOneFilePerSite(t *testing.T) {
	for base, file := range map[string]string{
		"https://claoj.edu.vn":  "claoj.edu.vn.json",
		"https://CLAOJ.edu.vn":  "claoj.edu.vn.json",
		"http://localhost:8080": "localhost_8080.json",
	} {
		assert.Equal(t, filepath.Join("dir", file), newSavedSignIn(Config{BaseURL: base, SignInDir: "dir"}).path)
	}
}

func TestFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps the rights of the user's folder")
	}
	p := newFakeProvider(t)
	dir := filepath.Join(t.TempDir(), "signin")
	s := p.signIn(t, dir, time.Hour)
	for path, mode := range map[string]os.FileMode{dir: 0o700, s.path: 0o600} {
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, mode, info.Mode().Perm(), path)
	}
}

func TestSignInFolderIsClosedToTools(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".claoj-mcp")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "x.json"), []byte("{}"), 0o600))
	files, err := NewSandbox(root, dir)
	require.NoError(t, err)
	for _, path := range []string{".claoj-mcp", ".claoj-mcp/x.json", ".claoj-mcp/new", "."} {
		_, err = files.Resolve(path)
		require.Error(t, err, path)
	}
	// Windows and macOS open the same folder under another spelling.
	_, err = files.Resolve(".CLAOJ-MCP/x.json")
	require.ErrorContains(t, err, "saved sign-in")
	_, err = files.Resolve(".claoj-mcp-notes")
	require.NoError(t, err)
}

func TestStartsWithoutAnySignIn(t *testing.T) {
	p := newFakeProvider(t)
	session := connectSignedOut(t, p, t.TempDir(), noBrowser)
	tools, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	assert.Len(t, tools.Tools, 10)
	text, isError := call(t, session, toolRead, map[string]any{"action": "adminProblemData", "path_params": map[string]string{"code": "A"}})
	assert.True(t, isError)
	assert.Contains(t, text, "not signed in to CLAOJ")
}

func TestSignInTool(t *testing.T) {
	p := newFakeProvider(t)
	opened := make(chan string, 2)
	session := connectSignedOut(t, p, t.TempDir(), func(u string) error { opened <- u; return nil })
	text, isError := call(t, session, toolSignIn, nil)
	require.False(t, isError, text)
	signInURL := <-opened
	assert.Contains(t, text, signInURL)

	p.answerInBrowser(t, signInURL, nil)
	require.Eventually(t, func() bool {
		_, isError := call(t, session, toolRead, map[string]any{"action": "adminProblemData", "path_params": map[string]string{"code": "A"}})
		return !isError
	}, 5*time.Second, 20*time.Millisecond)

	// Without a browser on this computer the address is still given.
	session = connectSignedOut(t, p, t.TempDir(), func(string) error { return os.ErrNotExist })
	text, isError = call(t, session, toolSignIn, nil)
	require.False(t, isError, text)
	assert.Contains(t, text, p.URL+"/api/oauth/authorize?")

	session, _ = connectTools(t, []byte(testDescription), (&fakeCLAOJ{}).handler())
	text, _ = call(t, session, toolSignIn, nil)
	assert.Contains(t, text, "CLAOJ_TOKEN is set")
}

func TestCommands(t *testing.T) {
	p := newFakeProvider(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	env := map[string]string{"CLAOJ_URL": p.URL, "CLAOJ_DIR": home}
	var out bytes.Buffer
	browse := func(u string) error { go p.answerInBrowser(t, u, nil); return nil }

	assert.Equal(t, 2, run([]string{"help"}, envFrom(env), &out, browse))
	assert.Contains(t, out.String(), "login")
	assert.Equal(t, 0, run([]string{"login"}, envFrom(env), &out, browse), out.String())

	data, err := os.ReadFile(newSavedSignIn(Config{BaseURL: p.URL, SignInDir: filepath.Join(home, ".claoj-mcp")}).path)
	require.NoError(t, err)
	var saved map[string]any
	require.NoError(t, json.Unmarshal(data, &saved))
	assert.Equal(t, "access-secret-1", saved["access_token"])
	assert.NotContains(t, out.String(), "secret")

	assert.Equal(t, 0, run([]string{"logout"}, envFrom(env), &out, browse), out.String())
	assert.Equal(t, 1, run([]string{"logout"}, envFrom(env), &out, browse))

	env["CLAOJ_TOKEN"] = testToken
	assert.Equal(t, 1, run([]string{"login"}, envFrom(env), &out, browse))
	assert.Contains(t, out.String(), "CLAOJ_TOKEN is set")
}

// CLAOJ takes a replaced refresh token again for a minute only, and the next tool
// call can be much later, so the lost answer is asked for again at once.
func TestLostRefreshAnswerIsAskedAgain(t *testing.T) {
	p := newFakeProvider(t)
	s := p.signIn(t, t.TempDir(), 0)
	p.dropped = 1
	token, err := s.Token(context.Background())
	require.NoError(t, err)
	require.Equal(t, "access-secret-2", token)
	require.Equal(t, 2, p.refreshCount())
}

func TestLogoutOfAnUnreadableSignInSaysWhatIsLeft(t *testing.T) {
	p := newFakeProvider(t)
	s := p.signIn(t, t.TempDir(), time.Hour)
	require.NoError(t, os.WriteFile(s.path, []byte("{broken"), 0o600))
	require.ErrorContains(t, s.Logout(context.Background()), "Connected apps")
	require.NoFileExists(t, s.path)
	require.Empty(t, p.revoked)
}

func TestRenewalFitsInTheLock(t *testing.T) {
	require.Less(t, 2*tokenTimeout, staleLock)
}
