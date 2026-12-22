package main

import (
	_ "embed"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// bundledSpec is the copy of docs/openapi/openapi.yaml the server carries, since
// Go cannot embed from outside the module. spec_test.go fails when the copy and
// the original differ.
//
//go:embed openapi.yaml
var bundledSpec []byte

// Param is one parameter an action takes.
type Param struct {
	Name, In, Description string
	Required              bool
}

// Action is one operation of the CLAOJ API that a tool may run. Blocked actions
// are not Actions at all.
type Action struct {
	ID, Method, Path, Summary, Description string
	Permissions                            []string
	Params                                 []Param
	Body                                   map[string]any // content type -> schema, $refs resolved
}

// Catalog holds the actions of the description by operation id.
type Catalog struct {
	byID map[string]Action
	ids  []string // every id, sorted
}

// LoadCatalog reads an OpenAPI description. Blocked actions are left out, so
// neither Get nor Search can return them. Parameters and request bodies are
// read where the file declares them: on the operation, on the path entry, or
// behind a $ref into components.
func LoadCatalog(raw []byte) (*Catalog, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("claoj-mcp: the API description is not readable YAML: %w", err)
	}
	paths, ok := asMap(doc["paths"])
	if !ok || len(paths) == 0 {
		return nil, fmt.Errorf("claoj-mcp: the API description lists no paths")
	}

	catalog := &Catalog{byID: map[string]Action{}}
	for _, pathKey := range sortedKeys(paths) {
		pathEntry, ok := asMap(paths[pathKey])
		if !ok {
			return nil, fmt.Errorf("claoj-mcp: %s is not an object in the API description", pathKey)
		}
		inherited := collectParams(pathEntry["parameters"], doc, nil)
		for _, method := range sortedKeys(pathEntry) {
			operation, ok := asMap(pathEntry[method])
			if !ok || !isHTTPMethod(method) {
				continue // tags, parameters and other keys of the path entry
			}
			action, err := actionOf(method, pathKey, operation, inherited, doc)
			if err != nil {
				return nil, err
			}
			if Blocked(action.Method, action.Path) {
				continue
			}
			if _, taken := catalog.byID[action.ID]; taken {
				return nil, fmt.Errorf("claoj-mcp: two operations are named %s", action.ID)
			}
			catalog.byID[action.ID] = action
			catalog.ids = append(catalog.ids, action.ID)
		}
	}
	sort.Strings(catalog.ids)
	return catalog, nil
}

// All returns every action in the catalogue, ordered by id.
func (c *Catalog) All() []Action {
	actions := make([]Action, 0, len(c.ids))
	for _, id := range c.ids {
		actions = append(actions, c.byID[id])
	}
	return actions
}

// SamePath returns the action of another method on the same path template, so a
// delete can show what it is about to remove. Ids are checked in order, so the
// answer is stable.
func (c *Catalog) SamePath(method, pathTemplate string) (Action, bool) {
	for _, id := range c.ids {
		action := c.byID[id]
		if action.Method == strings.ToUpper(method) && action.Path == pathTemplate {
			return action, true
		}
	}
	return Action{}, false
}

// Get returns one action. An unknown id is an error that points at find_actions.
func (c *Catalog) Get(id string) (Action, error) {
	if action, ok := c.byID[id]; ok {
		return action, nil
	}
	return Action{}, fmt.Errorf("there is no action named %q; find_actions searches all %d actions by name, summary and description", id, len(c.ids))
}

const (
	searchIDWeight          = 16
	searchSummaryWeight     = 8
	searchPathWeight        = 4
	searchDescriptionWeight = 1
)

