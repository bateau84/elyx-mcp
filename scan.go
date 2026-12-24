package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

func walk(n object, visit func(object)) {
	visit(n)
	children, _ := n["children"].([]any)
	for _, child := range children {
		if c, ok := child.(object); ok {
			walk(c, visit)
		}
	}
}

type scope struct {
	Path    string            `json:"path,omitempty" jsonschema:"Restrict inspection to this design file"`
	Context map[string]string `json:"context,omitempty"`
	Limit   int               `json:"limit,omitempty" jsonschema:"Max matches (default 50 up to 500)"`
}
type findInput struct {
	scope
	Ref          string `json:"ref,omitempty"`
	Override     string `json:"overridePath,omitempty"`
	At           string `json:"at,omitempty" jsonschema:"Board coordinates x,y"`
	In           string `json:"in,omitempty" jsonschema:"Board rectangle x,y,width,height"`
	Query        string `json:"query,omitempty" jsonschema:"Substring of a name or metadata value"`
	ClickThrough bool   `json:"clickThrough,omitempty"`
}

func (p project) find(ctx context.Context, in findInput) (object, error) {
	count := 0
	for _, v := range []string{in.Ref, in.At, in.In, in.Query} {
		if v != "" {
			count++
		}
	}
	if count != 1 {
		return nil, errors.New("choose one of ref, at, in or query")
	}
	if in.Query != "" {
		if in.Override != "" || in.ClickThrough {
			return nil, errors.New("query cannot use spatial or override flags")
		}
		q := strings.ToLower(in.Query)
		return p.scan(ctx, in.scope, func(n object, emit func(object)) {
			name, _ := n["name"].(string)
			meta, _ := n["meta"].(object)
			match := strings.Contains(strings.ToLower(name), q)
			for _, v := range meta {
				match = match || strings.Contains(strings.ToLower(fmt.Sprint(v)), q)
			}
			if match {
				emit(object{"name": name, "meta": meta})
			}
		})
	}
	a, e := p.args("find", selection{in.Path, in.Ref, in.Override, in.Context})
	if e != nil {
		return nil, e
	}
	if in.At != "" {
		a = append(a, "--at="+in.At)
	}
	if in.In != "" {
		a = append(a, "--in="+in.In)
	}
	if in.ClickThrough {
		a = append(a, "--click-through")
	}
	d, e := p.json(ctx, a...)
	if e != nil {
		return nil, e
	}
	limit, e := in.bound()
	if e != nil {
		return nil, e
	}
	rows, _ := d["results"].([]any)
	d["truncated"] = len(rows) > limit
	if len(rows) > limit {
		d["results"] = rows[:limit]
	}
	return d, nil
}

type referenceInput struct {
	DocumentKeys []string `json:"documentKeys,omitempty" jsonschema:"Additional top-level meta string keys for document addresses, e.g. spec and scenario. Includes document by default. Incoming queries with overridePath set (even empty) cover containment only and use no document keys."`
	Override     *string  `json:"overridePath,omitempty" jsonschema:"Exact outgoing source or incoming containment child. Empty selects the root. Omit to group uses."`
	scope
	Address   string `json:"address" jsonschema:"Exact design address, direct React export or metadata destination. CSS addresses match literal links only."`
	Direction string `json:"direction,omitempty" jsonschema:"incoming (default) or outgoing"`
}

