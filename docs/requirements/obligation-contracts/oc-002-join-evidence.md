---
type: Obligation Contract
title: "Keep independent evidence linked to its source (OC-002)"
description: "Define the exchange between documentation, design inspection, code resolution and the caller."
tags: [elyx, composition, provenance]
---

# Keep independent evidence linked to its source (OC-002)

A caller combining results must establish that the participating tools refer to the intended checkout. A cross-tool read has no automatic snapshot guarantee.

## Exchange

| Participant | Supplies | Consumer obligation |
| --- | --- | --- |
| Documentation owner | Document and explicit design references | Preserve each original file and symbol |
| Design resolver | Selected occurrence, context, token and any code declaration | Match the requested use and retain local values |
| Code resolver | Definition candidates and index status | Require a fresh, complete, unique file and symbol match before reporting a resolved definition |

## Failure and invariant

One successful definition lookup may serve several branches within the same checkout. The branches must remain independently attributable. Missing metadata, ambiguous matches, stale results or changes during inspection require an unresolved result or an explicit stop. A definition match establishes identity only.

A direct React export and a declared product implementation can differ. Keep both roles even when they point to the same symbol. Preserve document keys and fragments. Verify each peer address independently.

## Verify

Resolve two uses with a shared definition and count both branches and lookups. Repeat with stale, absent and duplicate matches. None may be presented as a verified definition.

## Refines

- [Trace shared decisions across documents, design and code](../../requirements/requirements/br-002-trace-sources.md)
- [Preserve selection across inspection and rendering](../../requirements/obligation-contracts/oc-001-preserve-selection.md)
