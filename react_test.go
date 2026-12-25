package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestWarningLimit(t *testing.T) {
	var log warningLog
	for _, s := range []string{strings.Repeat("a", 8191), "bc", "d"} {
		if n, err := log.Write([]byte(s)); err != nil || n != len(s) {
			t.Fatal(n, err)
		}
	}
	if !log.truncated || log.buf.Len() != 8192 || log.buf.Bytes()[8191] != 'b' {
		t.Fatal("stderr prefix was not preserved")
	}
}

func TestReactReferences(t *testing.T) {
	_, q := cliProbe(t, "react")
	ref := func(address, direction string, keys ...string) []any {
		in := object{"path": "board.elyx", "address": address, "direction": direction}
		if len(keys) > 0 {
			in["documentKeys"] = keys
		}
		d := q.data("references", in)
		if d["partial"] != false {
			t.Fatal(d)
		}
		return d["results"].([]any)
	}
	const src = "board.elyx#morning"
	rows := ref(src, "outgoing", "spec", "scenario", "spec")
	want := map[string]string{"Board.tsx#Board": "implemented_by", "Preview.tsx#Preview": "rendered_by", "design.md": "references_document", "spec.md#board": "references_document", "morning.md": "references_document"}
	if len(rows) != len(want) {
		t.Fatal(rows)
	}
	for _, row := range rows {
		edge := row.(object)
		dst := edge["destination"].(string)
		if edge["relation"] != want[dst] || edge["source"] != src {
			t.Fatal(edge)
		}
		if dst == "spec.md#board" && edge["metadataKey"] != "spec" {
			t.Fatal(edge)
		}
		delete(want, dst)
	}
	if len(ref("Preview.tsx#Preview", "incoming")) != 1 || len(ref("morning.md", "incoming")) != 0 || len(ref("morning.md", "incoming", "scenario")) != 1 {
		t.Fatal("incoming reference scope")
	}
}

func TestReactPreview(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires Git")
	}
	p, q := cliProbe(t, "react")
	git := func(args ...string) {
		c := exec.CommandContext(t.Context(), "git", args...)
		c.Dir = p.root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "commit", "-qm", "base")
	args := object{"path": "board.elyx", "ref": "morning"}
	initial := q.call("render", args).Content[0].(*mcp.ImageContent).Data
	path := filepath.Join(p.root, "preview.css")
	css, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.ReplaceAll(css, []byte("#6042cd"), []byte("#ff1100")), 0600); err != nil {
		t.Fatal(err)
	}
	args["base"] = "HEAD"
	r := q.call("render", args)
	if len(r.Content) != 3 || r.StructuredContent == nil {
		t.Fatal("missing preview evidence")
	}
	var report object
	if err := json.Unmarshal([]byte(r.Content[0].(*mcp.TextContent).Text), &report); err != nil {
		t.Fatal(err)
	}
	now := r.Content[2].(*mcp.ImageContent).Data
	if report["identicalPreviewBytes"] == true && report["comparisonOutcome"] != "inconclusive" {
		t.Fatal(report)
	}
	before := r.Content[1].(*mcp.ImageContent).Data
	if bytes.Equal(initial, now) || report["revisionEquivalence"] != "unverified" || report["dependenciesVerified"] != false || report["identicalPreviewBytes"] != bytes.Equal(now, before) {
		t.Fatal(report)
	}
	work := report["working"].(object)
	if work["height"] != 1024.0 || work["resolvedSize"].(object)["height"] != 1600.0 || work["pixelsPerLayoutUnit"].(object)["y"] != 0.64 {
		t.Fatal(work)
	}
	// The unsupported declaration is a renderer-specific control, not a permanent requirement.
	version := exec.CommandContext(t.Context(), p.bin, "-V")
	if out, err := version.Output(); err == nil && strings.TrimSpace(string(out)) == "1.0.2" {
		for _, key := range []string{"working", "basePreview"} {
			info := report[key].(object)
			if !strings.Contains(info["cliStderr"].(string), "Unsupported: font") || info["stderrTruncated"] != false {
				t.Fatal(info)
			}
		}
	}
}
