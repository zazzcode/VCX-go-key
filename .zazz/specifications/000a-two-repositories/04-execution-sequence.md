# 000a-two-repositories, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## Contents

- [8. TDD Entry Point + Prescriptive Execution Sequence](#8-tdd-entry-point--prescriptive-execution-sequence)
  - [TDD Entry Point](#tdd-entry-point)
  - [Prescriptive Execution Sequence](#prescriptive-execution-sequence)
  - [8.1 This pull request's commits, in order](#81-this-pull-requests-commits-in-order)
  - [8.2 Where later work lands](#82-where-later-work-lands)
  - [8.3 What each revised specification carries](#83-what-each-revised-specification-carries)
  - [8.4 The edits the Step 1 branch owns](#84-the-edits-the-step-1-branch-owns)
  - [8.5 What the plan, the architecture and the agent definitions say](#85-what-the-plan-the-architecture-and-the-agent-definitions-say)

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

No new code; the first record is AC8's check on this specification, before its first commit:

```text
AC8: every relative link and anchor of the seven files resolves; none is 400 lines or more → exit 0
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations. This pull request comes first; where each later piece of code is written is [8.2](#82-where-later-work-lands).

### 8.1 This pull request's commits, in order

The branch's commits, each made when the one before it is green. The first five are made in the drafting run, by this specification's writer, each by explicit path; the rest are made from the other agents' files, in this order, and the lead opens the pull request as a draft. The commits after the eleventh are the finish agent's, one per kind of change: the owner's answers; the publication's form; the README rule and the mark; the links; the reconciliation's leftovers; the publication's form again, in five pages a sweep found; the `TLS-003` cell back in the owner's table, the ruling on the probe becoming the lead's default; the owner's decision on the tests of `VCX-go`; and the record of them in this list and in §13.

| # | Commit | Files |
| --- | --- | --- |
| 1 | `docs(specs): 000a, two repositories: the answer key and the weak application` | This specification, alone |
| 2 | `docs(architecture): ADR-015, two repositories: the key and the lab` | The record; one row of `.zazz/architecture/decisions/README.md` |
| 3 | `docs(agents): two repositories, invariant 15, the switch line and the key-only marker` | `AGENTS.md` |
| 4 | `docs(specs): the index lists 000a` | One row of `.zazz/specifications/README.md` |
| 5 | `docs(specs): 000a says what a swap leaves unused` | This specification's [§13](06-change-log.md#13-implementation-and-review-change-log) entry of the same day: D-3, D-6, AC4 and AC14 |
| 6 | `docs(plan)`: the plan and the architecture pages | `.zazz/project/`, `.zazz/architecture/`, as §3's table names |
| 7 | `docs(port-map)` and `docs(specs)`: the Switch column; 002a to 002d | The port map's README and four pages; the four specifications |
| 8 | `docs(specs)`: 003 to 005 | The three specifications |
| 9 | The root `README.md` | `README.md` |
| 10 | The agent definitions | `.zcode/agents/` |
| 11 | The lead's rulings of 2026-12-06, made after seven agents had reported | This specification's [§13](06-change-log.md#13-implementation-and-review-change-log) entry and the sections it names; the record; `AGENTS.md` invariant 10; the four map pages and 002a to 002d, each service in a commit of its own; the plan pages and 003's one phrase, where a ruling made a sentence untrue; 005's paragraph on the rehearsal |
| 12 | The owner's answers and decisions of 2026-12-06; the README rule and the mark; the links; the reconciliation's leftovers; the `TLS-003` cell back in the owner's table; the owner's decision on the tests of `VCX-go` | This specification's [§13](06-change-log.md#13-implementation-and-review-change-log) entries after the third; [ADR-015](../../architecture/decisions/ADR-015-two-repositories-the-key-and-the-lab.md) and its row; `AGENTS.md`; `README.md`; the plan pages; the four map pages; 002a to 002d; 003 to 005; `.zazz/project/services/`; the testing strategy; the agent definitions |

**The edits of `AGENTS.md`** (commit 3, one word of commit 6's run, commit 11, and the owner's decisions of 2026-12-06, which reword the second and the fourth and add a sentence to the seventh): these and no others. [AC2](03-criteria-and-tests.md#61-this-pull-request) compares the file with them.

1. *Invariants, the preamble* — "the last four are new in Go" becomes "the last five are new in Go".
2. *What this is* — two repositories, a sentence each, and the last sentence kept:

   > **What this is:** two repositories. `VCX-go-key` is the answer key: the Go lab of VCX (Vulnerable Crypto Exchange), a deliberately vulnerable application built to test vulnerability scanners — a gateway that serves the same client API as VCX-nestjs, three services behind it speaking gRPC over mutual TLS — with its catalogue, its protected counterparts and the switch line of every row; on GitHub it is `zazzcode/VCX-go-key`, renamed by the owner on 2026-12-06 and public by the owner's choice. `VCX-go` is the weak application with no answers in it: the same application, produced from the key by a tool that removes five things (that it keeps the application whole is the lead's default, awaiting the owner's yes), so that the flaws are found and not read; its README names every weakness by class, with the CWE and a count, and no file, no function and no route. The flaws are the product.

3. *Documentation model* — one clause at the end: "`VCX-go` carries no `.zazz/`."
4. *Branch policy* — one sentence at the end, as the owner's decision of 2026-12-06 on a publication rewords it: "`VCX-go`'s only branches and pull requests are the publication's, and nothing else writes its `main`."
5. *Shared-file coordination* — the tool, the marker texts, the folder of the application's own files and both CI workflows belong to the lead; a builder writes the switch lines of its own rows and the first-line marker of its own key-only files.
6. *Read only what applies*, item 2 — one clause at the end, sending a builder to this specification for its switch lines:

   ```text
   and [000a-two-repositories](.zazz/specifications/000a-two-repositories/README.md) for its switch lines and its key-only files
   ```
7. *Invariants* — 1 and 3 unchanged. 4 ends with the sentence: "In `VCX-go` the counterparts exist as the application's own operations, and nothing names them." 7 adds, before its full stop: "and the tree of `VCX-go` is written by the publication, never by hand". 12 takes the words of [D-9](02-decisions-and-rules.md#d-9--invariant-12-keeps-its-meaning): "The hardened value is code that runs: in the services that are not the row's sink, and in the row's own service once its switch line is swapped", its examples kept, and "A comment is never the counterpart itself." at the end. A new 15: "**`VCX-go` holds no answer.** The five things are removed by the publication, and a check fails the build if any survives. By the owner's decision of 2026-12-06, every test of `VCX-go` sends only safe inputs: no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order."
8. *Invariant 10* — its last sentence, which said the sink marker was the one place a flaw is named: "The marker comment on the sink line (`// SQL-003 / CWE-89: …`) and the switch line under the live one are the two places a flaw is named in the key."
9. *Go in this repository* — one bullet: a switch line is one physical line, directly under the live line it swaps with; a key-only file begins with the marker; the texts are in this specification.
10. *Repository commands* — unchanged: none yet.

**The index row** (commit 4), after the row of 000 and before the row of 001:

```text
| [`000a-two-repositories`](000a-two-repositories/README.md) | 0a — Two repositories | `phase-0a-two-repositories` | Drafted 2026-12-06 on the owner's decision of that day, awaiting greenlight |
```

### 8.2 Where later work lands

| Step | Where | What lands | Verified by |
| --- | --- | --- | --- |
| Step 1, phase 7 | `phase-1-foundation`, pull request #3 — after 001 is revised as [8.4](#84-the-edits-the-step-1-branch-owns) lists and the owner has approved the change there | The tool: the publication, which renders the README's list from the catalogue ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)), and the check, with its rule for that README and its rule for a test file that gives a map ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). The harness's function that makes the swapped copy, built and tested with the build tag `swapped`, and its constant `Swapped`. The pattern switch line, in each service's pattern RPC. `application/` and its five files. The marker on every file that exists only for the key, from the day it is written. The ground-truth check extended to count a row's switch lines, proven on a fixture entry. CI: two more jobs in the key's workflow; the application's own workflow, written in `application/`. | AC10, then AC11 to AC14 by the tool's tests. 001 carries them |
| Step 2, each builder | `phase-2a-accounts`, `phase-2b-trading`, `phase-2c-notifications`, `phase-2d-gateway` | With each scenario, in the same commit as its marker, its test, its documentation and its catalogue entry, which carries `signpost` where the weak operation's name gives a hint ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)): its pair, where its Switch cell says, and the key-only file its row names where it has one: an adapter, or a copy of the weak operation with its weak line replaced. The marker on every key-only file it writes. A `//lint:ignore` over a sink line only. By the owner's decision of 2026-12-06, every test, fixture and functional request it writes that is not key-only sends only safe inputs, and none says which operation is weak ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). | AC16 and AC19, its own rows. 002a to 002d carry it |
| Step 3 | `phase-3-integration` | Both wirings through the gateway: the suites against the swapped copy, in which each scenario's test asserts by `Swapped` the refusal at the weak operation's own route, and the whole suite passes. The scenario collections are run by Newman as committed only. The scenario requests, in a collection of their own per service. The end-to-end files of the scenarios, key-only; every other file this step writes sends only safe inputs and says nothing of which operations are weak ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). The count of AC16 green over the 101. | AC14, AC15, AC16, AC18, AC19. 003 carries them |
| Step 4 | the Step 2 branches | Nothing new: the pins are the same in both trees, and the audit snapshot and the audit tool are key-only from Step 1 | 004; AC17's byte-identical module files |
| Step 5 | `phase-5-release-verify` | The publication, from a clean clone of the key's `main`: a branch pushed to `VCX-go` and one pull request there, whose body carries the check's result, which the owner merges ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)); the verification of `VCX-go` — from a clean clone of it once the owner has created it, and until then from the directory the publication wrote | AC11, AC12, AC13, AC17, AC19. 005 carries them; then one version number tags both repositories, by the owner's hand ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)) |
| VCX-nestjs | not in this plan | The same split, later: the same API at the edge, so that one UI repository serves both | its own plan |

**The pattern switch line.** Step 1 has no row, and its first invariant stays: no marker, no vulnerable line, no catalogue entry. Each service's pattern RPC carries one switch line that names no scenario. Its live line is the handler's own call; its statement makes the same call, so that swapping the two changes nothing a test can see. It is there so that three things are proven on real code before any row exists: the tool removes it, the check passes on what is left, and the harness's copy builds and passes Step 1's suites. It is also the line a Step 2 builder copies. It stays in the key and is never published.

**001 is approved and in implementation.** Its revision is a change to a contract the owner approved on 2026-12-05: it is made in place, recorded in 001's §13, and put before the owner in its pull request before any of phase 7's second half is built.

### 8.3 What each revised specification carries

| Specification | Section | What it says |
| --- | --- | --- |
| 002a, 002b, 002c, 002d — each | §2, the invariants | A new invariant: each row a client can reach has its pair, in the form fixed in this specification's [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form), where its Switch cell says; a key-only file begins with the marker |
| | §4, the decisions | The pair lands in the same commit as its scenario — its marker, its test, its documentation and its catalogue entry. The swapped line calls the counterpart directly where the builder's proto gives the two one request and one reply (preferred); otherwise through an adapter, a key-only file named for its operation that composes safe operations and holds no logic of its own; and where no short adapter can serve the route, a key-only copy of the weak operation with its weak line replaced, which the row's Note names. One test per scenario, asserting by `Swapped`, passes in both wirings. The files that hold a scenario's tests are key-only. A `//lint:ignore` stands over a sink line only. By the owner's decision of 2026-12-06 nothing in a test file that is published says which operations are weak: the honest use is tested in the service's ordinary test files, in one style, sending only safe inputs ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)) |
| | §5, the rules | The builder writes the switch lines of its own rows and the marker of its own key-only files. It halts on a swapped line that would be logic of its own, on a pair that could stand only on a line [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) does not allow, or on a key-only file that can carry no marker outside the paths of this specification's [D-15](02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) |
| | §6 and §7 | Acceptance criteria, with what verifies each: every scenario of the service has its pair as its cell says; every key-only file begins with the marker; a `//lint:ignore` stands over a sink line only; the service's suites pass in both wirings; nothing in a file that is published says which operations are weak. The scenario matrix is not changed |
| | §8, the sequence | "One scenario, one commit" names the switch line and the marker among what the commit holds. The functional Postman requests are published as they are; the scenario requests are Step 3's |
| | §13 | An entry dated 2026-12-06 |
| 003-integration | §4 | Both wirings: the suites run once as committed and once against the swapped copy, built and tested with the build tag `swapped`; in the copy a scenario's test asserts by `Swapped` the refusal at the weak operation's own route, and the whole suite passes in both. The scenario collections — the exploit requests — are run against the committed lab only, their scripts asserting what was gained. VCX-nestjs's gateway collection passes as committed and is run against the swapped copy too: a request of it that no longer passes there is one whose expected answer relied on a weakness, and the specification names each. The schema parity check passes in both wirings, its client carrying in the copy the credential the hardened settings ask for. The scenario requests of a service go in a collection of their own, `VCX-go.<service>.scenarios.postman_collection.json`, key-only by path; the functional collection is published, with ordinary requests only. The end-to-end files of the scenarios are key-only. No test of `VCX-go` gives a clue ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)) |
| | §6 and §7 | AC14, AC15, AC16, AC18 and AC19, carried by number |
| | §8 | A step that makes the swapped copy and runs the suites against it, built and tested with the tag `swapped`; a run of VCX-nestjs's collection against each wiring; a step for each service's scenario collection |
| | §13 | An entry dated 2026-12-06 |
| 004-dependency-pins | §4 | A builder's pins change nothing: the same `go.mod` in both trees. The audit snapshot is key-only by path and the audit tool by marker, so of the pins only the pins reach `VCX-go` |
| | §13 | An entry dated 2026-12-06 |
| 005-release | §4 | The publication, by the lead, after the owner merges to the key's `main`, from a clean clone; the verification of `VCX-go` from a clean clone of it once it exists, and until then from the directory the publication wrote. The evidence in the key's run log and in the pull request; that the publication takes the key's `main` at one commit and a rehearsal of another does not count; and one version number tags both repositories, by the owner's hand, the key's tag message naming the commit the publication took |
| | §6 and §7 | AC11, AC12, AC13, AC17 and AC19, carried by number: the diff of the two trees, one failing run of the check on a scratch copy, two publications compared |
| | §8 | A phase for the publication |
| | §13 | An entry dated 2026-12-06 |

### 8.4 The edits the Step 1 branch owns

Seven documents are being changed on `phase-1-foundation`, and the specifications index is edited there too. Their edits are not made in this pull request; they are made there, in one commit of that branch, in the places named here.

| Document | Where | The edit |
| --- | --- | --- |
| `.zazz/specifications/001-foundation/README.md` | The metadata block; §0 Capability | "Deliverable" and "Decomposition rationale" name phase 7's second half: the publication, the swapped copy, CI for both trees. §0 gains a sentence for the tool, the pattern switch line, the harness's copy and the application's own files |
| `001-foundation/01-reading-and-scope.md` | §1.c; §2; §3 | §1.c adds this specification (its §4, [6.2](03-criteria-and-tests.md#62-carried-into-later-steps) and this section). §2 gains an invariant: a key-only file begins with the marker, and a switch line has the form this specification fixes. §3's In Scope adds `tools/publish/`, `application/`, the harness's file and CI's two jobs, and its row for `catalog/` counts six new fields, `signpost` among them ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)). Its Out Of Scope keeps "any scenario": the pattern switch line is none — no marker, no ID, and both its lines safe |
| `001-foundation/02-decisions-and-rules.md` | §4: D-11, D-13, and one new decision; §5 | D-11's list of tools gains `publish`. D-13's table gains three rows, by purpose only, as that table plans: the publication, which renders the README's list from the catalogue ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)), the check, with its rule for a test file that gives a map ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)), the swapped copy. A new decision, at the next free number, fixes the pattern switch line as [8.2](#82-where-later-work-lands) says, and says that the harness's copy is built and tested with the build tag `swapped` and that `internal/labtest` holds the constant `Swapped` — false without the tag, true with it. §5's halt conditions gain: the check fails on the published tree; the swapped copy does not build; a module's `go.mod` other than the root's would change. §5 says that every test Step 1 writes, which the publication keeps, sends only safe inputs and marks no weak operation ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)) |
| `001-foundation/03-criteria-and-tests.md` | §6; §7 | §6 gains acceptance criteria carrying AC10 to AC14 of this specification, by number. §7 names the fixture tree and the tests' intents of this specification's §7, the test file that gives a map among them |
| `001-foundation/04-execution-sequence.md` | §8, Phase 7; the skeleton | Phase 7 gains its second half, in order: the harness's function and the pattern switch line first, then the tool, `application/`, and CI's two jobs. Its first half notes that `tools/{scenario,audit,coverage}` and their tests are key-only from the day they are written. The skeleton gains `application/` as [D-14](02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files) draws it |
| `001-foundation/05-completion-and-prompt.md` | §9; §12 | §9 gains two items: the published tree's check green in CI, and the swapped copy's suites green in CI. §12's prompt names this specification |
| `001-foundation/06-change-log.md` | §13 | An entry dated the day of the revision: what changed (the documents of this table), why (the owner's decision of 2026-12-06), and that it was put to the owner in the pull request |
| `ADR-001` (one Go module per service) | Consequences | One sentence: the tools that exist only for the key, and the publication itself, are `tool` directives of the root module in the key alone; the published root module is made true by a command, and no other module's `go.mod` differs between the two trees |
| `ADR-008` (the OWASP mapping) | Consequences; its row of the decisions index | One sentence: the catalogue and its fields exist in the key only; `VCX-go` carries no catalogue, and the check refuses a catalogue ID in it. And one: the schema's sixth new field is `signpost` ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)), so the index row says six |
| `.zazz/architecture/project.md` | §9 Decisions; §10 Risks | §9 gains the row of ADR-015. §10 gains a risk — an answer survives the publication — with its mitigation: the check, in CI and in the publication |
| `.zazz/architecture/repository-layout.md` | §1 Shape; §4 Conventions; §6 Branches | §1's tree gains `application/` and `tools/publish`, and marks `.zazz/`, `.agents/`, `.zcode/` and `catalog/` as the key's own. §4 gains two bullets: the switch line's form and the marker's text, citing this specification; its lint bullet keeps its rule and adds that the line is removed by the publication. §6 gains the sentence of `AGENTS.md`: `VCX-go`'s only branches and pull requests are the publication's, and nothing else writes its `main`; and one clause: at Step 5 one version number, by the owner's hand, tags both repositories ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)) |
| `.zazz/architecture/service-communication.md` | Where a direct caller with the `tool` certificate is spoken of; where `TLS-003`'s cleartext listener is spoken of | One sentence: a row that no entry wires is reached by such a caller, has no switch line, and its Switch cell names the counterpart RPC a caller uses instead. One sentence: the launcher's readiness probe uses the mTLS listener, through the lab's dialer, in both wirings, never the cleartext one; whether that listener is open is `TLS-003`'s own test ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)) — the lead's default, awaiting the owner's yes, and the owner's table is unchanged |
| `.zazz/project/scenario-catalog.md` | The page's first paragraph; §7 The catalogue entry | The page says it is the key's own and is never published. §7 says that an entry's `test`, `e2e` and `documentation` name key-only files. §7's table gains a sixth field, `signpost`, hand-recorded with the row as `span` is ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)) |
| `.zazz/specifications/README.md` | "Rules for this repository", the sixth rule | "A weakness is not done until its marker, **its switch line**, its both-directions test, its Postman request, its documentation and its catalogue entry are in the same commit." |

**Before `VCX-go` is created.** The new repository does not exist yet. Until it exists, a link or a command that names `zazzcode/VCX-go` still reaches the key, which the owner renamed on 2026-12-06; once an empty `VCX-go` exists, the same link or command reaches it and finds nothing. So the texts that still send a reader or a command to the old name are repointed in this commit of the Step 1 branch — the links to the key's pull requests, 001's among them — and `VCX-go` is created only after that branch's pull request is merged.

### 8.5 What the plan, the architecture and the agent definitions say

| Document | What it says |
| --- | --- |
| `.zazz/project/implementation-plan.md` | §1 gains Step 0a: who, its branch, its deliverable, this specification. §3 (Step 1) names phase 7's second half. §4 (Step 2): a builder writes the switch line of each of its rows and the marker of each of its key-only files, in the same commit as the scenario. §5 (Step 3): both wirings. §7 (Step 5): the publication. Step 1's Documentation row says what the README of `VCX-go` holds and that the tool renders its list ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)); Step 2 says the catalogue entry's `signpost` ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)) |
| The project pages that state what the repository is | Two repositories, as [D-1](02-decisions-and-rules.md#d-1--two-repositories-one-application) says; what the owner decided and answered on 2026-12-06, as the owner's decision; what goes beyond it as the lead's default awaiting the owner's yes |
| `.zazz/architecture/security-model.md` | §5, "As a twin operation": a step for the switch line, under the handler's live line and where the row's Switch cell says, and a step for the marker on the scenario's key-only files. §5, "As a setting": the pair on the wiring line or the sink's own weak line, whichever the row's cells name; one pair per site a row's Sink cell names. The `GRPC` counterpart rule keeps the words of this specification's [D-9](02-decisions-and-rules.md#d-9--invariant-12-keeps-its-meaning) |
| `.zazz/architecture/testing-strategy.md` | §2 (the harness): the swapped copy, built and tested with the build tag `swapped`; the constant `Swapped`. §3: both wirings. §6 (ground truth): the tools and files that are key-only, and what the publication checks, the README of `VCX-go` by its own rule ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)). §8 (CI): the two jobs |
| The architecture pages that state what the repository is | As for the project pages |
| `README.md` | What [AC6](03-criteria-and-tests.md#61-this-pull-request) says |
| `.zazz/project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md` | One dated line under B5, its row unchanged: the lead's default, awaiting the owner's yes, replaces the sentence that had Step 3 move the launcher's probe to the cleartext listener; the probe stays on the mTLS listener in both wirings, and the owner's table of `TLS-003` still reads "for the launcher's health check" until the owner answers ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)) |
| `.zcode/agents/service-builder.md` | Under "Go in this repository": the switch line — its form, where it goes, that it lands with its scenario — and the marker on its key-only files; a lint-ignore over a sink line only. Under "Where you work": it writes those two, and nothing else shared |
| `.zcode/agents/service-reviewer.md` | Its list of findings gains: a switch line missing, misplaced or wrongly formed; a key-only file without its marker; safe code commented out; a scenario ID outside a switch line and a sink marker |
