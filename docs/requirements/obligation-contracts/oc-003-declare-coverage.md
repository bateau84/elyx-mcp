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
- Each successful reference query identifies the direct relations and document keys it considered. A complete, empty search only excludes those matches in the selected scope.
- Declare the limits of token alias, variant, CSS, React re-export and transitive dependency discovery on positive and empty results. Preserve literal metadata matches separately. A caller-supplied second binding cannot establish an edge to the first.
- A syntactically valid address can still be wrong. Distinguish a missing file from an unmatched symbol in a regular file. A spelling observed in another case is only a suggestion. A successful literal document match needs no symbol-format warning.
- A missing comparison image leaves the comparison unresolved. A diagnostic finding can be valid evidence even when the design is invalid.

- Disclose clipped stderr and the size of each returned PNG. A successful image may still omit unsupported styling.
- A Git preview cannot certify that external code and CSS came from the requested revision. Equality of preview bytes alone leaves application impact unresolved.

- A scan reports attempted paths, exclusion rules and bounded samples of skipped locations. Warn when a workspace scan skips locations. Distinguish discovered boards left unattempted from a board interrupted during inspection. Only claim completeness within that inventory. A variant may change the selected colour without changing the directly referenced token.
- On an internal scan deadline, keep collected rows and identify the interrupted step. Preserve caller cancellation.
- A scan reports whether Git ignore rules applied. Preserve exact addresses and disclose malformed metadata separately from verified destinations.
- Label file-wide warnings and preserve requested scale separately from the measured image dimensions. Overflow can enlarge the painted region. An output-to-layout ratio alone cannot establish scale.

## Verify

Run the direct binding checks in QR-008 against an alias-only use and a mix of direct and re-exported uses. Compare a CSS address with and without a matching metadata key. Neither result establishes CSS use. Contrast a valid empty query with a capped query, a malformed neighbouring file and a missing revision. The reviewer must be able to distinguish all four outcomes and choose whether to narrow, repair or retry.

## Refines

- [Review a change with its limitations visible](../../requirements/requirements/br-003-review-change.md)
- [Trace shared decisions across documents, design and code](../../requirements/requirements/br-002-trace-sources.md)
