package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func renderEvidence(t *testing.T, q probe, args object) object {
	t.Helper()
	r := q.call("render", args)
	var out object
	if err := json.Unmarshal([]byte(r.Content[1].(*mcp.TextContent).Text), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRenderEvidence(t *testing.T) {
	p, q := cliProbe(t, "basic")
	args := object{"path": "screen.elyx", "ref": "bar", "scale": 2}
	for cap, width := range map[int]float64{1024: 600, 100: 100} {
		args["maxSize"] = cap
		r := renderEvidence(t, q, args)
		w := r["working"].(object)
		if r["requestedScale"] != 2.0 || w["width"] != width || w["warningScope"] != "file" || w["scaleVerified"] != false {
			t.Fatal(r)
		}
	}
	for _, bad := range []int{0, -1, 5} {
		args["scale"] = bad
		r, err := q.cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "design_render", Arguments: args})
		if err != nil || !r.IsError {
			t.Fatalf("scale %d: %v %v", bad, r, err)
		}
	}
	for _, tc := range []struct {
		depth any
		want  float64
	}{{0, 0}, {"0", 0}, {1000000, 1000000}, {"1000000", 1000000}} {
		if d := q.data("tree", object{"path": "screen.elyx", "ref": "bar", "depth": tc.depth}); d["depth"] != tc.want {
			t.Fatalf("depth %T(%v): got %v, want %v", tc.depth, tc.depth, d["depth"], tc.want)
		}
	}
	if err := os.WriteFile(filepath.Join(p.root, "pinned.elyx"), []byte(`@with-context(appearance = "dark")
pinned = frame {width:20px,height:10px,fill:#221100}
`), 0600); err != nil {
		t.Fatal(err)
	}
	r := renderEvidence(t, q, object{"path": "pinned.elyx", "ref": "pinned", "context": object{"appearance": "light"}})
	if r["contextAssessment"].(object)["status"] != "overridden" || r["requestedContext"].(object)["appearance"] != "light" || r["working"].(object)["effectiveContext"].(object)["appearance"] != "dark" {
		t.Fatal(r)
	}
}

func TestPaintOverflow(t *testing.T) {
	p, q := cliProbe(t, "react")
	for name, body := range map[string]string{
		"Glow.tsx": `export function Glow(){return <div style={{width:200,height:100,background:'#ffcc00',boxShadow:'0 0 0 400px #3366ff'}}/>}`,
		"glow.elyx": `import "Glow.tsx" as g
glow = frame : g.Glow {width:200px,height:100px}
`,
	} {
		if err := os.WriteFile(filepath.Join(p.root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	r := renderEvidence(t, q, object{"path": "glow.elyx", "ref": "glow"})
	w := r["working"].(object)
	ratios := w["outputToLayoutRatio"].(object)
	if ratios["x"] != 5.0 || ratios["y"] != 9.0 || w["scaleVerified"] != false || r["requestedScale"] != 1.0 {
		t.Fatal(r)
	}
}

func TestScanEvidence(t *testing.T) {
	p, q := cliProbe(t, "basic")
	for name, body := range map[string]string{
		".gitignore": "probe.elyx\n",
		"probe.elyx": `probe = frame {width:10px,height:10px,meta:{code:"Overview",scenario:42}}`,
	} {
		if err := os.WriteFile(filepath.Join(p.root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := q.data("references", object{"address": "probe.elyx#probe", "direction": "outgoing", "documentKeys": []string{"scenario"}})
	if d["partial"] != true || len(d["metadataIssues"].([]any)) != 2 || d["inventoryScope"].(object)["gitignoreApplied"] != false || d["results"].([]any)[0].(object)["destination"] != "Overview" {
		t.Fatal(d)
	}
	for _, address := range []string{"./progress.js#drawProgress", filepath.Join(p.root, "progress.js") + "#drawProgress", "progress.js"} {
		r := q.data("references", object{"path": "screen.elyx", "address": address})
		if r["addressHint"] == nil || len(r["results"].([]any)) != 0 || r["coverage"].(object)["destinationsVerified"] != false {
			t.Fatal(r)
		}
	}
}

func TestFailureEvidence(t *testing.T) {
	p := fixture(t, "basic")
	p.bin = filepath.Join(p.root, "missing-executable")
	d, err := p.references(t.Context(), referenceInput{Address: "doc.md"})
	if err != nil {
		t.Fatal(err)
	}
	details := d["failureDetails"].([]object)
	if d["partial"] != true || len(details) == 0 || len(details) != len(d["failed"].([]string)) || details[0]["message"] == nil {
		t.Fatal(d)
	}
	p.slots = make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	_, err = p.run(ctx, "tree")
	var ce *commandError
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &ce) || ce.phase != "queue" {
		t.Fatal(err)
	}
}

func TestExecutionDeadline(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("requires sleep")
	}
	p := fixture(t, "basic")
	p.bin = sleep
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err = p.run(ctx, "10")
	var ce *commandError
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &ce) || ce.phase != "execution" {
		t.Fatal(err)
	}
}