func (p project) references(ctx context.Context, in referenceInput) (object, error) {
	if strings.TrimSpace(in.Address) == "" {
		return nil, errors.New("address required")
	}
	if in.Direction == "" {
		in.Direction = "incoming"
	}
	if in.Direction != "incoming" && in.Direction != "outgoing" {
		return nil, errors.New("unrecognized direction")
	}
	keys := []string{"document"}
	for _, key := range in.DocumentKeys {
		if strings.TrimSpace(key) == "" || key == "code" {
			return nil, errors.New("documentKeys requires nonblank keys other than code")
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
		if len(keys) > 17 {
			return nil, errors.New("at most 16 additional document keys")
		}
	}
	var metadataIssues []object
	moreIssues := false
	result, err := p.scan(ctx, in.scope, func(n object, emit func(object)) {
		src := p.address(n)
		if in.Direction == "outgoing" && (src != in.Address || !in.matchesOverride(n)) {
			return
		}
		edge := func(kind, dst string) {
			if dst != "" && (in.Direction == "outgoing" || (in.Override == nil && dst == in.Address)) {
				emit(object{"relation": kind, "destination": dst})
			}
		}
		if inst, ok := n["instanceOf"].(object); ok {
			file, _ := inst["file"].(string)
			symbol, _ := inst["symbol"].(string)
			if file != "" && symbol != "" {
				edge("instance_of", p.relative(file)+"#"+symbol)
			}
		}
		meta, _ := n["meta"].(object)
		if component, ok := n["code"].(object); ok {
			file, _ := component["file"].(string)
			export, _ := component["export"].(string)
			if file != "" && export != "" {
				edge("rendered_by", p.relative(file)+"#"+export)
			}
		}
		// Preserve literal links for compatibility. Flag malformed metadata
		// only when this query can inspect it, including non-string values.
		value := func(key string) string {
			raw, exists := meta[key]
			if !exists || (in.Direction == "incoming" && in.Override != nil) {
				return ""
			}
			v, _ := raw.(string)
			reason := ""
			if strings.TrimSpace(v) == "" {
				reason = "expected-nonempty-string"
			} else if key == "code" && !symbolAddress(v) {
				reason = "expected-file-and-symbol"
			}
			if reason != "" {
				if len(metadataIssues) < 20 {
					metadataIssues = append(metadataIssues, object{"source": src, "key": key, "reason": reason})
				} else {
					moreIssues = true
				}
			}
			return v
		}
		edge("implemented_by", value("code"))
		for _, key := range keys {
			doc := value(key)
			if doc != "" && (in.Direction == "outgoing" || (in.Override == nil && doc == in.Address)) {
				emit(object{"relation": "references_document", "destination": doc, "metadataKey": key})
			}
		}
		children, _ := n["children"].([]any)
		for _, v := range children {
			child, _ := v.(object)
			dst := p.address(child)
			if dst != "" && (in.Direction == "outgoing" || (dst == in.Address && in.matchesOverride(child))) {
				emit(object{"relation": "contains", "destination": dst, "destinationTarget": child["target"]})
			}
		}
		tokens := map[string]bool{}
		for k, v := range n {
			if k != "children" && k != "meta" {
				bindings(v, tokens)
			}
		}
		names := []string{}
		for name := range tokens {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if i := strings.LastIndexByte(name, '#'); i > 0 && i < len(name)-1 {
				edge("uses_token", p.relative(name[:i])+name[i:])
			}
		}
	})
	if err != nil {
		return nil, err
	}
	// Report what the query could discover independently of the rows found.
	// An address suffix cannot establish which relationship the caller meant.
	relations := []string{"contains", "instance_of", "uses_token", "rendered_by", "implemented_by", "references_document"}
	if in.Direction == "incoming" && in.Override != nil {
		relations = []string{"contains"}
		keys = []string{}
	}
	if len(metadataIssues) > 0 {
		result["metadataIssues"] = metadataIssues
		result["metadataIssuesTruncated"] = moreIssues
		result["partial"] = true
	}
	// A literal document destination can be a path alone. Do not rewrite it
	// or guess the intended relationship from its suffix.
	if !symbolAddress(in.Address) {
		result["addressHint"] = "Exact literal lookup. Use project-relative file#symbol for code and design identities. File-only document links can still match."
	}
	result["coverage"] = object{
		"addressMatching":             "exact",
		"destinationsVerified":        false,
		"relations":                   relations,
		"documentKeys":                keys,
		"cssVariableDependencies":     "unsupported",
		"transitiveReactDependencies": "unsupported",
	}
	return result, nil
}

func symbolAddress(address string) bool {
	i := strings.LastIndexByte(address, '#')
	if i <= 0 || strings.TrimSpace(address[i+1:]) == "" {
		return false
	}
	file := address[:i]
	return filepath.IsLocal(file) && filepath.ToSlash(filepath.Clean(file)) == file && !strings.Contains(file, "\\") && !strings.Contains(file, ":")
}

func (in referenceInput) matchesOverride(n object) bool {
	target, _ := n["target"].(object)
	return in.Override == nil || target["overridePath"] == *in.Override
}

func bindings(v any, set map[string]bool) {
	switch x := v.(type) {
	case object:
		if t, ok := x["token"].(string); ok {
			if _, ok := x["value"]; ok {
				set[t] = true
			}
		}
		for _, field := range x {
			bindings(field, set)
		}
	case []any:
		for _, field := range x {
			bindings(field, set)
		}
	}
}

func (p project) address(n object) string {
	t, _ := n["target"].(object)
	file, _ := t["filePath"].(string)
	ref, _ := t["sourceRef"].(string)
	if file == "" || ref == "" {
		return ""
	}
	return p.relative(file) + "#" + ref
}

func (s scope) bound() (int, error) {
	if s.Limit == 0 {
		return 50, nil
	}
	if s.Limit < 1 || s.Limit > 500 {
		return 0, errors.New("limit must be 1..500")
	}
	return s.Limit, nil
}

const maxFiles = 200

// Pass the same inventory to diagnostics and tree expansion. Project
// inclusion rules can otherwise hide an imported file from diagnostics.
func (p project) inventory(ctx context.Context) ([]string, bool, error) {
	var files []string
	truncated := false
	err := filepath.WalkDir(p.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() && path != p.root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "elyx_deps") {
			return fs.SkipDir
		}
		if d.Type().IsRegular() && filepath.Ext(path) == ".elyx" {
			rel, err := filepath.Rel(p.root, path)
			if err != nil {
				return err
			}
			if len(files) == maxFiles {
				truncated = true
				return fs.SkipAll
			}
			files = append(files, rel)
		}
		return nil
	})

	return files, truncated, err
}

