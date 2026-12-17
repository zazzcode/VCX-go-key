# 005-release, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 6. Acceptance Criteria

- **AC1** — **SC1 to SC13.** Each holds on the clone, with its command, output and exit code in the PR (thirteen criteria, one record each). Verified by: the PR body.
- **AC2** — **Documentation.** `docs/` and `README.md` rewritten from the clone; `doc-check` clean. Verified by: `doc-check`; review.
- **AC3** — **Durable documents.** The implementation plan, the specifications index and the catalogue totals are current. Verified by: review.
- **AC4** — **Independent review.** Two `service-reviewer` agents, one per axis of `pr-review`, find nothing blocking; their reports in the PR. Verified by: the reports.
- **AC5** — **The publication removes the five things and nothing else.** Carries AC11 of [`000a-two-repositories`](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps). The published tree holds no switch line; no `catalog/` and no `tests/expected-*.json`; no write-up; no exploit test file and no exploit request; no sink marker and no `//lint:ignore`. By the owner's decision of 2026-12-06 no test of the published tree sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and nothing in a test file, a fixture or a collection says which operations are weak; a test file that exercises weak operations and no safe one of the same package fails the publication — the lead's default, awaiting the owner's yes ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). It carries AC19 of the same. Every other tracked file is there, byte-equal to the key's, except a Go file that held a switch line or a sink marker, the root module's `go.mod` and `go.sum`, and the six files of `application/`. Verified by: a diff of the two trees, read by the lead, its differing files listed by kind in the PR.
- **AC6** — **The check fails on a leak.** Carries AC12 of `000a-two-repositories`. One leak placed on a scratch copy of what would be published fails the check, which names the file and the line; the same tree without it passes. Verified by: one recorded failing run, on a scratch copy that is never pushed.
- **AC7** — **One commit, one tree; one branch, one pull request; a refusal writes nothing.** Carries AC13 of `000a-two-repositories`. Two publications of one commit give byte-identical trees. The publication's commit stands on one branch pushed to `VCX-go` and on one pull request, whose body carries the check's result — what the publication removed, and that nothing of the five survived — and which the owner merges; nothing else writes that repository's `main`. Verified by: two runs from the clean clone compared by hash, both hashes in the PR and in the run log; and the publication's pull request read: one branch, one pull request, its body carrying the check's result. The refusals are the tool's own tests' (Step 1), and none is provoked here.
- **AC8** — **`VCX-go` holds no answer.** Carries AC17 of `000a-two-repositories`. The published tree, produced from the key by a tool that removes five things, passes the check; builds, and passes every suite its own workflow runs; carries `github.com/zazzcode/VCX-go` in every module line and every import; holds the `go.mod` and `go.sum` of every service, of `proto/` and of every `internal/` module byte-identical to the key's, and a root module that requires nothing the key's does not, at no version above it; holds no `.zazz/`; and its `README.md`, `AGENTS.md`, `SECURITY.md`, workflow, `LICENSE` and `docs/setup-and-testing.md` are those of `application/`, the README saying in its first lines that it is a test with no answers in it and that the answers are in `VCX-go-key`, and carrying the list [000a, D-18](../000a-two-repositories/02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names) says: every weakness by class, with its CWE and a count, and no scenario ID, no path under the repository and no route, which the check's rule 6 reads, as it reads `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` for a path that is a sink's file, a route or a field of an operation that carries a row, and a weak operation; another path the three may name, to say how the application is built, started and tested. Its first lines are read at that run. Verified by: each with its command and its output in the PR and in the key's run log.
- **AC9** — **`VCX-go` built, started, exercised, stopped.** In the published tree SC1 holds, with the commands its own `docs/setup-and-testing.md` gives, and nothing is left behind (the listing of D-3, before and after); SC12 holds: VCX-nestjs's gateway collection passes against `VCX-go`. Until the owner created `VCX-go` on GitHub, on 2026-12-08, both are recorded from the directory the publication wrote, and nothing is pushed; from that day both are recorded again from a clean clone of it, and its own CI is green on its `main`. Verified by: the record in the PR, as for the key; then the clone's record in the key's run log.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- The project plan §4.
- The suites as merged.
- The key's tree at the commit under verification, which the publication reads, and the six files of `application/`.

Automated tests:

- No new test; the suites as they are, on the clone (AC1).
- No new test for `VCX-go` either: the publication's own run is the check, the build and the suites, each exit code read (AC8).

Existing coverage intentionally reused:

- Every suite and tool of Steps 1–4.
- The publication's tests and the check's, from Step 1's phase 7: one leak per rule and one per boundary, two runs compared, one refusal per cause (000a's AC11 to AC13). This step records one failing run, two compared runs and the diff of the two trees on the real tree.

Manual verification:

- D-7's scratch run, recorded.
- The before/after listing of D-3, in the published tree too.
- The diff of the two trees, read by the lead (AC5).
- One failing run of the check, on a scratch copy that is never pushed (AC6).
- Two publications of one commit, compared by hash (AC7).
