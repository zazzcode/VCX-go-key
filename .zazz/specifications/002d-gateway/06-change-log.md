# 002d-gateway, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

Drafted on `phase-0-plan-and-port-map`, 2026-12-03. The revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — Two repositories: the switch lines and the key-only files

**Source.** The owner's decision in chat on 2026-12-06, relayed by the lead; revised on `phase-0a-two-repositories` by the `gateway` agent, before any code is written.

**The owner decided** on 2026-12-06 that VCX-go becomes two repositories. Their words: "One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live."

**Two readings were open when this entry was written; the owner answered both the same day, in the entry below.** This revision follows the lead's default and says so wherever it matters:

- *What `VCX-go` loses.* Default: the application stays whole — every operation in both repositories, weak and safe alike — and `VCX-go` is produced from the key by a tool that removes five things: the switch lines, the catalogue and the expected findings, the write-ups, the exploit tests and requests, the markers on the sink lines. The literal reading, which removes also the safe operations that are counterparts, would leave no normal sign-in, end API parity with VCX-nestjs and break the shared UI: it is the alternative the owner can still choose ([D-10](02-decisions-and-rules.md#d-10--the-key-is-what-is-built-nothing-safe-is-left-out)).
- *GitHub.* The default was that nothing changes until the owner says so: `zazzcode/VCX-go`, public and with the whole catalogue already in its history, would become `VCX-go-key` by a rename the owner does before the first publication, and `VCX-go` would then be created new, with a history of its own. The owner answered the same day: the rename is done, and the key stays public by the owner's choice, in the entry below.

**Changed sections.**

| Sections | Change |
| --- | --- |
| [README](README.md) §0 | The capability names the two repositories, the switch lines and the key-only files |
| [01](01-reading-and-scope.md) §1.b, §2, §3 | A table of contents; `000a-two-repositories` in the required reading, linked; invariant 12; "Two Repositories" in the scope; the adapters, the key-only copies and the scenario tests as files of the scope; the publication, the proof of both wirings, the services' own switch lines and GitHub out of it |
| [02](02-decisions-and-rules.md) §4, §5 | D-10 to D-15: the key; the pair of lines and both wirings building; the direct call, the adapter and the key-only copy; a counterpart's protection inside its function; one test per scenario, passing in both wirings; the 26 rows by ID, the two helper rows exactly; the commit rule; the hard constraint; halt conditions 14 to 17 |
| [03](03-criteria-and-tests.md) §6, §7 | AC10 to AC14; §6.2, the same test in both wirings; the key-only test files and the tests of the adapters and of the copies. The scenario matrix of §6.1 is as it was |
| [04](04-execution-sequence.md) §8 | The entry point sends no scenario's payload; the pairs of lines and the markers in phases 2, 4 and 5; step 5.3, the CI job that builds the copy; the functional collection published as it is |
| [05](05-completion-and-prompt.md) §9, §10, §12 | A table of contents; three items of the DoD and one changed; OQ-2 and OQ-3; the prompt's rules 7 to 9 and its verifier |
| [01](01-reading-and-scope.md) §2 | By the lead's ninth ruling of the same day, applied after this specification was first written: INVARIANT 6 says the two places a flaw is named in the key, the sink marker and the switch line under the live one (`AGENTS.md`, invariant 10) |
| [01](01-reading-and-scope.md) §1, §3; [02](02-decisions-and-rules.md) D-10, D-15, §5; [03](03-criteria-and-tests.md) AC10; [05](05-completion-and-prompt.md) §9 | By the lead's third ruling of the same day, applied after this specification was first written: `XSS-001`, a row of the `notifications` page, has its second site here, where `announcementHTML` writes the page bytes as `text/html`, and that site has its pair here, under that line. The gateway builder writes it; the row's first pair, its test and its write-up are 002c's, one test covering both sites |

**Verification impact.** AC1 to AC9 stand as written. AC10 to AC14 are new; AC13's proof is the suite in both wirings that `003-integration` describes, which does not exist yet, so no command of it is given, and on this branch the CI job that builds the copy. The [port map's page](../../project/port-map/gateway.md#2a-switch-lines) changed in the same revision: its Switch column, its §2a, its §1 and its Counts.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the first entry left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [README](README.md), §0; [Part 1](01-reading-and-scope.md), "Two Repositories" and §3's Out Of Scope; [Part 2](02-decisions-and-rules.md), D-10's "Why"; [Part 5](05-completion-and-prompt.md), OQ-2; this section.

**Rationale.** A reading is open only until the owner answers it. The rename and the key's visibility are the owner's decision, with their date; no document asks for private. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The reconciliation's leftovers

**Source.** The reconciliation's report of 2026-12-06, section 6, items 3 and 5, and the lead's brief to the finish agent.

**Changed sections.** [Part 1](01-reading-and-scope.md): §1.d counts fifteen invariants. [Part 2](02-decisions-and-rules.md): the helper rows hold one "Why". [Part 3](03-criteria-and-tests.md): AC10 says whose reading it is that `VCX-go` keeps a file. This section.

**Rationale.** The count disagreed with `AGENTS.md`; two paragraphs under the helper rows said one thing twice; and one sentence stated what holds under the first reading without saying whose it was. The owner decided on 2026-12-06 that `VCX-go` holds no answer; that the application stays whole in it is the lead's reading of that decision, awaiting the owner's yes, and the sentence now says so.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — A publication is a branch and a pull request

**Source.** The owner's decision of 2026-12-06, in chat, on how a publication reaches `VCX-go`, as the lead reads it ([000a-two-repositories, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).

**Changed sections.** [Part 1](01-reading-and-scope.md), the last bullet of "Two Repositories". This section.

**Rationale.** That bullet still said `VCX-go` is created new, with a history of its own, before the first publication, and said nothing of how a publication reaches it. The owner decided that on 2026-12-06: a branch and one pull request, which they merge. `VCX-go` does not exist on GitHub yet; that it is created, empty and public, at the first publication, is the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — No test that is published says which operations are weak

**Source.** The owner's decision of 2026-12-06, in chat: the tests of `VCX-go` send only safe inputs, and do not give a clue to the flaws ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-14; [Part 3](03-criteria-and-tests.md), the line of `mapping_test.go`; [Part 4](04-execution-sequence.md), step 3.1. This section.

**Rationale.** The owner decided on 2026-12-06 that no test of `VCX-go` sends an attack payload or marks a weak operation. The honest use of every operation stays tested, in the service's ordinary test files, in one style.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — Every test that asserts a refusal is key-only

**Source.** The lead's reading of 2026-12-06 of the first part of [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): every test that asserts a refusal is key-only, whoever's operation it is. It is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 3](03-criteria-and-tests.md), the line of `mapping_test.go`. This section.

**Rationale.** By the letter of the owner's decision, a refusal asserted of a safe operation is an attack refused. The reading was left open; read two ways by four builders, it would leave the weak operations standing apart in `VCX-go` by the absence of their refusals.

**Summary.** The gateway has no `authz_test.go`; `mapping_test.go` is the file that stays, and it asserts no refusal: every test that asserts a refusal is key-only, whoever's operation it is, and it keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer. The lab's own tests, which are of no operation, stay. Read with the entry titled "A counterpart's proof is key-only too", of 2026-12-07: what stays is the lab's machinery that no row names, and a test that asserts a refusal or a containment of a counterpart is key-only.

**Verification impact.** AC1 was verified by `mapping_test.go`, as before, and no criterion's text changed, until the entry titled "Which errors a kept test maps", later the same day, which reads AC1 with D-20.

### 2026-12-06 — Which errors a kept test maps

**Source.** The Standards axis's fifth rock of the two reviews of draft pull request #5 on 2026-12-06, known to the lead and confirmed, and the lead's reading given to the fix agent of that day ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). AC1 asked that each error be mapped to VCX-nestjs's shape, verified by `mapping_test.go`, and the entry above has that file assert no refusal. The reading is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-14; [Part 3](03-criteria-and-tests.md), AC1, AC12, the line of `mapping_test.go` and a new line in the list of the test files; [Part 4](04-execution-sequence.md), step 3.1; and one sentence of the entry above, which now points here. This section.

