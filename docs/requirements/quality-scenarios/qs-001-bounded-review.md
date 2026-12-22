---
type: Quality Scenario
title: "Bound large review responses (QS-001)"
description: "Check that limiting a review preserves the distinction between partial and empty answers."
tags: [elyx, limits, coverage]
---

# Bound large review responses (QS-001)

When a reviewer asks for one match in a project with at least two matching occurrences, the result must contain at most one occurrence and explicitly signal omitted results.

## Acceptance and verification

Use a known two-use component. Request one incoming match. Expect one row and an incomplete coverage indication. Raise the limit above the known count, verify both uses appear, and check the incompleteness indication clears in a valid project. An empty first response or a silent omission fails. This is a result-size measure. No latency objective has been agreed.

## Measures

- [Declare what a review actually covered](../../requirements/obligation-contracts/oc-003-declare-coverage.md)
