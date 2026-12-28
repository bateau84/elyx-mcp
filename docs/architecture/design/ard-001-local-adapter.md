---
type: Architectural Design
title: "Keep design resolution local and compose evidence at the caller (ARD-001)"
description: "Separate design resolution, bounded discovery and cross-system verification so each result keeps its provenance."
tags: [elyx, architecture, composition]
external_refs:
  - relation: implemented_by
    path: main.go
  - relation: implemented_by
    path: scan.go
  - relation: implemented_by
    path: tools.go
---

# Keep design resolution local and compose evidence at the caller (ARD-001)

A designer and a developer need different slices of the same design. The adapter resolves a local selection once per request and lets the caller choose what to keep. The proposed design uses a Go stdio process per trusted project and the separately installed Elyx CLI.

## Responsibilities

| Owner | Decision and consequence |
| --- | --- |
| MCP host | Chooses the executable and project at launch. Each tool has a typed input and read-only intent. |
| Elyx CLI | Owns parsing, instance expansion, context resolution, layout, diagnostics and rendering. This avoids maintaining a second design interpreter. |
| Go adapter | Checks direct file inputs, limits child processes, projects fields and scans resolved occurrences. It issues fixed commands without invoking a shell. |
| Caller, such as OpenCode Code Mode | Joins OKF and code-intel results under the caller’s permissions. Neither peer is required for design inspection. |

## Two paths

For a known use, request only the selected tree fields. Keep the occurrence target beside the resolved component and token. The caller can reuse one definition lookup across occurrences in the same run. A pre-joined endpoint would couple the adapter to peer schemas and obscure which peer supplied a fact.

For reverse discovery, expand boards on demand and compare qualified addresses. A fresh scan avoids persistent index invalidation at the cost of repeated work. Project-wide reads can span concurrent edits. Scope the query or repeat it on a stable checkout when consistency matters.

Tree expansion can succeed with missing bindings. Batch editor diagnostics over
the bounded inventory rather than inferring completeness from process exit.
When a scoped query needs to rule out unrelated findings, check the project
scope and ask Elyx for transitive importers in one batch. This adds one CLI
call on a clean scan and at most two further checks for a scoped scan.

## Indirect uses

Elyx supplies the direct token address and the React export named by the frame.
An exported colour can lose its alias expression during resolution. A re-export
can rename the component. Inferring either link from the resolved value or
symbol would conflate unrelated uses. The caller checks declarations in the
same checkout and can send additional exact bindings for one bounded scan.
The adapter preserves those direct destinations and leaves ownership of the
intermediate relationship with the caller.

## React evidence

Read the CLI's native code export separately from authored metadata. Allow explicit top-level document keys so projects need no server-specific naming scheme. Leave CSS and transitive code ownership to the caller. Preserve bounded stderr even on successful renders. Read the selected working layout separately for pixel ratios. Avoid changing the checkout or installing dependencies to inspect Git history. The caller supplies independent trusted environments for a revision comparison.

## Evidence boundaries

Keep the CLI as the only interpreter. A custom context axis can originate in an imported variant, so a local text search cannot validate it. Recognise the built-in appearance and preserve other axes as unverified. A PNG and the subsequent layout read have independent outcomes. Keep a usable PNG if layout fails. A search that exhausts its own budget can likewise keep the rows already collected. An external cancellation still ends the request.

## Failure and trust boundaries

The adapter rejects unsafe direct file paths and limits resource use. Elyx resolves imports and Git revisions with the process’s permissions. Use trusted projects. There is no sandbox, atomic multi-tool snapshot or exhaustive navigation graph. Preserve partial coverage at the point where a reviewer makes a claim.

## Review the decision again if

Repeated scans prevent useful inspection of representative projects, or the CLI stops exposing required occurrence information. Measure those failures before adding a persistent index or a custom parser.

## Addresses

- [Preserve selection across inspection and rendering](../../requirements/obligation-contracts/oc-001-preserve-selection.md)
- [Keep independent evidence linked to its source](../../requirements/obligation-contracts/oc-002-join-evidence.md)
- [Declare what a review actually covered](../../requirements/obligation-contracts/oc-003-declare-coverage.md)
- [Bound large review responses](../../requirements/quality-scenarios/qs-001-bounded-review.md)
- [Distinguish a compact bar from its dialog counterpart](../../design/scenarios/sc-001-select-use.md)
- [Follow two design uses to one code definition](../../design/scenarios/sc-002-follow-decision.md)
- [Review a local edit with a broken neighbouring board](../../design/scenarios/sc-003-review-impact.md)
