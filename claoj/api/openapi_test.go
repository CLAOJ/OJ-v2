package api

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// openAPIMethods are the operations one path entry can carry.
var openAPIMethods = []string{"get", "post", "put", "patch", "delete"}

// openAPIParam is one `:x`, `*x` or `{x}` template segment in a gin path. Param
// names may contain underscores (`:export_id`), so the character class has to.
var openAPIParam = regexp.MustCompile(`(:|\*)([A-Za-z0-9_]+)|\{[A-Za-z0-9_]+\}`)

// The MCP client is generated from docs/openapi/openapi.yaml, so a route that
// is mounted but missing there is simply unreachable, and a path documented
// with a stale shape is called wrongly. Neither shows up at runtime: both only
// show up when this description and the router disagree.
func TestOpenAPIMatchesRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldCfg := config.C
	t.Cleanup(func() { config.C = oldCfg })
	config.C.App.JwtSecretKey = "openapi-test-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"

	var router *gin.Engine
	require.NotPanics(t, func() { router = NewRouter() })

	// Only the public API is described: /health, /metrics and the judge packet
	// endpoints sit outside /api/ on purpose (the ingress forwards /api/ only).
	mounted := map[string]bool{}
	for _, r := range router.Routes() {
		if strings.HasPrefix(r.Path, "/api/") {
			mounted[strings.ToUpper(r.Method)+" "+normaliseTemplate(r.Path)] = true
		}
	}

	documented := map[string]string{} // "METHOD path" -> operationId
	operationIDs := map[string]string{}
	for path, actions := range loadDocumentedActions(t) {
		for _, method := range openAPIMethods {
			op, present := actions[method]
			if !present {
				continue
			}
			key := strings.ToUpper(method) + " " + path
			mountedKey := key
			// A path entry describes one route, so a second verb on it can only
			// be a documentation mistake.
			require.True(t, mounted[mountedKey], "%s has an openapi entry but no route is mounted for it", key)

			operationID, _ := op["operationId"].(string)
			require.NotEmpty(t, operationID, "%s has no operationId", key)
			other, dupe := operationIDs[operationID]
			require.False(t, dupe, "operationId %q is used by both %s and %s", operationID, other, key)
			operationIDs[operationID] = key
			documented[key] = operationID
		}
	}

	var missing, extra []string
	for key := range mounted {
		if _, ok := documented[key]; !ok {
			missing = append(missing, key)
		}
	}
	for key := range documented {
		if !mounted[key] {
			extra = append(extra, key)
		}
	}
	require.Empty(t, missing, "mounted /api routes with no openapi entry")
	require.Empty(t, extra, "openapi entries with no mounted /api route")
}

// A 'quote that is never closed still parses: the YAML scalar runs on to the
// next ' and swallows the content:/$ref: lines below it, leaving the response
// with no schema and a garbled description. Walk the whole document and look
// inside every description for that swallowed block.
func TestOpenAPIDescriptionsAreClosed(t *testing.T) {
	raw, err := os.ReadFile("../../docs/openapi/openapi.yaml")
	require.NoError(t, err, "read docs/openapi/openapi.yaml")

	var doc any
	require.NoError(t, yaml.Unmarshal(raw, &doc), "parse docs/openapi/openapi.yaml")

	var broken []string
	check := func(path, key string, value any) {
		if key != "description" {
			return
		}
		text, ok := value.(string)
		if !ok {
			return
		}
		if strings.Contains(text, "$ref:") || strings.Contains(text, "content: application/json") {
			broken = append(broken, path)
		}
	}
	var walk func(node any, path string)
	walk = func(node any, path string) {
		switch value := node.(type) {
		case map[string]any:
			for key, child := range value {
				childPath := path + "." + key
				check(childPath, key, child)
				walk(child, childPath)
			}
		case map[any]any:
			for key, child := range value {
				name := fmt.Sprint(key)
				childPath := path + "." + name
				check(childPath, name, child)
				walk(child, childPath)
			}
		case []any:
			for index, child := range value {
				walk(child, fmt.Sprintf("%s[%d]", path, index))
			}
		}
	}
	walk(doc, "$")

	sort.Strings(broken)
	require.Empty(t, broken, "descriptions that swallowed the block below them; close the quote")
}

// loadDocumentedActions reads the spec and returns path -> method -> operation.
func loadDocumentedActions(t *testing.T) map[string]map[string]map[string]any {
	t.Helper()

	raw, err := os.ReadFile("../../docs/openapi/openapi.yaml")
	require.NoError(t, err, "read docs/openapi/openapi.yaml")

	var spec struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &spec), "parse docs/openapi/openapi.yaml")
	require.NotEmpty(t, spec.Paths, "the spec documents no paths")

	out := make(map[string]map[string]map[string]any, len(spec.Paths))
	for path, entry := range spec.Paths {
		if !strings.HasPrefix(path, "/api/") {
			continue
		}
		actions := make(map[string]map[string]any, len(openAPIMethods))
		for _, method := range openAPIMethods {
			op, present := entry[method]
			if !present {
				continue
			}
			body, ok := op.(map[string]any)
			require.True(t, ok, "%s %s is not an operation object", strings.ToUpper(method), path)
			actions[method] = body
		}
		out[normaliseTemplate(path)] = actions
	}
	return out
}

// normaliseTemplate rewrites every `:x`, `*x` and `{x}` segment to `{}` so a
// mounted route and a documented path can be compared on shape alone.
func normaliseTemplate(path string) string {
	return openAPIParam.ReplaceAllString(path, "{}")
}
