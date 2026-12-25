---
type: Behavioral Requirement
title: "Review a change with its limitations visible (BR-003)"
description: "Distinguish confirmed rendering differences and diagnostic findings from incomplete searches."
tags: [elyx, review, diagnostics]
---

# Review a change with its limitations visible (BR-003)

A reviewer must be able to inspect a proposed change without editing project sources or mistaking missing evidence for a clean result.

## Acceptance

- A reviewer can inspect diagnostics and candidate importers and compare the same selected use at a revision and in the working copy.
- A search reports when failures or limits prevent a complete answer. An unavailable baseline cannot be reported as unchanged.
- A finding identifies a design concern. It does not establish a regression in the running application.

- An agent can tell whether a selection lost its layout, a context axis needs verification or a size cap may have reduced the image. Explicit zero is an invalid size cap.
- Show the requested scale, actual PNG dimensions and file-wide warning scope. A reviewer can distinguish a pinned context from the request when inspecting a resolved occurrence.
- Distinguish preview equality from verified revision equivalence even if both images are byte-identical.
- A reviewer can distinguish waiting for capacity from an execution timeout and identify affected boards without losing positive matches.

## Verify

Change only one local height. Compare both renders in the stated order and inspect the unaffected occurrence. Break another design file and repeat the search. Distinguish a partial search from a successful search with zero matches. Compare source contents before and after inspection.

## Derived from

- [Trace a design choice to its use in code](../../anchors/design-traceability.md)
