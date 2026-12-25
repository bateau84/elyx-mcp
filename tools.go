package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type selection struct {
	Path     string            `json:"path"`
	Ref      string            `json:"ref,omitempty"`
	Override string            `json:"overridePath,omitempty"`
	Context  map[string]string `json:"context,omitempty"`
}

func validateAxes(axes map[string]string) error {
	for k := range axes {
		if strings.TrimSpace(k) == "" || strings.Contains(k, "=") {
			return errors.New("expected a nonblank context axis without '='")
		}
	}
	return nil
}

func (p project) args(cmd string, s selection) ([]string, error) {
	if err := validateAxes(s.Context); err != nil {
		return nil, err
	}
	if err := p.file(s.Path); err != nil {
		return nil, err
	}
	a := []string{cmd, s.Path}
	if s.Ref != "" {
		a = append(a, "--ref="+s.Ref)
	}
	if s.Override != "" {
		if s.Ref == "" {
			return nil, errors.New("overridePath requires ref")
		}
		a = append(a, "--override-path="+s.Override)
	}
	var keys []string
	for k := range s.Context {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		a = append(a, "--context="+k+"="+s.Context[k])
	}
	return a, nil
}

type treeInput struct {
	selection
	Depth  any      `json:"depth,omitempty" jsonschema:"shallow (default), full, or a nonnegative integer budget (number or decimal string)"`
	Fields []string `json:"fields,omitempty" jsonschema:"Node keys to retain alongside target and children"`
}

func (p project) tree(ctx context.Context, in treeInput) (object, error) {
	a, e := p.args("tree", in.selection)
	if e != nil {
		return nil, e
	}
	if in.Depth != nil && in.Depth != "" {
		var depth string
		switch value := in.Depth.(type) {
		case string:
			depth = value
		case float64:
			// JSON numbers can otherwise acquire exponent notation at 1e6.
			depth = strconv.FormatFloat(value, 'f', -1, 64)
		case int:
			depth = strconv.Itoa(value)
		}
		if depth != "shallow" && depth != "full" {
			if _, err := strconv.ParseUint(depth, 10, 32); err != nil {
				return nil, errors.New("depth requires shallow, full, or a nonnegative integer")
			}
		}
		a = append(a, "--depth="+depth)
	}
	d, e := p.json(ctx, a...)
	if e != nil {
		return nil, e
	}
	reported, _ := d["contexts"].(object)
	if len(in.Context) > 0 || len(reported) > 0 {
		d["contextAssessment"] = assessContext(in.Context, reported)
	}
	node, _ := d["tree"].(object)
	if node == nil {
		return nil, errors.New("missing resolved tree")
	}
	if len(in.Fields) > 0 {
		keep := map[string]bool{"target": true, "children": true}
		for _, k := range in.Fields {
			keep[k] = true
		}
		walk(node, func(n object) {
			for k := range n {
				if !keep[k] {
					delete(n, k)
				}
			}
		})
	}
	return d, nil
}

type tokenInput struct {
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
}

func (p project) tokens(ctx context.Context, in tokenInput) (object, error) {
	if e := p.file(in.Path); e != nil {
		return nil, e
	}
	d, e := p.json(ctx, "tokens", in.Path)
	if e != nil {
		return nil, e
	}
	d["coverage"] = object{"scope": "public-exports", "cssVariables": "unsupported", "privateTokens": "unsupported"}
	if in.Name != "" {
		matches := []any{}
		ts, _ := d["tokens"].([]any)
		for _, v := range ts {
			t, _ := v.(object)
			var parts []string
			scope, _ := t["scope"].([]any)
			for _, part := range scope {
				parts = append(parts, fmt.Sprint(part))
			}
			if strings.Join(append(parts, fmt.Sprint(t["name"])), ".") == in.Name {
				matches = append(matches, t)
			}
		}
		d["tokens"] = matches
	}
	return d, nil
}

type diagnosticInput struct {
	Path      string `json:"path,omitempty"`
	Importers bool   `json:"importers,omitempty"`
}

func (p project) diagnostics(ctx context.Context, in diagnosticInput) (object, error) {
	a := []string{"diagnostics"}
	if in.Path != "" {
		if e := p.file(in.Path); e != nil {
			return nil, e
		}
		a = append(a, in.Path)
	}
	if in.Importers {
		if in.Path == "" {
			return nil, errors.New("importers requires path")
		}
		a = append(a, "--importers")
	}
	d, e := p.json(ctx, a...)
	if e != nil {
		return nil, e
	}
	if d["summary"] == nil {
		return nil, errors.New("missing diagnostics summary")
	}
	return d, nil
}

type renderInput struct {
	selection
	Scale   *int   `json:"scale,omitempty" jsonschema:"Requested pixels per document unit (integer 1 to 4, default 1). maxSize can reduce this."`
	MaxSize *int   `json:"maxSize,omitempty" jsonschema:"PNG long side limit in pixels. Default 1024, maximum 2048."`
	Base    string `json:"base,omitempty" jsonschema:"Elyx Git preview only. External dependencies are not revision isolated."`
}

