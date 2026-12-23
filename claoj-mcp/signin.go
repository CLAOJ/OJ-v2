package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"
)

const (
	toolSignIn    = "sign_in"
	clientID      = "claoj-mcp"
	oauthPath     = "/api/oauth"
	signInTimeout = 10 * time.Minute
	refreshMargin = time.Minute
	signInAgain   = `use the sign_in tool or run "claoj-mcp login"`
	tokenIsSet    = "CLAOJ_TOKEN is set, so that token is used. Remove it from the client's settings to sign in with the browser instead"
	callbackPage  = `<!doctype html><meta charset="utf-8"><title>claoj-mcp</title><p>%s</p>`
	signInWorked  = "You are signed in. You can close this page."
	signInFailed  = "The sign-in did not work. Go back to your assistant and try again."
	removeTheApp  = "to be sure, remove the app in Settings → Connected apps on CLAOJ"
)

var errNotSignedIn = errors.New(`not signed in to CLAOJ: use the sign_in tool, run "claoj-mcp login", or set CLAOJ_TOKEN`)

// tokenSource gives the token for one request.
type tokenSource interface {
	Token(ctx context.Context) (string, error)
}

type apiKey string

func (k apiKey) Token(context.Context) (string, error) { return string(k), nil }

// secrets are the tokens this process has held, so none of them is ever shown.
type secrets struct {
	mu     sync.Mutex
	values map[string]bool
}

func (s *secrets) add(values ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil {
		s.values = map[string]bool{}
	}
	for _, value := range values {
		if value != "" {
			s.values[value] = true
		}
	}
}

func (s *secrets) redact(text string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for value := range s.values {
		text = strings.ReplaceAll(text, value, "[token]")
	}
	return text
}

// savedSignIn is the browser sign-in kept in a file that every claoj-mcp of this
// user shares.
type savedSignIn struct {
	base *url.URL
	path string
	http *http.Client
	now  func() time.Time
	held secrets

	mu   sync.Mutex
	open *openSignIn
}

// openSignIn is a sign-in waiting for the browser.
type openSignIn struct {
	url  string
	done chan error
}

func newSavedSignIn(cfg Config) *savedSignIn {
	base := mustParse(cfg.BaseURL)
	return &savedSignIn{
		base: base, path: signInFile(cfg.SignInDir, base), now: time.Now,
		http: &http.Client{
			Timeout:       tokenTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (s *savedSignIn) address(path string) string {
	return strings.TrimSuffix(s.base.String(), "/") + oauthPath + path
}

func (s *savedSignIn) config(redirect string) *oauth2.Config {
	return &oauth2.Config{
		ClientID: clientID, RedirectURL: redirect, Scopes: []string{"openid", "claoj:full", "offline_access"},
		Endpoint: oauth2.Endpoint{AuthURL: s.address("/authorize"), TokenURL: s.address("/token"), AuthStyle: oauth2.AuthStyleInParams},
	}
}

// Token returns the access token, replacing it first when it is about to end.
func (s *savedSignIn) Token(ctx context.Context) (string, error) {
	saved, err := s.load()
	if err != nil {
		return "", err
	}
	if s.fresh(saved) {
		return saved.Access, nil
	}
	err = s.locked(ctx, func() error {
		if saved, err = s.load(); err != nil || s.fresh(saved) {
			return err // another process was first
		}
		// CLAOJ replaces the refresh token as soon as it is used, so a caller that
		// gives up must not stop the new one from being saved.
		ctx := context.WithValue(context.WithoutCancel(ctx), oauth2.HTTPClient, s.http)
		renew := func() (*oauth2.Token, error) {
			return s.config("").TokenSource(ctx, &oauth2.Token{RefreshToken: saved.Refresh}).Token()
		}
		token, err := renew()
		var answer *oauth2.RetrieveError
		if err != nil && !(errors.As(err, &answer) && answer.ErrorCode != "") {
			// The answer may be lost after CLAOJ replaced the token. It takes the old
			// one again for a minute only, so ask now and not at the next call.
			token, err = renew()
		}
		if err != nil {
			return refreshError(err)
		}
		saved = fromOAuth(token)
		return s.save(saved)
	})
	if err != nil {
		return "", err
	}
	return saved.Access, nil
}

func (s *savedSignIn) fresh(saved savedTokens) bool {
	return saved.ExpiresAt.Sub(s.now()) > refreshMargin
}

// refreshError says what to do. The file stays in every case, because CLAOJ also
// answers invalid_grant when its database is away.
func refreshError(err error) error {
	var answer *oauth2.RetrieveError
	if errors.As(err, &answer) && answer.ErrorCode == "invalid_grant" {
		return fmt.Errorf("CLAOJ no longer accepts the saved sign-in: %s", signInAgain)
	}
	return fmt.Errorf("the sign-in could not be renewed, try again in a moment: %w", err)
}

// Start opens the browser on the Allow page and finishes in the background. While
// one sign-in is open, another call returns the same address.
func (s *savedSignIn) Start(openBrowser func(string) error) (string, <-chan error, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open == nil {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", nil, fmt.Errorf("cannot wait for the browser on this computer: %w", err)
		}
		conf := s.config("http://" + listener.Addr().String() + "/callback")
		state, verifier := rand.Text(), oauth2.GenerateVerifier()
		s.open = &openSignIn{url: conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), done: make(chan error, 1)}
		go s.wait(listener, conf, state, verifier, s.open)
	}
	// Without a browser the caller still has the address to show.
	_ = openBrowser(s.open.url)
	return s.open.url, s.open.done, nil
}

// wait serves the return address until the browser brings an answer to this
// sign-in, or the time is over.
func (s *savedSignIn) wait(listener net.Listener, conf *oauth2.Config, state, verifier string, open *openSignIn) {
	result := make(chan error, 1)
	var once sync.Once
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(state)) != 1 {
			http.Error(w, "This is not the sign-in claoj-mcp is waiting for.", http.StatusBadRequest)
			return
		}
		once.Do(func() {
			err := s.finish(r.Context(), conf, query, verifier)
			text := signInWorked
			if err != nil {
				text = signInFailed
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Referrer-Policy", "no-referrer")
			fmt.Fprintf(w, callbackPage, text)
			result <- err
		})
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go server.Serve(listener)

	var err error
	select {
	case err = <-result:
	case <-time.After(signInTimeout):
		err = errors.New("nobody allowed the sign-in within 10 minutes")
	}
	s.mu.Lock()
	s.open = nil
	s.mu.Unlock()
	open.done <- err
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx) // lets the page reach the browser first
}

