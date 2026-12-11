# 002a-accounts, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

### 2026-12-06 — The two repositories: the switch line of every row

**Source.** The owner's decision of 2026-12-06, in chat, that VCX-go becomes two repositories: `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things. The owner's words, as the lead relayed them:

> One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live.

**Two readings of these words were open when this entry was written; the owner answered them the same day, in the entry below.** Each was written in this specification as the lead's default until then:

- *What `VCX-go` loses.* Default: the application stays whole, and only the five things are removed — no safe code is removed. Read to the letter, the safe operations that are counterparts would go too, and with them ordinary sign-in, API parity with VCX-nestjs (G1, SC12) and the one user interface that is to serve both applications. This specification is written on the default and depends on nothing in the other reading.
- *What changes on GitHub.* The default was that nothing changes until the owner says so: `zazzcode/VCX-go` would become `VCX-go-key` by a rename the owner does, and `VCX-go` would be created new with a history of its own. The owner answered the same day: the rename is done, and the key is public by the owner's choice, in the entry below.

The design is [`000a-two-repositories`](../000a-two-repositories/README.md); this specification carries its part. Made on `phase-0a-two-repositories`, by one agent of the lead's, on the lead's rulings of the same day where the design left a reading open.

**What changed.**

- §1.c: `000a-two-repositories` in the required reading. §1.d: fifteen invariants.
- §2: a new INVARIANT 11 — each weak operation has its switch line, and a key-only file begins with the marker. INVARIANT 3, 6 and 8 take one sentence each.
- §3: the switch line of each row, its key-only file and the scenario tests are in scope, each with its scenario; the publication, the harness's swapped copy and the scenario requests are out.
- §4: [D-7](02-decisions-and-rules.md#d-7--tls-003s-cleartext-listener) no longer says the launcher's probe moves to the cleartext listener: it finds every service ready on the mTLS listener in both wirings — until the entry titled "The launcher's probe is `TLS-003`'s second site", which has D-7 say it again, the probe being the row's second site. [D-13](02-decisions-and-rules.md#d-13--the-switch-line-of-each-row) is new: per row, where the switch line stands, what its statement calls or applies, its key-only file, what the swapped wiring refuses and what the honest use answers; and every reading that was open, with the reason.
- §5: the builder writes the switch lines of its own rows and the marker of its own key-only files (the new "Switch Lines And Key-Only Files"); "one scenario, one commit" names the switch line and the marker; halt condition 10 names the switch line, and 12 to 15 are new.
- §6: AC4 says its scratch change is not the row's switch line; AC10 to AC13 are new. The scenario matrix of §6.1 is unchanged.
- §7: the tests assert by `labtest.Swapped` and pass in both wirings; the honest use of each weak operation is the functional suite's; the settings' hardened values.
- §8: the TDD entry point; phases 4.1, 4.3, 6.1 and 6.2. §9: four items. §12: a rule and the verifier's reading of AC10 to AC13.
- By the lead's ninth ruling of the same day, applied after this specification was first written: INVARIANT 6 says the two places a flaw is named in the key, the sink marker and the switch line under the live one (`AGENTS.md`, invariant 10).

**Verification impact.** Nothing changes in the committed wiring or in its counts. The suites run once more, against the swapped copy (AC12). AC10, AC11 and AC13 are read, and counted by the ground-truth check once it counts switch lines.

### 2026-12-03 — Drafted

Drafted on `phase-0-plan-and-port-map`; the revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the entry above left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [Part 2](02-decisions-and-rules.md), the paragraph under D-13 that opens "Where the readings were open"; this section.

**Rationale.** A reading is open only until the owner answers it. The rename and the key's visibility are the owner's decision, with their date. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The probe's ruling is the lead's default

**Source.** The lead's instruction of 2026-12-06 ([003-integration, D-6](../003-integration/02-decisions-and-rules.md#d-6--the-launchers-probe-is-tls-003s-second-site)).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-7's Decision. This section.

**Rationale.** The scenario's listener is the owner's row. That the launcher's probe stayed off it was the lead's default, awaiting the owner's yes, until the entry titled "The launcher's probe is `TLS-003`'s second site" replaced the ruling later that day.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — No test that is published says which operations are weak

**Source.** The owner's decision of 2026-12-06, in chat: the tests of `VCX-go` send only safe inputs, and do not give a clue to the flaws ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**Changed sections.** [Part 2](02-decisions-and-rules.md), the paragraph on the key-only files; [Part 3](03-criteria-and-tests.md), the line of `functional_test.go`; [Part 4](04-execution-sequence.md), step 4.1. This section.

**Rationale.** The owner decided on 2026-12-06 that no test of `VCX-go` sends an attack payload or marks a weak operation. The honest use of every operation stays tested, in the service's ordinary test files, in one style.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The launcher's probe is `TLS-003`'s second site

**Source.** The lead's revised ruling of 2026-12-06 ([`000a-two-repositories`, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy); [003-integration, D-6](../003-integration/02-decisions-and-rules.md#d-6--the-launchers-probe-is-tls-003s-second-site)): B5 stands as it was written, and the ruling the entry above records is replaced. It is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-7's Decision and Why, D-13's paragraph on where the line stands and its row for `TLS-003`; [Part 3](03-criteria-and-tests.md), AC10. This section.

**Rationale.** The owner's row says the cleartext listener is there for the launcher's health check, and that its counterpart is one listener with the health check speaking TLS. As B5 has it, the probe dials the cleartext listener as committed, and its dial line carries the row's second pair: both are true of one design.

**Summary.** As committed, the launcher's probe of `accounts` dials `TLS-003`'s cleartext listener, and that is the weakness. The probe's dial line, in `tools/start`, carries the row's second pair, swapped for a dial of the TLS listener with the `launcher` certificate; the lead writes it in Step 3, and this builder writes the listener's pair alone. A readiness signal may rest on a weakness only when its pair is swapped with it. D-7's Decision is given the subject its first sentence lacked on `main`.

**Verification impact.** AC10 says the second pair is not this builder's; nothing else changes for a criterion. AC5 and the ground-truth check are as they were.

### 2026-12-06 — Every test that asserts a refusal is key-only

**Source.** The lead's reading of 2026-12-06 of the first part of [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): every test that asserts a refusal is key-only, whoever's operation it is. It is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), the paragraph on the key-only files; [Part 3](03-criteria-and-tests.md), the lines of `functional_test.go` and `authz_test.go`. This section.

