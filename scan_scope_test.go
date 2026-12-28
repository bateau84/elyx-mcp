package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func writeBoard(t *testing.T, p project, name, contents string) {
	t.Helper()
	path := filepath.Join(p.root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestScanExclusions(t *testing.T) {
	p, q := cliProbe(t, "basic")
	for _, dir := range []string{".hidden", "elyx_deps", "node_modules"} {
		writeBoard(t, p, dir+"/use.elyx", `link = frame {width:10px, height:10px, meta:{document:"private.md"}}`)
	}
	if err := os.Symlink(".hidden/use.elyx", filepath.Join(p.root, "alias.elyx")); err != nil {
		t.Skipf("requires symlinks: %v", err)
	}
	r := q.data("references", object{"address": "private.md"})
	scope := r["inventoryScope"].(object)
	want := []any{
		object{"path": ".hidden", "reason": "hidden-directory"},
		object{"path": "alias.elyx", "reason": "symlink"},
		object{"path": "elyx_deps", "reason": "elyx_deps"},
		object{"path": "node_modules", "reason": "node_modules"},
	}
	if scope["exclusionWarning"] == nil || r["partial"] != false || len(r["results"].([]any)) != 0 ||
		!reflect.DeepEqual(scope["exclusions"], want) || scope["exclusionsTruncated"] != false ||
		!reflect.DeepEqual(scope["scannedPaths"], []any{"controls.elyx", "other.elyx", "screen.elyx", "tokens.elyx"}) {
		t.Fatal(r)
	}
	// An explicit regular board can be opened even when its parent was skipped.
	r = q.data("references", object{"address": "private.md", "path": ".hidden/use.elyx"})
	if r["inventoryScope"].(object)["exclusionWarning"] != nil || len(r["results"].([]any)) != 1 || !reflect.DeepEqual(r["inventoryScope"].(object)["scannedPaths"], []any{".hidden/use.elyx"}) {
		t.Fatal(r)
	}
}

func TestScanSamplesBounded(t *testing.T) {
	p := fixture(t, "basic")
	sample := metadataSample{observed: map[string]bool{}}
	for i := 20; i >= 0; i-- {
		key := fmt.Sprintf("key%02d", i)
		if err := os.Mkdir(filepath.Join(p.root, "."+key), 0700); err != nil {
			t.Fatal(err)
		}
		sample.inspect(object{key: "secret.md", "code": "file.js#fn"}, nil)
	}
	inv, err := p.inventory(t.Context())
	if err != nil || !inv.exclusionsTruncated || len(inv.exclusions) != 20 || inv.capped {
		t.Fatal(inv, err)
	}
	if !sample.more || len(sample.others) != 20 || sample.others[0] != "key00" || sample.others[19] != "key19" {
		t.Fatal(sample)
	}
}

func TestReferenceKeyEvidence(t *testing.T) {
	_, q := cliProbe(t, "react")
	r := q.data("find", object{"query": "Preview"})
	c := r["coverage"].(object)
	if len(r["results"].([]any)) != 0 || c["codeConsumers"] != "unsupported" || c["consumerTool"] != "design_references" ||
		!reflect.DeepEqual(c["fields"], []any{"name", "meta"}) {
		t.Fatal(r)
	}
	for _, keys := range [][]string{nil, {"sceNario"}} {
		r = q.data("references", object{"address": "morning.md", "documentKeys": keys})
		c = r["coverage"].(object)
		if len(r["results"].([]any)) != 0 || r["documentKeyHint"] == nil || len(c["unobservedDocumentKeys"].([]any)) != len(keys) ||
			!reflect.DeepEqual(c["otherMetadataKeys"], []any{"note", "scenario", "spec"}) {
			t.Fatal(r)
		}
	}
	r = q.data("references", object{"address": "morning.md", "documentKeys": []string{"scenario"}})
	if len(r["results"].([]any)) != 1 || r["documentKeyHint"] != nil {
		t.Fatal(r)
	}
	r = q.data("references", object{"address": "board.elyx#Morning", "direction": "outgoing"})
	if r["coverage"].(object)["sourceObserved"] != false || r["addressHint"] == nil {
		t.Fatal(r)
	}
	r = q.data("references", object{"address": "board.elyx#morning", "overridePath": "", "documentKeys": []string{"scenario"}})
	c = r["coverage"].(object)
	if len(c["otherMetadataKeys"].([]any)) != 0 || len(c["unobservedDocumentKeys"].([]any)) != 0 || r["documentKeyHint"] != nil {
		t.Fatal(r)
	}
}

func writeVariant(t *testing.T, p project) {
	t.Helper()
	writeBoard(t, p, "colors.elyx", `import "./colors-dark.elyx" as dark
@variants(dark.darkColors)
export colors = tokens {surface: #FFFFFF}
`)
	writeBoard(t, p, "colors-dark.elyx", `import "./colors.elyx" as base
@context(appearance=dark)
file {}
export darkColors = tokens : base.colors {surface: #171717}
`)
	writeBoard(t, p, "variant.elyx", `import "./colors.elyx" as T
home = frame {width: 100px, height: 40px, fill: T.colors.surface}
`)
}

func TestTokenVariantEvidence(t *testing.T) {
	p, q := cliProbe(t, "basic")
	writeVariant(t, p)
	for address, count := range map[string]int{"colors.elyx#colors.surface": 1, "colors-dark.elyx#darkColors.surface": 0} {
		r := q.data("references", object{"path": "variant.elyx", "address": address, "context": object{"appearance": "dark"}})
		if r["partial"] != false || len(r["results"].([]any)) != count || r["coverage"].(object)["tokenVariantDependencies"] != "unsupported" ||
			r["contextScope"] == nil || r["requestedContext"].(object)["appearance"] != "dark" {
			t.Fatal(r)
		}
	}
	for _, tool := range []string{"references", "find"} {
		args := object{"path": "variant.elyx", "context": object{"appearence": "dark"}}
		if tool == "references" {
			args["address"] = "colors.elyx#colors.surface"
		} else {
			args["query"] = "home"
		}
		res := q.data(tool, args)
		if res["partial"] != true || len(res["results"].([]any)) != 1 || res["contextAssessment"].(object)["status"] != "unverified" {
			t.Fatal(res)
		}
	}
	r := q.data("find", object{"path": "variant.elyx", "ref": "home", "context": object{"appearence": "dark"}})
	if r["contextAssessment"].(object)["status"] != "unverified" {
		t.Fatal(r)
	}
}

func TestScanParseLocation(t *testing.T) {
	p, q := cliProbe(t, "basic")
	name := strings.Repeat("long-project-name/", 16) + "broken.elyx"
	writeBoard(t, p, name, "broken = frame {\n")
	r := q.data("references", object{"address": "tokens.elyx#colors.accent"})
	detail := r["failureDetails"].([]any)[0].(object)
	message := detail["message"].(string)
	if detail["path"] != name || len([]rune(message)) > 256 || !strings.Contains(message, "at line") || !strings.Contains(message, "column") {
		t.Fatal(detail)
	}
}

// Only the first CLI call completes. The second simulates a slow board or
// diagnostics batch, depending on whether the query selects a single file.
func TestRequestDeadlineKeepsMatches(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("requires a POSIX shell")
	}
	p := fixture(t, "basic")
	p.bin = filepath.Join(p.root, "slow-cli")
	const script = `#!/bin/sh
if [ "$1" = tree ] && [ "$2" = controls.elyx ]; then
  echo '{"tree":{"name":"progress","target":{"sourceRef":"progress","filePath":"controls.elyx"},"meta":{"document":"guide.md"}}}'
else
  exec sleep 10
fi
`
	if err := os.WriteFile(p.bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, stage, interrupted string }{
		{"", "tree", "other.elyx"},
		{"controls.elyx", "diagnostics", ""},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			ctx, cancel := context.WithTimeoutCause(t.Context(), 500*time.Millisecond, errRequestDeadline)
			defer cancel()
			r, err := p.references(ctx, referenceInput{Address: "guide.md", scope: scope{Path: tc.path}})
			if err != nil || r["partial"] != true || len(r["results"].([]object)) != 1 || len(r["failed"].([]string)) != 0 {
				t.Fatal(r, err)
			}
			if tc.stage == "tree" && !reflect.DeepEqual(r["inventoryScope"].(object)["unattemptedPaths"], []string{"screen.elyx", "tokens.elyx"}) {
				t.Fatal(r)
			}
			stop := r["interruption"].(object)
			path, _ := stop["path"].(string)
			if stop["reason"] != "request-deadline" || stop["stage"] != tc.stage || path != tc.interrupted || stop["phase"] != "execution" {
				t.Fatal(r)
			}
		})
	}
	t.Run("caller cancels after a match", func(t *testing.T) {
		caller, cancel := context.WithCancel(t.Context())
		defer cancel()
		ctx, stop := context.WithTimeoutCause(caller, time.Minute, errRequestDeadline)
		defer stop()
		r, err := p.scan(ctx, scope{}, func(n object, emit func(object)) {
			emit(object{"name": n["name"]})
			cancel()
		})
		if r != nil || !errors.Is(err, context.Canceled) {
			t.Fatal(r, err)
		}
	})
}

