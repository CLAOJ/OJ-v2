package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const specCopyCommand = "cp ../docs/openapi/openapi.yaml openapi.yaml"

func TestSpecCopyIsCurrent(t *testing.T) {
	original, err := os.ReadFile(filepath.Join("..", "docs", "openapi", "openapi.yaml"))
	require.NoError(t, err, "the description the copy comes from")
	if sameIgnoringCRLF(bundledSpec, original) {
		return
	}
	t.Fatalf("claoj-mcp/openapi.yaml is not the copy of docs/openapi/openapi.yaml; refresh it with:\n\t%s\n%s", specCopyCommand, firstDifference(bundledSpec, original))
}

func sameIgnoringCRLF(a, b []byte) bool {
	return string(stripCRLFLines(a)) == string(stripCRLFLines(b))
}

func stripCRLFLines(raw []byte) []byte {
	return []byte(strings.ReplaceAll(string(raw), "\r\n", "\n"))
}

// firstDifference names the first line that differs, so the failure is usable.
func firstDifference(embedded, original []byte) string {
	want := strings.Split(string(stripCRLFLines(original)), "\n")
	got := strings.Split(string(stripCRLFLines(embedded)), "\n")
	for i := 0; i < len(want) && i < len(got); i++ {
		if want[i] != got[i] {
			return "first difference on line " + strconv.Itoa(i+1) + ":\n\tcopy:     " + got[i] + "\n\toriginal: " + want[i]
		}
	}
	return "the two files have a different number of lines (copy: " + strconv.Itoa(len(got)) + ", original: " + strconv.Itoa(len(want)) + ")"
}

func TestCatalogSearchFindsTheActionYouMean(t *testing.T) {
	catalog := loadBundledCatalog(t)

	t.Run("submit solution", func(t *testing.T) {
		hits := catalog.Search("submit solution", 5)
		require.NotEmpty(t, hits)
		assert.Equal(t, "submitSolution", hits[0].ID)
	})

	t.Run("create contest", func(t *testing.T) {
		hits := catalog.Search("create contest", 5)
		require.NotEmpty(t, hits)
		assert.Equal(t, "adminContestCreate", hits[0].ID)
	})

	t.Run("problem data upload", func(t *testing.T) {
		hits := catalog.Search("problem data upload", 5)
		require.NotEmpty(t, hits)
		assert.Equal(t, "adminProblemDataUpload", hits[0].ID)
	})

	t.Run("no word matches, nothing comes back", func(t *testing.T) {
		assert.Empty(t, catalog.Search("zzzqqq", 10))
		assert.Empty(t, catalog.Search("", 10))
	})

	t.Run("the limit is honoured", func(t *testing.T) {
		hits := catalog.Search("admin", 3)
		assert.Len(t, hits, 3)
	})
}

func TestSearchScoresTheIdAndSummaryAboveThePathAndDescription(t *testing.T) {
	catalog, err := LoadCatalog([]byte(`
paths:
  /api/alpha/{widget}:
    get:
      operationId: alphaRead
      summary: Read one row
      description: Nothing here matches.
  /api/beta/{widget}:
    get:
      operationId: betaRead
      summary: Read a widget
      description: Nothing here matches.
  /api/gamma/{widget}:
    get:
      operationId: gammaRead
      summary: Read a row
      description: The widget is described in words.
  /api/delta:
    get:
      operationId: widgetRead
      summary: Read a row
      description: Nothing here matches.
`))
	require.NoError(t, err)

	t.Run("the id beats the summary and the path", func(t *testing.T) {
		hits := catalog.Search("widget", 10)
		require.NotEmpty(t, hits)
		assert.Equal(t, "widgetRead", hits[0].ID)
		assert.Equal(t, "betaRead", hits[1].ID)
		assert.Equal(t, "gammaRead", hits[2].ID)
	})

	t.Run("equal scores fall back to the id", func(t *testing.T) {
		hits := catalog.Search("read", 10)
		require.Len(t, hits, 4)
		assert.Equal(t, []string{"alphaRead", "betaRead", "gammaRead", "widgetRead"}, idsOf(hits))
	})
}

func TestCatalogHidesBlockedActions(t *testing.T) {
	catalog := loadBundledCatalog(t)

	for _, id := range []string{"changePassword", "getTotpStatus", "getAPIToken", "adminUserSetPassword", "adminUserSecurity", "adminImpersonateStart", "eventsServeWS", "getMetrics", "postJudgeEvent"} {
		t.Run("get "+id, func(t *testing.T) {
			_, err := catalog.Get(id)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "find_actions")
		})
	}

	t.Run("nothing in the catalogue is blocked", func(t *testing.T) {
		for _, id := range catalog.ids {
			action := catalog.byID[id]
			assert.False(t, Blocked(action.Method, action.Path), "%s %s", action.Method, action.Path)
		}
	})

	t.Run("unknown id suggests find_actions", func(t *testing.T) {
		_, err := catalog.Get("noSuchAction")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "noSuchAction")
		assert.Contains(t, err.Error(), "find_actions")
	})
}

