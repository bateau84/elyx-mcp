# elyx-mcp

A read-only Go MCP server for inspecting a local Elyx project over stdio.
Use it from Code Mode to follow an OKF reference to a specific design occurrence,
inspect its resolved tokens and overrides, then look up its code symbol in code-intel.

## Product and architecture

Start with the [draft anchor](docs/anchors/design-traceability.md) or browse the
[OKF index](docs/index.md). Follow the [developer journey](docs/design/scenarios/sc-002-follow-decision.md)
to the [Code Mode contract](docs/architecture/spec/ars-003-composition.md)
and [reported live result](docs/architecture/qualification/qr-001-live-composition.md).
See [qualification cases](docs/architecture/qualification/qr-002-boundaries.md) for nested selections, token collisions and degraded responses.

From the repository root, run `okf-mcp --validate --path docs --require-profile`
to check document structure and typed relationships. External references use
repository-relative paths. Check them against the same checkout as the design.

## Run

Build with Go 1.26 and install the Elyx CLI separately (tested with 1.0.2).
Configure the MCP client to launch the following command, using absolute paths.

```sh
go build -o /tmp/elyx-mcp .
/tmp/elyx-mcp -root /path/to/project -elyx /path/to/elyx
```

The defaults are the current directory and `elyx` on PATH. The process waits
for MCP messages on stdin. Use a trusted workspace and executable. Direct paths
must be canonical project-relative regular .elyx files without symlinks. The CLI
resolves imports itself and runs with your permissions. The root is not a sandbox.

## Tools

Try these arguments with `-root testdata/basic`.

| Tool | Example | Result |
| --- | --- | --- |
| `design_find` | `{"path":"screen.elyx","at":"0,-8"}` | Board hit. Alternatively use `in` for a rectangle, `ref` for bounds or `query` for name and metadata search. |
| `design_tree` | `{"path":"screen.elyx","ref":"bar","fields":["instanceOf","meta","resolvedSize","style"]}` | Resolved layer with occurrence identity and selected properties |
| `design_tokens` | `{"path":"tokens.elyx","name":"colors.accent"}` | Matching public token. Omit the name for all exports. |
| `design_references` | `{"address":"tokens.elyx#colors.accent"}` | Incoming matches. Use `direction:"outgoing"` to follow an occurrence. |
| `design_diagnostics` | `{"path":"tokens.elyx","importers":true}` | CLI findings and candidate importers. Use `{}` for project diagnostics. |
| `design_render` | `{"path":"screen.elyx","ref":"bar"}` | PNG. Add `base:"HEAD"` in a Git project for an unverified Git preview and working image. |

Elyx supplies layout, hit testing, token values, diagnostics and rendering.
Go adds field selection, metadata search and reference traversal. Retain
`target.filePath`, `target.sourceRef` and `target.overridePath` together.
A `path#symbol` address can group multiple overrides. Pass `overridePath` with
`ref` to select a specific one. Use the same `context` map for related calls.

For a `contains` edge, `target` identifies the parent and `destinationTarget`
identifies the child. Their compact addresses can be identical. To follow a
child, pass its address and `overridePath` to an outgoing reference query.
Use an empty string for the root or omit the field to group all overrides.
Incoming queries with an explicit override path select containment only.

Reference scans follow containment, component instances, resolved token bindings
and explicit `meta.code` and `meta.document` links. Verify links in the owning
system before relying on them. The server cannot infer runtime DOM targets,
navigation behavior or impact across every context. PNG equality only compares bytes.

Search and references resolve files afresh. Scope with `path` for larger projects.
Workspace scans skip hidden directories, node_modules, elyx_deps and symlinks.
They inspect up to 200 files and return up to 50 matches by default (maximum 500).
Check relationship support and `partial` before concluding that a reference is absent. Inspect `failed`,
`truncated` and `resolutionIssues` for the reason. Even a scoped search checks
editor diagnostics across a bounded inventory because a dependency can fail
outside the selected file. See the [coverage contract](docs/architecture/spec/ars-002-discovery.md)
and [regression cases](docs/architecture/qualification/qr-003-discovery.md).
Two CLI calls can run concurrently. Each has 15 seconds after admission and
8 MiB of stdout. The one-minute request deadline includes queueing.
Inspect `failureDetails` alongside `failed`. Keep scratch boards outside the
project. Git ignore rules do not exclude them from scans. Read the attempted
files and skipped locations in `inventoryScope`. When `interruption` reports
a request deadline, preserve matches already found and narrow the next query.
The MCP handshake identifies the running build when Go embeds its revision.

## Interpret a reference result

Use `design_references` for direct React consumers. Convert an in-root absolute
`code.file` to the exact project-relative path and append `#Export`.
`design_find` searches names and metadata. It cannot establish consumer coverage.
For empty results check `addressHint`, `coverage.caseVariant`,
`coverage.addressFile` and `metadataIssues`. A regular file can still lack
the requested symbol. Check `inventoryScope.exclusionWarning` and
`inventoryScope.unattemptedPaths` for places the search did not reach.
Read `coverage` on each successful `design_references` response. Check that
`relations` includes the intended edge and `documentKeys` includes any required
metadata key. Only then can an empty result with `partial: false` exclude a
match within the selected boards and context. Preserve positive matches on
partial scans. A tool error leaves the question open. Check unobserved keys
and other metadata names before deciding a document has no links. The server
tracks direct token identities. A contextual replacement can supply a colour
without being listed as a direct dependency. Token export excludes private
bindings and CSS variables.