**Rationale.** By the letter of the owner's decision, a refusal asserted of a safe operation is an attack refused. The reading was left open; read two ways by four builders, it would leave the weak operations standing apart in `VCX-go` by the absence of their refusals.

**Summary.** `authz_test.go` is key-only now: its matrix asserts refusals, so it begins with the marker and `VCX-go` does not have it. `functional_test.go` stays and asserts no refusal: it keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer. The lab's own tests, which are of no operation, stay. Read with the entry titled "A counterpart's proof is key-only too", of 2026-12-07: what stays is the lab's machinery that no row names, and a test that asserts a refusal or a containment of a counterpart is key-only.

**Verification impact.** AC2 is verified by `authz_test.go` in the key, as before; in `VCX-go` no refusal is tested. No criterion's text changes.

### 2026-12-06 — `TLS-003`'s second site is named in its Sink cell

**Source.** The two reviews of draft pull request #5 on 2026-12-06, the Standards axis's second rock and the Spec axis's first point, and the lead's brief to the fix agent of that day: the row's Sink cell named only `ListenPlain`, and a dozen sentences carried an exception to "a pair at each site its Sink cell names".

**Changed sections.** [Part 2](02-decisions-and-rules.md), the last sentence of the paragraph "Where the line stands". This section.

**Rationale.** The owner's weakness cell of the service specification says the cleartext listener is there "for the launcher's health check", so the health check's dial is part of the weakness as the owner describes it. A Sink cell that names that dial line beside the listener says what the owner already wrote; no row is added, dropped or moved, and no sink moves.

**Summary.** The `accounts` map page's `TLS-003` row names its second site, the launcher's probe, in its Sink cell, as the six other rows with two sites do. Its Switch cell and its Note still place the pair, and it is still Step 3's to write and not this builder's: that the probe is the second site is the lead's default, awaiting the owner's yes, as [`000a-two-repositories`, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy) says.

**Verification impact.** None here: no criterion changes. 000a's AC4 reads that cell against `main`, and admits that one.

### 2026-12-07 — A counterpart's proof is key-only too

**Source.** The lead's correction of 2026-12-07, made on the Step 1 branch for [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): the port map names functions of the shared libraries as protected counterparts, and a test of one that asserts a refusal or a containment is the counterpart's proof. The reading is the lead's default, awaiting the owner's yes.

**Changed sections.** None in the body: the paragraph on the key-only files of [Part 2](02-decisions-and-rules.md) and the lines of `functional_test.go` and `authz_test.go` in [Part 3](03-criteria-and-tests.md) say that every test that asserts a refusal is key-only, whoever's operation it is, which this reading keeps and extends. The Summary of the entry titled "Every test that asserts a refusal is key-only", which restated the exception. This section.

**Rationale.** As that entry wrote it, the lab's own tests, which are of no operation, stayed. Read so, a test could stay in `VCX-go` that asserts what a counterpart refuses, and such a test tells which technique guards which weakness.

**Summary.** A test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names, this service's own hardened settings and helpers among them — is key-only too, whoever wrote it and in whichever package. What may assert a refusal and stay is the lab's machinery that no row names. No file of this specification moves: `authz_test.go` is key-only and `functional_test.go` stays, as the entry above has them.

**Verification impact.** None: no criterion changes. AC19 of `000a-two-repositories`, carried here by number, asks it of this step.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
