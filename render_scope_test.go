package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestContextEvidence(t *testing.T) {
	p, q := cliProbe(t, "basic")
	writeVariant(t, p)
	args := object{"path": "variant.elyx", "ref": "home"}
	// Check the effect independently of both the tree and render metadata.
	brightness := func(axis string) uint32 {
		args["context"] = object{axis: "dark"}
		b := q.call("render", args).Content[0].(*mcp.ImageContent).Data
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		red, _, _, _ := img.At(50, 20).RGBA()
		return red
	}
	if brightness("appearance") >= brightness("appearence") {
		t.Fatal("expected a dark control and a light typo")
	}
	args["context"] = object{"appearence": "dark"}
	r := renderEvidence(t, q, args)
	w := r["working"].(object)
	if w["effectiveContext"] != nil || r["partial"] != true || w["reportedContext"].(object)["appearence"] != "dark" {
		t.Fatalf("reported unverified axis as applied: %v", r)
	}
	for _, d := range []object{r, q.data("tree", args)} {
		if d["contextAssessment"].(object)["unverifiedAxes"].([]any)[0] != "appearence" {
			t.Fatal(d)
		}
	}
	args["context"] = object{"appearance": "dark", "lang": "fr"}
	r = renderEvidence(t, q, args)
	w = r["working"].(object)
	if w["effectiveContext"].(object)["appearance"] != "dark" || w["effectiveContext"].(object)["lang"] != nil || r["partial"] != true {
		t.Fatal(r)
	}
}

func TestRenderLimits(t *testing.T) {
	p, q := cliProbe(t, "basic")
	if err := os.WriteFile(filepath.Join(p.root, "phone.elyx"), []byte("phone = frame {width:360px,height:740px,fill:#221100}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	args := object{"path": "phone.elyx", "ref": "phone", "scale": 2}
	r := renderEvidence(t, q, args)
	w := r["working"].(object)
	if w["height"] != 1024.0 || w["sizeLimitReached"] != true || w["scaleStatus"] != "possibly-reduced" || w["layoutExceedsCap"] != true {
		t.Fatal(r)
	}
	args["maxSize"] = 1480
	r = renderEvidence(t, q, args)
	w = r["working"].(object)
	if w["sizeLimitReached"] != true || w["layoutExceedsCap"] != false || w["scaleVerified"] != false {
		t.Fatal(r)
	}
	args["maxSize"] = 0
	failed, err := q.cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "design_render", Arguments: args})
	if err != nil || !failed.IsError {
		t.Fatal("accepted explicit zero", failed, err)
	}
	d := q.data("tokens", object{"path": "phone.elyx"})
	if len(d["tokens"].([]any)) != 0 || d["coverage"].(object)["cssVariables"] != "unsupported" || d["coverage"].(object)["privateTokens"] != "unsupported" {
		t.Fatal(d)
	}
}

func TestMissingLayout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX shell")
	}
	p, _ := cliProbe(t, "basic")
	p.bin = filepath.Join(p.root, "render-only")
	if err := os.WriteFile(p.bin, []byte(`#!/bin/sh
[ "$1" = render ] || exit 1
exec elyx "$@"
`), 0700); err != nil {
		t.Fatal(err)
	}
	r, data, err := p.render(t.Context(), nil, renderInput{selection: selection{Path: "screen.elyx", Ref: "bar"}})
	if err != nil {
		t.Fatal(err)
	}
	d := data.(object)
	if len(r.Content) != 2 || d["partial"] != true || d["layoutStatus"] != "unavailable" || d["working"].(object)["layoutError"] == nil {
		t.Fatal(d)
	}
}

func TestServerVersion(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}
	if serverVersion(info) != "devel" {
		t.Fatal(serverVersion(info))
	}
	info.Settings = []debug.BuildSetting{{Key: "vcs.revision", Value: "abcd"}, {Key: "vcs.modified", Value: "true"}}
	if serverVersion(info) != "devel+abcd.dirty" {
		t.Fatal(serverVersion(info))
	}
	info.Main.Version = "v0.1.0+dirty"
	if serverVersion(info) != "v0.1.0+abcd.dirty" {
		t.Fatal(serverVersion(info))
	}
}
