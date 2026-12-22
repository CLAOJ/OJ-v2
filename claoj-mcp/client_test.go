package main

import (
	"context"
	"net/http"
	"net/http/httptest"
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

func TestClientPostsOnceOn502(t *testing.T) {
	calls := 0
	client := startServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`upstream is down`))
	})
	_, err := client.JSON(context.Background(), http.MethodPost, "/api/problem/A/data", nil, nil)
	require.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusBadGateway, apiErr.Status)
	require.Equal(t, 1, calls)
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
	resp, err := client.JSON(context.Background(), http.MethodGet, "/api/problem/A", nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusFound, resp.Status)
	require.Equal(t, 1, firstCalls)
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
