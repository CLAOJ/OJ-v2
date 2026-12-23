package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	userAgent         = "claoj-mcp"
	requestTimeout    = 60 * time.Second
	bulkTimeout       = 10 * time.Minute
	retryInterval     = time.Second
	readAttempts      = 3
	maxErrorBodyRunes = 500
)

// Response is one answer from the CLAOJ API.
type Response struct {
	Status      int
	ContentType string
	Body        []byte
}

// File is one named upload in a multipart request.
type File struct {
	Name string
	Data []byte
}

// APIError is any answer with status 400 or above. The message never
// contains the API token.
type APIError struct {
	Status  int
	Message string
	// body is the raw answer the error came from. It is kept so a caller can read
	// a field the message does not carry, such as the submission_id of a 500
	// answer, and nothing prints it.
	body []byte
}

// rawBody is the raw answer the error came from.
func (e *APIError) rawBody() []byte { return e.body }

func (e *APIError) Error() string { return fmt.Sprintf("CLAOJ answered %d: %s", e.Status, e.Message) }

// Client talks to the CLAOJ HTTP API with the user's API token or browser sign-in.
type Client struct {
	tokens tokenSource
	held   *secrets
	base   *url.URL
	http   *http.Client
	csrf   string
}

// NewClient returns a client for cfg. The CSRF value is generated once per
// client and sent as both cookie and header on every write.
func NewClient(cfg Config) *Client {
	var tokens tokenSource
	var held *secrets
	if cfg.Token != "" {
		held = &secrets{}
		held.add(cfg.Token)
		tokens = apiKey(cfg.Token)
	} else {
		saved := newSavedSignIn(cfg)
		tokens, held = saved, &saved.held
	}
	return &Client{
		tokens: tokens,
		held:   held,
		base:   mustParse(cfg.BaseURL),
		http: &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return http.ErrUseLastResponse // Go's normal redirect limit
				}
				original := via[0]
				if original.Method != http.MethodGet && original.Method != http.MethodHead {
					return http.ErrUseLastResponse // a redirect may turn a write into a read
				}
				if req.URL.Scheme != original.URL.Scheme || req.URL.Host != original.URL.Host {
					return http.ErrUseLastResponse // keep the scheme and the host; the token stays encrypted
				}
				return nil
			},
		},
		csrf: newCSRFValue(),
	}
}

func mustParse(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(fmt.Sprintf("claoj-mcp: bad CLAOJ_URL %q: %v", raw, err))
	}
	return u
}

func newCSRFValue() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("csrf-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

// JSON runs one API request. GETs and HEADs are retried; writes are sent once,
// because a failed write may have gone through. The body is JSON-encoded when
// it is not nil. Timeouts are 60 seconds.
func (c *Client) JSON(ctx context.Context, method, path string, query url.Values, body any) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	method = strings.ToUpper(method)
	var makeBody func() (io.Reader, string)
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		makeBody = func() (io.Reader, string) { return bytes.NewReader(data), "application/json" }
	}
	isRead := method == http.MethodGet || method == http.MethodHead
	return c.send(ctx, method, path, query, makeBody, isRead)
}

// Multipart runs one file upload. The map keys are form field names. There is
// no retry, because a failed upload may have gone through. Timeouts are
// 10 minutes.
func (c *Client) Multipart(ctx context.Context, method, path string, fields map[string]string, files map[string]File) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, bulkTimeout)
	defer cancel()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for _, name := range sortedKeys(fields) {
		if err := writer.WriteField(name, fields[name]); err != nil {
			return nil, err
		}
	}
	for _, name := range sortedKeys(files) {
		part, err := writer.CreateFormFile(name, files[name].Name)
		if err != nil {
			return nil, err
		}
		if _, err := part.Write(files[name].Data); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	payload := buf.Bytes()
	makeBody := func() (io.Reader, string) {
		return bytes.NewReader(payload), writer.FormDataContentType()
	}
	return c.send(ctx, strings.ToUpper(method), path, nil, makeBody, false)
}