// Rebuild only for this query. Keep incomplete answers distinguishable from empty ones.
func (p project) scan(ctx context.Context, s scope, match func(object, func(object))) (object, error) {
	limit, e := s.bound()
	if e != nil {
		return nil, e
	}
	rows := []object{}
	failures := []string{}
	failureDetails := []object{}
	scanned := 0
	var warnings []object
	warningsTruncated := false
	truncated := false
	inspect := func(path string) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		scanned++
		d, err := p.tree(ctx, treeInput{selection: selection{Path: path, Context: s.Context}, Depth: "full"})
		if err != nil {
			if s.Path != "" || ctx.Err() != nil {
				return err
			}
			failures = append(failures, path)
			detail := object{"path": path, "reason": "tree-error"}
			var ce *commandError
			if errors.As(err, &ce) {
				detail["phase"] = ce.phase
				detail["reason"] = ce.err.Error()
			} else {
				// Bound diagnostic text independently of the number of files.
				if len(failureDetails) < 8 {
					detail["message"] = fmt.Sprintf("%.256s", err.Error())
				}
			}
			failureDetails = append(failureDetails, detail)
			return nil
		}
		if msg, ok := d["cliStderr"].(string); ok {
			if len(warnings) < 8 {
				warnings = append(warnings, object{"board": path, "cliStderr": msg, "stderrTruncated": d["stderrTruncated"]})
			} else {
				warningsTruncated = true
			}
		}
		walk(d["tree"].(object), func(n object) {
			if truncated || p.address(n) == "" {
				return
			}
			match(n, func(row object) {
				if len(rows) >= limit {
					truncated = true
					return
				}
				row["source"] = p.address(n)
				row["target"] = n["target"]
				row["board"] = path
				row["contexts"] = d["contexts"]
				rows = append(rows, row)
			})
		})
		return nil
	}
	files, capped, err := p.inventory(ctx)
	if err != nil {
		return nil, err
	}
	boards := files
	if s.Path != "" {
		boards = []string{s.Path}
	}
	for _, file := range boards {
		if err := inspect(file); err != nil {
			return nil, err
		}
		if truncated {
			break
		}
	}
	if s.Path != "" && !slices.Contains(files, s.Path) {
		if len(files) == maxFiles {
			files = files[:maxFiles-1]
			capped = true
		}
		files = append(files, s.Path)
	}
	issues := p.resolutionIssues(ctx, s.Path, files)
	if capped {
		issues = append(issues, resolutionIssue{Code: "inventory-limit"})
	}
	truncated = truncated || (capped && s.Path == "")
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := object{
		"inventoryScope": object{"gitignoreApplied": false, "path": s.Path, "maxFiles": maxFiles},
		"failureDetails": failureDetails,
		"results":        rows, "scanned": scanned, "failed": failures, "truncated": truncated,
		"resolutionIssues": issues, "partial": truncated || len(failures) > 0 || len(issues) > 0,
	}
	if len(warnings) > 0 {
		result["treeWarnings"] = warnings
		result["warningsTruncated"] = warningsTruncated
	}
	return result, nil
}
