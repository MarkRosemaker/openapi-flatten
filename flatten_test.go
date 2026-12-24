package flatten_test

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
	flatten "github.com/MarkRosemaker/openapi-flatten"
)

// TestDocument_Golden flattens testdata/before.json, marking origins, three times over, and must get
// testdata/after.json each time: flattening a flat document changes nothing. Both are edited by hand; what each part
// of before.json is there for is said in it.
func TestDocument_Golden(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromFile("testdata/before.json")
	if err != nil {
		t.Fatal(err)
	}

	want, err := os.ReadFile("testdata/after.json")
	if err != nil {
		t.Fatal(err)
	}

	for run := range 3 {
		if err := flatten.Document(doc, flatten.Config{MarkOrigin: true}); err != nil {
			t.Fatalf("run %d: %v", run+1, err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatalf("run %d: %v", run+1, err)
		}

		got, err := doc.ToJSON()
		if err != nil {
			t.Fatal(err)
		}

		got = append(got, '\n')

		if line, ok := firstDifference(got, want); !ok {
			t.Fatalf("run %d: after.json %s", run+1, line)
		}
	}
}

// firstDifference describes the first line in which got and want differ, if any.
func firstDifference(got, want []byte) (string, bool) {
	if bytes.Equal(got, want) {
		return "", true
	}

	gotLines, wantLines := bytes.Split(got, []byte("\n")), bytes.Split(want, []byte("\n"))
	for i := range min(len(gotLines), len(wantLines)) {
		if !bytes.Equal(gotLines[i], wantLines[i]) {
			return fmt.Sprintf("line %d: got %s, want %s", i+1, bytes.TrimSpace(gotLines[i]), bytes.TrimSpace(wantLines[i])), false
		}
	}

	return fmt.Sprintf("has %d lines, got %d", len(wantLines), len(gotLines)), false
}

// TestDocument_MarkOriginOff: without MarkOrigin, no schema says where it came from.
func TestDocument_MarkOriginOff(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromFile("testdata/before.json")
	if err != nil {
		t.Fatal(err)
	}

	if err := flatten.Document(doc, flatten.Config{}); err != nil {
		t.Fatal(err)
	}

	for name, s := range doc.Components.Schemas {
		if bytes.Contains(s.Extensions, []byte(flatten.ExtensionOrigin)) {
			t.Errorf("%s is marked without MarkOrigin", name)
		}
	}
}

// TestDocument_OnePathKeepsItsPrefix: a prefix is moved into the servers only when several paths share it, as one path
// alone says nothing of what is common to the API.
func TestDocument_OnePathKeepsItsPrefix(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "servers": [{"url": "https://api.example.com"}],
  "paths": {"/v1/pets": {"get": {"responses": {"200": {"description": "ok"}}}}}
}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := flatten.Document(doc, flatten.Config{}); err != nil {
		t.Fatal(err)
	}

	if _, ok := doc.Paths["/v1/pets"]; !ok || doc.Servers[0].URL != "https://api.example.com" {
		t.Errorf("got paths %v and server %s, want them as they were", doc.Paths, doc.Servers[0].URL)
	}
}

// TestDocument_TitleWithoutLetters: a title no Go name can be made of, as one in Chinese, leaves the name as it is
// without a title.
func TestDocument_TitleWithoutLetters(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {"/user": {"get": {"operationId": "getUser", "responses": {"200": {"description": "ok", "content": {
    "application/json": {"schema": {"title": "用户", "type": "object", "properties": {"kind": {"oneOf": [
      {"title": "甲", "type": "object", "properties": {"a": {"type": "string"}}},
      {"title": "B", "type": "object", "properties": {"b": {"type": "string"}}}
    ]}}}}
  }}}}}}
}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := flatten.Document(doc, flatten.Config{}); err != nil {
		t.Fatal(err)
	}

	if got, want := slices.Sorted(maps.Keys(doc.Components.Schemas)), []string{"B", "User", "UserKind", "UserKindOneOf0"}; !slices.Equal(got, want) {
		t.Errorf("got schemas %q, want %q", got, want)
	}
}

