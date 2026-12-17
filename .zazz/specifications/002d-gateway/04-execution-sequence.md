# 002d-gateway, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first test that must fail, then pass — the helper every REST scenario crosses:

```go
// gateway/test/helpers_test.go
func TestRestCallCopiesHeaders(t *testing.T) {
	// A REST request with a header of the test's own reaches the stub service with that metadata;
	// the same header on a GraphQL request does not; x-internal-token never does.
	// No scenario's payload: this file is published, and the helpers are the same in both wirings (D-14).
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.

**Phase 2: Helpers and clients**

2.1. `graphCall`, `restCall` (D-2), `TLS-001`'s client; their tests; one scenario per commit (`GRPC-003`, `GRPC-007`, `TLS-001`), each holding the marker, a pair of lines at each site of the sink (D-15), the key-only copy the swapped line calls with its test where the row has one, and the test file. Every file that exists only for the key is born with the marker as its first line. The two helper rows' lines stand in a caller each; a caller Step 1 has not written is added to that commit as far as its call through the helper, and its mapping is Phase 3's.
2.2. Run: `go test -race ./...`. Expect exit 0.

**Phase 3: The mapping**

3.1. Service by service as each proto is pushed: resolvers and routes calling their RPCs; the error mapping; `mapping_test.go` growing with them, with the honest use of every operation and the errors that safe inputs of entitled callers bring; the mapping of a refusal in a key-only file (AC1). A file `VCX-go` keeps — this one, `helpers_test.go`, `own_test.go`, `parity_test.go`, `app_test.go` — sends no scenario's payload and names no scenario's ID (AC12), and says nothing of which operations are weak, by the owner's decision of 2026-12-06 ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).
3.2. Run: tests and parity at every commit. Expect exit 0.

**Phase 4: Own endpoints and settings**

4.1. The 14 safe endpoints, counterparts first. Each counterpart is live code behind its own route in both repositories, its protection inside its function (D-13); none is written for a switch line alone, and every swapped line of Phase 5 names code that is already there.
4.2. Settings `GQL-001` to `GQL-004`, `RES-003`, one scenario per commit: the weak value, its hardened twin, the test file, and a pair of lines at each site — two pairs for `GQL-004`.

**Phase 5: Vulnerable endpoints**

5.1. Own vulnerable endpoints, the G rows and the Go-only routes (`ERR-002`, `SHARED-001`, `/debug/pprof/`): one scenario per commit holding the marker, a pair of lines at each site of the sink — two pairs for `CONFIG-003` and for `CONFIG-004` — the adapter or the key-only copy the swapped line calls with its test where the row has one, the test, the documentation module and the catalogue entry. Every file that exists only for the key is born with the marker as its first line.
5.2. One regression check per family.
5.3. Both wirings. The key's CI job builds the copy of the tree with every pair of lines swapped, from Step 1's phase 7 ([`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). Read its result on this branch: a function the copy cannot build is rewritten, never the line's form or the check (D-11). That the copy's whole suite passes is Step 3's (AC13). Record what the job said in the run log.

**Phase 6: Finish**

6.1. Postman requests for its own functional flows, in `postman/gateway/VCX-go.gateway.postman_collection.json`, which is published as it is. The scenario requests are Step 3's, in a collection of their own and key-only.
6.2. Run: everything of §6; `git diff main --stat`.
6.3. Dispatch the verifier; mark the PR ready; report to the lead.
