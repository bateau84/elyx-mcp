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
| `design_render` | `{"path":"screen.elyx","ref":"bar"}` | PNG. Add `base:"HEAD"` in a Git project for base and working images plus a byte equality check. |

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
Check `partial` before concluding that a reference is absent. Inspect `failed`,
`truncated` and `resolutionIssues` for the reason. Even a scoped search checks
editor diagnostics across a bounded inventory because a dependency can fail
outside the selected file. See the [coverage contract](docs/architecture/spec/ars-002-discovery.md)
and [regression cases](docs/architecture/qualification/qr-003-discovery.md).
Each CLI invocation has a 15-second deadline and 8 MiB stdout limit. Up to two
run concurrently. JSON tools have a one-minute overall deadline.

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
