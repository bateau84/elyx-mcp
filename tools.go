package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"sort"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type selection struct {
	Path     string            `json:"path"`
	Ref      string            `json:"ref,omitempty"`
	Override string            `json:"overridePath,omitempty"`
	Context  map[string]string `json:"context,omitempty"`
}

func (p project) args(cmd string, s selection) ([]string, error) {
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
	Depth  string   `json:"depth,omitempty" jsonschema:"shallow (default) or full or a nonnegative instance budget"`
	Fields []string `json:"fields,omitempty" jsonschema:"Node keys to retain alongside target and children"`
}

func (p project) tree(ctx context.Context, in treeInput) (object, error) {
	a, e := p.args("tree", in.selection)
	if e != nil {
		return nil, e
	}
	if in.Depth != "" {
		a = append(a, "--depth="+in.Depth)
	}
	d, e := p.json(ctx, a...)
	if e != nil {
		return nil, e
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
	MaxSize int    `json:"maxSize,omitempty"`
	Base    string `json:"base,omitempty" jsonschema:"Optional Git revision to compare rendered PNGs against the working tree"`
}

func (p project) render(ctx context.Context, _ *mcp.CallToolRequest, in renderInput) (*mcp.CallToolResult, any, error) {
	a, e := p.args("render", in.selection)
	if e != nil {
		return nil, nil, e
	}
	if in.MaxSize == 0 {
		in.MaxSize = 1024
	}
	if in.MaxSize < 1 || in.MaxSize > 2048 {
		return nil, nil, errors.New("maxSize must be 1..2048")
	}
	a = append(a, "--max-size="+strconv.Itoa(in.MaxSize), "--no-annotations", "-o", "-")
	image := func(args []string) (*mcp.ImageContent, error) {
		b, e := p.run(ctx, args...)
		if e != nil {
			return nil, e
		}
		if _, e := png.DecodeConfig(bytes.NewReader(b)); e != nil {
			return nil, e
		}
		return &mcp.ImageContent{MIMEType: "image/png", Data: b}, nil
	}
	now, e := image(a)
	if e != nil {
		return nil, nil, e
	}
	result := &mcp.CallToolResult{}
	if in.Base != "" {
		before, e := image(append(a, "--git-ref="+in.Base))
		if e != nil {
			return nil, nil, e
		}
		msg := fmt.Sprintf("Base then working tree. Identical PNG bytes: %t", bytes.Equal(before.Data, now.Data))
		result.Content = []mcp.Content{&mcp.TextContent{Text: msg}, before}
	}
	result.Content = append(result.Content, now)
	return result, nil, nil
}
