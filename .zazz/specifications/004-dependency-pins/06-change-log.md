# 004-dependency-pins, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

Drafted on `phase-0-plan-and-port-map`, 2026-12-03. The revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — Two repositories: the same pins in both, the snapshot and the tool in the key

**Source.** The owner's decision in chat on 2026-12-06 that VCX-go becomes two repositories (their words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it)); revised on `phase-0a-two-repositories` by the agent that wrote `003` to `005`, the root `README.md` and the agent definitions, before any code is written, as [000a's §8.3](../000a-two-repositories/04-execution-sequence.md#83-what-each-revised-specification-carries) lists. Two readings of that decision were open when this entry was written; the owner answered both the same day, in the entry below. What this revision says of `VCX-go` holds under the lead's default — the application stays whole — and is written as that, awaiting the owner's yes.

**Changed sections.**

| Sections | Change |
| --- | --- |
| [README](README.md) §0 | The pins are in both repositories; the snapshot and the audit tool are the key's |
| [01](01-reading-and-scope.md) §1.c, §1.d, §1.e, §2, §3 | `000a-two-repositories` in the prior specifications; fifteen invariants; the audit tool as a file that exists only for the key; invariant 5; the snapshot's path in the scope; the publication out of it |
| [02](02-decisions-and-rules.md) §4 | D-7: a builder's pins change nothing between the two trees |
| [03](03-criteria-and-tests.md) §7 | Where the proof of D-7 is: Step 5's, and nothing written here |

**Rationale.** A pin is a dependency of the application, not an answer: the student who finds the advisory has found the flaw. The snapshot that says what the scanner is to report, and the tool that writes it, are answers, and stay in the key.

**Verification impact.** AC1 to AC5 and the test strategy's own tests stand as written. Nothing of this step is verified in Step 0a's pull request; that the pins are the same in both trees is Step 5's (000a's AC17, carried by [`005-release`](../005-release/README.md)).

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the entry above left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-7's last sentence; this section.

**Rationale.** A reading is open only until the owner answers it. The rename and the key's visibility are the owner's decision, with their date. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
