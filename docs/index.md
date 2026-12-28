# Elyx MCP documentation

Start with the anchor for product intent. Read the requirements and obligations as proposed acceptance criteria. The scenarios describe intended use. The qualification report records observed behaviour.

## Anchor

- [Trace a design choice to its use in code](anchors/design-traceability.md)

## Behavioral Requirement

- [Identify the intended occurrence (BR-001)](requirements/requirements/br-001-identify-use.md)
- [Trace shared decisions across documents, design and code (BR-002)](requirements/requirements/br-002-trace-sources.md)
- [Review a change with its limitations visible (BR-003)](requirements/requirements/br-003-review-change.md)

## Obligation Contract

- [Preserve selection across inspection and rendering (OC-001)](requirements/obligation-contracts/oc-001-preserve-selection.md)
- [Keep independent evidence linked to its source (OC-002)](requirements/obligation-contracts/oc-002-join-evidence.md)
- [Declare what a review actually covered (OC-003)](requirements/obligation-contracts/oc-003-declare-coverage.md)

## Quality Scenario

- [Bound large review responses (QS-001)](requirements/quality-scenarios/qs-001-bounded-review.md)

## User Story

- [Specify a local design change (US-001)](design/user-stories/us-001-select-use.md)
- [Find the implementation behind a design choice (US-002)](design/user-stories/us-002-follow-decision.md)
- [Judge the reach of a proposed edit (US-003)](design/user-stories/us-003-review-impact.md)

## Scenario

- [Distinguish a compact bar from its dialog counterpart (SC-001)](design/scenarios/sc-001-select-use.md)
- [Follow two design uses to one code definition (SC-002)](design/scenarios/sc-002-follow-decision.md)
- [Review a local edit with a broken neighbouring board (SC-003)](design/scenarios/sc-003-review-impact.md)

## Architectural Design

- [Keep design resolution local and compose evidence at the caller (ARD-001)](architecture/design/ard-001-local-adapter.md)

## Architectural Specification

- [Inspect an occurrence through MCP stdio (ARS-001)](architecture/spec/ars-001-inspection.md)
- [Search resolved uses and report coverage (ARS-002)](architecture/spec/ars-002-discovery.md)
- [Compose documentation, design and code in Code Mode (ARS-003)](architecture/spec/ars-003-composition.md)

## Qualification Report

- [Two live design lookups shared one definition (QR-001)](architecture/qualification/qr-001-live-composition.md)
- [Nested selections, token identity and incomplete joins (QR-002)](architecture/qualification/qr-002-boundaries.md)
- [Discovery after the first review (QR-003)](architecture/qualification/qr-003-discovery.md)
- [React references, renderer warnings and revision evidence (QR-004)](architecture/qualification/qr-004-react.md)
- [Reference coverage and unsupported dependencies (QR-005)](architecture/qualification/qr-005-reference-coverage.md)
- [Render scope and scan diagnostics (QR-006)](architecture/qualification/qr-006-render-scope.md)
- [Interpret incomplete render and search results (QR-007)](architecture/qualification/qr-007-evidence-outcomes.md)
- [Qualify direct bindings and incomplete searches (QR-008)](architecture/qualification/qr-008-direct-bindings.md)
