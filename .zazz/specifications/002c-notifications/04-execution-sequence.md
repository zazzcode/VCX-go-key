# 002c-notifications, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first scenario test that must fail, then pass — one test, asserting by the constant of [D-14](02-decisions-and-rules.md#d-14--one-test-per-scenario-passing-in-both-wirings-and-the-honest-use-is-the-functional-suites), the same in both wirings:

```go
// notifications/test/scenarios/ssrf_test.go
func TestSSRF001(t *testing.T) {
	// testWebhook to http://127.0.0.1:<stub>/ in both wirings
	if labtest.Swapped {
		// RegisterWebhook's refusal of that URL; no dial
	} else {
		// the delivery reaches the stub
	}
	// RegisterWebhook and SetWebhookUrl refuse the same URL, naming the rule, in both wirings
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

**Phase 1: Specification and proto**

1.1. Revise this specification; commit; open the draft PR; wait for the greenlight.
1.2. Write every RPC of the service specification §4–§5 in `proto/notifications/v1/`; `go tool buf generate`; commit and **push at once**, so the gateway builder builds against it.
1.3. Run: `go tool buf lint`. Expect exit 0.

**Phase 2: Store and fake data**

2.1. Entities and seed in full; health and reset; the reset test.
2.2. Run: the integration tests. Expect exit 0.

**Phase 3: Safe operations**

3.1. The counterparts of §6.1 first, then the rest, each with its functional test, until the counts of the service specification §8 hold. A counterpart outranks the ratio. Each is live code behind its own route, in both repositories, where the application is whole by the owner's decision of 2026-12-06 as the lead reads it ([000a, D-1](../000a-two-repositories/02-decisions-and-rules.md#d-1--two-repositories-one-application)); none is written for a switch line alone.
3.2. Run: `functional_test.go`, `authz_test.go`. Expect exit 0.

**Phase 4: Vulnerable operations**

4.1. Family by family, one scenario, one commit, pushed: the marker; the switch line directly under its live line (D-15), with its adapter and the adapter's test where the row has one; the row's one test, asserting by `labtest.Swapped`; the documentation module; the catalogue entry. Every file that exists only for the key — the test file, the adapter, the write-up — begins with the key-only marker from its first commit: it exists in `VCX-go-key` alone, and `VCX-go` is produced from the key by a tool that removes five things.
4.2. One regression check per family (AC4).
4.3. Both wirings: the key's CI builds the swapped copy of the tree on every pull request, from Step 1's phase 7 ([`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md), D-7). Read that job's result on this branch. A twin the copy cannot build is rewritten, never the check (D-12). The copy is built and tested with the build tag `swapped`, and every test passes in it; the proof through the gateway is Step 3's (AC11d). Record what the job said in the run log.
4.4. Run: the scenario tests with `-race`. Expect exit 0.

**Phase 5: Pins**

5.1. `expr-lang/expr` at the version Step 4 confirms, by `go get`, with `go tool audit update`.
5.2. Run: `GOWORK=off go list -m <module>`; `go tool audit check`. Expect the pinned versions; exit 0.

**Phase 6: Finish**

6.1. Postman requests for the service's functional flows, in the functional collection, which is published as it is; the scenario requests are Step 3's, in a collection of their own, key-only.
6.2. Run: everything of §6, AC11's searches among it; the stop check; `git diff main --stat`. Expect all green, scope clean.
6.3. Dispatch the verifier; mark the PR ready; report to the lead with counts and exit codes.
