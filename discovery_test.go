package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResolutionCoverage(t *testing.T) {
	for _, tc := range []struct{ name, code string }{
		{"missing import", "import-error"},
		{"missing token", "missing-symbol"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, q := cliProbe(t, "basic")
			tokens := filepath.Join(p.root, "tokens.elyx")
			if tc.code == "import-error" {
				if err := os.Rename(tokens, tokens+".old"); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(tokens, []byte("export colors = tokens { other: #221144 }\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{"", "screen.elyx"} {
				r := q.data("references", object{"path": path, "address": "tokens.elyx#colors.accent"})
				if r["partial"] != true || r["truncated"] != false {
					t.Fatalf("missing coverage signal: %v", r)
				}
				found := false
				for _, item := range r["resolutionIssues"].([]any) {
					issue := item.(object)
					if issue["path"] == "controls.elyx" && issue["code"] == tc.code {
						found = true
					}
				}
				if !found {
					t.Fatal(r)
				}
			}
			r := q.data("find", object{"path": "screen.elyx", "query": "drawProgress"})
			if r["partial"] != true || len(r["results"].([]any)) != 2 {
				t.Fatal(r)
			}
		})
	}
}

func TestCoverageScope(t *testing.T) {
	p, q := cliProbe(t, "basic")
	// Overlap lint on its own must not invalidate a known empty search.
	extra := filepath.Join(p.root, "extra.elyx")
	if err := os.WriteFile(extra, []byte("a = frame {width: 50px, height: 50px}\nb = frame {width: 50px, height: 50px}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if q.data("diagnostics", object{"path": "extra.elyx"})["summary"].(object)["warnings"] == 0.0 {
		t.Fatal("fixture needs overlap warning")
	}
	if r := q.data("references", object{"address": "tokens.elyx#colors.unknown"}); r["partial"] != false || len(r["results"].([]any)) != 0 {
		t.Fatal(r)
	}
	if err := os.WriteFile(extra, []byte("import \"absent.elyx\" as A\na = frame : A.item {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{"": true, "screen.elyx": false} {
		r := q.data("references", object{"path": path, "address": "tokens.elyx#colors.accent"})
		if r["partial"] != want || len(r["results"].([]any)) == 0 {
			t.Fatal(r)
		}
	}
}

func TestContainmentTraversal(t *testing.T) {
	_, q := cliProbe(t, "nested")
	const board = "screen.elyx"
	const address = board + "#first"
	target := object{"sourceRef": "first", "overridePath": ""}
	for _, next := range []string{"/C.track", "/C.track/C.bar"} {
		rows := q.data("references", object{"path": board, "address": address, "direction": "outgoing", "overridePath": target["overridePath"]})["results"].([]any)
		var children []object
		for _, v := range rows {
			row := v.(object)
			if row["relation"] == "contains" {
				children = append(children, row)
			}
		}
		if len(children) != 1 {
			t.Fatal(rows)
		}
		edge := children[0]
		if edge["destination"] != address || edge["target"].(object)["overridePath"] != target["overridePath"] {
			t.Fatal(edge)
		}
		child, ok := edge["destinationTarget"].(object)
		if !ok || child["overridePath"] != next || child["sourceRef"] != "first" {
			t.Fatal(edge)
		}
		parents := q.data("references", object{"path": board, "address": address, "overridePath": next})["results"].([]any)
		if len(parents) != 1 || !reflect.DeepEqual(parents[0], edge) {
			t.Fatal(parents)
		}
		target = child
	}
	node := q.data("tree", object{"path": board, "ref": target["sourceRef"], "overridePath": target["overridePath"]})["tree"].(object)
	if !reflect.DeepEqual(node["target"], target) || node["resolvedSize"].(object)["height"] != 5.0 {
		t.Fatal(node)
	}
}

func TestHashInPath(t *testing.T) {
	p, _ := cliProbe(t, "basic")
	p.root = filepath.Join(t.TempDir(), "case#1")
	if err := os.CopyFS(p.root, os.DirFS("testdata/basic")); err != nil {
		t.Fatal(err)
	}
	q := probe{t, session(t, p)}
	const address = "tokens.elyx#colors.accent"
	r := q.data("references", object{"address": address})
	if r["partial"] != false || len(r["results"].([]any)) != 3 {
		t.Fatal(r)
	}
	for _, row := range r["results"].([]any) {
		if row.(object)["destination"] != address {
			t.Fatal(row)
		}
	}
}

func TestBoardPoint(t *testing.T) {
	_, q := cliProbe(t, "basic")
	hits := q.data("find", object{"path": "screen.elyx", "at": "0,-8"})["results"].([]any)
	refs := q.data("find", object{"path": "screen.elyx", "ref": "bar"})["results"].([]any)
	if len(hits) != 1 || len(refs) != 1 || !reflect.DeepEqual(hits[0].(object)["target"], refs[0].(object)["target"]) {
		t.Fatal(hits, refs)
	}
}

func TestRestrictedProjectCoverage(t *testing.T) {
	p, q := cliProbe(t, "basic")
	if err := os.Remove(filepath.Join(p.root, "tokens.elyx")); err != nil {
		t.Fatal(err)
	}
	for _, included := range []string{"screen.elyx", "controls.elyx"} {
		config := []byte(`{"files":{"include":["` + included + `"]}}`)
		if err := os.WriteFile(filepath.Join(p.root, "elyx.json"), config, 0600); err != nil {
			t.Fatal(err)
		}
		r := q.data("references", object{"path": "screen.elyx", "address": "tokens.elyx#colors.accent"})
		if r["partial"] != true {
			t.Fatal(included, r)
		}
	}
}

func TestUnavailableDiagnostics(t *testing.T) {
	p := fixture(t, "basic")
	p.bin = filepath.Join(p.root, "missing-cli")
	issues, err := p.resolutionIssues(t.Context(), "", []string{"screen.elyx"})
	if err != nil || len(issues) != 1 || issues[0].Code != "diagnostics-unavailable" {
		t.Fatal(issues)
	}
}

func TestInventoryLimit(t *testing.T) {
	p, q := cliProbe(t, "basic")
	for i := range 200 {
		file := filepath.Join(p.root, fmt.Sprintf("a%03d.elyx", i))
		if err := os.WriteFile(file, []byte("a = frame {}\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	r := q.data("references", object{"path": "screen.elyx", "address": "tokens.elyx#colors.accent"})
	if r["partial"] != true || r["scanned"] != 1.0 || len(r["results"].([]any)) != 2 {
		t.Fatal(r)
	}
	for _, v := range r["resolutionIssues"].([]any) {
		if v.(object)["code"] == "inventory-limit" {
			return
		}
	}
	t.Fatal(r)
}
