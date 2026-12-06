# 005-release, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

Drafted on `phase-0-plan-and-port-map`, 2026-12-03. The revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — Two repositories: the publication, and `VCX-go` verified beside the key

**Source.** The owner's decision in chat on 2026-12-06 that VCX-go becomes two repositories (their words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it)); revised on `phase-0a-two-repositories` by the agent that wrote `003` to `005`, the root `README.md` and the agent definitions, before any code is written, as [000a's §8.3](../000a-two-repositories/04-execution-sequence.md#83-what-each-revised-specification-carries) lists. Two readings of that decision were open and the owner had not answered. This step rests on both, and each is written here as the lead's default, awaiting the owner's word: that the application stays whole in `VCX-go` (D-10), and that nothing changes on GitHub until the owner says so (D-11).

**Changed sections.**

| Sections | Change |
| --- | --- |
| [README](README.md) §0 | Beside the key's proof, the same proof of `VCX-go`: built, started, exercised and stopped, from a clone of its own once it exists and until then from the directory the publication wrote |
| [01](01-reading-and-scope.md) §1.c, §1.d, §1.e, §2, §3 | `000a-two-repositories` and ADR-015 in the prior specifications; fifteen invariants; the publication and `application/` among the code references; invariant 4; `application/` in the scope; a push and a change in the published tree out of it |
| [02](02-decisions-and-rules.md) §4, §5 | A table of contents; D-9 (who publishes, when, what it refuses, and the tag), D-10 (`VCX-go` beside the key), D-11 (GitHub); the hard constraints; a row of the table; halt conditions 10 to 12 |
| [03](03-criteria-and-tests.md) §6, §7 | AC5 to AC9, carrying AC11, AC12, AC13 and AC17 of 000a by number; what this step reuses and what it reads by hand |
| [04](04-execution-sequence.md) §8 | A second first record; Phase 3, the publication; the publication once more after the documentation; what follows the merge |
| [05](05-completion-and-prompt.md) §9, §10, §12 | An item of the DoD; OQ-3 and OQ-4; the prompt's rule 7 and its verifier |

**Rationale.** The lab becomes an answer key and a weak application made from it. Step 5 is where the tool that makes the second from the first is run for real, and the only place that proves the published tree is the application and nothing else: built, started, exercised and stopped by a person who has the answers nowhere near.

**Added the same day, by the lead's ruling.** D-9 says what happens if the key's `main` moves between the rehearsal of the publication and the publication itself: the publication takes the key's `main` at one commit, named in the publication's commit; a rehearsal made on another commit does not count, so if `main` moves, the publication waits for a new rehearsal and for the owner's word. It is the lead's default, awaiting the owner's word, as [`000a-two-repositories`, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github) writes it; [part 4](04-execution-sequence.md)'s paragraph after the merge says the same.

**Verification impact.** AC1 to AC4 stand as written. AC5 to AC9 are new; none can be verified in Step 0a's pull request. No command line is given for the publication or for its check: neither has been run ([invariant 3](01-reading-and-scope.md#invariant-3--never-document-a-command-that-has-not-been-run)). The scope gains `application/`.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
