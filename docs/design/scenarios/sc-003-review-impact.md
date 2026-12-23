---
type: Scenario
title: "Review a local edit with a broken neighbouring board (SC-003)"
description: "A reviewer has a proposed change from 5 to 6 px and a request to leave the dialog alone."
tags: [elyx, reviewer, workflow]
---

# Review a local edit with a broken neighbouring board (SC-003)

A reviewer has a proposed change from 5 to 6 px and a request to leave the dialog alone.

1. Compare the selected bar before and after the edit. Repeat for the dialog and expect 7 px in both views.
2. Look for other uses of the component and check diagnostics. One unrelated board fails to resolve.
3. Report the two observed comparisons and name the missing coverage. Narrow the conclusion or repeat the review once the board is repaired.

The reviewer can accept evidence about the two selected uses while withholding a project-wide conclusion. If the base revision cannot be rendered, the reviewer sees that comparison is unavailable.

In a React project, change only an imported CSS colour. If both Git previews use working styles, withhold the verdict. Render the same occurrence in independent checkouts and inspect the change at adequate resolution.

## Illustrates

- [Judge the reach of a proposed edit](../../design/user-stories/us-003-review-impact.md)
