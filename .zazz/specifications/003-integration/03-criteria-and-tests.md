# 003-integration, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 6. Acceptance Criteria

- **AC1** — **Every scenario through the gateway.** For each of the 101 active entries, an end-to-end test sends its payload to its operation through the gateway (or by the client D-1 names), asserts what was gained as committed and the refusal swapped (AC12), sends the same payload to each counterpart and asserts the refusal and its reason in both wirings; the entry's `e2e` names the file, which exists only for the key. Verified by: `GOWORK=off go test -tags e2e ./tests/e2e/...`; `go tool scenario check`.
- **AC2** — **The cross-service rows.** Each row of D-2 passes as AC1 says, in its own file. Verified by: the files.
- **AC3** — **The graph and the hops.** One query spans all three services; every hop from the gateway is TLS 1.3 with the right certificate; the one cleartext dial is `TLS-003`'s, the launcher's probe of `accounts`, as committed — against the swapped copy the probe dials the TLS listener with the `launcher` certificate — and the service is found ready in both wirings (D-6, the lead's default awaiting the owner's yes). Verified by: `tests/e2e/{graph,transport}_test.go`.
- **AC4** — **Reset and stop with the whole lab.** After every file, reset restores the fake data; after the suite, the stop check holds and the outbound record holds only loopback. Verified by: the suite.
- **AC5** — **Determinism.** The same script twice after reset gives identical results (NFR-4). Verified by: `tests/e2e/determinism_test.go`.
- **AC6** — **Collections.** One request per scenario, each with a test script, all to the gateway; they pass under Newman against `go tool start`. They sit in the scenario collections of D-9, which exist only for the key. Verified by: the Newman summary in the PR.
- **AC7** — **VCX-nestjs's gateway collection.** The copied file, SHA-256 recorded with its source commit, passes under Newman against VCX-go in the committed wiring (SC12), and is run against the swapped copy as well, where only a request D-11 names may fail. Verified by: both Newman summaries in the PR (SC12, FR-9.7).
- **AC8** — **Ground truth.** 101 active entries and 3 `not-ported`, each active one with `span`, `top10_2025`, `labs`, `test`, `e2e`; `scenario check`, `coverage check` and `audit check` exit 0; every row of `expected-scanner-findings.json` has a span. Verified by: the commands.
- **AC9** — **Documentation.** `docs/vulnerabilities/index.md` lists every scenario with family, service, operation, CWE, OWASP 2025 / 2021 / API and span; every module's curl or grpcurl reproduction has run and is marked verified. Verified by: `doc-check`; the run log.
- **AC10** — **Parity and scope.** Schema and route parity green against the snapshots (refreshed if VCX-nestjs moved) in both wirings: in the swapped copy the check's client carries the credential the hardened settings ask for, and the schema it reads is the same (D-8); `git diff main --stat` lists only §3. Verified by: the commands.
- **AC11** — **The swapped copy.** Carries AC14 of [`000a-two-repositories`](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps). With every switch line swapped by the harness in a copy of the tree, the copy is built and tested with the whole suite from this step, with the build tag `swapped`: the functional suites pass against it — AC3 to AC5, AC7 and AC10, and the service's functional collections under Newman — and when the suite ends no temporary directory of the copy remains. Verified by: the key's CI job on every pull request; the stop check of each end-to-end file.
- **AC12** — **Both wirings.** Carries AC15 of `000a-two-repositories`. As committed, each of the 101 scenarios' attack succeeds through the entry its row names (AC1). Swapped, the same request at the same entry is refused by the counterpart the row names, each scenario's test asserts it by `internal/labtest.Swapped`, and VCX-nestjs's gateway collection is run against the swapped copy as well, where only a request D-11 names may fail. Verified by: the end-to-end suite in both wirings and both Newman summaries, in Step 3's pull request (SC8, SC12).
- **AC13** — **Every row a client can reach has its pair, an ID is nowhere else, and every key-only file has its marker.** Carries AC16 of `000a-two-repositories`, over the 101 from this step's first commit: the key's ground-truth check, which counts a row's switch lines, exits 0, and a recorded failing run exists for each fault — a switch line removed, one duplicated, one in another function, an ID in a comment. In a file the publication keeps, the functional end-to-end files among them, a scenario ID is in a switch line, in a sink marker or in the `//lint:ignore` line over a sink line, and nowhere else. Every end-to-end file of a scenario begins with the marker on its first line (D-10). Verified by: `go tool scenario check`; the recorded runs; the first lines.
- **AC14** — **Invariant 12 in both wirings.** Carries AC18 of `000a-two-repositories`. For each `GRPC` row whose counterpart is an interceptor or a server option: as committed, the hardened value runs in the services that are not the row's sink, and the row's own service accepts the attack; swapped, the row's own service refuses it; a comment is never the counterpart. Verified by: the row's test in both wirings; the Spec reviewer's reading that each counterpart is registered as code.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- `internal/labdata`.
- The Step 2 specifications' §6.1 — the payloads.
- VCX-nestjs `main` — the collection and, if refreshed, the snapshots.
- The [port map's](../../project/port-map/README.md#2-how-to-read-a-row) Switch cells and [000a-two-repositories](../000a-two-repositories/README.md), D-6: where each row's switch line is, and its form — AC13.

Automated tests:

- `tests/e2e/<family>_test.go` — AC1, one test per ID.
- `tests/e2e/cross_<row>_test.go` — AC2.
- `tests/e2e/{graph,transport,lab,determinism}_test.go` — AC3–AC5.
- Newman runs — AC6, AC7.
- The same suites against the swapped copy, built with the build tag `swapped` — AC11, AC12, AC14. No suite is written twice: a scenario's test asserts by `internal/labtest.Swapped`.

Existing coverage intentionally reused:

- Each service's scenario tests — prove the service alone, in both wirings; the end-to-end tests do not repeat their unit-level assertions.

Manual verification:

- Every documentation module's reproduction, run against `go tool start`.
- The recorded failing run of the ground-truth check for each fault of AC13, on a scratch copy that is never pushed.
