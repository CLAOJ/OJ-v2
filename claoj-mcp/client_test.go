package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testToken = "tok-secret-42"

func startServer(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(Config{Token: testToken, BaseURL: srv.URL})
}

func TestClientSendsBearerToken(t *testing.T) {
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer "+testToken, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	})
	resp, err := client.JSON(context.Background(), http.MethodGet, "/api/whoami", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.Status)
}

func TestClientWritesSendMatchingCSRF(t *testing.T) {
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("csrf_token")
		assert.NoError(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, cookie.Value)
		assert.Equal(t, cookie.Value, r.Header.Get("X-CSRF-Token"))
		w.WriteHeader(http.StatusOK)
	})
	_, err := client.JSON(context.Background(), http.MethodPost, "/api/problem/A/data", nil, map[string]any{"a": 1})
	require.NoError(t, err)
}

func TestClientRetriesGETOn502(t *testing.T) {
	calls := 0
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	resp, err := client.JSON(context.Background(), http.MethodGet, "/api/problem/A", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.Status)
	require.Equal(t, 2, calls)
}

func TestClientPostsOnceOnGatewayErrors(t *testing.T) {
	// 520 to 524 are Cloudflare's own timeouts, so a write answered with one
	// may have gone through just like one answered 502 to 504.
	for _, status := range []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, 520, 521, 524} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			calls := 0
			client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(status)
				w.Write([]byte(`upstream is down`))
			})
			_, err := client.JSON(context.Background(), http.MethodPost, "/api/problem/A/data", nil, nil)
			require.Error(t, err)
			require.Contains(t, err.Error(), "may have gone through")
			require.True(t, mayHaveApplied(err), "the write may have gone through")
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, status, apiErr.Status)
			require.Equal(t, 1, calls)
		})
	}
}

func TestClientRetriesGETOnCloudflareTimeout(t *testing.T) {
	calls := 0
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(522)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	resp, err := client.JSON(context.Background(), http.MethodGet, "/api/problem/A", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.Status)
	require.Equal(t, 2, calls, "a read is retried on a Cloudflare timeout")
}

func TestClientDroppedWriteMayHaveGoneThrough(t *testing.T) {
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		assert.NoError(t, err)
		if err != nil {
			return
		}
		conn.Close()
	})
	_, err := client.JSON(context.Background(), http.MethodDelete, "/api/problem/A/tests", nil, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "may have gone through")
}

func TestClientDoesNotFollowRedirectToAnotherHost(t *testing.T) {
	otherCalls := 0
	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otherCalls++
		w.WriteHeader(http.StatusOK)
	}))
	defer otherSrv.Close()

	firstCalls := 0
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		firstCalls++
		http.Redirect(w, r, otherSrv.URL+"/api/problem/A", http.StatusFound)
	})
	_, err := client.JSON(context.Background(), http.MethodGet, "/api/problem/A", nil, nil)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusFound, apiErr.Status)
	require.Contains(t, apiErr.Message, "redirected")
	require.Equal(t, 1, firstCalls)
	require.Equal(t, 0, otherCalls)
}

func TestClientRedirectSameHostWriteIsRefused(t *testing.T) {
	targetCalls := 0
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/submit" {
			http.Redirect(w, r, "/api/submitted", http.StatusFound)
			return
		}
		targetCalls++
		w.WriteHeader(http.StatusOK)
	})
	_, err := client.JSON(context.Background(), http.MethodPost, "/api/submit", nil, nil)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Contains(t, apiErr.Message, "redirected")
	require.Equal(t, 0, targetCalls)
}

func TestClientRedirectSameHostGetIsFollowed(t *testing.T) {
	finalCalls := 0
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/problem/A" {
			http.Redirect(w, r, "/api/problem/A/view", http.StatusFound)
			return
		}
		finalCalls++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	})
	resp, err := client.JSON(context.Background(), http.MethodGet, "/api/problem/A", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.Status)
	require.Equal(t, 1, finalCalls)
}