// TestDocument_PrefixKeepsURLs: wherever a common prefix goes, each operation answers at the URL it had.
func TestDocument_PrefixKeepsURLs(t *testing.T) {
	t.Parallel()

	const op = `{"get": {"responses": {"200": {"description": "ok"}}}}`

	for name, tc := range map[string]struct {
		servers, paths string
		want           []string // the paths afterwards
	}{
		"no server to take it": {
			``, `"/v1/a": ` + op + `, "/v1/b": ` + op, []string{"/v1/a", "/v1/b"},
		},
		"servers of a path and an operation": {
			`"servers": [{"url": "https://a.example/"}],`,
			`"/v1/a": ` + op + `,
				"/v1/b": {"servers": [{"url": "https://b.example"}], "get": {"responses": {"200": {"description": "ok"}}}},
				"/v1/c": {"get": {"servers": [{"url": "https://c.example"}], "responses": {"200": {"description": "ok"}}}}`,
			[]string{"/a", "/b", "/c"},
		},
		"a parameter in what is shared": {
			`"servers": [{"url": "https://a.example"}],`,
			`"/v1/users/{id}/posts": ` + op + `, "/v1/users/{id}/photos": ` + op,
			[]string{"/{id}/photos", "/{id}/posts"},
		},
		"with and without a slash": {
			`"servers": [{"url": "https://a.example"}],`, `"/v1": ` + op + `, "/v1/": ` + op, []string{"/v1", "/v1/"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			doc, err := openapi.LoadFromDataJSON([]byte(
				`{"openapi": "3.1.0", "info": {"title": "t", "version": "1"}, ` + tc.servers + `"paths": {` + tc.paths + `}}`,
			))
			if err != nil {
				t.Fatal(err)
			}

			before := urls(doc)

			if err := flatten.Document(doc, flatten.Config{}); err != nil {
				t.Fatal(err)
			}

			if got := urls(doc); !slices.Equal(got, before) {
				t.Errorf("the operations answer at %q, before at %q", got, before)
			}

			got := []string{}
			for path := range doc.Paths {
				got = append(got, string(path))
			}

			if slices.Sort(got); !slices.Equal(got, tc.want) {
				t.Errorf("got paths %q, want %q", got, tc.want)
			}
		})
	}
}

// urls are the URLs the operations of doc answer at, sorted.
func urls(doc *openapi.Document) []string {
	var out []string

	for path, pi := range doc.Paths {
		for _, op := range pi.Operations {
			servers := doc.Servers
			if pi.Servers != nil {
				servers = pi.Servers
			}

			if op.Servers != nil {
				servers = op.Servers
			}

			if servers == nil {
				servers = openapi.Servers{{URL: "/"}}
			}

			for _, s := range servers {
				out = append(out, strings.TrimSuffix(s.URL, "/")+string(path))
			}
		}
	}

	slices.Sort(out)

	return out
}

// TestDocument_ValidComponentNames: a name made from an operation ID or a property key holds only what a component
// name may, whatever those hold.
func TestDocument_ValidComponentNames(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{
  "openapi": "3.1.0",
  "info": {"title": "t", "version": "1"},
  "paths": {"/a/{v}": {"get": {
    "operationId": "put_a-{v}",
    "parameters": [{"name": "v", "in": "path", "required": true, "schema": {"type": "string"}}],
    "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {
      "type": "object",
      "properties": {
        "x": {"type": "string"},
        "CasdiSFqTw7i8FtJGuQyFEq0==": {"type": "object", "properties": {"y": {"type": "string"}}}
      }
    }}}}}
  }}}
}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := flatten.Document(doc, flatten.Config{}); err != nil {
		t.Fatal(err)
	}

	if err := doc.Validate(); err != nil {
		t.Fatal(err)
	}

	// the braces and the padding break words, so each word keeps its own capital
	for _, want := range []string{"PutAVOk", "PutAVOkCasdiSFqTw7i8FtJGuQyFEq0"} {
		if _, ok := doc.Components.Schemas[want]; !ok {
			t.Errorf("no schema %s among %v", want, slices.Collect(maps.Keys(doc.Components.Schemas)))
		}
	}
}
