---
type: Qualification Report
title: "Discovery after the first review (QR-003)"
description: "Reproduce incomplete searches, follow nested containment in both directions and verify board and token addresses."
tags: [elyx, qualification, coverage, identity]
external_refs:
  - relation: verified_by
    path: discovery_test.go
    symbol: TestResolutionCoverage
  - relation: verified_by
    path: discovery_test.go
    symbol: TestCoverageScope
  - relation: verified_by
    path: discovery_test.go
    symbol: TestRestrictedProjectCoverage
  - relation: verified_by
    path: discovery_test.go
    symbol: TestUnavailableDiagnostics
  - relation: verified_by
    path: discovery_test.go
    symbol: TestInventoryLimit
  - relation: verified_by
    path: discovery_test.go
    symbol: TestContainmentTraversal
  - relation: verified_by
    path: discovery_test.go
    symbol: TestHashInPath
  - relation: verified_by
    path: discovery_test.go
    symbol: TestBoardPoint
---

# Discovery after the first review (QR-003)

**Passed in the local Go suite with Elyx 1.0.2 on 22 December 2026.**
The first review of [PR #1](https://github.com/bateau84/elyx-mcp/pull/1)
identified four gaps at revision `d8742d801f81`. Run
`go test -race -count=1 -v ./...` with Elyx on PATH. Check the output for skips.

## Reproduction and acceptance

| Case | Original observation | Required result after correction |
| --- | --- | --- |
| Missing dependency | Moving the token file yielded zero matches marked complete. | Report partial coverage for both the workspace and its importing screen. Preserve both metadata hits. Repeat with only the token declaration removed. |
| Nested containment | Two containment rows appeared to point to the parent itself. | Follow the first instance to its track and then its bar. Reverse each edge and reopen the selected 5 px bar. |
| Hash in directory name | A checkout named `case#1` returned zero incoming token matches. | Recover all three matches with the same repository-relative token destination. |
| Board point | The README point `12,12` missed the bar. | The corrected board point `0,-8` returns exactly the target selected by `bar`. |

## Controls and limits

A layout overlap still permits a complete empty result. In a default project,
an unrelated broken file affects project coverage while the separate screen
remains complete. Restricting project inclusion to the screen or the imported
component cannot hide the missing token file. An unavailable diagnostic process
returns a coverage issue. A capped inventory retains the selected screen's two
positive token matches and signals partial coverage.

The tests use an in-memory MCP client with the real CLI, except the unavailable
process check which calls the coverage helper directly. The board-point case
covers this fixture and does not establish browser coordinate mapping.

The maintainer separately reported that the revised integration suite passed
before these discovery changes. The report supplied no revision or version
transcript. Code Mode's progress example exercises tree selection and cannot
establish reference completeness on its own.

## Checks

- [Inspect an occurrence](../spec/ars-001-inspection.md)
- [Search resolved uses and report coverage](../spec/ars-002-discovery.md)