func TestCatalogCoversTheRealDescription(t *testing.T) {
	catalog := loadBundledCatalog(t)
	doc := parseSpec(t, bundledSpec)

	paths, ok := asMap(doc["paths"])
	require.True(t, ok, "the description has paths")
	checked := 0
	for _, pathKey := range sortedKeys(paths) {
		pathEntry, ok := asMap(paths[pathKey])
		require.True(t, ok, "%s is an object", pathKey)
		for _, method := range sortedKeys(pathEntry) {
			operation, ok := asMap(pathEntry[method])
			if !ok || !isHTTPMethod(method) {
				continue
			}
			id, _ := operation["operationId"].(string)
			require.NotEmpty(t, id, "%s %s has an operationId", method, pathKey)
			if strings.HasPrefix(pathKey, "/api/") {
				checked++
			}
			if Blocked(strings.ToUpper(method), pathKey) {
				_, err := catalog.Get(id)
				assert.Error(t, err, "%s %s is refused, so it is not in the catalogue", method, pathKey)
				continue
			}
			action, err := catalog.Get(id)
			require.NoError(t, err, "%s %s", method, pathKey)
			assert.Equal(t, strings.ToUpper(method), action.Method)
			assert.Equal(t, pathKey, action.Path)
			for _, name := range templateParamNames(pathKey) {
				assert.Contains(t, paramNames(action.Params, "path"), name, "%s %s declares the path parameter %s", method, pathKey, name)
			}
		}
	}
	assert.Positive(t, checked, "the description covers routes under /api/")
}

func TestCatalogResolvesParametersAndBodies(t *testing.T) {
	catalog, err := LoadCatalog([]byte(fixture))
	require.NoError(t, err)

	read, err := catalog.Get("widgetRead")
	require.NoError(t, err)
	assert.Equal(t, []Param{
		{Name: "id", In: "path", Description: "overridden description", Required: true},
		{Name: "include", In: "query", Description: "Extra sections to return."},
	}, read.Params, "the operation parameter wins over the inherited one")
	assert.Equal(t, []string{"widget.read"}, read.Permissions, "x-required-permission may be a single string")

	create, err := catalog.Get("thingCreate")
	require.NoError(t, err)
	schema, ok := asMap(create.Body["application/json"])
	require.True(t, ok, "the request body content type is resolved")
	properties, ok := asMap(schema["properties"])
	require.True(t, ok)
	name, ok := asMap(properties["name"])
	require.True(t, ok)
	assert.Equal(t, "string", name["type"])
	assert.Equal(t, []any{"name"}, schema["required"])
	// A reference back to a schema already being resolved becomes its name.
	assert.Equal(t, map[string]any{"$ref": "#/components/schemas/Thing"}, properties["parent"])
	child, ok := asMap(properties["child"])
	require.True(t, ok)
	childProperties, ok := asMap(child["properties"])
	require.True(t, ok)
	assert.Equal(t, map[string]any{"$ref": "#/components/schemas/Thing"}, childProperties["parent"])
}

func TestCatalogRequiresPathParametersItDoesNotDeclare(t *testing.T) {
	catalog, err := LoadCatalog([]byte(`
paths:
  /api/gadget/{serial}:
    get:
      operationId: gadgetRead
      summary: Read a gadget
      parameters:
`))
	require.NoError(t, err)
	action, err := catalog.Get("gadgetRead")
	require.NoError(t, err)
	assert.Equal(t, []Param{{Name: "serial", In: "path", Required: true}}, action.Params)
}

