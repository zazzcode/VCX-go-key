# 000a-two-repositories, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
  - [1.b The owner's decision, and the documents around it](#1b-the-owners-decision-and-the-documents-around-it)
- [2. Invariants](#2-invariants)
- [3. Scope](#3-scope)

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first. A builder about to write a row's safe path may read [D-2](02-decisions-and-rules.md#d-2--where-a-switch-line-is), [D-3](02-decisions-and-rules.md#d-3--what-the-swapped-line-does), [D-5](02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker), [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) and the Switch column of its own service's map page, and nothing more.

### 1.b The Owner's Decision, And The Documents Around It

**The owner's decision of 2026-12-06, in chat, as the lead relayed it to the drafting:**

> One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live.

What the owner decided that day is the split itself: `VCX-go` becomes two repositories. Later the same is to be done to VCX-nestjs, so that both applications keep the same API and one UI repository serves both.

**The owner's answers of the same day, 2026-12-06, in chat, as the lead relayed them to the drafting:**

> the main change in philosophy is to have a completed separate answer-key repo and the base repo VCX-go is a test for AI agent or SAST or human

> the VCX-go should not provide the answers ... esp is the test is being given to an LLM agent that can read the source and use the info in the repo to 'cheat' and solve the problem ... the user needs to look in the -key repo for how to solve or the answers ... the updated readme in VCX-go can call out all the vulns demonstrated but not show where they are in code or what route

> the VCX-go should be a go app with 1 gateway graphql microservice and 3 star pattern microservices

> the answer-key repo can be public for now .. I can change later

> once all done we will need to push both the -go and -go-key branches to GH and create PRs for each repo with updates

> for VCX-go we will have tests in place that do not give clues to the vulnerabilities ... these tests should only be in the -key repo. we do not want the 'test' repo to give the student or agent how to find the flaws based on tests

> tests in VCX-go should not pass in exploits ... only safe examples

> there are tests in VCX-go but they do not demonstrate exploits ... only safe inputs payloads

**What the owner decided and answered that day.** Each is written in every document as the owner's decision, with its date, and as no more than the owner's words say:

- **`VCX-go` holds no answer, and is the test** — for an AI agent, a SAST tool or a person. `VCX-go-key` is the complete, separate answer key.
- **The owner renamed the repository that day:** `zazzcode/VCX-go` is `zazzcode/VCX-go-key` on GitHub.
- **The key is public, by the owner's choice.** No document asks for private and none lists it as open; the owner may change it.
- **The README of `VCX-go`** says in its first lines that it is a test with no answers in it and that the answers are in `VCX-go-key`; it names every weakness demonstrated, by class, with the CWE and a count, and beside that list nothing else of the flaws — no scenario ID, no file, no function and no route ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)).
- **A publication is a branch and a pull request.** As the lead reads the last of these words: a branch pushed to `VCX-go` and one pull request there, which the owner merges; nothing is ever written to that repository's `main` directly, and `VCX-go` has no other branch and no other pull request. The pull request's body carries the check's result ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).
- **The tests of `VCX-go` send only safe inputs.** The last three of these words: no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**What goes beyond the owner's words is the lead's default, awaiting the owner's yes.** In every document it is written as that, never as the owner's decision, and it is put to the owner first, in [part 5](05-completion-and-prompt.md#for-the-owner):

- **The application stays whole in `VCX-go`**: only the five things are removed ([D-1](02-decisions-and-rules.md#d-1--two-repositories-one-application)). The owner restated the architecture — one gateway and three services in a star — and did not contradict the reading when the lead stated it. Asked for a suggestion on the app's normal features staying beside the weak ones they were copied from, the lead suggested that they stay, and that the key mark each name that gives a hint ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)). The owner's words read to the letter would also remove every safe operation that is a counterpart: about 60 of the 117.
- **The publication** is run by the lead, by a local command, after a merge to the key's `main`. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1 ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).
- **The rest of the design**: the safe path of each row, joined by the switch line of its process's start (since [001a-the-switch](../001a-the-switch/README.md), 2026-12-16; until then a switch line and its pair at each site), the copy for eleven rows, the README's list rendered from the catalogue ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)), `SECURITY.md` among the application's own files ([D-14](02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)), one version number on both repositories, the launcher's probe as `TLS-003`'s second site — its safe path standing with every other, so that the safe lab is found ready, and the owner's table true as it stands ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). Of [D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs), the check that fails a test file exercising weak operations alone and one that names a counterpart and asserts a refusal, and how its first part is read — every test that asserts a refusal of an operation is key-only, whoever's operation it is, and every test that asserts a refusal or a containment of a counterpart is, whoever wrote it — which are the lead's defaults too.

The design this specification changes:

- [`security-model.md`](../../architecture/security-model.md) — §5 (how a flaw is added, as a twin and as a setting), §6 (the HTTP-sink rule).
- [`testing-strategy.md`](../../architecture/testing-strategy.md) — §2 (the harness), §3 (both directions), §6 (ground truth), §8 (CI).
- [`repository-layout.md`](../../architecture/repository-layout.md) — §1 (the tree), §4 (the conventions: the sink marker, the lint-ignore, neutral names), §6 (branches).
- The [port map](../../project/port-map/README.md) — §2 (how to read a row); the Switch column of [gateway.md](../../project/port-map/gateway.md), [accounts.md](../../project/port-map/accounts.md), [trading.md](../../project/port-map/trading.md) or [notifications.md](../../project/port-map/notifications.md).
- ADRs [011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md) and [012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md).
- [`requirements.md`](../../project/requirements.md) — "Lab content" (FR-8.1 to FR-8.9) and "Tests and automation" (FR-9.1 to FR-9.7).
- [`project-plan.md`](../../project/project-plan.md) — §3 (G1, G4, G7), §4 (SC1, SC2, SC12).

### 1.c Prior Specifications In This Delivery Effort

- [`000-plan-and-port-map`](../000-plan-and-port-map/README.md) — [D-3](../000-plan-and-port-map/02-decisions-and-rules.md#d-3--paths-follow-repository-layout): a twin's code in files of its own. A row's safe path keeps that rule: where it is a key-only copy of the operation it is in a key-only file of its own, and the counterpart stays where it is.
- [`001-foundation`](../001-foundation/README.md), as it stands on `phase-1-foundation` — D-11 (the tools), D-13 (the planned commands), Phase 7 of its execution sequence. This specification changes that contract; [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns) lists the edits, to be made on that branch.
- [`002a-accounts`](../002a-accounts/README.md), [`002b-trading`](../002b-trading/README.md), [`002c-notifications`](../002c-notifications/README.md), [`002d-gateway`](../002d-gateway/README.md) — §6.1 of each, its scenario matrix: what a row's test is today.
- [`003-integration`](../003-integration/README.md) — D-1, D-2, D-4. [`005-release`](../005-release/README.md) — D-1, D-4.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" | Once this change is in, fifteen: 1 and 4 (a flaw is never fixed; a counterpart for every row, in both repositories), 7 (the tree of `VCX-go` is written by the publication), 9, 10 (a flaw is named on its sink line, and nowhere else in a file the publication keeps, since [001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-8--where-a-scenarios-id-is-written-in-a-published-file-on-the-sink-marker-alone)), 12, 15 |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | The sink marker; the lint-ignore over a marked line; neutral names; sizes; commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | The safety rails; how a flaw is added; the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

None. This change writes no code, and `main` at `2e95588` holds no Go file: the code this specification speaks of is written in Steps 1 to 3, from its own step's specification.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §1 (who does what).
- The [ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) — how an open reading is recorded until the owner answers it.

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — No row is added, dropped or moved; the operation and scenario tables are unchanged

The port map keeps its 101 rows (gateway 26, accounts 31, trading 27, notifications 17), each with its sink, its counterparts, its span and its CWE. The Switch column says where a row's safe path stands and what it calls; it moves nothing. The scenario tables of the four service specifications, the catalogue's §3 and the scenario matrices of 002a to 002d stay as they are. A Note cell changes only where a sentence became untrue, the row uses a key-only copy, or the row's second site is the launcher's probe, whose safe path is Step 3's — twelve rows, as [AC4](03-criteria-and-tests.md#61-this-pull-request) names them. One Sink cell differs from `main`, `TLS-003`'s, and every other Sink cell is as on `main`: it names its second site, the launcher's probe, as the six other rows with two sites name theirs. It is legitimate, and no sink moves: the owner's own weakness cell says the cleartext listener is there "for the launcher's health check", so the health check's dial is part of the weakness as the owner describes it; the cell is `main`'s word for word, with the second site after it, and no row is added, dropped or moved. The operation and scenario tables are byte-equal to `main`: they are the owner's, as 000's INVARIANT 2 says of a row, and what does not fit is reported, not changed. The owner's `TLS-003` row is true as it stands: as the lead's default, awaiting the owner's yes, the launcher's probe is the row's second site, and its safe path is written in Step 3 ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).

### INVARIANT 2 — No safe code is removed from the application

Every operation the plan gives the exchange is in both repositories, weak and safe alike. The publication removes the five things and nothing else. This is the lead's default, awaiting the owner's yes: on 2026-12-06 the owner restated the architecture and did not contradict the reading when the lead stated it ([§1.b](#1b-the-owners-decision-and-the-documents-around-it)); no document says the owner decided it.

### INVARIANT 3 — Nothing safe is a comment, and the weak operation is the code

Nothing safe is commented out. The weak operation is the code the application is built on, written once in the files the publication keeps; each row's safe path is code that runs, in a key-only file at each site its Sink cell names; and the counterpart's code is live in both repositories: compiled, linted and tested on every change. The key runs vulnerable by default (`VCX_LAB_MODE` unset or `vulnerable`) and safe as a whole with `VCX_LAB_MODE=safe`, by the owner's words of 2026-12-16 and 2026-12-17 ([001a-the-switch](../001a-the-switch/01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)): as the key starts, the weak operation answers, and a test that proves a flaw stopped being exploitable then is a regression.

### INVARIANT 4 — `VCX-go` holds no answer

The five things are removed by the publication, and a check fails the build if any survives in what would be published.

### INVARIANT 5 — No code, and no command that has not been run

This change writes documents only. `go tool publish` is planned; no document gives a command line for it, for the check or for the swapped copy until each has been run.

### INVARIANT 6 — Nothing changes on GitHub

The owner renamed the key on 2026-12-06. By this change nothing else does: it renames nothing, creates no repository and publishes nothing. `VCX-go` is created on the owner's yes, and its `main` is written only by the owner's merge of a publication's pull request ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).

### INVARIANT 7 — "The owner decided" is written only of what the owner decided

With its date, 2026-12-06, and as no more than the owner's words say: the two repositories; that `VCX-go` holds no answer; the rename; that the key is public for now; what the README of `VCX-go` names; how a publication reaches `VCX-go`; that the tests of `VCX-go` send only safe inputs ([§1.b](#1b-the-owners-decision-and-the-documents-around-it)). Everything else in this change is "the lead's default, awaiting the owner's yes".

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** One design is said by a dozen documents. A builder's switch line, the tool that removes it, the map's Switch column, the invariants and the agent definitions are each checked against the others; in two pull requests they could disagree without anyone seeing it. Rejected: one pull request for the contract (this specification, the decision record, `AGENTS.md`) and one for the documents that apply it.

**Review units owned by this specification.**

- The Step 0a PR — this specification and the documents of the table below; evidence: AC1 to AC9, each with what verified it.
- The contract for later steps, carried into their specifications by number — AC10 to AC19; evidence: where it lands is [§8.2](04-execution-sequence.md#82-where-later-work-lands).

### Strict Scope Constraint

Every file modification lives under the paths of the table below. If implementation surfaces a need to modify outside this scope, stop and surface it to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `.zazz/specifications/000a-two-repositories/` | New | This specification |
| `.zazz/architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md`; `decisions/README.md` | New; Modified | The decision record, and one row for it |
| `AGENTS.md` | Modified | The edits of [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order)'s list — the third commit's, its second item as the owner's answers of 2026-12-06 reword it, the preamble's one word, invariant 10's sentence and invariant 15's, by the owner's decision of that day on the tests — and no others |
| `.zazz/specifications/README.md` | Modified | One index row; and the links to the key's pull requests in the rows of 000, rewritten to the renamed repository |
| `.zazz/specifications/000-plan-and-port-map/README.md`, `01-reading-and-scope.md`, `06-change-log.md` | Modified | The links to the key's pull requests, and nothing else: each rewritten to the renamed repository |
| `.zazz/specifications/002a-accounts/`, `002b-trading/`, `002c-notifications/`, `002d-gateway/`, `003-integration/`, `004-dependency-pins/`, `005-release/` | Modified | Each carries its part of the design: [§8.3](04-execution-sequence.md#83-what-each-revised-specification-carries) |
| `.zazz/project/port-map/README.md`, `gateway.md`, `accounts.md`, `trading.md`, `notifications.md` | Modified | The Switch column, and how to read it; and one Sink cell, `TLS-003`'s, which names its second site as [INVARIANT 1](#invariant-1--no-row-is-added-dropped-or-moved-the-operation-and-scenario-tables-are-unchanged) admits it |
| `.zazz/project/services/<service>.md`; `.zazz/project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md` | Modified | Only what a ruling made untrue: the scenario tests are the key's (`notifications`, §9); and, under B5 of the note, one dated line saying that B5 stands as it was written and that the launcher's probe of `accounts` is `TLS-003`'s second site, its pair written in Step 3 — the lead's default, awaiting the owner's yes. No operation or scenario table changes: the owner's `TLS-003` row is true as it stands |
| `.zazz/project/` and `.zazz/architecture/`, their pages that state what the repository is, the implementation plan, the security model and the testing strategy | Modified | They say two repositories, as this specification does: [§8.5](04-execution-sequence.md#85-what-the-plan-the-architecture-and-the-agent-definitions-say) |
| `README.md` | Modified | The two repositories |
| `.zcode/agents/service-builder.md`, `service-reviewer.md` | Modified | What a builder writes of this design, and what a reviewer looks for |

### Out Of Scope

- Any row: none added, dropped or moved. Any operation or scenario table.
- Any code: no switch line is written, no marker is placed, no tool is built. That is Steps 1 to 3, from [§8.2](04-execution-sequence.md#82-where-later-work-lands).
- Any safe operation removed from the application.
- `.zazz/specifications/001-foundation/`, ADR-001, ADR-008, `.zazz/architecture/project.md`, `repository-layout.md`, `service-communication.md` and `.zazz/project/scenario-catalog.md`: the Step 1 branch (`phase-1-foundation`, [#3](https://github.com/zazzcode/VCX-go-key/pull/3)) changes them. Their edits are written in [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns), to be made there.
- Anything on GitHub: by this change, no rename, no repository, no publication. The owner renamed the key on 2026-12-06.
- VCX-nestjs: the same split is to be done there later, and is not planned here.
- `AGENTS.md` "Repository commands": none yet.
