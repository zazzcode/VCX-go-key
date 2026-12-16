# 003-integration, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

Drafted on `phase-0-plan-and-port-map`, 2026-12-03. The revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — Two repositories: both wirings, and what exists only for the key

**Source.** The owner's decision in chat on 2026-12-06 that VCX-go becomes two repositories (their words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it)); revised on `phase-0a-two-repositories` by the agent that wrote `003` to `005`, the root `README.md` and the agent definitions, before any code is written, as [000a's §8.3](../000a-two-repositories/04-execution-sequence.md#83-what-each-revised-specification-carries) lists. Two readings of that decision were open when this entry was written; the owner answered both the same day, in the entry below. Neither changes this step, which builds in the key.

**Changed sections.**

| Sections | Change |
| --- | --- |
| [README](README.md) §0 | The step builds in `VCX-go-key`, the answer key, and proves every scenario in both wirings; the exploit requests, the write-ups, the catalogue and the expected findings exist only for the key |
| [01](01-reading-and-scope.md) §1.c, §1.d, §1.e, §2, §3 | `000a-two-repositories` in the prior specifications; fifteen invariants; the harness's copy and its constant among the code references; invariants 7 and 8; the scope's key-only files, the scenario collection's path, the launcher row and three things out of it |
| [02](02-decisions-and-rules.md) §4, §5 | A table of contents; D-6 rewritten: the probe stays off the cleartext listener; D-8, D-9, D-10 and D-11; the two texts among the hard constraints; halt conditions 11 to 16 |
| [03](03-criteria-and-tests.md) §6, §7 | AC1, AC3, AC6, AC7 and AC10 made true in both wirings; AC11 to AC14, carrying AC14, AC15, AC16 and AC18 of 000a by number; and, by the lead's first ruling, AC13's title says every row a client can reach, since `GRPC-006` has none |
| [04](04-execution-sequence.md) §8 | The entry point in both wirings; the marker on each scenario file; the suites against the copy; the scenario collections; the count of the switch lines |
| [05](05-completion-and-prompt.md) §9, §12 | The DoD in both wirings and to AC14; the prompt's rule 7 and its verifier |

**Rationale.** The lab becomes an answer key and a weak application made from it. Step 3 writes the proof of every scenario through the gateway, the exploit requests and the merged answers: each has to pass in both wirings, and each has to be a file the publication can remove whole.

**Verification impact.** AC1 to AC10 stand, with the clauses above. AC11 to AC14 are new; none can be verified in Step 0a's pull request. No command line is given for the swapped copy or for the check: neither has been run ([invariant 6](01-reading-and-scope.md#invariant-6--never-document-a-command-that-has-not-been-run)). The scenario matrices of the four service specifications are not touched.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the entry above left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [README](README.md), §0; [Part 2](02-decisions-and-rules.md), D-11's "Why"; this section.

**Rationale.** A reading is open only until the owner answers it. The rename and the key's visibility are the owner's decision, with their date. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — A publication is a branch and a pull request

**Source.** The owner's decision of 2026-12-06, in chat, on how a publication reaches `VCX-go`, as the lead reads it ([000a-two-repositories, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).

**Changed sections.** [Part 1](01-reading-and-scope.md), §3's Out Of Scope, its line on `VCX-go` itself. This section.

**Rationale.** That line said `VCX-go` has no branch of its own. The owner decided on 2026-12-06 that a publication is a branch pushed to it and one pull request there, which they merge, and that it has no other.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The probe's ruling is the lead's default

**Source.** The lead's instruction of 2026-12-06: the ruling on the launcher's probe is the lead's default, awaiting the owner's yes, and the owner's table is the owner's ([000a-two-repositories, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-6's Decision and Why; [Part 3](03-criteria-and-tests.md), AC3; [Part 4](04-execution-sequence.md), step 2.1. This section.

**Rationale.** D-6 said the probe stays off the cleartext listener as settled. The owner's proposal says the listener is there for the launcher's health check; that reading stood in the owner's table, and D-6 said so, until the entry titled "The launcher's probe is `TLS-003`'s second site" replaced the ruling later that day.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — No test of `VCX-go` gives a clue

**Source.** the owner's decision of 2026-12-06, in chat, as [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs) holds it.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-9's sentence on the functional collection and D-10's paragraph on the files that stay. This section.

**Rationale.** The owner decided on 2026-12-06 that the tests of `VCX-go` send only safe inputs and do not demonstrate exploits. The functional collection holds ordinary requests only, and the end-to-end files that belong to no scenario say nothing of which operation is weak.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The launcher's probe is `TLS-003`'s second site

**Source.** The lead's revised ruling of 2026-12-06 ([`000a-two-repositories`, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)): B5 stands as the plan has it, and the ruling the entry above records is replaced. It is the lead's default, awaiting the owner's yes; the owner's table is true as it stands.

**Changed sections.** [Part 1](01-reading-and-scope.md): the strict scope, §3's row for the launcher and its Out Of Scope. [Part 2](02-decisions-and-rules.md): D-6, retitled, its Decision and Why; one clause of D-10's paragraph. [Part 3](03-criteria-and-tests.md): AC3. [Part 4](04-execution-sequence.md): step 2.1. This section.

**Rationale.** The earlier D-6 made the owner's `TLS-003` row untrue as committed. As B5 has it, the launcher's health check dials the cleartext listener, and the row's counterpart — one listener, the health check speaking TLS — is what the two pairs swapped give.

**Summary.** As committed, the launcher's probe of `accounts` dials `TLS-003`'s cleartext listener, and that is the weakness. Its dial line, in `tools/start`, carries the row's second pair: the live line dials the cleartext address; the switch line under it dials the TLS listener with the `launcher` certificate, as Step 1's probe does. This step writes it, by the lead, and its scope admits `tools/start` beside `internal/launcher/`. The harness swaps the pair with every other, so the swapped lab is found ready: a readiness signal may rest on a weakness only when its pair is swapped with it.

**Verification impact.** AC3 asserts the probe in both wirings as it now reads; AC13's count gains `TLS-003`'s second pair. Halt condition 14 stands as it is.

### 2026-12-06 — Every test that asserts a refusal is key-only

**Source.** The lead's reading of 2026-12-06 of the first part of [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): every test that asserts a refusal is key-only, whoever's operation it is. It is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), one sentence of D-10's paragraph. This section.

**Rationale.** By the letter of the owner's decision, a refusal asserted of a safe operation is an attack refused. The reading was left open; read two ways, it would leave the weak operations standing apart in `VCX-go` by the absence of their refusals.

**Summary.** The end-to-end files that belong to no scenario keep the tests that send a safe input from a caller entitled to it and assert the honest answer, for every operation alike; the lab's own tests, which are of no operation — mutual TLS, a clean stop, the outbound record — stay. Read with the entry titled "A counterpart's proof is key-only too", of 2026-12-07: what stays is the lab's machinery that no row names, and a test that asserts a refusal or a containment of a counterpart is key-only.

**Verification impact.** None: no criterion changes. AC19 of 000a, carried here by number, asks it from Step 5.

### 2026-12-06 — `TLS-003`'s second site is named in its Sink cell

**Source.** The two reviews of draft pull request #5 on 2026-12-06, the Standards axis's second rock and the Spec axis's first point, and the lead's brief to the fix agent of that day: the row's Sink cell named only `ListenPlain`, and a dozen sentences carried an exception to "a pair at each site its Sink cell names".

**Changed sections.** [Part 2](02-decisions-and-rules.md), one sentence of D-10's paragraph: what the ground-truth check counts. This section.

**Rationale.** The owner's weakness cell of the `accounts` service specification says the cleartext listener is there "for the launcher's health check", so the health check's dial is part of the weakness as the owner describes it, and its cell can name it. A check that counts a pair "at each site the row's Sink cell names" needs no exception once the cell does.

**Summary.** The key's ground-truth check counts one pair per site, at each site the row's Sink cell names: the `accounts` map page names `TLS-003`'s second site, the launcher's dial line, there now, as the six other rows with two sites do. This step still writes none of the pairs but that second one (D-6), and that the probe is the second site is still the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes. AC16 of 000a, carried here by number, asks it from Step 3.

### 2026-12-06 — 001's AC10, as Step 3 makes it

**Source.** The Standards axis's sixth rock of the two reviews of draft pull request #5 on 2026-12-06, and the lead's instruction to the fix agent of that day: 001's AC10 says "the launcher's probe uses the `launcher` certificate and can call nothing else", and from this step's first commit the probe of `accounts` dials `TLS-003`'s cleartext listener.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-6's citation of 001's AC10. This section.

**Rationale.** A criterion that stands over the lab must be true of the lab as committed. AC10's sentence stays for every service but `accounts`; of `accounts` the criterion says what D-6 decides, and that the swapped pair makes its first sentence hold there too.

**Summary.** 000a's §8.4 names the edit 001's AC10 needs on the Step 1 branch's pull request; this step makes no edit to 001. D-6 cites that criterion as §8.4 revises it.

**Verification impact.** None here: 001's own revision verifies it, on its branch.

### 2026-12-07 — A counterpart's proof is key-only too

**Source.** The lead's correction of 2026-12-07, made on the Step 1 branch for [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): the port map names functions of the shared libraries as protected counterparts, and a test of one that asserts a refusal or a containment is the counterpart's proof. The reading is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), one sentence of D-10's paragraph. This section.

**Rationale.** As written on 2026-12-06 the sentence kept "the lab's own tests, which are of no operation", and read so a test could stay in `VCX-go` that asserts what a counterpart refuses. In `VCX-go` such a test tells which technique guards which weakness.

**Summary.** A test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names — is key-only, whoever wrote it and in whichever package. What stays in the four end-to-end files that belong to no scenario is what it was: the honest answers, and the tests of the lab's machinery that no row names, which may assert a refusal. The publication fails, too, a test file that names a counterpart and asserts a refusal.

**Verification impact.** None: no criterion changes. AC19 of 000a, carried here by number, asks it from Step 5.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