func (p project) render(ctx context.Context, _ *mcp.CallToolRequest, in renderInput) (*mcp.CallToolResult, any, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	a, e := p.args("render", in.selection)
	if e != nil {
		return nil, nil, e
	}
	maxSize := 1024
	if in.MaxSize != nil {
		maxSize = *in.MaxSize
	}
	if maxSize < 1 || maxSize > 2048 {
		return nil, nil, errors.New("maxSize must be 1..2048")
	}
	scale := 1
	if in.Scale != nil {
		scale = *in.Scale
	}
	if scale < 1 || scale > 4 {
		return nil, nil, errors.New("scale must be 1..4")
	}
	a = append(a, "--scale="+strconv.Itoa(scale), "--max-size="+strconv.Itoa(maxSize), "--no-annotations", "-o", "-")
	image := func(args []string) (*mcp.ImageContent, object, error) {
		var warnings warningLog
		b, err := p.capture(ctx, &warnings, args...)
		if err != nil {
			return nil, nil, err
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return nil, nil, err
		}
		info := object{"warningScope": "file", "width": cfg.Width, "height": cfg.Height, "cliStderr": warnings.buf.String(), "stderrTruncated": warnings.truncated}
		atLimit := max(cfg.Width, cfg.Height) >= maxSize
		info["sizeLimitReached"] = atLimit
		info["scaleVerified"] = false
		info["scaleStatus"] = "unverified"
		if atLimit {
			info["scaleStatus"] = "possibly-reduced"
		}
		return &mcp.ImageContent{MIMEType: "image/png", Data: b}, info, nil
	}
	now, working, err := image(a)
	if err != nil {
		return nil, nil, err
	}
	requested := in.Context
	if requested == nil {
		requested = map[string]string{}
	}
	report := object{"partial": false, "layoutStatus": "not-requested", "maxSize": maxSize, "requestedScale": scale, "requestedContext": requested, "working": working}
	var reported object
	if in.Ref != "" {
		// Keep the PNG even if the later layout read fails.
		d, err := p.tree(ctx, treeInput{selection: in.selection, Fields: []string{"resolvedSize"}})
		report["layoutStatus"] = "unavailable"
		if err != nil {
			working["layoutError"] = err.Error()
		} else {
			reported, _ = d["contexts"].(object)
			if reported != nil {
				working["reportedContext"] = reported
			}
			if appearance, ok := appearanceOf(reported); ok {
				working["effectiveContext"] = object{"appearance": appearance}
			}
			node, _ := d["tree"].(object)
			size, _ := node["resolvedSize"].(object)
			w, _ := size["width"].(float64)
			h, _ := size["height"].(float64)
			if w > 0 && h > 0 {
				report["layoutStatus"] = "available"
				working["resolvedSize"] = size
				working["layoutExceedsCap"] = max(w, h)*float64(scale) > float64(maxSize)
				// Paint may extend beyond layout. Even equal ratios cannot certify scale.
				ratios := object{"x": float64(working["width"].(int)) / w, "y": float64(working["height"].(int)) / h}
				working["outputToLayoutRatio"] = ratios
				working["pixelsPerLayoutUnit"] = ratios
			} else {
				working["layoutError"] = "missing positive resolvedSize"
			}
		}
		report["partial"] = report["layoutStatus"] == "unavailable"
	}
	if len(requested) > 0 || len(reported) > 0 {
		assessment := assessContext(requested, reported)
		report["contextAssessment"] = assessment
		if assessment["status"] == "unverified" {
			report["partial"] = true
		}
	}
	result := &mcp.CallToolResult{}
	if in.Base != "" {
		before, preview, err := image(append(a, "--git-ref="+in.Base))
		if err != nil {
			return nil, nil, err
		}
		report["base"] = in.Base
		report["basePreview"] = preview
		report["comparisonScope"] = "Unverified Git preview then working image. React/CSS may use working files in both. Render separate trusted checkouts for revision evidence."
		report["dependenciesVerified"] = false
		report["revisionEquivalence"] = "unverified"
		same := bytes.Equal(before.Data, now.Data)
		report["identicalPreviewBytes"] = same
		report["comparisonOutcome"] = "preview-bytes-differ"
		if same {
			report["comparisonOutcome"] = "inconclusive"
		}
		result.Content = append(result.Content, before)
	}
	result.Content = append(result.Content, now)
	encoded, err := json.Marshal(report)
	if err != nil {
		return nil, nil, err
	}
	text := &mcp.TextContent{Text: string(encoded)}
	if in.Base != "" {
		result.Content = append([]mcp.Content{text}, result.Content...)
	} else {
		result.Content = append(result.Content, text)
	}
	return result, report, nil
}

// Elyx 1.0.2 validates the built-in appearance axis. It can echo arbitrary
// user-defined keys, even misspellings, without a registered variant.
func appearanceOf(reported object) (string, bool) {
	value, _ := reported["appearance"].(string)
	return value, value == "dark" || value == "light"
}

func assessContext(requested map[string]string, reported object) object {
	appearance, known := appearanceOf(reported)
	unknown := map[string]bool{}
	for key := range requested {
		if key != "appearance" || !known {
			unknown[key] = true
		}
	}
	for key := range reported {
		if key != "appearance" || !known {
			unknown[key] = true
		}
	}
	status := "reported"
	if wanted, ok := requested["appearance"]; ok && known && wanted != appearance {
		status = "overridden"
	}
	result := object{"status": status}
	if len(unknown) > 0 {
		keys := make([]string, 0, len(unknown))
		for key := range unknown {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		result["status"] = "unverified"
		result["unverifiedAxes"] = keys
		result["hint"] = "Check axis spelling and declarations. Compare with an unpinned control before inferring a visual effect."
	}
	return result
}