func (s *savedSignIn) finish(ctx context.Context, conf *oauth2.Config, query url.Values, verifier string) error {
	if refused := query.Get("error"); refused != "" {
		return fmt.Errorf("CLAOJ did not allow the sign-in: %s", refused)
	}
	ctx = context.WithValue(context.WithoutCancel(ctx), oauth2.HTTPClient, s.http)
	token, err := conf.Exchange(ctx, query.Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return fmt.Errorf("CLAOJ did not finish the sign-in: %w", err)
	}
	return s.locked(ctx, func() error { return s.save(fromOAuth(token)) })
}

// Logout deletes the saved sign-in and ends its access on CLAOJ. The file is gone
// even when CLAOJ cannot be reached.
func (s *savedSignIn) Logout(ctx context.Context) error {
	var saved savedTokens
	err := s.locked(ctx, func() (err error) {
		if saved, err = s.load(); err != nil && !errors.Is(err, errBadSignIn) {
			return err
		}
		return s.remove()
	})
	if err != nil {
		return err
	}
	if saved.Refresh == "" {
		return fmt.Errorf("the saved sign-in could not be read; it is deleted from this computer, but its access may still work: %s", removeTheApp)
	}
	resp, err := s.http.PostForm(s.address("/revoke"), url.Values{
		"token": {saved.Refresh}, "token_type_hint": {"refresh_token"}, "client_id": {clientID},
	})
	if err == nil {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		resp.Body.Close()
		if resp.StatusCode < 300 {
			return nil
		}
		err = fmt.Errorf("it answered %d", resp.StatusCode)
	}
	return fmt.Errorf("the sign-in is deleted from this computer, but CLAOJ did not confirm that its access ended (%w); %s", err, removeTheApp)
}

type signInInput struct{}

// signIn starts the browser sign-in and answers at once, because an MCP client
// stops waiting for a tool after about a minute.
func (app *App) signIn(ctx context.Context, req *mcp.CallToolRequest, in signInInput) (*mcp.CallToolResult, any, error) {
	saved, ok := app.Client.tokens.(*savedSignIn)
	if !ok {
		return app.text(tokenIsSet), nil, nil
	}
	address, _, err := saved.Start(app.Browser)
	if err != nil {
		return nil, nil, err
	}
	return app.text("Ask the user to press Allow on the CLAOJ page that opened in their browser. If none opened, " +
		"they can open this address on this computer within 10 minutes:\n" + address +
		"\nThen repeat what you were doing. This tool does not wait for them."), nil, nil
}
