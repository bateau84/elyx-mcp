---
type: Architectural Specification
title: "Inspect an occurrence through MCP stdio (ARS-001)"
description: "Specify inputs, result semantics, errors and execution limits for local design inspection."
tags: [elyx, protocol, inspection]
external_refs:
  - relation: verified_by
    path: main_test.go
    symbol: TestNestedBindings
  - relation: implemented_by
    path: tools.go
  - relation: verified_by
    path: main_test.go
    symbol: TestInput
  - relation: verified_by
    path: main_test.go
    symbol: TestCatalog
  - relation: verified_by
    path: main_test.go
    symbol: TestCLI
  - relation: verified_by
    path: main_test.go
    symbol: TestRevision
---

# Inspect an occurrence through MCP stdio (ARS-001)

Launch `elyx-mcp -root DIR -elyx EXE`. Defaults are the working directory and `elyx` on PATH. Startup requires a directory and resolvable executable. The host exchanges MCP messages on stdio. JSON tools return structured results with a text representation. Rendering uses MCP image content.

## Selection and tools

Use canonical project-relative regular `.elyx` paths without symlinks or a leading dash. For tree and render, `path` selects the file, `ref` selects a use, `overridePath` requires a reference, and `context` maps strings to strings. Carry the same context through related calls.

| Tool | Contract |
| --- | --- |
| `design_find` | Choose exactly one of `ref`, `at` (x,y), `in` (x,y,width,height) or `query`. The first three require a path. Coordinates are board coordinates. Spatial hits may request `clickThrough`. Results can be capped and expose `truncated`. |
| `design_tree` | Use `shallow`, `full` or a nonnegative integer instance budget as a number or decimal string, including zero. A nonempty `fields` list filters each node while retaining existing `target` and `children`. Inspect source identity and override separately from `instanceOf`. |
| `design_tokens` | Supply a file. Optional `name` matches the complete dotted scope and name exactly. A missing match yields an empty token list. |
| `design_diagnostics` | Omit the path for the workspace. `importers: true` requires a file. A valid summary may contain findings even on CLI exit 1. |
| `design_render` | Request a PNG. Optional integer `scale` requests 1–4 pixels per unit (default 1). The independent long-side cap can reduce this. Raising only the cap cannot enlarge an image. Omitted or zero `maxSize` means 1024, otherwise use 1–2048. With `base`, return comparison text, the Git image, then the working image. Equality concerns encoded bytes. |

## Execution and compatibility

The adapter allows two simultaneous CLI invocations, each with a 15-second execution budget starting after slot acquisition. The overall deadline bounds slot wait. Timeout errors distinguish queue and execution. It limits stdout to 8 MiB and stderr to 8 KiB per invocation. Render and JSON requests each have a one-minute context. A CLI error, missing required tree or summary, malformed JSON or unreadable PNG header fails the request. A failed baseline yields no comparison.

Elyx 1.0.2 is the tested baseline. Recheck selection identity, CLI output shapes, diagnostic exit handling and PNG order before claiming compatibility with another release.

## Render evidence

A single image is followed by a JSON text block. With `base` the JSON text comes first, then the Git preview and working PNG. The same report is available as structured content. `working` and optional `basePreview` each contain PNG `width` and `height`, `cliStderr` (untrusted diagnostic text) and `stderrTruncated`. Drain stderr beyond the first 8192 bytes. Direct JSON tools expose those stderr fields when present. Diagnostics and renderer warnings answer separate questions.

The report preserves `requestedScale` and `requestedContext`. Each image carries `warningScope: "file"`. Elyx 1.0.2 can report unrelated declarations. Isolate a declaration to attribute a warning. A clean render can still clip. For a selected working occurrence, `working.effectiveContext` comes from the accompanying tree when available. Inspect differences from the request, including pinned axes. This second read assumes a stable checkout.

For a working `ref`, a second tree read supplies positive `resolvedSize` dimensions and `outputToLayoutRatio` with deprecated alias `pixelsPerLayoutUnit` (pixel width and height divided by their respective layout dimensions). These ratios include rounding and possible overflow. `scaleVerified: false` accompanies the ratios even when they happen to agree. Whole boards, missing sizes and historical previews have no inferred ratios. A failed layout lookup records `layoutError` and preserves the PNG.

`base` adds `revisionEquivalence: "unverified"`, `comparisonScope`, `dependenciesVerified: false` and `identicalPreviewBytes`. External sources may come from the current checkout in both images. Validate a revision claim with independent renders in separate trusted checkouts.

## Conformance

Exercise the catalog, invalid paths, a projected bar and a changed Git fixture. Expect six read-only tools, retained target identity and images of 5 then 6 px. Resume a nested selection from the reference scan. Check the parent and override path together, compare heights across bounds, tree and PNG, and require an error for a missing descendant. In the basic fixture, the board point `0,-8` must resolve to the same target as `screen.elyx#bar`.

## Specifies

- [Keep design resolution local and compose evidence at the caller](../../architecture/design/ard-001-local-adapter.md)
- [Preserve selection across inspection and rendering](../../requirements/obligation-contracts/oc-001-preserve-selection.md)
- [Declare what a review actually covered](../../requirements/obligation-contracts/oc-003-declare-coverage.md)