func TestScanDeadlineCauses(t *testing.T) {
	p := fixture(t, "basic")
	p.slots = make(chan struct{})
	in := findInput{Query: "progress"}
	ctx, cancel := context.WithTimeoutCause(t.Context(), 100*time.Millisecond, errRequestDeadline)
	defer cancel()
	r, err := p.find(ctx, in)
	if err != nil || r["partial"] != true || r["interruption"].(object)["phase"] != "queue" {
		t.Fatal(r, err)
	}
	ctx, cancel = context.WithTimeoutCause(t.Context(), 0, errRequestDeadline)
	defer cancel()
	r, err = p.find(ctx, in)
	if err != nil || r["partial"] != true || r["interruption"].(object)["stage"] != "inventory" || r["scanned"] != 0 {
		t.Fatal(r, err)
	}
	expired, expire := context.WithTimeout(t.Context(), 0)
	defer expire()
	cancelled, stop := context.WithCancel(t.Context())
	stop()
	for _, caller := range []context.Context{expired, cancelled} {
		ctx, cancel := context.WithTimeoutCause(caller, time.Minute, errRequestDeadline)
		r, err := p.find(ctx, in)
		cancel()
		if r != nil || !errors.Is(err, caller.Err()) {
			t.Fatal("swallowed caller cancellation", r, err)
		}
	}
}

