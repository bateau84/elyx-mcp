---
type: Obligation Contract
title: "Preserve selection across inspection and rendering (OC-001)"
description: "Define what the selecting person and inspecting agent must carry between views."
tags: [elyx, identity, handoff]
---

# Preserve selection across inspection and rendering (OC-001)

The designer selects a candidate in a known board and context. The inspecting agent must carry that choice through to the evidence returned to the designer.

## Exchange

Given the board, selected source, nested override if present and context, the agent returns properties or a rendering of that same use. Keep the shared component and token origins alongside it. A request for fewer properties still needs enough identity to resume inspection.

## Failure and invariant

A board coordinate is a starting point. A component name may identify many uses. If the choice is ambiguous or has disappeared, present the candidates or ask for a fresh selection. Never silently replace the selected use with its shared definition. A parent-to-child handoff must identify both ends independently, even when the child inherits the parent’s source reference.

Keep the request and the tree response separate. A declaration can pin the built-in appearance. The CLI can also echo a spelling error. Identify any axis whose meaning cannot be established and leave its visual effect open. Missing tree evidence leaves the effective context unknown. Never copy working context into a historical preview.

## Verify

Pass two uses of the same component through the handoff in both orders. Verify the rendered heights against each selection. For a nested use, vary just the override and check that a resumed inspection still addresses the selected child.

## Refines

- [Identify the intended occurrence](../../requirements/requirements/br-001-identify-use.md)
