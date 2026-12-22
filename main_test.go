package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func fixture(t *testing.T, name string) project {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/"+name)); err != nil {
		t.Fatal(err)
	}
	return project{dir, "", make(chan struct{}, 2)}
}

func TestInput(t *testing.T) {
	p := fixture(t, "basic")
	if err := p.file("screen.elyx"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../x.elyx", "/bad.elyx", "--ref.elyx", "elyx.json", "./screen.elyx", "missing.elyx"} {
		if p.file(path) == nil {
			t.Fatal(path)
		}
	}
	if err := os.Symlink("screen.elyx", filepath.Join(p.root, "link.elyx")); err == nil && p.file("link.elyx") == nil {
		t.Fatal("followed link")
	}
	if _, err := p.args("tree", selection{Path: "screen.elyx", Override: "child"}); err == nil {
		t.Fatal("accepted override without ref")
	}
	if _, err := (scope{Limit: 501}).bound(); err == nil {
		t.Fatal("accepted oversized query")
	}
	b := limited{max: 3}
	if _, err := b.Write([]byte("long")); err == nil {
		t.Fatal("accepted oversized output")
	}
}

func TestEdges(t *testing.T) {
	tokens := map[string]bool{}
	bindings([]any{object{"fill": object{"token": "a", "value": "v"}}, object{"token": "b"}}, tokens)
	if !tokens["a"] || len(tokens) != 1 {
		t.Fatal(tokens)
	}
}

