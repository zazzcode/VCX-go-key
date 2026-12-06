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

**Rationale.** D-6 said the probe stays off the cleartext listener as settled. The owner's proposal says the listener is there for the launcher's health check; until the owner answers, that reading stands in the owner's table, and D-6 says so.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — No test of `VCX-go` gives a clue

**Source.** the owner's decision of 2026-12-06, in chat, as [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs) holds it.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-9's sentence on the functional collection and D-10's paragraph on the files that stay. This section.

**Rationale.** The owner decided on 2026-12-06 that the tests of `VCX-go` send only safe inputs and do not demonstrate exploits. The functional collection holds ordinary requests only, and the end-to-end files that belong to no scenario say nothing of which operation is weak.

**Verification impact.** None: no criterion changes.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
