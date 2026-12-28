// Command elyx-mcp exposes a local Elyx workspace over MCP stdio.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type object = map[string]any
type project struct {
	root, bin string
	slots     chan struct{}
}

func main() {
	root := flag.String("root", ".", "trusted project directory")
	bin := flag.String("elyx", "elyx", "Elyx executable")
	flag.Parse()
	dir, err := filepath.Abs(*root)
	if err != nil {
		log.Fatal(err)
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		log.Fatal(err)
	}
	if st, e := os.Stat(dir); e != nil || !st.IsDir() {
		log.Fatal("invalid project directory")
	}
	exe, err := exec.LookPath(*bin)
	if err != nil {
		log.Fatal(err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		log.Fatal(err)
	}
	p := project{dir, exe, make(chan struct{}, 2)}
	if err := p.server().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

var errRequestDeadline = errors.New("request deadline exceeded")

func register[I any](s *mcp.Server, name, desc string, f func(context.Context, I) (object, error)) {
	mcp.AddTool(s, tool(name, desc), func(ctx context.Context, _ *mcp.CallToolRequest, in I) (*mcp.CallToolResult, object, error) {
		ctx, cancel := context.WithTimeoutCause(ctx, time.Minute, errRequestDeadline)
		defer cancel()
		data, err := f(ctx, in)
		return nil, data, err
	})
}

func tool(name, desc string) *mcp.Tool {
	return &mcp.Tool{Name: name, Description: desc, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}
}

// Report the running build, never the state of the inspected workspace.
func serverVersion(info *debug.BuildInfo) string {
	version := info.Main.Version
	if version == "" || version == "(devel)" {
		version = "devel"
	}
	var revision string
	dirty := false
	for _, item := range info.Settings {
		switch item.Key {
		case "vcs.revision":
			revision = item.Value
		case "vcs.modified":
			dirty = item.Value == "true"
		}
	}
	if revision != "" {
		version = strings.TrimSuffix(version, "+dirty") + "+" + revision
	}
	if dirty && !strings.HasSuffix(version, "+dirty") {
		version += ".dirty"
	}
	return version
}

func (p project) server() *mcp.Server {
	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		version = serverVersion(info)
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "elyx-mcp", Version: version}, nil)
	register(s, "design_tree", "Resolve a design file or occurrence. For React request code (file, export, props), meta and resolvedSize. Children are design layers. Check contextAssessment before relying on CLI-reported axes.", p.tree)
	register(s, "design_find", "Find by ref, board point (at), rectangle (in), or search resolved names and metadata by query. For direct code export consumers use design_references.", p.find)
	register(s, "design_tokens", "Export public Elyx tokens only, excluding CSS variables and private bindings. Optionally filter by qualified name, e.g. colors.accent.", p.tokens)
	register(s, "design_diagnostics", "Check Elyx diagnostics only. Render to inspect renderer warnings. Importers are candidate files only.", p.diagnostics)
	register(s, "design_references", "Use project-relative file#export for code. Match exact addresses including rendered_by (direct React export), implemented_by (meta.code) and references_document. Supply documentKeys for project metadata. Token aliases, variants, re-exports, CSS variable use and transitive React dependencies are not followed. Pass source-checked additionalBindings for direct alias or export uses. Check coverage, inventoryScope and partial before inferring absence.", p.references)
	mcp.AddTool(s, tool("design_render", "Render a PNG. Warnings cover the file. Check partial, contextAssessment and sizeLimitReached. Output/layout ratios cannot verify scale. Base is a preview only: React/CSS may use working files. Verify revisions with separate trusted checkouts."), p.render)
	return s
}

// Only direct input files are checked here. The CLI itself resolves imports.
func (p project) file(name string) error {
	if !filepath.IsLocal(name) || filepath.Clean(name) != name || strings.HasPrefix(name, "-") || filepath.Ext(name) != ".elyx" {
		return fmt.Errorf("expected project-relative .elyx path: %q", name)
	}
	path := filepath.Join(p.root, name)
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if real != path {
		return errors.New("symlinked targets are unsupported")
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return errors.New("expected regular file")
	}
	return nil
}

type limited struct {
	buf bytes.Buffer
	max int
}

func (b *limited) Write(v []byte) (int, error) {
	if len(v) > b.max-b.buf.Len() {
		return 0, errors.New("Elyx output limit exceeded")
	}
	return b.buf.Write(v)
}

func (p project) run(ctx context.Context, args ...string) ([]byte, error) {
	return p.capture(ctx, &warningLog{}, args...)
}

// Drain excess stderr so a chatty renderer cannot fail a successful PNG write.
type warningLog struct {
	buf       bytes.Buffer
	truncated bool
}

func (w *warningLog) Write(b []byte) (int, error) {
	n := min(len(b), 8192-w.buf.Len())
	_, _ = w.buf.Write(b[:n])
	w.truncated = w.truncated || n < len(b)
	return len(b), nil
}

type commandError struct {
	phase, command string
	err            error
}

func (e *commandError) Error() string {
	return fmt.Sprintf("elyx %s (%s): %v", e.command, e.phase, e.err)
}
func (e *commandError) Unwrap() error { return e.err }

func (p project) capture(ctx context.Context, stderr *warningLog, args ...string) ([]byte, error) {
	// The request deadline bounds queueing. Start the subprocess budget
	// only after admission so other work cannot consume that budget.
	if ctx.Err() != nil {
		return nil, &commandError{"queue", args[0], ctx.Err()}
	}
	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	case <-ctx.Done():
		return nil, &commandError{"queue", args[0], ctx.Err()}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.bin, args...)
	cmd.Dir = p.root
	cmd.WaitDelay = time.Second
	out := &limited{max: 8 << 20}
	cmd.Stdout, cmd.Stderr = out, stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, &commandError{"execution", args[0], ctx.Err()}
	}
	if err != nil {
		// Elyx returns 1 for findings as well as scan failures.
		if args[0] == "diagnostics" && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 && json.Valid(out.buf.Bytes()) {
			return out.buf.Bytes(), nil
		}
		return nil, fmt.Errorf("elyx %s: %w %s", args[0], err, strings.TrimSpace(stderr.buf.String()))
	}
	return out.buf.Bytes(), nil
}

func (p project) json(ctx context.Context, args ...string) (object, error) {
	var log warningLog
	b, e := p.capture(ctx, &log, args...)
	if e != nil {
		return nil, e
	}
	var data object
	if err := json.Unmarshal(b, &data); err != nil || data == nil {
		return nil, fmt.Errorf("invalid JSON object from elyx %s", args[0])
	}
	if log.buf.Len() > 0 {
		data["cliStderr"] = log.buf.String()
		data["stderrTruncated"] = log.truncated
	}
	return data, nil
}

func (p project) relative(path string) string {
	if rel, e := filepath.Rel(p.root, path); e == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return path
}
