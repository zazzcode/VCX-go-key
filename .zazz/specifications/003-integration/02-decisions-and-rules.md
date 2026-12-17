# 003-integration, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Every scenario through the gateway](#d-1--every-scenario-through-the-gateway)
  - [D-2 — Cross-service rows get files of their own](#d-2--cross-service-rows-get-files-of-their-own)
  - [D-3 — The VCX-nestjs collection runs unchanged](#d-3--the-vcx-nestjs-collection-runs-unchanged)
  - [D-4 — Collections go to the gateway](#d-4--collections-go-to-the-gateway)
  - [D-5 — Expected findings generated](#d-5--expected-findings-generated)
  - [D-6 — The launcher's probe is `TLS-003`'s second site](#d-6--the-launchers-probe-is-tls-003s-second-site)
  - [D-7 — Run order](#d-7--run-order)
  - [D-8 — Both wirings, and one test per scenario](#d-8--both-wirings-and-one-test-per-scenario)
  - [D-9 — The exploit requests are a collection of their own](#d-9--the-exploit-requests-are-a-collection-of-their-own)
  - [D-10 — What this step writes that exists only for the key](#d-10--what-this-step-writes-that-exists-only-for-the-key)
  - [D-11 — VCX-nestjs's collection against the swapped lab](#d-11--vcx-nestjss-collection-against-the-swapped-lab)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Every scenario through the gateway

**Decision.** Each row is sent with the request a person would send: its operation, the payload of its Step 2 specification; a `direct` row (`GRPC-002`, `GRPC-006`, `TLS-004`) by the harness's `tool` client; a setting with no operation (`GRPC-001`, `TLS-002`, `TLS-003`, `TLS-005`) by the client its row needs. The counterpart gets the identical payload by the same route.

**Why.** Step 2 proved each service alone; only the gateway proves what a scanner sees from the edge.

### D-2 — Cross-service rows get files of their own

**Decision.** `GRPC-003` → `ACCESS-005`, `GQL-006`, `XSS-002`, `XSS-004`, `ERR-002`, `GQL-007` each in its own file.

**Why.** These rows are why the step exists; mixing them into families would hide a failure.

### D-3 — The VCX-nestjs collection runs unchanged

**Decision.** Copied from VCX-nestjs `main`, commit recorded; run by VCX-go's Newman runner with VCX-nestjs's environment values. A failing request is a parity defect in VCX-go, fixed where it lies, or reported to the owner when it cannot be fixed without breaking a scenario. That is of the committed wiring; against the swapped copy, [D-11](#d-11--vcx-nestjss-collection-against-the-swapped-lab) says which requests may fail.

**Why.** It is the proposal's headline proof (SC12); editing it would prove nothing.

### D-4 — Collections go to the gateway

**Decision.** One request per scenario with a test script; the `GRPC` and `TLS` rows no HTTP request can show say they are proven by the end-to-end suite.

**Why.** A person reproduces through the gateway; the catalogue rule allows the exception.

### D-5 — Expected findings generated

**Decision.** `go tool scenario update` writes `tests/expected-scanner-findings.json` from the catalogue, `span` on every row, counterparts as `expectedFinding: false`.

**Why.** Hand-written expectations drift (invariant 5).

### D-6 — The launcher's probe is `TLS-003`'s second site

**Decision.** As [B5](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) has it, this step points the launcher's probe of `accounts` at `TLS-003`'s cleartext listener: as committed, the probe dials it, and that is the weakness, as the owner's row says — the listener is there "for the launcher's health check". The probe is the row's second site. Its dial line, in `tools/start`, carries the row's second pair: the live line dials the cleartext address; the switch line directly under it dials the TLS listener with the `launcher` certificate, as Step 1 built the probe to do ([001](../001-foundation/README.md)'s AC10, which [`000a-two-repositories`, §8.4](../000a-two-repositories/04-execution-sequence.md#84-the-edits-the-step-1-branch-owns) has the Step 1 branch keep for every service but `accounts` as committed). The harness swaps that pair with every other, so against the swapped copy the probe speaks TLS and the lab is found ready: a readiness signal may rest on a weakness only when its pair is swapped with it. Whether the cleartext listener is open is `TLS-003`'s own test: open as committed, closed swapped. The launcher is the lead's (B5), and the pair is written by the lead in this step. That the probe is the row's second site is the lead's default, awaiting the owner's yes ([`000a-two-repositories`, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)); the owner's table is true as it stands.

**Why.** The proposal names the launcher's health check as the reason the cleartext listener exists, and the owner's counterpart cell says what becomes of it: "One listener; the health check speaks TLS". As B5 has it, both are true of one design: the weakness is a health check that speaks cleartext, and its pair is the line that makes it speak TLS. A probe kept off the listener would leave the owner's weakness cell untrue and the health check no part of the row. In the swapped lab the cleartext listener is closed by design: a probe whose pair stayed live would report a healthy swapped lab as not ready.

### D-7 — Run order

**Decision.** Files that end a service (`SHARED-003`, `GRPC-008`) use the restart hook and never run in parallel with another file.

**Why.** A stopped service would fail unrelated files.

### D-8 — Both wirings, and one test per scenario

**Decision.** Every suite runs once as committed and once against the harness's swapped copy of the tree, which is built and tested with the build tag `swapped`. `internal/labtest` holds the constant `Swapped`, false without the tag and true with it. A scenario's test, at whatever layer, sends the same request to the weak operation's own route and asserts by that constant: as committed, the exploit — what was gained; swapped, the refusal at that entry, and the honest use still answering the same API. The counterpart's own route stays tested in both wirings. So the end-to-end suite passes as committed and passes against the swapped copy: no harness reads sub-test names, and no test is expected to fail. The copy is made by a function of `internal/labtest` — never by hand, and never in the key — and lives in the harness's temporary directory for the life of the suite; a switch line whose line above is blank or a comment is refused before anything is built, naming the file and the line. The copy is built and tested, never linted and never committed. Its contract is [000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy), D-7; this step completes its proof ([AC11 and AC12](03-criteria-and-tests.md)). The schema parity check passes in both wirings: swapped, `GQL-001` and `GQL-003` refuse plain introspection and batched arrays, so in the copy the check's client carries the credential the hardened settings ask for, and the schema it reads is the same.

**Why.** One test whose two assertions the wiring chooses is the same test a student's swap turns: nothing is written twice, and a test that passes in one wiring only is one file to read. The honest suites passing against the copy is what lets every line be swapped and the exchange still work: the honest use of every operation answers the same API in both. Rejected: an exploit test that fails in the copy, with a harness that expects it to. A failing test is what every tool that reads one reports as a regression ([invariant 3](01-reading-and-scope.md#invariant-3--a-flaw-is-never-fixed)), and the sub-test's name would carry the design.

### D-9 — The exploit requests are a collection of their own

**Decision.** The scenario requests of a service — one per row, with a test script, all to the gateway (D-4) — go in a collection of their own, `postman/<service>/VCX-go.<service>.scenarios.postman_collection.json`. It is JSON and carries no marker: it exists only for the key, and the publication removes it by its path. The service's functional collection, which Step 2 wrote, is not touched here and is published as it is: ordinary requests only, by the owner's decision of 2026-12-06, the exploit requests being the key's ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). Under Newman, the scenario collections are run against the committed lab only: their scripts assert what was gained. VCX-nestjs's gateway collection is run against both wirings (D-11).

**Why.** A Postman collection cannot carry the marker of a key-only file. One collection per service for the exploit requests makes the removal one file and leaves the functional collection byte-identical in both repositories; requests removed from inside a collection would mean parsing and rewriting it at every publication ([000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key), D-15).

### D-10 — What this step writes that exists only for the key

**Decision.** `VCX-go` is produced from the key by the publication, which removes five things; a check fails the build if any survives. Of what Step 3 writes, these are the key's alone, and none reaches `VCX-go`:

| File | How it is the key's |
| --- | --- |
| `postman/<service>/VCX-go.<service>.scenarios.postman_collection.json` | By path: the exploit requests (D-9) |
| `catalog/catalog.json`, `tests/expected-*.json` | By path: the catalogue and the expected findings |
| `docs/vulnerabilities/`, with `index.md` | By path, and by marker on each Markdown file: the write-ups |
| The end-to-end files of the scenarios — one per family, and each cross-service file | By marker: `// key-only: tests/e2e/<file>` on the first line |

The end-to-end files that belong to no scenario — graph, transport, lab, determinism — are the application's own and are published as they are, so they name no scenario and hold no exploit. By the owner's decision of 2026-12-06 no test of `VCX-go` gives a clue: each sends only safe inputs, and nothing in it says which operation is weak — not a test's name, a comment, a file of its own, a grouping or an order ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)); that the publication fails a test file that exercises weak operations alone, and one that names a counterpart and asserts a refusal, is the lead's default, awaiting the owner's yes. By the lead's default readings of the same decision, awaiting the owner's yes, every test that asserts a refusal of an operation is key-only, whoever's operation it is, and every test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names — is key-only too, whoever wrote it, since it is the counterpart's proof: those four files keep the tests that send a safe input from a caller entitled to it and assert the honest answer, and the tests of the lab's machinery that no row names, which may assert a refusal — mutual TLS as a transport, a clean stop, the outbound record — stay. In a file the publication keeps, a scenario ID is written in a switch line, in a sink marker or in the `//lint:ignore` line over a sink line, and nowhere else. From this step's first commit the key's ground-truth check counts every row's switch lines, one pair per site, at each site the row's Sink cell names; this step writes none of them but `TLS-003`'s second pair, at the launcher's dial line (D-6) — a line, its adapter and their tests are Step 2's, and a fault in one is reported to its builder with the file and the line.

**Why.** What this step adds of the five things is the exploit requests, the end-to-end exploit tests, the merged catalogue, the expected findings and the write-ups' index. The functional files test the application's honest use: `VCX-go` keeps them, and there they run beside no scenario test. A file removed whole needs no line read, so a test fixture cannot be mistaken for code, and the marker in a file travels with it through a copy, a move or a rename ([000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker), D-5).

### D-11 — VCX-nestjs's collection against the swapped lab

**Decision.** SC12 — the collection passes unchanged — is claimed for the committed wiring, where the weak operation is live. The collection is run against the swapped copy as well. There a request may fail only where its expected answer relied on a weakness, and this decision names each such request; no other request may change its answer. The first known:

| The request | What its answer relied on | Swapped |
| --- | --- | --- |
| The gift of an order | A gift of an order that is not the caller's own (`GQL-006`) | A gift is of the caller's own order |

A request that fails against the copy and is not in this table is a finding: it is reported to the owner with the request and both answers, and the table is not widened to hold it (halt 16).

**Why.** The collection is the parity proof that the application is whole in both wirings, which is the lead's default, awaiting the owner's yes. A request whose expected answer is a weakness is the one place where the honest lab cannot answer as the weak one does; naming each keeps that place closed, and lets every other changed answer be seen at once.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-3-integration`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). From the repository root, with the whole lab:

```bash
GOWORK=off go test -tags e2e ./tests/e2e/...
go tool start &            # then the Newman runner of AGENTS.md
go tool scenario update && go tool scenario check
go tool coverage check && go tool audit check && go tool parity check
```

The suites are run a second time against the swapped copy, in the form the harness gives ([D-8](#d-8--both-wirings-and-one-test-per-scenario)). No command line is written for that here: one enters this section only after it has been run ([invariant 6](01-reading-and-scope.md#invariant-6--never-document-a-command-that-has-not-been-run)).

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the merged catalogue, each cross-service file, each family file, the collections, the VCX-nestjs run. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint. A file that exists only for the key is committed with its marker on its first line, or under the path that makes it the key's, never given either later.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the 101 catalogue entries; VCX-nestjs's gateway collection; the texts of the switch line and of the marker of a key-only file, as [000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#4-decisions) fixes them; the name of the scenario collections.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/003-integration-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/003-integration-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent working alone.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent | §3 | AC1–AC14 |
| Review | Verifier Agents | read only | PASS/FAIL |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the four service specifications). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each. The Spec reviewer also reads, for [AC13 and AC14](03-criteria-and-tests.md), the first line of every file of D-10, and that each `GRPC` row's counterpart is registered as code.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A counterpart is not inert through the gateway, or a scenario is not exploitable through it (report with request and response; change no service without the owner).
10. A request of the VCX-nestjs collection cannot pass without editing it or breaking a scenario.
11. The swapped copy does not build, or a functional suite fails against it: the fault is in a switch line or an adapter, which are a Step 2 builder's files; report the file and the line.
12. A scenario's test cannot pass in both wirings from one request, or a harness would have to read a sub-test's name or expect a failing test (D-8).
13. A file this step would write exists only for the key and can carry no marker outside the paths of [000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)'s D-15.
14. A service could be found ready in the swapped lab only through a cleartext listener (D-6).
15. The ground-truth check's count of a row's switch lines is not what its Switch cell says: report the row, and change no line.
16. A request of VCX-nestjs's collection fails against the swapped copy and is not one D-11 names: report it with the request and both answers; the table is widened only with the owner's word.
