---
type: Obligation Contract
title: "Declare what a review actually covered (OC-003)"
description: "Keep findings, search limits and unavailable evidence distinguishable in review."
tags: [elyx, coverage, failure]
---

# Declare what a review actually covered (OC-003)

The inspection service and the reviewer share responsibility for interpreting a search over a declared scope.

## Exchange

The reviewer supplies the intended board or project, context and subject. The service returns candidates together with available coverage information. The reviewer keeps the scope and any limitations attached when summarizing impact.

## Failure and invariant

- A failed query leaves the question open.
- An unresolved import or missing declaration that could hide a match makes the answer incomplete even when the board opens.
- A partial result can establish a positive match. It cannot establish absence.
- A successful empty result excludes matches only within the searched scope and supported relationships.
- A missing comparison image leaves the comparison unresolved. A diagnostic finding can be valid evidence even when the design is invalid.

- Disclose clipped stderr and the size of each returned PNG. A successful image may still omit unsupported styling.
- A Git preview cannot certify that external code and CSS came from the requested revision. Equality of preview bytes alone leaves application impact unresolved.

## Verify

Contrast a valid empty query with a capped query, a malformed neighbouring file and a missing revision. The reviewer must be able to distinguish all four outcomes and choose whether to narrow, repair or retry.

## Refines

- [Review a change with its limitations visible](../../requirements/requirements/br-003-review-change.md)
- [Trace shared decisions across documents, design and code](../../requirements/requirements/br-002-trace-sources.md)
