# 002c-notifications, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

Drafted on `phase-0-plan-and-port-map`, 2026-12-03. The revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — Two repositories: the switch lines and the key-only files

**Source.** The owner's decision in chat on 2026-12-06, relayed by the lead; revised on `phase-0a-two-repositories` by the `notifications` agent, before any code is written.

**The owner decided** on 2026-12-06 that VCX-go becomes two repositories. Their words: "One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live."

**Two readings were open when this entry was written; the owner answered both the same day, in the entry below.** This revision follows the lead's default and says so wherever it matters:

- *What `VCX-go` loses.* Default: the application stays whole — every operation in both repositories, weak and safe alike — and `VCX-go` is produced from the key by a tool that removes five things: the switch lines, the catalogue and the expected findings, the write-ups, the exploit tests and requests, the markers on the sink lines. The literal reading, which removes also the safe operations that are counterparts, is the alternative the owner can still choose ([D-11](02-decisions-and-rules.md#d-11--the-key-is-what-is-built-nothing-safe-is-left-out)).
- *GitHub.* The default was that nothing changes until the owner says so: `zazzcode/VCX-go`, public and with the whole catalogue already in its history, would become `VCX-go-key` by a rename the owner does before the first publication, and `VCX-go` would then be created new, with a history of its own. The owner answered the same day: the rename is done, and the key stays public by the owner's choice, in the entry below.

**Changed sections.**

| Sections | Change |
| --- | --- |
| [README](README.md) §0 | The capability names the two repositories, the switch lines and the key-only files |
| [01](01-reading-and-scope.md) §1.b, §1.c, §2, §3 | A table of contents; `000a-two-repositories` in the required reading, linked; invariants 11 to 13; "Two Repositories" in the scope; the adapters, their tests and the scenario tests as files of the scope; the publication, GitHub and the scenario requests out of it |
| [02](02-decisions-and-rules.md) §4, §5 | D-11 to D-15: the key, the one-line swap and its form, the direct call or the adapter and its test, one test per scenario passing in both wirings and the honest uses, the 17 lines by ID, `GQL-007`'s second site and `XSS-001`'s second site in the gateway; the builder's rule in §5; the commit rule; the hard constraint; halt conditions 12 to 15 |
| [03](03-criteria-and-tests.md) §6, §7 | AC11; the tests assert by `labtest.Swapped`; the adapters' tests; `functional_test.go` keeps the honest use. The scenario matrix of §6.1 is as it was |
| [04](04-execution-sequence.md) §8 | The entry point's one test; the switch line and the markers in phase 4; step 4.3, the CI job that builds the swapped copy |
| [05](05-completion-and-prompt.md) §9, §10, §12 | A table of contents; a box of the DoD; OQ-2 and OQ-3; the prompt's rule 7 and its verifier |

**Corrected the same day to the lead's rulings**, after this specification was first written: one test per scenario, passing in both wirings, by the constant `Swapped` and the build tag `swapped` (D-12, D-14, AC11d, §6.1's preamble, §7, the entry point and phases 4.1 and 4.3); the direct call preferred where the proto gives the twin and its counterpart one request and one reply (D-13); `GQL-007`'s second site has its pair here, and OQ-3 is settled (D-15); `XSS-001`'s second site, in the gateway, has its pair there, by the same third ruling (D-15, AC11); INVARIANT 6 and 12 say the two places a flaw is named and the pair.

**Verification impact.** AC1 to AC10 stand as written. AC11 is new; its part (d) is proven by the suite in both wirings that `003-integration` describes, which does not exist yet, so no command of it is given, and in this pull request by the CI job that builds the swapped copy. The [port map's page](../../project/port-map/notifications.md#2a-switch-lines) changed in the same revision: its Switch column, its §2a, the adapters in its §1 and one sentence of its Counts.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the first entry left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [README](README.md), §0; [Part 1](01-reading-and-scope.md), "Two Repositories" and §3's Out Of Scope; [Part 2](02-decisions-and-rules.md), D-11's "Why"; [Part 5](05-completion-and-prompt.md), OQ-2; this section.

**Rationale.** A reading is open only until the owner answers it. The rename and the key's visibility are the owner's decision, with their date; no document asks for private. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The reconciliation's leftovers

**Source.** The reconciliation's report of 2026-12-06, section 6, items 3 and 5, and the lead's brief to the finish agent.

**Changed sections.** [Part 1](01-reading-and-scope.md): §1.d counts fifteen invariants. [Part 3](03-criteria-and-tests.md): AC11's clause (c) says whose reading it is that `VCX-go` keeps a file. [Part 4](04-execution-sequence.md): step 3.1's sentence on the counterparts says the same. This section.

**Rationale.** The count disagreed with `AGENTS.md`, and two sentences stated what holds under the first reading without saying whose it was. The owner decided on 2026-12-06 that `VCX-go` holds no answer; that the application stays whole in it is the lead's reading of that decision, awaiting the owner's yes, and both sentences now say so.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — A publication is a branch and a pull request

**Source.** The owner's decision of 2026-12-06, in chat, on how a publication reaches `VCX-go`, as the lead reads it ([000a-two-repositories, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).

**Changed sections.** [Part 1](01-reading-and-scope.md), the last bullet of "Two Repositories". This section.

**Rationale.** That bullet still said `VCX-go` is created new, with a history of its own, before the first publication, and said nothing of how a publication reaches it. The owner decided that on 2026-12-06: a branch and one pull request, which they merge. `VCX-go` does not exist on GitHub yet; that it is created, empty and public, at the first publication, is the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — No test that is published says which operations are weak

**Source.** The owner's decision of 2026-12-06, in chat: the tests of `VCX-go` send only safe inputs, and do not give a clue to the flaws ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-14; [Part 3](03-criteria-and-tests.md), the line of `functional_test.go`. This section.

**Rationale.** The owner decided on 2026-12-06 that no test of `VCX-go` sends an attack payload or marks a weak operation. The honest use of every operation stays tested, in the service's ordinary test files, in one style.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — Every test that asserts a refusal is key-only

**Source.** The lead's reading of 2026-12-06 of the first part of [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): every test that asserts a refusal is key-only, whoever's operation it is. It is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-14; [Part 3](03-criteria-and-tests.md), the lines of `functional_test.go` and `authz_test.go`. This section.

**Rationale.** By the letter of the owner's decision, a refusal asserted of a safe operation is an attack refused. The reading was left open; read two ways by four builders, it would leave the weak operations standing apart in `VCX-go` by the absence of their refusals.

**Summary.** `authz_test.go` is key-only now: its matrix asserts refusals, so it begins with the marker and `VCX-go` does not have it. `functional_test.go` stays and asserts no refusal: it keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer. The lab's own tests, which are of no operation, stay. Read with the entry below, of 2026-12-07: what stays is the lab's machinery that no row names, and a test that asserts a refusal or a containment of a counterpart is key-only.

**Verification impact.** AC2 is verified by `authz_test.go` in the key, as before; in `VCX-go` no refusal is tested. No criterion's text changes.

### 2026-12-07 — A counterpart's proof is key-only too

**Source.** The lead's correction of 2026-12-07, made on the Step 1 branch for [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): the port map names functions of the shared libraries as protected counterparts, and a test of one that asserts a refusal or a containment is the counterpart's proof. The reading is the lead's default, awaiting the owner's yes.

**Changed sections.** None in the body: D-14 of [Part 2](02-decisions-and-rules.md) and the lines of `functional_test.go` and `authz_test.go` in [Part 3](03-criteria-and-tests.md) say that every test that asserts a refusal is key-only, whoever's operation it is, which this reading keeps and extends. The Summary of the entry above, which restated the exception. This section.

**Rationale.** As the entry above wrote it, the lab's own tests, which are of no operation, stayed. Read so, a test could stay in `VCX-go` that asserts what a counterpart refuses, and such a test tells which technique guards which weakness.

**Summary.** A test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names, this service's own hardened settings and helpers among them — is key-only too, whoever wrote it and in whichever package. What may assert a refusal and stay is the lab's machinery that no row names. No file of this specification moves: `authz_test.go` is key-only and `functional_test.go` stays, as the entry above has them.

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