func session(t *testing.T, p project) *mcp.ClientSession {
	t.Helper()
	ctx := t.Context()
	a, b := mcp.NewInMemoryTransports()
	ss, err := p.server().Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestCatalog(t *testing.T) {
	cs := session(t, fixture(t, "basic"))
	tools, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 6 {
		t.Fatal(len(tools.Tools))
	}
	for _, tool := range tools.Tools {
		if !tool.Annotations.ReadOnlyHint {
			t.Fatal(tool.Name)
		}
	}
}

type probe struct {
	t  *testing.T
	cs *mcp.ClientSession
}

func cliProbe(t *testing.T, name string) (project, probe) {
	t.Helper()
	bin, err := exec.LookPath("elyx")
	if err != nil {
		t.Skip("requires Elyx CLI")
	}
	p := fixture(t, name)
	p.bin = bin
	return p, probe{t, session(t, p)}
}

func (q probe) call(name string, args object) *mcp.CallToolResult {
	q.t.Helper()
	r, err := q.cs.CallTool(q.t.Context(), &mcp.CallToolParams{Name: "design_" + name, Arguments: args})
	if err != nil {
		q.t.Fatal(err)
	}
	if r.IsError {
		q.t.Fatalf("%s: %v", name, r.Content[0])
	}
	return r
}

func (q probe) data(name string, args object) object {
	q.t.Helper()
	r := q.call(name, args)
	var d object
	if err := json.Unmarshal([]byte(r.Content[0].(*mcp.TextContent).Text), &d); err != nil {
		q.t.Fatal(err)
	}
	return d
}

func TestCLI(t *testing.T) {
	p, q := cliProbe(t, "basic")
	ctx := t.Context()
	call, data := q.call, q.data
	screen := "screen.elyx"
	arg := object{"path": screen, "ref": "bar"}
	node := data("tree", object{"path": screen, "ref": "bar", "fields": []string{"resolvedSize"}})["tree"].(object)
	if node["style"] != nil || node["target"] == nil || node["resolvedSize"].(object)["height"] != 5.0 {
		t.Fatal(node)
	}
	bounds := data("find", arg)["results"].([]any)[0].(object)
	if bounds["parentRef"] != "main" {
		t.Fatal(bounds)
	}
	if len(data("find", object{"query": "drawProgress", "path": screen})["results"].([]any)) != 2 {
		t.Fatal("metadata search")
	}
	tokens := data("tokens", object{"path": "tokens.elyx", "name": "colors.accent"})["tokens"].([]any)
	if len(tokens) != 1 {
		t.Fatal(tokens)
	}
	refs := object{"address": "tokens.elyx#colors.accent"}
	d := data("references", refs)
	if d["partial"] != false || len(d["results"].([]any)) != 3 {
		t.Fatal(d)
	}
	for _, v := range d["results"].([]any) {
		if strings.Contains(v.(object)["source"].(string), "other.elyx") {
			t.Fatal(v)
		}
	}
	if data("references", object{"address": "controls.elyx#progress", "limit": 1})["truncated"] != true {
		t.Fatal("expected truncation")
	}
	edges := data("references", object{"path": screen, "address": "screen.elyx#bar", "direction": "outgoing"})["results"].([]any)
	if len(edges) != 3 {
		t.Fatal(edges)
	}
	if len(data("diagnostics", object{"path": "tokens.elyx", "importers": true})["importers"].([]any)) != 3 {
		t.Fatal("importers")
	}
	img := call("render", arg).Content[0].(*mcp.ImageContent)
	cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
	if err != nil || cfg.Height != 5 {
		t.Fatal(cfg, err)
	}
	if err := os.WriteFile(filepath.Join(p.root, "bad.elyx"), []byte("broken = frame {"), 0600); err != nil {
		t.Fatal(err)
	}
	if data("diagnostics", object{"path": "bad.elyx"})["summary"].(object)["total"] == 0.0 {
		t.Fatal("missing diagnostic")
	}
	if data("references", refs)["partial"] != true {
		t.Fatal("incomplete workspace appeared complete")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := p.run(cancelled, "-V"); err == nil {
		t.Fatal("ignored cancellation")
	}
}

func TestRevision(t *testing.T) {
	bin, err := exec.LookPath("elyx")
	if err != nil {
		t.Skip("requires Elyx CLI")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires Git")
	}
	p := fixture(t, "basic")
	p.bin = bin
	git := func(args ...string) {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = p.root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	file := filepath.Join(p.root, "screen.elyx")
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, bytes.Replace(src, []byte("height: 5px"), []byte("height: 6px"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	r, _, err := p.render(t.Context(), nil, renderInput{selection: selection{Path: "screen.elyx", Ref: "bar"}, Base: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{5, 6} {
		cfg, err := png.DecodeConfig(bytes.NewReader(r.Content[i+1].(*mcp.ImageContent).Data))
		if err != nil || cfg.Height != want {
			t.Fatal(i, cfg, err)
		}
	}
}

// Both instances expose the same nested path and token name. Only the
// containing instance and token file distinguish their resolved bindings.
func TestNestedBindings(t *testing.T) {
	p, q := cliProbe(t, "nested")
	const board = "screen.elyx"
	const child = "/C.track/C.bar"
	for _, tc := range []struct {
		ref, file, value string
		height           int
	}{
		{"first", "palette.elyx", "rgb(255 0 0 / 1)", 5},
		{"second", "controls.elyx", "rgb(96 66 205 / 1)", 7},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			q := probe{t, q.cs}
			address := tc.file + "#colors.accent"
			result := q.data("references", object{"path": board, "address": address})
			rows := result["results"].([]any)
			if result["partial"] != false || len(rows) != 1 {
				t.Fatal(result)
			}
			row := rows[0].(object)
			target := row["target"].(object)
			if row["source"] != board+"#"+tc.ref || row["relation"] != "uses_token" || row["destination"] != address ||
				target["sourceRef"] != tc.ref || target["overridePath"] != child || target["filePath"] != filepath.Join(p.root, board) {
				t.Fatal(row)
			}

			// Resume from the scan target, including the nested path.
			args := object{"path": board, "ref": target["sourceRef"], "overridePath": target["overridePath"]}
			hits := q.data("find", args)["results"].([]any)
			if len(hits) != 1 || hits[0].(object)["absoluteBounds"].(object)["height"] != float64(tc.height) {
				t.Fatal(hits)
			}
			img := q.call("render", args).Content[0].(*mcp.ImageContent)
			cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
			if err != nil || cfg.Height != tc.height {
				t.Fatal(cfg, err)
			}
			args["fields"] = []string{"resolvedSize", "style"}
			node := q.data("tree", args)["tree"].(object)
			if !reflect.DeepEqual(node["target"], target) || node["resolvedSize"].(object)["height"] != float64(tc.height) {
				t.Fatal(node)
			}
			fill := node["style"].(object)["fills"].([]any)[0].(object)["color"].(object)
			if fill["token"] != filepath.Join(p.root, address) || fill["value"] != tc.value {
				t.Fatal(fill)
			}
			tokens := q.data("tokens", object{"path": tc.file, "name": "colors.accent"})["tokens"].([]any)
			if len(tokens) != 1 || tokens[0].(object)["value"] != tc.value {
				t.Fatal(tokens)
			}
		})
	}
	for _, tool := range []string{"design_tree", "design_render"} {
		r, err := q.cs.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: object{"path": board, "ref": "first", "overridePath": "/C.track/C.missing"}})
		if err != nil || !r.IsError {
			t.Fatalf("%s should return a tool error for missing descendant: %v %v", tool, r, err)
		}
	}
}
