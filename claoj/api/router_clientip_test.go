package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// ClientIP feeds login lockout, rate limits and audit logs, so a client must not
// pick it with a forwarding header. Only the in-network proxy may set it
// (audit finding router-trusted-proxies-unset).
func TestClientIP_OnlyTrustsInternalProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldCfg := config.C
	t.Cleanup(func() { config.C = oldCfg })
	config.C.App.JwtSecretKey = "router-test-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"

	r := NewRouter()
	r.GET("/__ip", func(c *gin.Context) { c.String(200, c.ClientIP()) })
	ip := func(remote string, hdr map[string]string) string {
		req := httptest.NewRequest(http.MethodGet, "/__ip", nil)
		req.RemoteAddr = remote
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Body.String()
	}

	spoof := map[string]string{"X-Forwarded-For": "1.2.3.4", "X-Real-IP": "1.2.3.4"}
	require.Equal(t, "203.0.113.9", ip("203.0.113.9:5000", spoof), "public peer chose its own ClientIP")
	require.Equal(t, "198.51.100.7", ip("172.18.0.5:5000", map[string]string{
		"X-Real-IP": "198.51.100.7", "X-Forwarded-For": "1.2.3.4, 198.51.100.7",
	}), "nginx-set X-Real-IP must win")
}

// JSON bodies are capped before any handler buffers them, so an anonymous
// request can't make the shared process allocate a multiple of a huge upload
// (audit finding no-request-body-cap:preauth-memory-amplification).
func TestJSONBodyCap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldCfg := config.C
	t.Cleanup(func() { config.C = oldCfg })
	config.C.App.JwtSecretKey = "router-test-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"

	r := NewRouter()
	var got int
	r.POST("/__echo", func(c *gin.Context) {
		var v map[string]any
		if err := c.ShouldBindJSON(&v); err != nil {
			got = -1
		} else {
			got = 1
		}
	})
	send := func(n int) int {
		got = 0
		body := `{"a":"` + strings.Repeat("x", n) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/__echo", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(httptest.NewRecorder(), req)
		return got
	}
	require.Equal(t, 1, send(1<<20), "1 MiB JSON is fine")
	require.Equal(t, -1, send(9<<20), "9 MiB JSON must be cut off")
}
