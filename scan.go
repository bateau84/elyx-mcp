package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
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
		result, err := p.scan(ctx, in.scope, func(n object, emit func(object)) {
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
		if err != nil {
			return nil, err
		}
		result["coverage"] = object{
			"fields":        []string{"name", "meta"},
			"codeConsumers": "unsupported",
			"consumerTool":  "design_references",
		}
		return result, nil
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
	reported, _ := d["contexts"].(object)
	if len(in.Context) > 0 || len(reported) > 0 {
		d["contextAssessment"] = assessContext(in.Context, reported)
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
	AdditionalBindings []string `json:"additionalBindings,omitempty" jsonschema:"Up to 16 extra project-relative file#symbol identities for incoming uses_token and rendered_by. Check alias or re-export links in source first. Incompatible with overridePath."`
	DocumentKeys       []string `json:"documentKeys,omitempty" jsonschema:"Additional top-level meta string keys for document addresses, e.g. spec and scenario. Includes document by default. Incoming queries with overridePath set (even empty) cover containment only and use no document keys."`
	Override           *string  `json:"overridePath,omitempty" jsonschema:"Exact outgoing source or incoming containment child. Empty selects the root. Omit to group uses."`
	scope
	Address   string `json:"address" jsonschema:"Exact design address, direct React export or metadata destination. CSS addresses match literal links only."`
	Direction string `json:"direction,omitempty" jsonschema:"incoming (default) or outgoing"`
}

// Other string keys are suggestions, not assumed document links. Keep a
// deterministic sample across boards even though metadata is unordered.
type metadataSample struct {
	observed map[string]bool
	others   []string
	more     bool
}

func (m *metadataSample) inspect(meta object, keys []string) {
	for key, raw := range meta {
		if slices.Contains(keys, key) {
			m.observed[key] = true
			continue
		}
		value, _ := raw.(string)
		if key == "code" || strings.TrimSpace(value) == "" {
			continue
		}
		if i, found := slices.BinarySearch(m.others, key); !found {
			m.others = slices.Insert(m.others, i, key)
			if len(m.others) > 20 {
				m.others = m.others[:20]
				m.more = true
			}
		}
	}
}

// The caller can supply additional direct bindings after checking the source.
// They do not establish an alias relationship or expand metadata matching.
func (in referenceInput) extraBindings() ([]string, error) {
	if len(in.AdditionalBindings) == 0 {
		return nil, nil
	}
	if in.Direction != "incoming" || in.Override != nil || !symbolAddress(in.Address) {
		return nil, errors.New("additionalBindings requires an incoming file#symbol without overridePath")
	}
	if len(in.AdditionalBindings) > 16 {
		return nil, errors.New("at most 16 additionalBindings")
	}
	var extra []string
	for _, address := range in.AdditionalBindings {
		if !symbolAddress(address) {
			return nil, errors.New("additionalBindings requires project-relative file#symbol addresses")
		}
		if address != in.Address && !slices.Contains(extra, address) {
			extra = append(extra, address)
		}
	}
	return extra, nil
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
	extra, err := in.extraBindings()
	if err != nil {
		return nil, err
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
	containmentOnly := in.Direction == "incoming" && in.Override != nil
	if containmentOnly {
		keys = []string{}
	}
	sample := metadataSample{observed: map[string]bool{}, others: []string{}}
	sourceObserved := false
	var caseVariant string
	var metadataIssues []object
	moreIssues := false
	result, err := p.scan(ctx, in.scope, func(n object, emit func(object)) {
		src := p.address(n)
		if in.Direction == "outgoing" && (src != in.Address || !in.matchesOverride(n)) {
			return
		}
		sourceObserved = true
		edge := func(kind, dst string) {
			if in.Direction == "incoming" && in.Override == nil && caseVariant == "" && dst != in.Address && strings.EqualFold(dst, in.Address) {
				caseVariant = dst
			}
			if dst != "" && (in.Direction == "outgoing" || (in.Override == nil && dst == in.Address)) {
				emit(object{"relation": kind, "destination": dst})
			} else if (kind == "uses_token" || kind == "rendered_by") && slices.Contains(extra, dst) {
				emit(object{"relation": kind, "destination": dst, "additionalBinding": true})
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
		if !containmentOnly {
			sample.inspect(meta, keys)
		}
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
			if !exists || containmentOnly {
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
	if containmentOnly {
		relations = []string{"contains"}
	}
	if len(metadataIssues) > 0 {
		result["metadataIssues"] = metadataIssues
		result["metadataIssuesTruncated"] = moreIssues
		result["partial"] = true
	}
	// A literal document destination can be a path alone. Do not rewrite it
	// or guess the intended relationship from its suffix.
	rows := result["results"].([]object)
	primaryMatched := slices.ContainsFunc(rows, func(row object) bool { return row["additionalBinding"] != true })
	form := "file#symbol"
	if !symbolAddress(in.Address) {
		form = "literal"
		if !primaryMatched {
			result["addressHint"] = "For a symbol use project-relative file#symbol. Document links match literally, including fragments."
		}
	} else if in.Direction == "outgoing" && !sourceObserved {
		result["addressHint"] = "Source not observed. Check the board, override path, exact case and scan coverage."
	}
	unobserved := []string{}
	for _, key := range keys {
		if key != "document" && !sample.observed[key] {
			unobserved = append(unobserved, key)
		}
	}
	if len(unobserved) > 0 || (!primaryMatched && len(sample.others) > 0) {
		result["documentKeyHint"] = "Check coverage.unobservedDocumentKeys and coverage.otherMetadataKeys. Pass exact top-level documentKeys to search additional metadata."
	}
	coverage := object{
		"addressMatching":             "exact",
		"addressForm":                 form,
		"primaryMatched":              primaryMatched,
		"tokenAliasDependencies":      "unsupported",
		"reactReExportDependencies":   "unsupported",
		"destinationsVerified":        false,
		"relations":                   relations,
		"documentKeys":                keys,
		"unobservedDocumentKeys":      unobserved,
		"otherMetadataKeys":           sample.others,
		"otherMetadataKeysTruncated":  sample.more,
		"tokenVariantDependencies":    "unsupported",
		"cssVariableDependencies":     "unsupported",
		"transitiveReactDependencies": "unsupported",
	}
	if !primaryMatched && in.Direction == "incoming" && form == "file#symbol" && ctx.Err() == nil {
		status := p.addressFile(in.Address)
		coverage["addressFile"] = status
		if caseVariant != "" {
			coverage["caseVariant"] = caseVariant
		} else if status == "missing" {
			result["addressHint"] = "The file part of this address was not found under the project root. Check the folder and spelling."
		}
	}
	if len(extra) > 0 {
		coverage["additionalBindings"] = extra
	}
	if in.Direction == "outgoing" {
		coverage["sourceObserved"] = sourceObserved
	}
	result["coverage"] = coverage
	return result, nil
}

// Check only the file part of an unmatched, well-formed incoming address.
// A regular file says nothing about the requested symbol or fragment.
func (p project) addressFile(address string) string {
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return "unverified"
	}
	defer root.Close()
	info, err := root.Lstat(address[:strings.LastIndexByte(address, '#')])
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "missing"
	case err == nil && info.Mode().IsRegular():
		return "regular"
	default:
		return "unverified"
	}
}

func symbolAddress(address string) bool {
	i := strings.LastIndexByte(address, '#')
	if i <= 0 || strings.IndexFunc(address, unicode.IsControl) >= 0 {
		return false
	}
	file, symbol := address[:i], address[i+1:]
	if file == "." || strings.TrimSpace(file) != file || symbol == "" || strings.TrimSpace(symbol) != symbol {
		return false
	}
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

type inventory struct {
	files               []string
	capped              bool
	exclusions          []object
	exclusionsTruncated bool
	interruptedPath     string
}

func exclusionReason(d fs.DirEntry) string {
	switch {
	case d.Type()&fs.ModeSymlink != 0:
		return "symlink"
	case d.IsDir() && strings.HasPrefix(d.Name(), "."):
		return "hidden-directory"
	case d.IsDir() && (d.Name() == "node_modules" || d.Name() == "elyx_deps"):
		return d.Name()
	}
	return ""
}

// Pass the same inventory to diagnostics and tree expansion. Project
// inclusion rules can otherwise hide an imported file from diagnostics.
func (p project) inventory(ctx context.Context) (inventory, error) {
	inv := inventory{exclusions: []object{}}
	err := filepath.WalkDir(p.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			inv.interruptedPath = p.relative(path)
			return ctx.Err()
		}
		if reason := exclusionReason(d); path != p.root && reason != "" {
			if len(inv.exclusions) < 20 {
				inv.exclusions = append(inv.exclusions, object{"path": p.relative(path), "reason": reason})
			} else {
				inv.exclusionsTruncated = true
			}
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && filepath.Ext(path) == ".elyx" {
			rel, err := filepath.Rel(p.root, path)
			if err != nil {
				return err
			}
			if len(inv.files) == maxFiles {
				inv.capped = true
				return fs.SkipAll
			}
			inv.files = append(inv.files, rel)
		}
		return nil
	})

	return inv, err
}

// The CLI puts parse locations after the absolute file name. Keep the tail
// even when a deeply nested project-relative path exceeds the sample limit.
func (p project) failureMessage(err error) string {
	msg := strings.ReplaceAll(err.Error(), p.root+string(filepath.Separator), "")
	runes := []rune(msg)
	if len(runes) > 256 {
		return string(runes[:64]) + "…" + string(runes[len(runes)-191:])
	}
	return msg
}

// Rebuild only for this query. Keep incomplete answers distinguishable from empty ones.
func (p project) scan(ctx context.Context, s scope, match func(object, func(object))) (object, error) {
	if err := validateAxes(s.Context); err != nil {
		return nil, err
	}
	limit, e := s.bound()
	if e != nil {
		return nil, e
	}
	rows := []object{}
	failures := []string{}
	failureDetails := []object{}
	scannedPaths := []string{}
	treeSucceeded := false
	var contextWarning object
	var warnings []object
	warningsTruncated := false
	truncated := false
	inspect := func(path string) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		scannedPaths = append(scannedPaths, path)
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
					detail["message"] = p.failureMessage(err)
				}
			}
			failureDetails = append(failureDetails, detail)
			return nil
		}
		treeSucceeded = true
		// A board-level CLI echo cannot validate a custom or misspelled axis.
		// Keep the first warning even when the board returns no matches.
		if a, ok := d["contextAssessment"].(object); ok && a["status"] == "unverified" && contextWarning == nil {
			contextWarning = a
			contextWarning["board"] = path
		}
		if msg, ok := d["cliStderr"].(string); ok {
			if len(warnings) < 8 {
				warnings = append(warnings, object{"board": path, "cliStderr": msg, "stderrTruncated": d["stderrTruncated"]})
			} else {
				warningsTruncated = true
			}
		}
		walk(d["tree"].(object), func(n object) {
			if truncated || ctx.Err() != nil || p.address(n) == "" {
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
		return ctx.Err()
	}
	inv, err := p.inventory(ctx)
	stage, path := "inventory", inv.interruptedPath
	boards := inv.files
	if s.Path != "" {
		boards = []string{s.Path}
		if !slices.Contains(inv.files, s.Path) {
			if len(inv.files) == maxFiles {
				inv.files = inv.files[:maxFiles-1]
				inv.capped = true
			}
			inv.files = append(inv.files, s.Path)
		}
	}
	for _, file := range boards {
		if err != nil || truncated {
			break
		}
		stage, path = "tree", file
		err = inspect(file)
	}
	issues := []resolutionIssue{}
	if err == nil {
		// Diagnostics covers the whole inventory, even for a scoped scan.
		stage, path = "diagnostics", ""
		issues, err = p.resolutionIssues(ctx, s.Path, inv.files)
		if err == nil {
			err = ctx.Err()
		}
	}
	// Preserve evidence only on our own request deadline. A caller's
	// cancellation or deadline and a failed explicit board remain errors.
	if err != nil && !(errors.Is(context.Cause(ctx), errRequestDeadline) && errors.Is(err, context.DeadlineExceeded)) {
		return nil, err
	}
	if inv.capped {
		issues = append(issues, resolutionIssue{Code: "inventory-limit"})
	}
	truncated = truncated || (inv.capped && s.Path == "")
	result := object{
		"inventoryScope": object{
			"gitignoreApplied":    false,
			"path":                s.Path,
			"maxFiles":            maxFiles,
			"scannedPaths":        scannedPaths,
			"exclusionRules":      []string{"hidden-directory", "node_modules", "elyx_deps", "symlink"},
			"exclusions":          inv.exclusions,
			"exclusionsTruncated": inv.exclusionsTruncated,
		},
		"failureDetails":   failureDetails,
		"results":          rows,
		"scanned":          len(scannedPaths),
		"failed":           failures,
		"truncated":        truncated,
		"resolutionIssues": issues,
		"partial":          err != nil || truncated || len(failures) > 0 || len(issues) > 0,
	}
	inventoryScope := result["inventoryScope"].(object)
	if len(boards) > len(scannedPaths) {
		inventoryScope["unattemptedPaths"] = boards[len(scannedPaths):]
	}
	if s.Path == "" && len(inv.exclusions) > 0 {
		inventoryScope["exclusionWarning"] = "Skipped locations may contain boards. Even partial:false covers only eligible files. Check exclusions before claiming workspace coverage."
	}
	// Without a successful tree there is no evidence for any requested
	// axis. Keep the warning independent of a particular board.
	if !treeSucceeded && len(s.Context) > 0 {
		contextWarning = assessContext(s.Context, nil)
	}
	if contextWarning != nil {
		result["contextAssessment"] = contextWarning
		result["partial"] = true
	}
	if err != nil {
		stop := object{"reason": "request-deadline", "stage": stage}
		if path != "" {
			stop["path"] = path
		}
		var ce *commandError
		if errors.As(err, &ce) {
			stop["phase"] = ce.phase
		}
		result["interruption"] = stop
	}
	if len(s.Context) > 0 {
		result["requestedContext"] = s.Context
		result["contextScope"] = "Row contexts are CLI reports only. Effects on rendered pixels are unverified."
	}
	if len(warnings) > 0 {
		result["treeWarnings"] = warnings
		result["warningsTruncated"] = warningsTruncated
	}
	return result, nil
}