func TestCheckRedirectRules(t *testing.T) {
	client := NewClient(Config{Token: "t", BaseURL: "https://claoj.edu.vn"})
	check := client.http.CheckRedirect

	request := func(method, target string) *http.Request {
		r, err := http.NewRequest(method, target, nil)
		require.NoError(t, err)
		return r
	}
	get := func(target string) *http.Request { return request(http.MethodGet, target) }

	// GET, same scheme and host: followed.
	require.NoError(t, check(get("https://claoj.edu.vn/api/x"), []*http.Request{get("https://claoj.edu.vn/api/first")}))

	// A write: never followed, even on the same host.
	require.ErrorIs(t, check(get("https://claoj.edu.vn/api/x"), []*http.Request{request(http.MethodPost, "https://claoj.edu.vn/api/first")}), http.ErrUseLastResponse)

	// Same host, dropped scheme: refused, so the token stays encrypted.
	require.ErrorIs(t, check(get("http://claoj.edu.vn/api/x"), []*http.Request{get("https://claoj.edu.vn/api/first")}), http.ErrUseLastResponse)

	// Another host: refused.
	require.ErrorIs(t, check(get("https://other.example/api/x"), []*http.Request{get("https://claoj.edu.vn/api/first")}), http.ErrUseLastResponse)

	// Go's normal ten-redirect limit is kept.
	var via []*http.Request
	for i := 0; i < 10; i++ {
		via = append(via, get("https://claoj.edu.vn/api/first"))
	}
	require.ErrorIs(t, check(get("https://claoj.edu.vn/api/x"), via), http.ErrUseLastResponse)
}

func TestClientSendsEscapedPathExactly(t *testing.T) {
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/f/a%20b", r.RequestURI)
		w.WriteHeader(http.StatusOK)
	})
	_, err := client.JSON(context.Background(), http.MethodGet, "/api/f/a%20b", nil, nil)
	require.NoError(t, err)
}

func TestClientDownloadRedirectIsNotSaved(t *testing.T) {
	otherCalls := 0
	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otherCalls++
		w.Write([]byte("zip bytes"))
	}))
	defer otherSrv.Close()

	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, otherSrv.URL+"/api/problem/A/download", http.StatusFound)
	})
	dir := t.TempDir()
	dest := filepath.Join(dir, "tests.zip")
	_, err := client.Download(context.Background(), "/api/problem/A/download", dest)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Contains(t, apiErr.Message, "redirected")
	_, statErr := os.Stat(dest)
	require.True(t, os.IsNotExist(statErr))
	entries, readErr := os.ReadDir(dir)
	require.NoError(t, readErr)
	require.Empty(t, entries)
	require.Equal(t, 0, otherCalls)
}

func TestClientRedactsTokenInErrors(t *testing.T) {
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad token ` + testToken + ` here"}`))
	})
	_, err := client.JSON(context.Background(), http.MethodGet, "/api/whoami", nil, nil)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Contains(t, apiErr.Message, "[token]")
	require.NotContains(t, apiErr.Error(), testToken)
}

func TestAPIErrorMessage(t *testing.T) {
	require.Equal(t, "nope", apiErrorMessage([]byte(`{"error":"nope"}`)))
	require.Equal(t, "nope", apiErrorMessage([]byte(`{"error":{"message":"nope"}}`)))
	require.Equal(t, "boom", apiErrorMessage([]byte(`boom`)))
	require.Len(t, []rune(apiErrorMessage([]byte(strings.Repeat("x", 600)))), 500)
	require.Equal(t, "CLAOJ answered 403: nope", (&APIError{Status: 403, Message: "nope"}).Error())
}

// mayHaveApplied has to ask the error, not only look for one in its chain: a
// request that made no row is certain, and the next caller reads it too.
func TestMayHaveAppliedReadsTheAnswer(t *testing.T) {
	dropped := maybeApplied{detail: "POST /api/admin/problem/A/data may have gone through", err: errors.New("the connection dropped")}
	assert.True(t, mayHaveApplied(dropped), "a write that never answered is unclear")
	assert.True(t, mayHaveApplied(fmt.Errorf("subtask 2: %w", dropped)), "still unclear under a wrapper")

	certain := certainError(http.MethodPost, "/api/admin/problem/A/data/chunk", dropped)
	assert.False(t, mayHaveApplied(certain), "a request that made no row is certain")
	assert.False(t, mayHaveApplied(fmt.Errorf("chunk 0: %w", certain)), "still certain under a wrapper")
	assert.False(t, mayHaveApplied(errors.New("the server answered 400")), "an answer is not unclear")
}
