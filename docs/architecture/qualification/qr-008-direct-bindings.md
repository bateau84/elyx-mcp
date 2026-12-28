---
type: Qualification Report
title: "Qualify direct bindings and incomplete searches (QR-008)"
description: "Reproduce a hidden token alias, a renamed React re-export and misleading scan evidence from YuHaul qualification v3."
tags: [elyx, coverage, references, qualification]
external_refs:
  - relation: verified_by
    path: indirect_test.go
    symbol: TestTokenAliasConsumers
  - relation: verified_by
    path: indirect_test.go
    symbol: TestReExportConsumers
  - relation: verified_by
    path: indirect_test.go
    symbol: TestBindingInput
  - relation: verified_by
    path: indirect_test.go
    symbol: TestAddressEvidence
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestScanExclusions
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestTokenVariantEvidence
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestNoTreeContextEvidence
  - relation: verified_by
    path: scan_scope_test.go
    symbol: TestRequestDeadlineKeepsMatches
---

# Qualify direct bindings and incomplete searches (QR-008)

Run on Linux with Go 1.26, Node 24 and the Elyx 1.0.2 npm launcher on PATH.
Check that no case was skipped. The tests use temporary projects and the Go
MCP client. The deadline control uses a deliberately slow CLI substitute.

```sh
go test -race -count=1 -v -run 'Test(TokenAliasConsumers|ReExportConsumers|BindingInput|AddressEvidence|ScanExclusions|TokenVariantEvidence|NoTreeContextEvidence|RequestDeadlineKeepsMatches)$' .
```

## Results

The earlier server at `87a101c2` failed the alias, re-export, address,
exclusion, scan context and deadline evidence checks. The candidate passed
those checks and the input rejection cases.

| Case | Check and expected conclusion |
| --- | --- |
| F-02 token alias | Changing only `base.elyx#colors.accent` changes a button's fill. The button still names `brand.elyx#brand.main`. The base lookup has no direct hits and declares alias discovery unsupported. Supplying that checked alias returns the button and its direct binding once. Neither a literal colour nor a metadata link to the alias counts. |
| F-12 re-export | A second board uses `index.ts#Widget`, a renamed export of `Preview.tsx#Preview`. The first query has one direct user and discloses the unsupported hop. Include the re-export to get both users with distinct destinations. A shared limit of one retains a hit and marks the scan partial. |
| Input limits | Reject a malformed additional address even alongside a valid one. Test a dot as the file, a padded symbol and embedded control characters. Reject over 16 entries, a non-symbol primary address, an outgoing query or an incoming override filter. |
| F-11 address hint | A leading `./` gets a format hint. A missing folder gets a path hint. An unused name in a regular file gets neither. A wrong-case query suggests the observed direct spelling and never returns it as a match. A matching file-only document gets no format hint. |
| F-16 exclusions | An empty workspace search warns about excluded locations. Selecting a hidden regular board directly recovers the missing use. |
| F-18 scan context | Search names and references with `appearence=dark`. Preserve the match and mark the unverified axis partial. With an empty inventory, only hidden boards or a failed CLI, both scans must report any requested axis as unverified without naming a board. |
| F-20 deadline | After the first positive row the next tree stalls. The interrupted file and remaining known files are distinct. Caller cancellation remains an error. |

These controls test the supplied binding addresses. They cannot establish a
complete alias chain, enumerate skipped directories or measure throughput
under real host contention.

## Checks

- [Search resolved uses and report coverage](../spec/ars-002-discovery.md)
- [Compose documentation, design and code in Code Mode](../spec/ars-003-composition.md)
