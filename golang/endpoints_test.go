package bunnycdn

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// endpoint is one call of a client method and the request that it must send.
type endpoint[C any] struct {
	name     string // the client method
	call     func(context.Context, C) error
	want     string // "METHOD /path?query", with the query sorted by name
	body     string // expected JSON request body
	response string // what the server answers
}

// testEndpoints checks every request that a client's methods send. It also checks them against
// Bunny's spec: the operation must exist, and the method must use its request and response
// types. Methods in untyped differ from the spec on purpose.
func testEndpoints[C any](
	t *testing.T, api, prefix string, newClient func(baseURL string) C, endpoints []endpoint[C], untyped ...string,
) {
	t.Helper()
	operations := loadOperations(t, api)
	covered := map[string]bool{"Do": true}
	for _, e := range endpoints {
		covered[e.name] = true
		t.Run(e.name, func(t *testing.T) {
			var got, gotBody string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Method + " " + r.URL.EscapedPath()
				if r.URL.RawQuery != "" {
					got += "?" + r.URL.RawQuery
				}
				data, _ := io.ReadAll(r.Body)
				gotBody = string(data)
				if r.Header.Get("AccessKey") != "key" {
					t.Errorf("AccessKey = %q", r.Header.Get("AccessKey"))
				}
				_, _ = io.WriteString(w, e.response)
			}))
			defer server.Close()
			if err := e.call(t.Context(), newClient(server.URL+prefix)); err != nil {
				t.Fatal(err)
			}
			if want := strings.Replace(e.want, " ", " "+prefix, 1); got != want {
				t.Errorf("sent %s, want %s", got, want)
			}
			if !sameJSON(gotBody, e.body) {
				t.Errorf("sent body %s, want %s", gotBody, e.body)
			}

			op := findOperation(operations, strings.Split(got, "?")[0])
			if op == nil {
				t.Fatalf("%s is not in the %s spec", got, api)
			}
			if slices.Contains(untyped, e.name) {
				return
			}
			method, ok := reflect.TypeFor[C]().MethodByName(e.name)
			if !ok {
				t.Fatalf("no method %s", e.name)
			}
			if request := modelIn(method.Type); request != op.request {
				t.Errorf("takes %q, the spec says %q", request, op.request)
			}
			if response := modelOut(method.Type); response != op.response {
				t.Errorf("returns %q, the spec says %q", response, op.response)
			}
		})
	}
	for m := range reflect.TypeFor[C]().Methods() {
		if !covered[m.Name] {
			t.Errorf("method %s has no test", m.Name)
		}
	}
}

func sameJSON(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	var x, y any
	return json.Unmarshal([]byte(a), &x) == nil && json.Unmarshal([]byte(b), &y) == nil && reflect.DeepEqual(x, y)
}

// modelIn is the generated type among a method's parameters, or "".
func modelIn(method reflect.Type) string {
	for i := range method.NumIn() {
		if in := strings.TrimPrefix(method.In(i).String(), "*"); strings.Contains(method.In(i).String(), ".") &&
			strings.Contains(elem(method.In(i)).PkgPath(), "/models/") {
			return in
		}
	}
	return ""
}

func elem(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
		t = t.Elem()
	}
	return t
}

// modelOut is a method's first result, or the item type of an iterator, or "".
func modelOut(method reflect.Type) string {
	out := method.Out(0)
	if strings.Contains(elem(out).PkgPath(), "/models/") {
		return strings.TrimPrefix(out.String(), "*")
	}
	return ""
}

type operation struct {
	call              *regexp.Regexp
	literals          int
	request, response string
}

type specSchema struct {
	Ref                  string      `json:"$ref"`
	Items                *specSchema `json:"items"`
	AdditionalProperties any         `json:"additionalProperties"`
}

func (s *specSchema) goType(api string) string {
	switch {
	case s == nil:
		return ""
	case s.Ref != "":
		return api + "." + s.Ref[strings.LastIndex(s.Ref, "/")+1:]
	case s.Items != nil:
		return "[]" + s.Items.goType(api)
	}
	if values, ok := s.AdditionalProperties.(map[string]any); ok {
		ref, _ := values["$ref"].(string)
		return "map[string]" + (&specSchema{Ref: ref}).goType(api)
	}
	return ""
}

type specContent struct {
	Content map[string]struct {
		Schema *specSchema `json:"schema"`
	} `json:"content"`
}

func (c specContent) goType(api string) string {
	for _, kind := range []string{"application/json", "text/json", "*/*"} {
		if media, ok := c.Content[kind]; ok && media.Schema != nil {
			return media.Schema.goType(api)
		}
	}
	return ""
}

func loadOperations(t *testing.T, api string) []operation {
	t.Helper()
	file, err := os.Open("../docs/apis/" + api + ".json.gz") //nolint:gosec // fixed names
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.NewDecoder(reader).Decode(&spec); err != nil {
		t.Fatal(err)
	}
	param := regexp.MustCompile(`\\\{[^}]*\\\}`)
	var operations []operation
	for path, methods := range spec.Paths {
		for method, raw := range methods {
			var op struct {
				RequestBody specContent            `json:"requestBody"`
				Responses   map[string]specContent `json:"responses"`
			}
			if json.Unmarshal(raw, &op) != nil {
				continue // path-level parameters
			}
			pattern := param.ReplaceAllString(regexp.QuoteMeta(path), "[^/]+")
			o := operation{
				call:     regexp.MustCompile("^" + strings.ToUpper(method) + " " + pattern + "$"),
				literals: -strings.Count(path, "{"),
				request:  op.RequestBody.goType(api),
			}
			for _, status := range []string{"200", "201", "202"} {
				if o.response == "" {
					o.response = op.Responses[status].goType(api)
				}
			}
			operations = append(operations, o)
		}
	}
	return operations
}

// findOperation prefers the path with the fewest parameters: /pullzone/tags, not /pullzone/{id}.
func findOperation(operations []operation, call string) *operation {
	var best *operation
	for i, op := range operations {
		if op.call.MatchString(call) && (best == nil || op.literals > best.literals) {
			best = &operations[i]
		}
	}
	return best
}