// Download saves a file response to dest, writing a temporary file first and
// renaming it at the end. GETs are retried; timeouts are 10 minutes.
func (c *Client) Download(ctx context.Context, path, dest string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, bulkTimeout)
	defer cancel()
	token, err := c.tokens.Token(ctx)
	if err != nil {
		return 0, err
	}
	var lastErr error
	for attempt := 1; attempt <= readAttempts; attempt++ {
		if attempt > 1 {
			if err := waitBetweenAttempts(ctx); err != nil {
				return 0, err
			}
		}
		n, err := c.downloadOnce(ctx, token, path, dest)
		if err == nil {
			return n, nil
		}
		lastErr = err
		var apiErr *APIError
		if errors.As(err, &apiErr) && !uncertainStatus(apiErr.Status) {
			return 0, err
		}
	}
	return 0, lastErr
}

// uncertainStatus reports a server answer whose request may have been carried out:
// the connection died before the answer, or a proxy timed out waiting for it. 520
// to 524 are Cloudflare's own timeouts, so they mean the same as 502 to 504.
func uncertainStatus(status int) bool {
	return (status >= 502 && status <= 504) || (status >= 520 && status <= 524)
}

func isRedirect(status int) bool {
	return status >= 300 && status < 400
}

func redirectMessage(location string) string {
	if location == "" {
		return "CLAOJ redirected the request"
	}
	return "CLAOJ redirected the request to " + location
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func waitBetweenAttempts(ctx context.Context) error {
	timer := time.NewTimer(retryInterval)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// maybeApplied is a failed write that may have gone through: the answer never
// arrived, or a proxy answered with a status that means the request reached the
// server. Nothing is sent again on top of one.
type maybeApplied struct {
	detail string
	err    error
}

func (e maybeApplied) Error() string        { return e.detail + ": " + e.err.Error() }
func (e maybeApplied) Unwrap() error        { return e.err }
func (e maybeApplied) mayHaveApplied() bool { return true }

// mayHaveApplied reports whether a failed write may have gone through. The error
// in the chain answers for itself, so a request that made no row is not counted as
// an unclear one.
func mayHaveApplied(err error) bool {
	var unsure interface{ mayHaveApplied() bool }
	return errors.As(err, &unsure) && unsure.mayHaveApplied()
}

// certain marks a failed request as one that certainly changed nothing, so it is
// not reported as "may have gone through". A chunk upload only fills the server's
// temporary folder and makes no row, so a chunk that died on the way is certain:
// only the type=batch call creates rows.
type certain struct{ err error }

func (e certain) Error() string        { return e.err.Error() }
func (e certain) Unwrap() error        { return e.err }
func (e certain) mayHaveApplied() bool { return false }

// certainError reports a failed request that made no row. The client's wording is
// only true of a call that creates rows, so it is dropped and the failure stays
// certain, with the answer's own message kept.
func certainError(method, path string, err error) error {
	var unsure maybeApplied
	if errors.As(err, &unsure) {
		return certain{fmt.Errorf("%s %s went wrong: %w", method, path, unsure.err)}
	}
	return certain{err}
}

// send runs one request. A write is sent once, because a failed write may have
// gone through; GETs and HEADs are retried.
func (c *Client) send(ctx context.Context, method, path string, query url.Values, makeBody func() (io.Reader, string), isRead bool) (*Response, error) {
	token, err := c.tokens.Token(ctx)
	if err != nil {
		return nil, err // nothing was sent
	}
	attempts := 1
	if isRead {
		attempts = readAttempts
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempt > 1 {
			if err := waitBetweenAttempts(ctx); err != nil {
				return nil, err
			}
		}
		resp, err := c.attempt(ctx, token, method, path, query, makeBody)
		if err != nil {
			var apiErr *APIError
			if errors.As(err, &apiErr) {
				return nil, err // the server answered; nothing to retry
			}
			lastErr = err
			if !isRead {
				return nil, maybeApplied{detail: fmt.Sprintf("%s %s may have gone through", method, path), err: err}
			}
			continue
		}
		if isRead && attempt < attempts && uncertainStatus(resp.Status) {
			lastErr = c.apiError(resp.Status, resp.Body)
			continue
		}
		if resp.Status >= 400 {
			apiErr := c.apiError(resp.Status, resp.Body)
			if !isRead && uncertainStatus(resp.Status) {
				return nil, maybeApplied{detail: fmt.Sprintf("%s %s may have gone through", method, path), err: apiErr}
			}
			return nil, apiErr
		}
		return resp, nil
	}
	return nil, lastErr
}

func (c *Client) attempt(ctx context.Context, token, method, path string, query url.Values, makeBody func() (io.Reader, string)) (*Response, error) {
	var body io.Reader
	var contentType string
	if makeBody != nil {
		body, contentType = makeBody()
	}
	req, err := http.NewRequestWithContext(ctx, method, c.target(path, query), body)
	if err != nil {
		return nil, err
	}
	c.decorate(req, token, contentType)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if isRedirect(res.StatusCode) {
		return nil, c.apiError(res.StatusCode, []byte(redirectMessage(res.Header.Get("Location"))))
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return &Response{Status: res.StatusCode, ContentType: res.Header.Get("Content-Type"), Body: data}, nil
}

func (c *Client) downloadOnce(ctx context.Context, token, path, dest string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.target(path, nil), nil)
	if err != nil {
		return 0, err
	}
	c.decorate(req, token, "")
	res, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if isRedirect(res.StatusCode) {
		return 0, c.apiError(res.StatusCode, []byte(redirectMessage(res.Header.Get("Location"))))
	}
	if res.StatusCode >= 400 {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		return 0, c.apiError(res.StatusCode, data)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".*")
	if err != nil {
		return 0, err
	}
	name := tmp.Name()
	n, err := io.Copy(tmp, res.Body)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(name)
		return 0, err
	}
	if err := os.Rename(name, dest); err != nil {
		os.Remove(name)
		return 0, err
	}
	return n, nil
}

func (c *Client) target(path string, query url.Values) string {
	// Callers pass an already escaped path; send it exactly as given.
	target := strings.TrimSuffix(c.base.String(), "/") + path
	if encoded := query.Encode(); encoded != "" {
		target += "?" + encoded
	}
	return target
}

func (c *Client) decorate(req *http.Request, token, contentType string) {
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if req.Method != http.MethodGet {
		req.Header.Set("X-CSRF-Token", c.csrf)
		req.AddCookie(&http.Cookie{Name: "csrf_token", Value: c.csrf})
	}
}

// redact keeps every token this process has held out of anything a tool can show.
func (c *Client) redact(s string) string { return c.held.redact(s) }

// apiError builds one error from an answer, keeping the raw body for the fields
// a message does not carry.
func (c *Client) apiError(status int, body []byte) *APIError {
	message := c.redact(apiErrorMessage(body))
	if _, signedIn := c.tokens.(*savedSignIn); signedIn && status == http.StatusUnauthorized {
		message += " (if you removed the app on CLAOJ, sign in again: " + signInAgain + ")"
	}
	return &APIError{Status: status, Message: message, body: body}
}

// apiErrorMessage reads the JSON "error" field: a string, or its "message"
// when it is an object. Otherwise it falls back to the first 500 characters
// of the body.
func apiErrorMessage(body []byte) string {
	var payload struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && len(payload.Error) > 0 {
		var message string
		if json.Unmarshal(payload.Error, &message) == nil {
			return message
		}
		var object struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(payload.Error, &object) == nil && object.Message != "" {
			return object.Message
		}
	}
	return firstRunes(string(body), maxErrorBodyRunes)
}

func firstRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}
