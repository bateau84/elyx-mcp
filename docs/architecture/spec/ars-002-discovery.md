---
type: Architectural Specification
title: "Search resolved uses and report coverage (ARS-002)"
description: "Specify address matching, relationship extraction and partial results for workspace scans."
tags: [elyx, references, coverage]
external_refs:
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

| Relation | Destination |
| --- | --- |
| `instance_of` | Component file and symbol from `instanceOf` |
| `contains` | Addressable immediate child |
| `uses_token` | Distinct qualified token in resolved token/value pairs outside child and metadata subtrees |
| `implemented_by` | Literal `meta.code` |
| `references_document` | Literal `meta.document` |

The adapter does not resolve metadata links against peer systems. Importers can include boards that never use the selected token.

## Limits and failures

Scan regular `.elyx` files, skipping symlinks, hidden directories, `node_modules` and `elyx_deps`. Inspect at most 200 files. Omitted or zero `limit` selects 50 rows. Explicit nonzero values must be 1–500.

Return `results`, attempted file count `scanned`, failed paths `failed`, and `truncated` for omitted matches or files. `partial` is true for truncation or any failed path. Failure of an explicitly selected board or a traversal error fails the request. A successful scan covers only supported edges in the requested context.

## Conformance

In the basic fixture, expect three incoming matches for `tokens.elyx#colors.accent`. The unrelated importer uses `colors.other`. Limit the component query to one row and check truncation. Add a malformed board and require partial coverage. In the nested fixture, scope the scan to `screen.elyx`. Query `palette.elyx#colors.accent` and `controls.elyx#colors.accent` separately. Expect only the first and second instance respectively, even though both have the same descendant path.

## Specifies

- [Keep design resolution local and compose evidence at the caller](../../architecture/design/ard-001-local-adapter.md)
- [Declare what a review actually covered](../../requirements/obligation-contracts/oc-003-declare-coverage.md)
- [Bound large review responses](../../requirements/quality-scenarios/qs-001-bounded-review.md)
