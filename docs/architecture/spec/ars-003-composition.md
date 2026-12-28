---
type: Architectural Specification
title: "Compose documentation, design and code in Code Mode (ARS-003)"
description: "Specify how an independent caller preserves two design branches while resolving one shared definition."
tags: [elyx, code-mode, trace]
external_refs:
  - relation: verified_by
    path: scripts/codemode.mjs
  - relation: implemented_by
    path: scripts/compose.mjs
    symbol: compose
  - relation: verified_by
    path: scripts/compose.test.mjs
---

# Compose documentation, design and code in Code Mode (ARS-003)

This is a consumer contract for the progress experiment. The caller launches the three servers against one temporary project. A scripted local provider requests one Code Mode execution. No model judgement is under test.

## Join contract

1. Ask `okf.external_references` for `progress.md` with the expected root. Require exactly one illustration of each expected use from that document. This pair is specific to the progress probe.
2. Call `elyx.design_tree` for each use with `instanceOf`, `meta`, `resolvedSize` and `style`. Normalize the returned project prefix and confirm the requested path and source reference. Preserve override, context, component, height, token, resolved value and code address.
3. Validate both design results before contacting code-intel. Reject unexpected descendants, missing token bindings and malformed code addresses. Share one pending `intel.symbol_definition` request per code address within this run. Require a fresh index, no incomplete flag and exactly one matching file and symbol. Require a nonnegative integer row and preserve zero.
4. Return a document with one branch per use. Reject an unexpected occurrence, absent code link, stale or incomplete result, missing definition or ambiguous match. The probe stops on error.

## React projects

Discover the project relation names. A file-level OKF reference may identify a sheet only. Select a declaration separately and carry `code.props` and context. Join `rendered_by` and `implemented_by` independently. Resolve CSS values through their actual stylesheet and theme. Never substitute annotation tokens for production bindings.

When joining reference results, first check `coverage` against the relationship and document keys the question needs. For older servers with no coverage object, verify support separately or leave negative claims unresolved. Check `inventoryScope` and `partial` before excluding a supported direct edge. For known aliases and re-exports, verify the intermediate declarations and match each row to its exact destination and relation. Verify each reverse leg independently, including its source, relationship and expected document. A title match alone cannot close the trace. Keep any verified direct matches when a different branch requires source inspection.

## Conformance and limits

Both branches must survive even when the definition is shared. Expect `screen.elyx#bar` at 5 px and `screen.elyx#secondary` at 7 px, with `controls.elyx#progress` and `progress.js#drawProgress` at row 1. When OpenCode exposes nested calls, check one OKF call, two design calls and one code call.

The generated fixture has one fill and empty overrides. It defines the token in `controls.elyx`. The separate Go fixture defines it in `tokens.elyx`. Do not interchange their expected addresses. Extending this consumer to nested selections requires carrying override and context in the input too.

## Specifies

- [Keep design resolution local and compose evidence at the caller](../../architecture/design/ard-001-local-adapter.md)
- [Keep independent evidence linked to its source](../../requirements/obligation-contracts/oc-002-join-evidence.md)
- [Follow two design uses to one code definition](../../design/scenarios/sc-002-follow-decision.md)
