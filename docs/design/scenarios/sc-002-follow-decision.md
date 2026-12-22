---
type: Scenario
title: "Follow two design uses to one code definition (SC-002)"
description: "A developer receives a change request linked to the progress decision. The two instances look different, and it is unclear whether they use different implementations."
tags: [elyx, coder, workflow]
---

# Follow two design uses to one code definition (SC-002)

A developer receives a change request linked to the progress decision. The two instances look different, and it is unclear whether they use different implementations.

1. Follow both illustrations from the decision. Compare their heights and token sources side by side.
2. Follow the declared implementation and check its identity in the current checkout.
3. Return both uses with the common definition and explain which property differs.

If the declaration has moved or several definitions match, keep the design comparison and mark the implementation unresolved, or stop and report why. Success means the developer can inspect the right definition while retaining the local difference. The trace alone does not decide where to edit.

## Illustrates

- [Find the implementation behind a design choice](../../design/user-stories/us-002-follow-decision.md)