// Search returns the actions whose id, summary, path or description hold at
// least one word of the query. The id and the summary count above the path and
// the description, equal scores fall back to the id, and a limit above zero
// caps the answer.
func (c *Catalog) Search(query string, limit int) []Action {
	words := searchWords(query)
	if len(words) == 0 {
		return nil
	}
	type hit struct {
		action Action
		score  int
	}
	var hits []hit
	for _, id := range c.ids {
		action := c.byID[id]
		if score := scoreAction(action, words); score > 0 {
			hits = append(hits, hit{action: action, score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].action.ID < hits[j].action.ID
	})
	found := make([]Action, 0, len(hits))
	for index, item := range hits {
		if limit > 0 && index >= limit {
			break
		}
		found = append(found, item.action)
	}
	return found
}

// BuildPath fills the path template with values and escapes each one, because
// the client sends the finished path exactly as given. The result is checked
// against the blocked list again: a value can turn an allowed template into a
// refused path.
func (a Action) BuildPath(params map[string]string) (string, error) {
	declared := map[string]bool{}
	for _, param := range a.Params {
		if param.In == "path" {
			declared[param.Name] = true
		}
	}
	for _, name := range sortedKeys(params) {
		if !declared[name] {
			return "", fmt.Errorf("%s takes no path parameter %q", a.ID, name)
		}
	}
	path := a.Path
	for _, name := range templateParamNames(a.Path) {
		value, given := params[name]
		if !given || value == "" {
			return "", fmt.Errorf("%s needs a value for the path parameter %q", a.ID, name)
		}
		segment, err := escapePathValue(a.ID, name, value)
		if err != nil {
			return "", err
		}
		path = strings.ReplaceAll(path, "{"+name+"}", segment)
	}
	if Blocked(a.Method, path) {
		return "", fmt.Errorf("%s %s is refused by the blocked list", a.Method, path)
	}
	return path, nil
}

func actionOf(method, pathKey string, operation map[string]any, inherited []Param, doc map[string]any) (Action, error) {
	id, _ := operation["operationId"].(string)
	if strings.TrimSpace(id) == "" {
		return Action{}, fmt.Errorf("claoj-mcp: %s %s has no operationId", strings.ToUpper(method), pathKey)
	}
	return Action{
		ID:          id,
		Method:      strings.ToUpper(method),
		Path:        pathKey,
		Summary:     stringAt(operation, "summary"),
		Description: stringAt(operation, "description"),
		Permissions: permissionList(operation["x-required-permission"]),
		Params:      mergeParams(inherited, collectParams(operation["parameters"], doc, nil), pathKey),
		Body:        bodyOf(operation["requestBody"], doc),
	}, nil
}

// collectParams reads one declared parameter list, following $ref into
// components/parameters. A reference that comes back to itself stops there.
func collectParams(raw any, doc map[string]any, seen []string) []Param {
	items, ok := raw.([]any)
	if !ok {
		return nil
	}
	var params []Param
	for _, item := range items {
		entry, ok := asMap(item)
		if !ok {
			continue
		}
		if ref, ok := entry["$ref"].(string); ok {
			if containsString(seen, ref) {
				continue
			}
			target, ok := deref(ref, doc)
			if !ok {
				continue
			}
			params = append(params, collectParams(target, doc, append(seen, ref))...)
			continue
		}
		name, _ := entry["name"].(string)
		in := strings.ToLower(stringAt(entry, "in"))
		if name == "" || in == "" {
			continue
		}
		// A path parameter is always required, whatever the file says.
		params = append(params, Param{
			Name:        name,
			In:          in,
			Description: stringAt(entry, "description"),
			Required:    in == "path" || boolAt(entry, "required"),
		})
	}
	return params
}

// mergeParams puts the declared parameters of an action in one list: the
// operation's own parameters win over the ones inherited from the path entry,
// and every {name} in the template is present as a required path parameter even
// when the file does not declare it. The result is ordered path, query, header,
// cookie, then name.
func mergeParams(inherited, declared []Param, pathTemplate string) []Param {
	byKey := map[string]Param{}
	for _, param := range append(append([]Param{}, declared...), inherited...) {
		key := param.In + " " + param.Name
		if _, exists := byKey[key]; exists {
			continue
		}
		byKey[key] = param
	}
	for _, name := range templateParamNames(pathTemplate) {
		key := "path " + name
		if _, exists := byKey[key]; !exists {
			byKey[key] = Param{Name: name, In: "path", Required: true}
		}
	}
	params := make([]Param, 0, len(byKey))
	for _, param := range byKey {
		params = append(params, param)
	}
	sort.Slice(params, func(i, j int) bool {
		if params[i].In != params[j].In {
			return paramWeight(params[i].In) < paramWeight(params[j].In)
		}
		return params[i].Name < params[j].Name
	})
	return params
}

func paramWeight(in string) int {
	switch in {
	case "path":
		return 0
	case "query":
		return 1
	case "header":
		return 2
	case "cookie":
		return 3
	}
	return 4
}

// bodyOf reads the request body, following a $ref into components/requestBodies,
// and returns one resolved schema per content type.
func bodyOf(raw any, doc map[string]any) map[string]any {
	entry, ok := asMap(raw)
	if !ok {
		return nil
	}
	if ref, ok := entry["$ref"].(string); ok {
		target, ok := deref(ref, doc)
		if !ok {
			return nil
		}
		entry, ok = asMap(target)
		if !ok {
			return nil
		}
	}
	content, ok := asMap(entry["content"])
	if !ok {
		return nil
	}
	bodies := make(map[string]any, len(content))
	for _, contentType := range sortedKeys(content) {
		media, ok := asMap(content[contentType])
		if !ok {
			continue
		}
		if schema, declared := media["schema"]; declared {
			bodies[contentType] = resolveRefs(schema, doc, nil)
			continue
		}
		bodies[contentType] = resolveRefs(media, doc, nil)
	}
	return bodies
}

// resolveRefs replaces every $ref with what it points at. A reference that
// comes back to a schema already being resolved becomes {"$ref": name}, so a
// cycle ends instead of looping.
func resolveRefs(value any, doc map[string]any, stack []string) any {
	switch typed := value.(type) {
	case map[string]any:
		if ref, ok := typed["$ref"].(string); ok {
			if containsString(stack, ref) {
				return map[string]any{"$ref": ref}
			}
			target, ok := deref(ref, doc)
			if !ok {
				return map[string]any{"$ref": ref}
			}
			return resolveRefs(target, doc, append(stack, ref))
		}
		out := make(map[string]any, len(typed))
		for _, key := range sortedKeys(typed) {
			out[key] = resolveRefs(typed[key], doc, stack)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[fmt.Sprint(key)] = resolveRefs(item, doc, stack)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for index, item := range typed {
			out[index] = resolveRefs(item, doc, stack)
		}
		return out
	}
	return value
}

// deref follows a local JSON pointer such as #/components/schemas/User.
func deref(ref string, doc map[string]any) (any, bool) {
	if !strings.HasPrefix(ref, "#/") {
		return nil, false
	}
	current := any(doc)
	for _, step := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		step = strings.ReplaceAll(step, "~1", "/")
		step = strings.ReplaceAll(step, "~0", "~")
		entry, ok := asMap(current)
		if !ok {
			return nil, false
		}
		current, ok = entry[step]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

// permissionList reads x-required-permission, which is a list of permissions or
// a single one.
func permissionList(raw any) []string {
	switch typed := raw.(type) {
	case []any:
		permissions := make([]string, 0, len(typed))
		for _, item := range typed {
			if permission, ok := item.(string); ok && permission != "" {
				permissions = append(permissions, permission)
			}
		}
		if len(permissions) == 0 {
			return nil
		}
		return permissions
	case string:
		if typed == "" {
			return nil
		}
		return []string{typed}
	}
	return nil
}

var pathParamRe = regexp.MustCompile(`\{([^/}]+)\}`)

// templateParamNames are the {name} placeholders of a path template, in order.
func templateParamNames(path string) []string {
	matches := pathParamRe.FindAllStringSubmatch(path, -1)
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		names = append(names, match[1])
	}
	return names
}

// escapePathValue escapes one value for one path segment. A value may hold
// separators only for a parameter named `path`, which the API reads as a
// catch-all, and no value may hide a separator, a dot segment or a query
// delimiter behind a percent escape.
func escapePathValue(actionID, name, value string) (string, error) {
	if err := rejectEscapes(actionID, name, value); err != nil {
		return "", err
	}
	if name == "path" {
		// One leading slash is optional; the rest are real segments.
		parts := strings.Split(strings.TrimPrefix(value, "/"), "/")
		escaped := make([]string, 0, len(parts))
		for _, part := range parts {
			if part == "" || part == "." || part == ".." {
				return "", fmt.Errorf("%s: the path parameter %q is not a usable file path: %q", actionID, name, value)
			}
			escaped = append(escaped, url.PathEscape(part))
		}
		return strings.Join(escaped, "/"), nil
	}
	for _, forbidden := range []string{"/", `\`, "?", "#"} {
		if strings.Contains(value, forbidden) {
			return "", fmt.Errorf("%s: the path parameter %q may not contain %q: %q", actionID, name, forbidden, value)
		}
	}
	if value == "." || value == ".." {
		return "", fmt.Errorf("%s: the path parameter %q may not be %q", actionID, name, value)
	}
	return url.PathEscape(value), nil
}

// rejectEscapes refuses a percent escape that hides a slash, a backslash, a dot,
// a question mark or a hash, whatever its letter case.
func rejectEscapes(actionID, name, value string) error {
	for i := 0; i+2 < len(value); i++ {
		if value[i] != '%' || hexValue(value[i+1]) < 0 || hexValue(value[i+2]) < 0 {
			continue
		}
		switch byte(hexValue(value[i+1])<<4 | hexValue(value[i+2])) {
		case '/', '\\', '.', '?', '#':
			return fmt.Errorf("%s: the path parameter %q hides a slash, a backslash, a dot, ? or # behind an escape: %q", actionID, name, value)
		}
	}
	return nil
}

func searchWords(query string) []string {
	var words []string
	for _, word := range strings.FieldsFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		words = append(words, strings.ToLower(word))
	}
	return words
}

func scoreAction(action Action, words []string) int {
	score := 0
	for _, word := range words {
		score += wordScore(action.ID, word, searchIDWeight) +
			wordScore(action.Summary, word, searchSummaryWeight) +
			wordScore(action.Path, word, searchPathWeight) +
			wordScore(action.Description, word, searchDescriptionWeight)
	}
	return score
}

func wordScore(text, word string, weight int) int {
	if weight > 0 && strings.Contains(strings.ToLower(text), word) {
		return weight
	}
	return 0
}

var httpMethods = []string{"get", "post", "put", "patch", "delete", "head", "options"}

func isHTTPMethod(name string) bool {
	return containsString(httpMethods, strings.ToLower(name))
}

// asMap reads a decoded YAML value as a string-keyed object.
func asMap(value any) (map[string]any, bool) {
	switch typed := value.(type) {
	case map[string]any:
		return typed, true
	case map[any]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			name, ok := key.(string)
			if !ok {
				return nil, false
			}
			out[name] = item
		}
		return out, true
	}
	return nil, false
}

func stringAt(entry map[string]any, key string) string {
	value, _ := entry[key].(string)
	return value
}

func boolAt(entry map[string]any, key string) bool {
	value, _ := entry[key].(bool)
	return value
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
