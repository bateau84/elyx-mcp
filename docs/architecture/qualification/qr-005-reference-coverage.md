---
type: Qualification Report
title: "Reference coverage and unsupported dependencies (QR-005)"
description: "Distinguish an exact link from a CSS consumer, and unsupported questions from incomplete scans."
tags: [elyx, references, coverage, qualification]
external_refs:
  - relation: verified_by
    path: reference_coverage_test.go
    symbol: TestReferenceCoverage
---

# Reference coverage and unsupported dependencies (QR-005)

Run `go test -count=1 -v -run '^TestReferenceCoverage$' .` with Elyx on PATH. Check that the test ran. It creates a real CSS consumer and an explicit `meta.spec` link in a temporary copy of the basic fixture.

## Observations

On Linux with Elyx 1.0.2 the old response to `web/src/index.css#--orange` had no rows and `partial: false`. A caller could not tell from the payload whether CSS consumption was covered. The corrected response distinguishes the following cases.

| Question | Observation | Permitted conclusion |
| --- | --- | --- |
| Does CSS use the variable? | `cssVariableDependencies` is `unsupported` with or without matches | Inspect CSS independently. |
| Is the address an explicit document destination? | One `references_document` row with `spec` enabled, zero with the default keys | The link exists under that selected key. |
| Are there direct matches for an absent Elyx token? | No rows, `uses_token` eligible and `partial: false` | No binding found within scope. |
| Which instances use a shared component with limit one? | One positive row and `partial: true` | More matches may exist. |
| Does a missing board contain the reference? | Tool error | The question remains open. |

The test also verifies that incoming overrides reduce the eligible set to containment while outgoing overrides preserve it. A separate stdio run confirmed matching text and structured payloads for the successful cases and an error for a missing board. These checks do not establish consumer behavior in a live agent session.

## Checks

- [Search resolved uses and report coverage](../spec/ars-002-discovery.md)
- [Compose evidence in Code Mode](../spec/ars-003-composition.md)
