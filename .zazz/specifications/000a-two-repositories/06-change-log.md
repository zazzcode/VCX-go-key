# 000a-two-repositories, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

### 2026-12-06 — First draft

**Source.** The owner's decision in chat, 2026-12-06, that `VCX-go` becomes two repositories; drafted by the lead with Contributor Agents on `phase-0a-two-repositories`.

**Changed Sections.** All of it: §0 to §12 are new, with ADR-015.

**Rationale.** The answer key and the weak application must say the same thing in a dozen documents, and a builder's switch line must be the line the tool removes. Two readings of the owner's words were open and unanswered, so both are written as the lead's default and put to the owner first.

**Summary.** The contract of the two repositories: where a switch line is and what it does, the marker of a key-only file, what the publication does and what the check refuses, the folder of the application's own files, who publishes and when, and where each later step lands. This step writes no code and moves no row.

**Verification Impact.** AC1 to AC9 are verified on this pull request. AC10 to AC18 are carried into Steps 1, 2, 3 and 5 and verified there; the edits the Step 1 branch owns are listed in [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns).

### 2026-12-06 — What a swap leaves unused

**Source.** The drafting of the port map's Switch column, in the same run: a row whose wiring is one line of an imported package — `GRPC-001` registers reflection in `New` — showed that the swapped copy would not build, and the point was routed to the lead.

**Changed Sections.** [D-3](02-decisions-and-rules.md#d-3--what-the-swapped-line-does), [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form), [AC4](03-criteria-and-tests.md#61-this-pull-request), [AC14](03-criteria-and-tests.md#62-carried-into-later-steps), [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order), [§8.3](04-execution-sequence.md#83-what-each-revised-specification-carries), [§9](05-completion-and-prompt.md#9-definition-of-done).

**Rationale.** A swap changes one line and parses no Go. So each file must compile in both wirings as it is written: as committed, the statement is a comment and cannot be an import's only use; swapped, the live line is a comment and cannot be one either.

**Summary.** An adapter has a second use — where the counterpart is reached through a package the handler's file does not already import — and is a function of the handler's own package. Where the live line is the only use of an import, the statement keeps that name alive (`_ = <name>;` before what follows), which is live only in the copy. The drafting run's fifth commit is this one.

**Verification Impact.** AC14 gains a boundary. Nothing else changes for this pull request.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