func TestBuildPath(t *testing.T) {
	t.Run("values are escaped", func(t *testing.T) {
		action := pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path")
		built, err := action.BuildPath(map[string]string{"code": "my problem", "path": "tests/s1-01.in"})
		require.NoError(t, err)
		assert.Equal(t, "/api/admin/problem/my%20problem/data/file/tests/s1-01.in", built)
	})

	t.Run("a path parameter keeps its own segments", func(t *testing.T) {
		action := pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path")
		for _, tc := range []struct{ value, want string }{
			{"tests/a.in", "/api/admin/problem/p1/data/file/tests/a.in"},
			{"/tests/a.in", "/api/admin/problem/p1/data/file/tests/a.in"},
			{"tests/deep/a.in", "/api/admin/problem/p1/data/file/tests/deep/a.in"},
		} {
			built, err := action.BuildPath(map[string]string{"code": "p1", "path": tc.value})
			require.NoError(t, err)
			assert.Equal(t, tc.want, built)
		}
	})

	t.Run("an escaped percent stays literal", func(t *testing.T) {
		action := pathAction("/api/problem/{code}", "code")
		built, err := action.BuildPath(map[string]string{"code": "100% "})
		require.NoError(t, err)
		assert.Equal(t, "/api/problem/100%25%20", built)
	})

	t.Run("non-ASCII is escaped", func(t *testing.T) {
		action := pathAction("/api/problem/{code}", "code")
		built, err := action.BuildPath(map[string]string{"code": "тест"})
		require.NoError(t, err)
		assert.Equal(t, "/api/problem/%D1%82%D0%B5%D1%81%D1%82", built)
	})

	bad := []struct {
		name   string
		action Action
		params map[string]string
	}{
		{"missing value", pathAction("/api/problem/{code}", "code"), nil},
		{"empty value", pathAction("/api/problem/{code}", "code"), map[string]string{"code": ""}},
		{"dot", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "."}},
		{"dot dot", pathAction("/api/problem/{code}", "code"), map[string]string{"code": ".."}},
		{"slash", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p/1"}},
		{"backslash", pathAction("/api/problem/{code}", "code"), map[string]string{"code": `p\1`}},
		{"question mark", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p?x"}},
		{"hash", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p#x"}},
		{"escaped slash", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p%2f1"}},
		{"escaped slash, other case", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p%2F1"}},
		{"escaped backslash", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p%5C1"}},
		{"escaped dot", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p%2E1"}},
		{"escaped question mark", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p%3fx"}},
		{"escaped hash", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p%23x"}},
		{"unknown name", pathAction("/api/problem/{code}", "code"), map[string]string{"code": "p1", "junk": "x"}},
		{"dot dot in a path parameter", pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path"), map[string]string{"code": "p1", "path": "tests/../a.in"}},
		{"empty segment in a path parameter", pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path"), map[string]string{"code": "p1", "path": "tests//a.in"}},
		{"trailing slash in a path parameter", pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path"), map[string]string{"code": "p1", "path": "tests/a.in/"}},
		{"a lone slash in a path parameter", pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path"), map[string]string{"code": "p1", "path": "/"}},
		{"escaped slash in a path parameter", pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path"), map[string]string{"code": "p1", "path": "tests%2Fa.in"}},
		{"a built path that is refused", Action{ID: "sectionRead", Method: http.MethodGet, Path: "/api/{section}", Params: []Param{{Name: "section", In: "path", Required: true}}}, map[string]string{"section": "events"}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			built, err := tc.action.BuildPath(tc.params)
			assert.Error(t, err)
			assert.Empty(t, built)
		})
	}

	t.Run("the error names the parameter that is missing", func(t *testing.T) {
		_, err := pathAction("/api/admin/problem/{code}/data/file/{path}", "code", "path").BuildPath(map[string]string{"code": "p1"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "path")
	})
}

func pathAction(path string, names ...string) Action {
	action := Action{ID: "testAction", Method: http.MethodGet, Path: path}
	for _, name := range names {
		action.Params = append(action.Params, Param{Name: name, In: "path", Required: true})
	}
	return action
}

func idsOf(actions []Action) []string {
	ids := make([]string, 0, len(actions))
	for _, action := range actions {
		ids = append(ids, action.ID)
	}
	return ids
}

func loadBundledCatalog(t *testing.T) *Catalog {
	t.Helper()
	catalog, err := LoadCatalog(bundledSpec)
	require.NoError(t, err)
	return catalog
}

func parseSpec(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	return doc
}

func paramNames(params []Param, in string) []string {
	names := []string{}
	for _, param := range params {
		if param.In == in {
			names = append(names, param.Name)
		}
	}
	return names
}

const fixture = `
paths:
  /api/widget/{id}:
    parameters:
    - $ref: '#/components/parameters/WidgetId'
    get:
      operationId: widgetRead
      summary: Read one widget
      x-required-permission: widget.read
      parameters:
      - name: id
        in: path
        description: overridden description
        required: true
      - name: include
        in: query
        description: Extra sections to return.
  /api/thing/{slug}:
    post:
      operationId: thingCreate
      summary: Create a thing
      requestBody:
        $ref: '#/components/requestBodies/ThingBody'
components:
  parameters:
    WidgetId:
      name: id
      in: path
      description: Numeric widget ID.
      required: true
      schema:
        type: integer
  requestBodies:
    ThingBody:
      required: true
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Thing'
  schemas:
    Thing:
      type: object
      required:
      - name
      properties:
        name:
          type: string
        parent:
          $ref: '#/components/schemas/Thing'
        child:
          $ref: '#/components/schemas/Child'
    Child:
      type: object
      properties:
        parent:
          $ref: '#/components/schemas/Thing'
`
