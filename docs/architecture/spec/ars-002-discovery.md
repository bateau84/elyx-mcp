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

## Known aliases and re-exports

An incoming query without `overridePath` can pass up to 16
`additionalBindings`. With this option the primary and extra addresses must
all have project-relative `file#symbol` form. Reject a dot in place of the
file, control characters and leading or trailing whitespace in either part.
Preserve spaces within names. Remove repeats and the primary
address from the extras. Echo the effective list as `coverage.additionalBindings`
when nonempty. Extra addresses match only `uses_token` and `rendered_by`.
These rows retain their actual `destination` and add `additionalBinding: true`.
All rows share the same order, limit, contexts, scan and request deadline.

The caller establishes each alias or re-export from source. A claim about a base
token cannot rely on a matching colour. An export name cannot establish that an
index module re-exports the implementation. See QR-008.

## Relationship coverage

Every successful `design_references` result includes a `coverage` object. An incoming query with one direct binding and no other observed keys includes these fields.

```json
{
  "addressMatching": "exact",
  "addressForm": "file#symbol",
  "primaryMatched": true,
  "tokenAliasDependencies": "unsupported",
  "reactReExportDependencies": "unsupported",
  "destinationsVerified": false,
  "relations": ["contains", "instance_of", "uses_token", "rendered_by", "implemented_by", "references_document"],
  "documentKeys": ["document"],
  "unobservedDocumentKeys": [],
  "otherMetadataKeys": [],
  "otherMetadataKeysTruncated": false,
  "tokenVariantDependencies": "unsupported",
  "cssVariableDependencies": "unsupported",
  "transitiveReactDependencies": "unsupported"
}
```

`relations` names the eligible edge types regardless of match count. `documentKeys` lists the effective deduplicated keys, including the default. Incoming queries with an explicit `overridePath` return only `contains` and an empty key list. Outgoing override filters still allow all six relations.

A token binding keeps its direct identity even when a contextual variant supplies the resolved value. A reverse search for the replacement token can therefore be empty. The unsupported capabilities remain unsupported on both complete and partial scans. The caller selects the relevant capability based on the question. File extensions cannot identify the intended relationship. A literal `meta.spec` pointing to `web/src/index.css#--orange` remains discoverable with `documentKeys: ["spec"]`. It says nothing about CSS consumers.

`addressForm` describes the shape of the address, either `file#symbol` or
`literal`. `primaryMatched` means a returned row matches the main address in
the requested direction. Check the row's relation. A partial response may
omit other hits. Outgoing `sourceObserved` distinguishes a selected source with
no edges from an unseen source.

On an incoming query without a primary hit, `caseVariant` can suggest the first
observed case-only alternative among component, code or token destinations.
This suggestion supplies no result row. For an unmatched incoming
`file#symbol` query with time remaining, `addressFile` checks the path within
the project. It reports `missing`, `regular` or `unverified` for other outcomes
such as unreadable paths or a symlink at the file itself. A regular file with
a missing symbol and one with an unused symbol still look alike. Verify
declarations separately.

The server reports unobserved additional document keys and up to 20 other string metadata keys encountered, without treating those as links. A key hint invites a retry. A misspelling and a genuinely absent key can look alike. Query-mode find lists its searched fields and directs code consumer questions to `design_references`. Row contexts reflect CLI reports only.

## Limits and failures

Scan regular `.elyx` files, skipping symlinks, hidden directories, `node_modules` and `elyx_deps`. Inspect at most 200 files. Omitted or zero `limit` selects 50 rows. Explicit nonzero values must be 1–500.

Return `results`, attempted file count `scanned`, failed paths `failed`, and `truncated` for omitted matches or files. `partial` is true for truncation, a failed path or any `resolutionIssues` entry. An unverified context axis also makes a scan partial. Preserve any rows and attach the first such `contextAssessment` with its board, including on empty results. If no tree succeeds, mark any requested axes unverified and the scan partial. In that case the assessment omits the board. Outside the internal scan deadline, failure of an explicitly selected board or a traversal error fails the request. A successful scan covers only supported edges in the requested context.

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

## Scope and diagnostic evidence

Both scans report `inventoryScope` with `path` (empty for all boards), `maxFiles` and `gitignoreApplied: false`. The scope lists `scannedPaths` attempted in order, `exclusionRules`, and up to 20 observed `exclusions` as paths and reasons, with `exclusionsTruncated` on overflow. A skipped directory identifies a boundary. Its contents are unknown. A workspace scan with exclusions returns `exclusionWarning` even when `partial` is false. Exclusions define inventory scope. A direct board query selects one file even when its parent directory was skipped. No scan follows symlinks. When inspection stops early, `unattemptedPaths` lists known selected boards left untried within the inventory cap. An interrupted tree attempt appears in `scannedPaths` and `interruption`. Git-ignored files can still be imported. Keep experiments outside the scan root or use a specific board and acknowledge the narrower scope.

Workspace tree failures preserve the `failed` paths and add one `failureDetails` entry per path. Timeout entries identify the phase. Other tree errors include up to 256 characters of untrusted diagnostic text for the first eight failures. Keep the start and end of long diagnostics so a trailing parse location survives. An internal request deadline returns collected rows with `partial: true` and `interruption` naming the stage (inventory, tree or diagnostics), path and phase when known. An interrupted attempt is distinct from a failed board. External cancellation and caller deadlines still terminate the call.

For references, `addressHint` flags unmatched literal inputs unsuitable for project-relative file and symbol lookup, or an unobserved outgoing source. A missing file without a case suggestion gets a path hint. An unused symbol in a regular file gets no format hint. A matching file-only document keeps its literal address without a hint. Never rewrite a literal metadata edge or guess a basename. A non-string or empty selected metadata value, or a malformed code address, sets `partial` and adds a source, key and reason to `metadataIssues` (20 samples, then `metadataIssuesTruncated`). A nonempty malformed code string remains visible as declared. Incoming containment-only queries ignore metadata. No successful lookup verifies a file, symbol or anchor in another system.

## Conformance

In the basic fixture, expect three incoming matches for `tokens.elyx#colors.accent`. The unrelated importer uses `colors.other`. Limit the component query to one row and check truncation. Add a malformed board and require partial coverage. In the nested fixture, scope the scan to `screen.elyx`. Query `palette.elyx#colors.accent` and `controls.elyx#colors.accent` separately. Expect only the first and second instance respectively, even though both have the same descendant path.

## Specifies

- [Keep design resolution local and compose evidence at the caller](../../architecture/design/ard-001-local-adapter.md)
- [Declare what a review actually covered](../../requirements/obligation-contracts/oc-003-declare-coverage.md)
- [Bound large review responses](../../requirements/quality-scenarios/qs-001-bounded-review.md)
