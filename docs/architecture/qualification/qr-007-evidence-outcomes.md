---
type: Qualification Report
title: "Interpret incomplete render and search results (QR-007)"
description: "Reproduce misleading successes from the second YuHaul run and bound the conclusions from each response."
tags: [elyx, qualification, context, inventory]
external_refs:
  - relation: verified_by
    path: render_scope_test.go
    symbol: TestContextEvidence
  - relation: verified_by
    path: render_scope_test.go
    symbol: TestRenderLimits
  - relation: verified_by
    path: render_scope_test.go
    symbol: TestMissingLayout
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestScanExclusions
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestReferenceKeyEvidence
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestTokenVariantEvidence
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestRequestDeadlineKeepsMatches
---

# Interpret incomplete render and search results (QR-007)

Run `go test -race -count=1 -v ./...` on Linux with Git, Node and the Elyx 1.0.2 launcher. Check for skips. These controls exercise MCP through the Go client, plus direct calls with deliberately shortened deadlines. No remote peer or model is needed.

## Render controls

| Change | Expected outcome |
| --- | --- |
| Change the built-in `appearance` axis to `appearence` | The dark swatch becomes light. The tree retains the CLI echo. The render is partial and excludes the typo from effective context. |
| Request light on a pinned dark selection | The assessment reports an override. With a custom language axis, preserve its value as reported and require independent verification. |
| Render a 360 × 740 frame at 2× | The default cap gives 499 × 1024. A 1480 cap is an exact fit. Both reach their cap, only the first exceeds it at the requested scale. Reject explicit zero. |
| Fail only the follow-up tree read | Keep the PNG, expose unavailable layout at the top level and return the error with the working image. |
| Change only imported CSS | Compare with the saved pre-change image. Equal preview bytes give an inconclusive comparison. For revision claims, render separate checkouts. |

## Search controls

- Inspect a visible file and a file under a hidden folder. The inventory records the skipped directory. An explicit direct request can inspect the hidden regular file. Never traverse a symlink.
- Misspell a document key and check unobserved and alternative keys. Repeat using the actual spelling. A missing outgoing source is distinguishable from a source with no matching links.
- Query a dark token variant and its base identity. Only the direct binding has a row. Variant dependency discovery remains unsupported. An empty public export list excludes neither private bindings nor CSS variables.
- Return a known document match, then block a second tree or diagnostics step. Expire the internal budget. Keep the row, mark the scan partial and identify the interrupted stage. Repeat with external cancellation and expect an error. These deterministic cases do not measure production throughput.

## YuHaul check

A local stdio run against YuHaul `d8ec06d9` found 21 direct `rendered_by` edges for `web/src/elyx/DesignApp.tsx#DesignApp` in three scanned files. A misspelled scenario key suggested `scenario` and `spec`. On `proudPhone` the misspelled appearance was unverified and 2× reached the default cap. On `darkState` the light request was overridden. This checks response semantics independently of the later Board corrections.

## Checks

- [Inspect an occurrence through MCP stdio](../spec/ars-001-inspection.md)
- [Search resolved uses and report coverage](../spec/ars-002-discovery.md)