**Aliases and re-exports.** Check the source for indirect paths even if the
query found a direct user. Elyx reports a button's binding to `brand.main`
but cannot tell which base token supplied that alias. To search both direct
addresses after checking that link, use one incoming query.

```json
{"address":"base.elyx#colors.accent","additionalBindings":["brand.elyx#brand.main"]}
```

For a React re-export the equivalent input is
`{"address":"Preview.tsx#Preview","additionalBindings":["index.ts#Widget"]}`.
The extra rows have `additionalBinding: true` and keep their real destination.
`coverage.primaryMatched` indicates whether the response has a row for the
primary address. Neither a matching colour nor a matching export name proves
a dependency. See [the direct binding checks](docs/architecture/qualification/qr-008-direct-bindings.md).

For example, `web/src/index.css#--orange` can match an explicit document link.
Neither that link nor an empty response tells you which elements use the CSS
variable. `coverage.cssVariableDependencies` and
`coverage.transitiveReactDependencies` both report `unsupported`. Inspect the
stylesheet, active theme and implementation for those dependencies. See the
[coverage experiment](docs/architecture/qualification/qr-005-reference-coverage.md).

## Inspect React without losing evidence

Use the repository root when code and design live in different subdirectories. Only inspect trusted projects. Rendering and tree expansion can execute project code. Install project dependencies and check the npm launcher with Node on PATH. A bare native executable can pass `elyx -V` while missing the props analyzer. Try `elyx code preview Preview.tsx#Preview --prop scenario=morning` inside `testdata/react`. Check actual rendered content as well as prop analysis.

For a server rooted at `testdata/react` try these inputs.

- `design_tree` — `{"path":"board.elyx","ref":"morning","fields":["code","meta","resolvedSize"]}`. Inspect the direct export and props even when `instanceOf` is null.
- `design_references` — `{"address":"board.elyx#morning","direction":"outgoing","documentKeys":["spec","scenario"]}`. Distinguish `rendered_by` from `implemented_by`. Repeat incoming lookups with the same keys. Verify metadata in its owning system. CSS variables and transitive React calls require source inspection.
- `design_render` — `{"path":"board.elyx","ref":"morning","maxSize":1600}`. Inspect `working.cliStderr` and `stderrTruncated` even after clean diagnostics. The default 1024 px cap can shrink the 1280 × 1600 frame. Check the returned dimensions before judging detail. The maximum is 2048.

**Git previews do not isolate dependencies.** A CSS-only edit can produce identical preview bytes even when the application changed. Use separate trusted checkouts with matching toolchains and each revision's dependencies. Render each independently without `base`. See the [React qualification](docs/architecture/qualification/qr-004-react.md).

## Interpret a render

For a closer look, try `{"path":"screen.elyx","ref":"bar","scale":2,"maxSize":1024}`.
The basic bar renders at 600 × 10. Raising the cap alone cannot enlarge it.
Check `working.sizeLimitReached` and actual dimensions. Both an exact fit and
a reduced image can reach the cap. Shadows can shrink the output even with
`working.layoutExceedsCap: false`. A 360 × 740 layout
at 2× exceeds the default cap. Pass `maxSize: 1600` for a plain phone frame.
Explicit zero is invalid. Check `partial` and `layoutStatus` before using the
layout. Compare `requestedContext` with the built-in `appearance` in
`working.effectiveContext`. A pinned declaration can win. A misspelling such
as `appearence` can survive in `working.reportedContext`. Verify each
`contextAssessment.unverifiedAxes` entry against a known visual control.
Identical Git previews give an inconclusive comparison. See
[the qualification](docs/architecture/qualification/qr-007-evidence-outcomes.md).
Warnings can originate elsewhere in the file. Neither the absence of warnings
nor preview equality establishes visual correctness. See the
[qualification cases](docs/architecture/qualification/qr-006-render-scope.md).

## Verify

```sh
go test -race -count=1 -v ./...
go vet ./...
bun test scripts/compose.test.mjs
```

CLI tests skip when `elyx` is missing from PATH. The revision test also needs Git.
For the optional Code Mode experiment, put `opencode`, `okf-mcp` and
`code-intel-mcp` on PATH. From this checkout on Linux x64, run the following
with Bash and Bun to use an isolated Elyx install.

```sh
bash -e <<'EOF'
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
go build -o "$work/elyx-mcp" .
(
  cd "$work"
  echo '{"private":true}' > package.json
  bun add --ignore-scripts @elyx-design/cli@1.0.2
)
export PATH="$work:$work/node_modules/@elyx-design/cli-linux-x64/bin:$PATH"
elyx -V
go test -count=1 -v ./...
bun test scripts/compose.test.mjs
bun scripts/codemode.mjs --missing-code
bun scripts/codemode.mjs
EOF
```

The Bun tests use controlled replies and need no running servers.
The `--missing-code` run omits the implementation link and expects the join to
stop before calling code-intel. The normal run verifies the complete trace.
The script starts OpenCode with a temporary home and a scripted loopback provider.
It expects two OKF references, two resolved occurrences (5 and 7 px), one shared
accent token and one shared code definition. No model account is needed.
Override binary locations with `OPENCODE_BIN`, `OKF_MCP_BIN`, `CODE_INTEL_MCP_BIN`,
`ELYX_BIN` and `ELYX_MCP_BIN`.

## License

[Apache-2.0](LICENSE) covers this independent adapter. The Elyx CLI is a
separate dependency distributed under its own terms.
