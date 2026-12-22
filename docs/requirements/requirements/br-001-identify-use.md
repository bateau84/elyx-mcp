---
type: Behavioral Requirement
title: "Identify the intended occurrence (BR-001)"
description: "Recover the selected occurrence and its resolved properties even when several uses share a component."
tags: [elyx, selection, occurrences]
external_refs:
  - relation: illustrated_by
    path: testdata/basic/screen.elyx
    symbol: bar
---

# Identify the intended occurrence (BR-001)

A designer must be able to inspect the use they selected in a specific design context.

## Acceptance

- A known reference or board hit leads to an addressable result. If several layers match, the caller can inspect candidates before choosing.
- The result distinguishes the selected use from its component and preserves any nested override path. The caller can request only the properties needed for the decision.
- Switching between two instances of the same component preserves each local value. A missing target cannot silently select a different use.

## Verify

Select the compact bar by board position and by reference. Compare the selected identities, then inspect the second bar. Expect heights of 5 and 7 px and the same component. Repeat with an invalid reference and check that no unrelated layer is offered as a match.

## Derived from

- [Trace a design choice to its use in code](../../anchors/design-traceability.md)
