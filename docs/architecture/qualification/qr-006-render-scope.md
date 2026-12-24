---
type: Qualification Report
title: "Render scope and scan diagnostics (QR-006)"
description: "Check what a PNG, a literal reference and a timed-out query can establish."
tags: [elyx, qualification, coverage, render]
external_refs:
  - relation: verified_by
    path: evidence_test.go
    symbol: TestRenderEvidence
  - relation: verified_by
    path: evidence_test.go
    symbol: TestPaintOverflow
  - relation: verified_by
    path: evidence_test.go
    symbol: TestScanEvidence
  - relation: verified_by
    path: evidence_test.go
    symbol: TestFailureEvidence
  - relation: verified_by
    path: react_test.go
    symbol: TestReactPreview
---

# Render scope and scan diagnostics (QR-006)

Run `go test -count=1 -v -run 'Evidence|PaintOverflow|ReactPreview|ExecutionDeadline' ./...` with Git, Node and the packaged Elyx 1.0.2 launcher on PATH. A skipped case leaves the corresponding claim open. The fixtures reduce the YuHaul Board investigation to local inputs.

## Render checks

| Change | Expected evidence |
| --- | --- |
| Request scale 2 for the basic bar | 600 × 10 with a 1024 cap and 100 × 2 with a 100 cap. Reject 0, negative and above 4. |
| Pin dark and request light | Keep both values. The selected working tree reports dark. |
| Extend paint 400 units beyond each edge | The 200 × 100 layout produces a 1000 × 900 PNG. Ratios 5 and 9 cannot prove a scale. |
| Change only imported CSS | The current image differs from the saved initial render. Report preview byte equality accurately and leave revision equivalence unverified. |

To check warning attribution, put an unsupported CSS declaration in one component and render its neighbour. Repeat with the component removed. Compare stderr separately from pixels. The same PNG can have different warnings. Check text clipping against the application even when both reports are quiet.

## Discovery checks

- Check 0 and 1000000 as both JSON numbers and decimal strings for depth. For a direct code export, use its project-relative file and exact export. A file alone, an absolute path and a leading ./ produce a hint. Preserve literal document matches.
- Place malformed code and numeric scenario metadata on a Git-ignored board. Keep the literal code row, report both issues and mark the search partial. A scoped search still checks candidate dependencies.
- Use an unavailable executable to exercise per-board failure details. Occupy all worker slots and expire the caller to exercise queue cancellation. This does not measure throughput under production load.

## Checks

- [Inspect an occurrence through MCP stdio](../spec/ars-001-inspection.md)
- [Search resolved uses and report coverage](../spec/ars-002-discovery.md)