**Rationale.** An error's shape can be asserted only by provoking the error. Read one way, AC1's error half was verified by a file that could not assert it; read the other, `mapping_test.go` would have asserted refusals in `VCX-go`, against D-20's reading.

**Summary.** A test that maps an error stays in `VCX-go` when its errors come from safe inputs of entitled callers — a record that does not exist, a duplicate, the honest answer to an honest request. A test that maps a refusal — a caller not entitled, an input rejected, an attack — is key-only. So `mapping_test.go` maps the reply and those errors, and a refusal's shape is mapped in a key-only file, `errors_test.go` or the name the builder gives it. Each scenario's test asserts the refusal at the weak operation's own route in the swapped wiring, as it did.

**Verification impact.** AC1 is verified by `mapping_test.go` for the reply and for those errors, and by a key-only file for a refusal's shape. AC12 names that file. None can be verified before the code exists.

### 2026-12-07 — A counterpart's proof is key-only too

**Source.** The lead's correction of 2026-12-07, made on the Step 1 branch for [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): the port map names functions of the shared libraries as protected counterparts, and a test of one that asserts a refusal or a containment is the counterpart's proof. The reading is the lead's default, awaiting the owner's yes.

**Changed sections.** None in the body: AC1 and AC12 of [Part 3](03-criteria-and-tests.md) and D-14 of [Part 2](02-decisions-and-rules.md) say that every test that asserts a refusal is key-only, whoever's operation it is, which this reading keeps and extends. The Summary of the entry titled "Every test that asserts a refusal is key-only", which restated the exception. This section.

