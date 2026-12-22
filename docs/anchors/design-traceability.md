---
type: Anchor
title: "Trace a design choice to its use in code"
description: "Keep design occurrences distinct as people move from documented intent to a visual decision and its implementation."
tags: [elyx, intent, scope]
---

# Trace a design choice to its use in code

**Draft for review · 22 December 2026.** This records the maintainer’s direction in the discussion that led to [PR #1](https://github.com/bateau84/elyx-mcp/pull/1). The wording and acceptance conditions are proposed.

## Why this matters

“Make the progress bar taller” can mean changing one screen or changing every instance of a component. A screenshot shows the symptom. The shared component name alone loses the local height. A developer needs to know which use the designer meant, what it inherits, and where to check the implementation.

## Intended outcome

A person working with an agent can start from a documented decision or a location on a design board, inspect the particular occurrence, and hand a developer enough evidence to check the corresponding code. A reviewer can trace a proposed change back to that same occurrence. Agents can combine small, structured answers without pasting entire design files into a conversation.

## Done for the first release when

- A designer can identify one occurrence and recover its resolved appearance and shared sources.
- A developer can follow two documented occurrences to one definition without losing the 5 px and 7 px distinction.
- A reviewer can inspect likely dependants, surface invalid inputs and compare saved and working designs. Incomplete evidence remains visible.
- People can reproduce the trace locally without modifying their designs or registering a shared service.

## Boundaries and decisions

Keep rationale and constraints in human-readable documentation such as `DESIGN.md` and OKF. Keep authored visual values in Elyx and implementation facts in source. Each system can evolve independently. The caller chooses which results to combine.

The adapter is read-only. Editing, cloud synchronization, runtime browser selection and automatic proof of UI parity are outside this release. A future browser workflow needs evidence connecting a rendered element to a particular design occurrence. A similar name or position cannot establish that link.
