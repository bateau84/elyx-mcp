---
type: Architectural Specification
title: "Search resolved uses and report coverage (ARS-002)"
description: "Specify address matching, relationship extraction and partial results for workspace scans."
tags: [elyx, references, coverage]
external_refs:
  - relation: implemented_by
    path: coverage.go
  - relation: verified_by
    path: main_test.go
    symbol: TestNestedBindings
  - relation: implemented_by
    path: scan.go
  - relation: verified_by
    path: main_test.go
    symbol: TestEdges
  - relation: verified_by
    path: main_test.go
    symbol: TestCLI
  - relation: illustrated_by
    path: testdata/basic/tokens.elyx
    symbol: colors
---

# Search resolved uses and report coverage (ARS-002)

`design_references` requires `address`. The default direction matches incoming destinations. `outgoing` matches sources. Compare exact strings, normally `path#symbol`. The optional `path` restricts the board scanned, even when the destination lives elsewhere.

`design_find` with `query` performs a case-insensitive substring search of resolved names and top-level metadata values. It rejects `overridePath` and `clickThrough` in this mode. Both scans accept `context` and visit addressable nodes in full resolved trees.

## Reference rows

Each row retains the board, source address, target object and contexts. References also carry a relation and destination. Preserve the target because several override paths can share an address.
For `contains`, retain the parent's `target` and the child's `destinationTarget`.
Each includes the file path, source reference and override path. Use these
identities with the board and contexts when traversing a graph. Equal compact
addresses alone do not establish a cycle.

Omitting `overridePath` groups all occurrences as before. An explicit string
matches the source for outgoing requests or the child for incoming containment
requests. The empty string selects a root. An incoming request with this filter
excludes other relations because their destinations are declarations or metadata.
Split token addresses at the final `#` before normalizing the file path.

| Relation | Destination |
| --- | --- |
| `instance_of` | Component file and symbol from `instanceOf` |
| `contains` | Addressable immediate child |
| `uses_token` | Distinct qualified token in resolved token/value pairs outside child and metadata subtrees |
| `rendered_by` | Direct `code.file#export` from the resolved React component, normalized relative to the root when local |
| `implemented_by` | Literal `meta.code` |
| `references_document` | Literal `meta.document` or a selected string field, with its `metadataKey` |

`documentKeys` accepts up to 16 distinct additional top-level metadata keys. Blank keys and `code` are invalid. The default `document` stays enabled. Repeat the same keys for reverse queries and match the whole address including any fragment. Keys, CSS and transitive React dependencies outside this scope cannot be excluded by `partial: false`.

Search and reference responses retain tree stderr for up to eight boards in `treeWarnings` with per-board `stderrTruncated`. `warningsTruncated` signals additional boards with messages. This limit concerns diagnostic text. `partial` concerns reference discovery.

The adapter does not resolve metadata links against peer systems. Importers can include boards that never use the selected token.

## Limits and failures

Scan regular `.elyx` files, skipping symlinks, hidden directories, `node_modules` and `elyx_deps`. Inspect at most 200 files. Omitted or zero `limit` selects 50 rows. Explicit nonzero values must be 1–500.

Return `results`, attempted file count `scanned`, failed paths `failed`, and `truncated` for omitted matches or files. `partial` is true for truncation, a failed path or any `resolutionIssues` entry. Failure of an explicitly selected board or a traversal error fails the request. A successful scan covers only supported edges in the requested context.

## Dependency coverage

Check the same bounded inventory with Elyx editor diagnostics, including
dependencies outside a scoped board. Reserve a place for the selected file
if the inventory fills. The `scanned` count measures tree attempts only.
A full inventory with omitted files adds `inventory-limit`. A scoped search
can therefore be partial even when it returns every selected row.

Report up to 20 editor findings as path and code pairs, then `more-diagnostics`
if needed. Layout overlap lint is excluded. An unavailable or malformed
diagnostics report adds `diagnostics-unavailable`. Preserve positive rows
under partial coverage. Use `design_diagnostics` for the detailed report.

For a single board in a whole-root project, discard findings elsewhere only
when Elyx confirms the board imports none of the affected files transitively.
Otherwise retain the candidate findings as a group. Restricted inclusion rules
or unknown importer coverage can make this conservative. No completeness claim
extends beyond the inventory, supported relationships or current context.

## Conformance

In the basic fixture, expect three incoming matches for `tokens.elyx#colors.accent`. The unrelated importer uses `colors.other`. Limit the component query to one row and check truncation. Add a malformed board and require partial coverage. In the nested fixture, scope the scan to `screen.elyx`. Query `palette.elyx#colors.accent` and `controls.elyx#colors.accent` separately. Expect only the first and second instance respectively, even though both have the same descendant path.

## Specifies

- [Keep design resolution local and compose evidence at the caller](../../architecture/design/ard-001-local-adapter.md)
- [Declare what a review actually covered](../../requirements/obligation-contracts/oc-003-declare-coverage.md)
- [Bound large review responses](../../requirements/quality-scenarios/qs-001-bounded-review.md)
