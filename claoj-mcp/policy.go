package main

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// blockedRules are the shapes of a path every tool refuses. Each rule is a list
// of segments; an empty entry matches any single segment, so a rule written for
// /api/admin/user/{id}/password also matches /api/admin/user/5/password, and
// the rule covers everything below it. `writes` limits a rule to the methods
// that change something.
var blockedRules = []blockedRule{
	{segments: [][]string{{"api"}, {"auth"}}},                // own account: password, e-mail, sessions, two-factor
	{segments: [][]string{{"api"}, {"user"}, {"api-token"}}}, // the token itself
	{segments: [][]string{{"api"}, {"oauth"}}},               // giving another app access
	{segments: [][]string{{"api"}, {"admin"}, {"oauth-apps"}}},
	{segments: [][]string{{"api"}, {"admin"}, {"impersonate"}}},
	{segments: [][]string{{"api"}, {"admin"}, {"user"}, nil, {"password"}}},
	{segments: [][]string{{"api"}, {"admin"}, {"user"}, nil, {"security"}}},
	{segments: [][]string{{"api"}, {"admin"}, {"group", "groups"}}, writes: true},
	{segments: [][]string{{"api"}, {"admin"}, {"user"}, nil, {"groups"}}, writes: true},
	{segments: [][]string{{"api"}, {"admin"}, {"user"}, nil, {"permissions"}}, writes: true},
	{segments: [][]string{{"api"}, {"events"}}}, // a socket an assistant cannot hold
	{segments: [][]string{{"internal"}}},        // judge endpoints
	{segments: [][]string{{"metrics"}}},
}

// blockedFields are the fields that turn a user write into a route to taking
// over the account: staff, superuser and e-mail, since a changed e-mail allows
// a password reset.
var blockedFields = []string{"is_staff", "is_superuser", "email"}

// userWritePaths are the routes where a body can carry a user's own fields.
var userWritePaths = [][][]string{
	{{"api"}, {"admin"}, {"users"}},
	{{"api"}, {"admin"}, {"user"}, nil},
}

type blockedRule struct {
	segments [][]string
	writes   bool
}

// Blocked reports whether the action is refused. It takes a real path or a URL
// template, so {id} in a template stands for any one segment. Matching ignores
// letter case, percent escapes, repeated slashes and a trailing slash, because
// gin routes on the decoded path and a caller may write either form.
func Blocked(method, path string) bool {
	segments := normalizeSegments(path)
	for _, rule := range blockedRules {
		if rule.matches(method, segments) {
			return true
		}
	}
	return false
}

// BlockedField names the field of a user write that is refused, or "" when the
// body is fine. It applies to creating or editing a user: /api/admin/users and
// /api/admin/user/{id} and anything below them. Names are compared with
// strings.EqualFold, because Go's JSON decoding ignores case on struct fields,
// which also folds some non-ASCII letters.
func BlockedField(path string, body any) string {
	segments := normalizeSegments(path)
	for _, rule := range userWritePaths {
		if segmentsMatch(segments, rule) {
			return blockedFieldIn(body)
		}
	}
	return ""
}

func (r blockedRule) matches(method string, segments []string) bool {
	if r.writes && isReadMethod(method) {
		return false
	}
	return segmentsMatch(segments, r.segments)
}

// segmentsMatch reports whether segments begin with the rule. An empty entry
// matches any single segment, and the segments below the rule are always
// allowed.
func segmentsMatch(segments []string, rule [][]string) bool {
	if len(segments) < len(rule) {
		return false
	}
	for i, allowed := range rule {
		if len(allowed) == 0 {
			continue // any single segment
		}
		matched := false
		for _, literal := range allowed {
			if segments[i] == literal {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// normalizeSegments decodes percent escapes, lowercases and splits on slashes,
// dropping empty segments, so /api//user/5/ and /api/user/5 are one path.
func normalizeSegments(path string) []string {
	decoded := percentDecode(strings.ToLower(path))
	parts := strings.Split(decoded, "/")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			segments = append(segments, part)
		}
	}
	return segments
}

// blockedFieldIn walks a decoded JSON body and names the first refused field.
// Map keys are visited in sorted order, so one body always gives one answer.
func blockedFieldIn(body any) string {
	switch value := body.(type) {
	case map[string]any:
		for _, key := range sortedKeys(value) {
			if isBlockedField(key) {
				return key
			}
			if found := blockedFieldIn(value[key]); found != "" {
				return found
			}
		}
	case map[any]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, fmt.Sprint(key))
		}
		sort.Strings(keys)
		for _, key := range keys {
			if isBlockedField(key) {
				return key
			}
			if found := blockedFieldIn(value[key]); found != "" {
				return found
			}
		}
	case []any:
		for _, item := range value {
			if found := blockedFieldIn(item); found != "" {
				return found
			}
		}
	}
	return ""
}

func isBlockedField(name string) bool {
	for _, blocked := range blockedFields {
		if strings.EqualFold(name, blocked) {
			return true
		}
	}
	return false
}

func isReadMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead:
		return true
	}
	return false
}

// percentDecode turns %XX escapes back into bytes. An escape that is cut short
// or not hexadecimal stays as it was written.
func percentDecode(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && hexValue(s[i+1]) >= 0 && hexValue(s[i+2]) >= 0 {
			out.WriteByte(byte(hexValue(s[i+1])<<4 | hexValue(s[i+2])))
			i += 2
			continue
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

// hexValue is the value of one hexadecimal digit, or -1.
func hexValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
