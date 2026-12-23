---
type: Qualification Report
title: "React references, renderer warnings and revision evidence (QR-004)"
description: "Distinguish a live export from a declaration, a warning from an error, and a preview from an isolated render."
tags: [elyx, qualification, react]
external_refs:
  - relation: verified_by
    path: react_test.go
    symbol: TestReactReferences
  - relation: verified_by
    path: react_test.go
    symbol: TestReactPreview
  - relation: verified_by
    path: react_test.go
    symbol: TestWarningLimit
  - relation: illustrated_by
    path: testdata/react/board.elyx
    symbol: morning
---

# React references, renderer warnings and revision evidence (QR-004)

Run `go test -v -count=1 -run 'React|Warning' ./...` with Git and the packaged Elyx launcher on PATH. Check for skipped tests. The fixture's product and document addresses are deliberately unverified declarations.

## Expected observations

- Follow `morning` to `Preview.tsx#Preview` and the distinct declared `Board.tsx#Board`. Request `spec` and `scenario` to retain the exact fragment and scenario alongside `document`. Omit the keys and verify that a reverse scenario lookup loses the match. No unrelated metadata should become an edge.
- Inspect the 1280 × 1600 selection at the default limit. Expect a 1024 px image height and a vertical ratio of 0.64. With Elyx 1.0.2 the fixture's variable family shorthand triggers stderr even on success. Verify both image reports. A separate overflow test checks that clipping stderr keeps its prefix and signals truncation.
- Capture the initial PNG before editing only the stylesheet. Require a different working image and unverified dependency coverage regardless of whether the CLI isolates the Git preview. Compare preview byte equality with the two actual payloads.

## Observed scope

On Linux with Elyx 1.0.2, a separate stdio experiment used the Board declarations from [YuHaul #62](https://github.com/bateau84/YuHaul/pull/62) at `6454706a15ab` with a substitute React export. All 21 occurrences pointed to the wrapper. The Christmas selection exposed four links with the two additional keys. A CSS-only change yielded identical Git preview and working images, while a detached baseline worktree differed by 131 pixels. The working render retained the CSS warning and reported 820 × 1024 pixels. These observations do not establish full YuHaul fidelity or peer symbol resolution.

## Checks

- [Inspect an occurrence](../spec/ars-001-inspection.md)
- [Search resolved uses](../spec/ars-002-discovery.md)
- [Compose evidence](../spec/ars-003-composition.md)
