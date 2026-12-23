package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// One address can name a real CSS variable and be the destination of an
// authored link. Neither zero nor one match counts CSS consumers.
func TestReferenceCoverage(t *testing.T) {
	p, q := cliProbe(t, "basic")
	const css = "web/src/index.css#--orange"
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(p.root, path), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(p.root, "web/src"), 0700); err != nil {
		t.Fatal(err)
	}
	write("web/src/index.css", ":root { --orange: orange; } .button { color: var(--orange); }")
	write("explicit.elyx", `link = frame {width: 10px, height: 10px, meta: {spec: "web/src/index.css#--orange"}}`)

	check := func(in object, partial bool, n int, relations, keys []any) []any {
		t.Helper()
		d := q.data("references", in)
		rows := d["results"].([]any)
		c, ok := d["coverage"].(object)
		if !ok || d["partial"] != partial || len(rows) != n ||
			c["cssVariableDependencies"] != "unsupported" || c["transitiveReactDependencies"] != "unsupported" ||
			!reflect.DeepEqual(c["relations"], relations) || !reflect.DeepEqual(c["documentKeys"], keys) {
			t.Fatalf("%v: unexpected coverage %v", in, d)
		}
		return rows
	}

	all := []any{"contains", "instance_of", "uses_token", "rendered_by", "implemented_by", "references_document"}
	defaults := []any{"document"}
	check(object{"address": css}, false, 0, all, defaults)
	check(object{"address": "tokens.elyx#colors.absent"}, false, 0, all, defaults)
	rows := check(object{"address": css, "documentKeys": []string{"spec", "spec", "document"}}, false, 1, all, []any{"document", "spec"})
	if row := rows[0].(object); row["relation"] != "references_document" || row["metadataKey"] != "spec" || row["destination"] != css {
		t.Fatal(row)
	}
	check(object{"address": css, "overridePath": "", "documentKeys": []string{"spec"}}, false, 0, []any{"contains"}, []any{})
	check(object{"address": "explicit.elyx#link", "direction": "outgoing", "overridePath": "", "documentKeys": []string{"spec"}}, false, 1, all, []any{"document", "spec"})
	check(object{"address": "controls.elyx#progress", "limit": 1}, true, 1, all, defaults)

	failed, err := q.cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "design_references", Arguments: object{"path": "missing.elyx", "address": css}})
	if err != nil || !failed.IsError || failed.StructuredContent != nil {
		t.Fatal("expected a tool error without a successful result", failed, err)
	}
}
