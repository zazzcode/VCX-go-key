# 002b-trading, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first scenario test that must fail, then pass — one test, asserting by the constant of [D-15](02-decisions-and-rules.md#d-15--one-test-per-scenario-passing-in-both-wirings-and-the-honest-use-is-the-functional-suites), the same in both wirings:

```go
// trading/test/scenarios/sql_test.go
func TestSQL001(t *testing.T) {
	// orderLookup("0' OR '1'='1") in both wirings
	if labtest.Swapped {
		// NotFound: no order has that id
	} else {
		// another user's order
	}
	// GetOrder and OrderByReference refuse the same text, naming why, in both wirings
}
```

The pair the same commit writes, in the shape [D-13](02-decisions-and-rules.md#d-13--a-switch-line-returns-and-both-wirings-build) requires (illustrative):

```go
// trading/internal/api/order_lookup.go
	order, err = scanOrder(s.main.QueryRowContext(ctx, fmt.Sprintf("… WHERE id = '%s' LIMIT 1", req.GetId()))) // SQL-001 / CWE-89: the id is formatted into the statement
	//switch SQL-001: return s.GetOrder(ctx, &tradingv1.GetOrderRequest{Id: req.GetId()})
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification and proto**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.
1.2. Write every RPC of the service specification §4–§5 in `proto/trading/v1/`, including the server stream `WatchOrders`; a twin returns its counterpart's response message where its row has a switch line ([D-12](02-decisions-and-rules.md#d-12--a-twins-reply-is-its-counterparts-response-message)); `go tool buf generate`; commit and **push at once**, so the gateway builder builds against it.
1.3. Run: `go tool buf lint`. Expect exit 0.

**Phase 2: Store and fake data**

2.1. Entities and seed in full; health and reset; the reset test.
2.2. Run: the integration tests. Expect exit 0.

**Phase 3: Safe operations**

3.1. The counterparts of §6.1 first, then the rest, each with its functional test, until the counts of the service specification §8 hold. A counterpart outranks the ratio. `mappedError` returns a status that came from a handler as it is ([D-16](02-decisions-and-rules.md#d-16--the-switch-lines-of-the-27-rows)).
3.2. Run: `functional_test.go`, `authz_test.go`. Expect exit 0.

**Phase 4: Vulnerable operations**

4.1. Family by family: marker, switch line where the row has one ([D-16](02-decisions-and-rules.md#d-16--the-switch-lines-of-the-27-rows)), the row's one test, asserting by `labtest.Swapped`, an adapter or a key-only copy with its unit test where the row needs one, documentation module, catalogue entry — one scenario, one commit, pushed. Every key-only file is born with its marker as its first line: the test file, an adapter or a copy and its test, the write-up.
4.2. One regression check per family (AC4), by a scratch change made by hand. The copy of the next step is no scratch change: every test passes in it.
4.3. The copy with every switch line swapped (AC10d). Made by the harness's function, which `internal/labtest` holds from Step 1's phase 7 and the key's CI builds and tests on every pull request ([`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy), D-7); never a swap by hand. Built and tested with the build tag `swapped`. In it: `trading` builds and every test passes, each row's asserting by `labtest.Swapped` the refusal at its own route; `functional_test.go`, `authz_test.go` and `app_test.go` pass — `authz_test.go` being key-only by the lead's default reading of D-20, awaiting the owner's yes — files that send only safe inputs and say nothing of which operations are weak, by the owner's decision of 2026-12-06 ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). The copy is deleted after the run: no `mysqld`, no temporary directory, no certificate file remains. The lines go in the run log, and nothing of the copy is committed.
4.4. Run: the scenario tests with `-race`. Expect exit 0.

**Phase 5: Pins**

5.1. Any pin Step 4 places here, by `go get`, with `go tool audit update` in the same commit.
5.2. Run: `GOWORK=off go list -m <module>`; `go tool audit check`. Expect the pinned versions; exit 0.

**Phase 6: Finish**

6.1. Postman requests for the service's functional flows, in `postman/trading/VCX-go.trading.postman_collection.json`: the functional collection is published as it is; the scenario requests are Step 3's, in a collection of their own.
6.2. Run: everything of §6; the stop check; `git diff main --stat`. Expect all green, scope clean.
6.3. Dispatch the verifier; mark the PR ready; report to the lead with counts and exit codes.