**Rationale.** As that entry wrote it, the lab's own tests, which are of no operation, stayed. Read so, a test could stay in `VCX-go` that asserts what a counterpart refuses — and the gateway's call helpers and its two hardened settings are counterparts that rows name — and such a test tells which technique guards which weakness.

**Summary.** A test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names, `GraphCall`, `RestCall`, `strictSettings` and `strictServer` among them — is key-only too, whoever wrote it and in whichever package. What may assert a refusal and stay is the lab's machinery that no row names. Of the files the two entries above place, none moves: the gateway has no `authz_test.go`, `mapping_test.go` stays and asserts no refusal, and a refusal's shape is mapped in a key-only file.

**Seen and left, and reported to the lead.** AC2 verifies by `helpers_test.go`, which AC12 keeps in both repositories, that `graphCall` sends only `authorization` and `cookie` and that `restCall` calls on the request's context: each is a containment whose technique a Counterparts cell names, GRPC-003's and GRPC-007's, so by this reading the file is a counterpart's proof. The brief of this correction changes none of the body of this specification; the lead settles that file before this step is built.

**Verification impact.** None: no criterion changes. AC19 of `000a-two-repositories`, carried here by number, asks it of this step.

### 2026-12-16 — `VCX-go` is on GitHub

**Source.** The review of the whole branch of Step 1 ([#3](https://github.com/zazzcode/VCX-go-key/pull/3)) on the Spec axis, 2026-12-16, its finding 2: the last bullet of "Two Repositories" in [Part 1](01-reading-and-scope.md) still said that `VCX-go` does not exist on GitHub yet. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1. The change is made on Step 1's branch, in its pull request, as the entry of 2026-12-07 was; [000a-two-repositories](../000a-two-repositories/06-change-log.md#2026-12-16--vcx-go-is-on-github-nine-places-say-so-and-two-rules-stay) records it for the nine places.

**Changed sections.** [Part 1](01-reading-and-scope.md), the last sentence of the last bullet of "Two Repositories". This section.

**Rationale.** A builder reads this page to learn what is there. The sentence was the lead's default of 2026-12-06 on when the repository would be created; the owner created it on 2026-12-08, and the default is spent.

**Summary.** The bullet says the fact. The owner's decision of 2026-12-06 in that bullet stays word for word, and the creation of `VCX-go` on GitHub stays out of this deliverable's scope.

**Verification impact.** None: no criterion changes.

### 2026-12-16 — `go tool publish` exists: its commands are written in the key's documents

**Source.** The report of the run that closed the five findings of the review of the whole branch ([#3](https://github.com/zazzcode/VCX-go-key/pull/3)), its "For the lead", I; and the Lead Agent's brief of 2026-12-16 (15:15Z) for a second run of cures, on Step 1's branch. The tool has existed since 2026-12-08, as [001](../001-foundation/06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github)'s §13 records; its commands are in the key's `AGENTS.md`, its section Repository commands, and in the key's `docs/setup-and-testing.md`.

**Changed sections.** [Part 1](01-reading-and-scope.md), the parenthesis of `go tool publish` in the first bullet of "Two Repositories". This section.

**Rationale.** A builder reads this page to learn what is there. The parenthesis said that the tool does not exist, so that no command of it is written here; it exists, and its commands are written where every command of the key is, so the parenthesis points there. The rule stays: the tool is the key's alone, and no command of it is written in this deliverable.

**Verification impact.** None: no criterion changes.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
