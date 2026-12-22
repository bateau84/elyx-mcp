---
type: Scenario
title: "Distinguish a compact bar from its dialog counterpart (SC-001)"
description: "A designer reviewing two similar progress bars wants the main bar to be one pixel taller. The dialog already looks right."
tags: [elyx, designer, workflow]
---

# Distinguish a compact bar from its dialog counterpart (SC-001)

A designer reviewing two similar progress bars wants the main bar to be one pixel taller. The dialog already looks right.

1. Identify the main board and point at the bar. Check the preview and parent before describing the change.
2. Compare the selected height of 5 px with the dialog’s 7 px. Both use the same component.
3. Hand over the selected use, its current context and the proposed 6 px height. State that the dialog should remain at 7 px.

If the hit selects an overlapping frame, inspect the other candidates or use the known reference. If the designer cannot confirm the intended use, pause the handoff. Success means the developer can identify the exact use without guessing from a screenshot.

## Illustrates

- [Specify a local design change](../../design/user-stories/us-001-select-use.md)
