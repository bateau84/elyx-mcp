---
type: Behavioral Requirement
title: "Trace shared decisions across documents, design and code (BR-002)"
description: "Follow qualified token and implementation references while preserving each originating use."
tags: [elyx, tokens, composition]
external_refs:
  - relation: illustrated_by
    path: testdata/basic/screen.elyx
    symbol: secondary
---

# Trace shared decisions across documents, design and code (BR-002)

An agent must be able to trace a documented use to its resolved token and declared implementation, and find candidate uses of a shared decision.

## Acceptance

- A token binding exposes both the qualified origin and resolved value. A token of the same name in another file stays separate.
- A developer can follow a declared code address to a candidate definition. Two uses may share one lookup while remaining separate results.
- Missing or ambiguous evidence leaves the affected link unresolved. An authored link alone cannot establish implementation behaviour.
- Distinguish a directly rendered code export from an authored implementation link. Support project-selected document metadata without assuming a universal vocabulary.

- A caller can distinguish an unsupported dependency question from a complete search with no direct links, even when both use the same address.
- A reviewer can search known token aliases and React re-exports alongside a primary binding. Each match keeps its actual destination so the reviewer can check the intervening declaration separately.

## Verify

Start with a document identifying both bars. Check that the trace includes two branches and one definition lookup. Then query a token with a same-named neighbour and compare the returned file identities. Remove the implementation link and verify that no definition is inferred from the layer name.

## Derived from

- [Trace a design choice to its use in code](../../anchors/design-traceability.md)
