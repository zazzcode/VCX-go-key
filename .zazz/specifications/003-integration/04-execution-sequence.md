# 003-integration, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first end-to-end test that must fail, then pass in both wirings — the row that only the whole lab can show:

```go
// tests/e2e/cross_access005_test.go
func TestGRPC003ReachesACCESS005(t *testing.T) {
	// GET /api/v1/me/summary with alice's token and x-user-id: u-admin answers the administrator's profile;
	// the GraphQL `me` with the same header answers alice.
	// Swapped, the summary answers alice as well: one test asserts both by labtest.Swapped.
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification and catalogue**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.
1.2. Merge the four ephemeral catalogues; `go tool scenario update`; `scenario check`.

**Phase 2: Cross-service and families**

2.1. The launcher's probe of `accounts` as D-6 says — the lead's default, awaiting the owner's yes: pointed at `TLS-003`'s cleartext listener, as B5 has it, and its dial line carrying the row's second pair, swapped for a dial of the TLS listener with the `launcher` certificate. The launcher is changed only where Step 1 did not build it so.
2.2. The cross-service files (D-2). Each begins with the marker (D-10).
2.3. One file per family, filling `e2e` in the catalogue. Each begins with the marker.
2.4. Graph, transport, lab, determinism.
2.5. Run: the end-to-end suite, as committed and against the swapped copy (D-8). Expect exit 0 in both wirings.

**Phase 3: Collections**

3.1. The scenario collection of each service (D-9): one request per row, service by service.
3.2. The VCX-nestjs collection copied, recorded, run; every failure resolved or reported.
3.3. Run: Newman — the scenario collections against the committed lab; VCX-nestjs's against both wirings, where only a request D-11 names may fail. Expect both summaries as D-9 and D-11 say.

**Phase 4: Finish**

4.1. Snapshots refreshed if VCX-nestjs moved; parity.
4.2. The documentation index; every reproduction run.
4.3. The count of the switch lines over the 101 (AC13), with one recorded failing run per fault.
4.4. Durable documents updated; the whole of §6 once more; the PR body with the evidence.