func TestInvalidContextBeforeScan(t *testing.T) {
	p := fixture(t, "basic")
	for _, key := range []string{" ", "a=b"} {
		d, err := p.find(t.Context(), findInput{scope: scope{Context: map[string]string{key: "dark"}}, Query: "foo"})
		if err == nil || d != nil || !strings.Contains(err.Error(), "axis") {
			t.Fatal(d, err)
		}
	}
}

func TestNoTreeContextEvidence(t *testing.T) {
	p := project{root: t.TempDir(), bin: filepath.Join(t.TempDir(), "absent-cli"), slots: make(chan struct{}, 2)}
	q := probe{t, session(t, p)}
	for _, scope := range []string{"empty", "excluded", "failed"} {
		switch scope {
		case "excluded":
			writeBoard(t, p, ".hidden/board.elyx", "hidden = frame {}")
		case "failed":
			writeBoard(t, p, "broken.elyx", "broken = frame {")
		}
		for _, tool := range []string{"find", "references"} {
			args := object{"query": "widget"}
			if tool == "references" {
				args = object{"address": "src.ts#Widget"}
			}
			for _, axis := range []string{"", "appearance", "appearence"} {
				if axis != "" {
					args["context"] = object{axis: "dark"}
				}
				r := q.data(tool, args)
				if axis == "" {
					if r["contextAssessment"] != nil || r["partial"] != (scope == "failed") {
						t.Errorf("%s/%s without context: %v", scope, tool, r)
					}
					continue
				}
				a, _ := r["contextAssessment"].(object)
				if r["partial"] != true || a["status"] != "unverified" || a["board"] != nil ||
					!reflect.DeepEqual(a["unverifiedAxes"], []any{axis}) {
					t.Errorf("%s/%s/%s: %v", scope, tool, axis, r)
				}
			}
		}
	}
}
