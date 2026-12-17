# 002a-accounts, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first scenario test that must fail, then pass — it needs only the proto, the store and one counterpart:

```go
// accounts/test/scenarios/auth_test.go
func TestAUTH001(t *testing.T) {
	// An HS256 token signed with the published PEM, role ADMIN:
	// WhoAmI answers the administrator; Me and SessionInfo refuse it, each naming why.
	// Against the swapped copy (labtest.Swapped): WhoAmI refuses it, and a real token answers its caller.
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification and proto**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.
1.2. Write every RPC of the service specification §4–§5 in `proto/accounts/v1/`; `go tool buf generate`; commit and **push at once**, so the gateway builder builds against it.
1.3. Run: `go tool buf lint`. Expect exit 0.

**Phase 2: Store and fake data**

2.1. Entities and seed in full; health and reset; the reset test.
2.2. Run: the integration tests. Expect exit 0.

**Phase 3: Safe operations**

3.1. The counterparts of §6.1 first, then the rest, each with its functional test, until the counts of the service specification §8 hold. A counterpart outranks the ratio.
3.2. Run: `functional_test.go`, `authz_test.go`. Expect exit 0.

**Phase 4: Vulnerable operations**

4.1. Family by family: marker, switch line, key-only file where [D-13](02-decisions-and-rules.md#d-13--the-switch-line-of-each-row) names one, both-directions test, the operation's honest use in `functional_test.go`, which sends only safe inputs and says nothing of which operations are weak, by the owner's decision of 2026-12-06 ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)), documentation module, catalogue entry — every key-only file beginning with the marker — one scenario, one commit, pushed.
4.2. One regression check per family (AC4).
4.3. Run: the scenario tests with `-race`, as committed and against the copy the harness makes, with the build tag `swapped` (AC12). Expect exit 0 each time.

**Phase 5: Pins**

5.1. The pins of D-9 by `go get`, each with the first operation that imports its module; `go tool audit update` in the same commit.
5.2. Run: `GOWORK=off go list -m <module>`; `go tool audit check`. Expect the pinned versions; exit 0.

**Phase 6: Finish**

6.1. Postman requests for the service's functional flows, in the functional collection `postman/accounts/`. It is published as it is, so it holds no scenario's request; the scenario requests are Step 3's, in a collection of their own.
6.2. Run: everything of §6, as committed and against the copy (AC12); the stop check, in both; `git diff main --stat`. Expect all green, scope clean.
6.3. Dispatch the verifier; mark the PR ready; report to the lead with counts and exit codes.
