package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// AuditMiddleware creates middleware that logs admin actions. It is
// mounted only on the admin route group (see api/router.go:
// admin.Use(middleware.Audit())), so every request that reaches it is
// already an admin request - no extra path guard is needed here.
func Audit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user info from context
		userID, userIDExists := c.Get("user_id")
		username, _ := c.Get("username")

		// Read request body for details (without consuming it)
		var requestBody map[string]interface{}
		if c.Request.Body != nil && c.Request.Body != http.NoBody {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				if json.Unmarshal(bodyBytes, &requestBody) == nil {
					requestBody, _ = redactSecrets(requestBody).(map[string]interface{})
				}
				// Restore body for downstream handlers
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Process request
		c.Next()

		// Determine action based on HTTP method
		action := "VIEW"
		switch c.Request.Method {
		case "POST":
			action = "CREATE"
		case "PUT", "PATCH":
			action = "UPDATE"
		case "DELETE":
			action = "DELETE"
		}

		// Determine status
		status := "success"
		if c.Writer.Status() >= 400 {
			status = "failure"
		}

		// Extract resource info from path
		resource, resourceID := extractResourceInfo(c.Request.URL.Path)

		// An impersonated session must not launder the actor's identity: the
		// entry records the superuser who started it, with the assumed
		// account kept in details. A DB lookup is acceptable because it only
		// runs for the (rare, short-lived) impersonation sessions.
		details := gin.H{
			"method":       c.Request.Method,
			"path":         c.Request.URL.Path,
			"query":        c.Request.URL.RawQuery,
			"request_body": requestBody,
			"status_code":  c.Writer.Status(),
		}

		entry := auditlog.Entry{
			UserID:     0,
			Username:   "anonymous",
			Action:     action,
			Resource:   resource,
			ResourceID: resourceID,
			IPAddress:  c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			Status:     status,
			CreatedAt:  time.Now(),
		}

		// Add user info if authenticated
		if userIDExists {
			if id, ok := userID.(uint); ok {
				entry.UserID = id
			}
			if uname, ok := username.(string); ok {
				entry.Username = uname
			}
		}

		if impersonatorID := c.GetUint("impersonator_id"); impersonatorID != 0 {
			details["impersonated_id"] = entry.UserID
			details["impersonated_user"] = entry.Username
			var impersonator models.AuthUser
			if err := db.DB.Select("id", "username").First(&impersonator, impersonatorID).Error; err == nil {
				entry.UserID, entry.Username = impersonator.ID, impersonator.Username
			}
			details["impersonator_id"] = impersonatorID
		}

		rawDetails, _ := json.Marshal(details)
		entry.Details = string(rawDetails)

		// Save audit log asynchronously (don't block response). Failures are
		// logged: silently dropping them made a broken audit trail (Redis
		// down, store not wired) look like "no admin traffic".
		go func() {
			// A panic here runs outside the request goroutine, so
			// RecoveryMiddleware cannot catch it and the process would die.
			defer func() {
				if r := recover(); r != nil {
					log.Printf("audit: recovered panic writing %s %s: %v", entry.Action, entry.Resource, r)
				}
			}()
			store := auditlog.Default
			if store == nil {
				log.Printf("audit: auditlog.Default is not configured; dropping %s %s", entry.Action, entry.Resource)
				return
			}
			if err := store.Write(entry); err != nil {
				log.Printf("audit: write failed for %s %s: %v", entry.Action, entry.Resource, err)
			}
		}()
	}
}

// redactSecrets returns a copy of a decoded JSON value with the value of every
// secret field replaced by "[redacted]", at any depth. A key is secret when,
// case-insensitively, it contains "password", "secret" or "token", or equals
// "auth_key".
func redactSecrets(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			lk := strings.ToLower(k)
			if lk == "auth_key" || strings.Contains(lk, "password") || strings.Contains(lk, "secret") || strings.Contains(lk, "token") {
				out[k] = "[redacted]"
			} else {
				out[k] = redactSecrets(val)
			}
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, val := range t {
			out[i] = redactSecrets(val)
		}
		return out
	}
	return v
}

// extractResourceInfo extracts resource name and ID from the URL path
func extractResourceInfo(path string) (string, string) {
	// Remove /api/admin prefix (see api/router.go: apiv2 := r.Group("/api"),
	// admin routes mounted as "/admin/...", giving real paths like
	// "/api/admin/users" or "/api/admin/user/42").
	path = strings.TrimPrefix(path, "/api/admin")
	path = strings.TrimPrefix(path, "/")

	// These name no problem, and only the first one creates any.
	switch path {
	case "problems/import-polygon":
		return "Problems", ""
	case "problems/import-polygon/chunk", "problems/import-polygon/preview":
		return "Import-Polygon", ""
	}

	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return "unknown", ""
	}

	// First part is usually the resource
	resource := parts[0]

	// Look for ID patterns (:id, :key, :code, or actual values)
	var resourceID string
	for i, part := range parts {
		if i == 0 {
			continue // Skip resource name
		}
		// Skip if it's a parameter name or action
		if strings.HasPrefix(part, ":") {
			continue
		}
		if part == "clone" || part == "lock" || part == "disqualify" {
			continue
		}
		// If previous part was a parameter name, this is the value
		if i > 0 && strings.HasPrefix(parts[i-1], ":") {
			resourceID = part
			break
		}
		// Otherwise, first numeric or alphanumeric ID
		if resourceID == "" && len(part) > 0 {
			resourceID = part
		}
	}

	// Capitalize resource name
	resource = strings.Title(strings.ToLower(resource))

	return resource, resourceID
}
