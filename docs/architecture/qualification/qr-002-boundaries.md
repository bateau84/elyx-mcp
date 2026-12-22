---
type: Qualification Report
title: "Nested selections, token identity and incomplete joins (QR-002)"
description: "Separate real Elyx inspection evidence from controlled peer failures and the OpenCode missing-metadata run."
tags: [elyx, overrides, tokens, code-mode, qualification]
external_refs:
  - relation: verified_by
    path: main_test.go
    symbol: TestNestedBindings
  - relation: illustrated_by
    path: testdata/nested/screen.elyx
    symbol: first
  - relation: illustrated_by
    path: testdata/nested/screen.elyx
    symbol: second
  - relation: verified_by
    path: scripts/compose.test.mjs
  - relation: verified_by
    path: scripts/codemode.mjs
---

# Nested selections, token identity and incomplete joins (QR-002)

**Passed for the cases below on 22 December 2026.** The Go server preserved
nested identity. The Code Mode consumer needed corrections to reject incomplete
evidence. This report covers the revised consumer.

## Two nested bars with the same token name

With Elyx 1.0.2, the Go test queried each token address on the same board.
Each query returned exactly one complete match. Both targets had the same
override path, `/C.track/C.bar`. Resuming from the returned parent reference
and path gave the following results.

| Parent on screen.elyx | Token origin | Resolved colour | Bounds, tree and PNG height |
| --- | --- | --- | --- |
| first | `palette.elyx#colors.accent` | red | 5 px |
| second | `controls.elyx#colors.accent` | purple | 7 px |

The first instance overrides both properties. The second inherits them.
The projected tree retained the selected target and matched the token export.
Both tree and render rejected a missing descendant. This exercises reference
selection through an in-memory MCP client, without testing pointer hit selection.

## Degraded joins

The original consumer could return an incomplete pair, accept an unexpected
descendant or return a definition without a row. It could start a code lookup
before the other design was validated. The revised consumer validates the pair
before requesting definitions and rejects a failed join as a whole.

Bun 1.4.5 ran the same composition function with controlled peer responses.
All 19 cases passed. One positive case accepted row zero and reused one lookup.
The other 18 rejected missing, duplicate or misdirected references, invalid
design evidence, stale or partial indexes, absent or ambiguous matches,
an invalid row or peer failure.

## OpenCode check and limits

OpenCode 2.6.3 ran with OKF-MCP v1.4.2, the Go server and real Elyx.
Removing the code declaration from the shared component produced one OKF call,
two completed tree calls and zero code calls. The positive control used a
simulated code-intel response and produced two branches with one lookup.
The earlier all-live run predates these consumer changes. No live index was
forced into a stale or ambiguous state.

## Reproduce

With Elyx on PATH, run `go test -race -count=1 -v ./...` and check that
`TestNestedBindings` ran. Run `bun test scripts/compose.test.mjs` for controlled
responses. With the MCP binaries and OpenCode on PATH, run
`bun scripts/codemode.mjs --missing-code` and `bun scripts/codemode.mjs`.

## Checks

- [Inspect an occurrence](../spec/ars-001-inspection.md)
- [Search resolved uses](../spec/ars-002-discovery.md)
- [Compose independent evidence](../spec/ars-003-composition.md)
