---
type: Qualification Report
title: "Two live design lookups shared one definition (QR-001)"
description: "Record the maintainer-reported Code Mode result and distinguish it from remaining qualification work."
tags: [elyx, evidence, integration]
external_refs:
  - relation: verified_by
    path: scripts/codemode.mjs
---

# Two live design lookups shared one definition (QR-001)

**Passed for the supplied progress example on 22 December 2026.** The maintainer supplied the terminal result after receiving the worktree instructions for PR #1. The transcript contains no checkout SHA or binary versions. This is a reported run, without independent revision attestation.

## Observed

The nested call list contained one `okf.external_references`, two `elyx.design_tree` and one `intel.symbol_definition`. The script printed its final PASS line. The document was `progress.md`.

| Occurrence | Height | Override | Context |
| --- | --- | --- | --- |
| `screen.elyx#bar` | 5 px | empty | `{}` |
| `screen.elyx#secondary` | 7 px | empty | `{}` |

Both branches returned `controls.elyx#progress`, `controls.elyx#colors.accent` with `rgb(96 66 205 / 1)` and `progress.js#drawProgress` at zero-based row 1.

## Interpretation and reproduction

This establishes that the live peers could exchange the selected evidence through the Go adapter in this case. The scripted provider removes model choice from the experiment. The earlier run with simulated peers is separate evidence.

Build the adapter, make the three MCP executables, Elyx and OpenCode available on PATH and run `bun scripts/codemode.mjs` from the checkout. Capture the revision and tool versions on subsequent runs.

The transcript does not establish the result of the Go suite, nested overrides, stale or ambiguous definitions, browser parity or the usability of the three design journeys.

## Checks

- [Compose documentation, design and code in Code Mode](../../architecture/spec/ars-003-composition.md)
