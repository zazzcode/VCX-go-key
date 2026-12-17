# The switch — Deliverable Specification

**Worktree / branch:** `phase-1a-the-switch-code`, the code and the contract, built in a worktree of the lead's; `phase-1a-the-switch-documents` above it. The record's own branch, `phase-1a-the-switch`, was deleted when #12 merged.
**Feature:** VCX-go, the deliberately vulnerable Go lab, and its answer key
**Milestone:** M2 — the services (Step 2, before either half)
**Deliverable:** the switch: the key runs vulnerable by default, and runs safe as a whole by one environment variable, in the place of commented lines
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** stacked review lane, one deep: this branch and the one above it
**Review artifact:** this pull request holds the specification as its first commit and, after the greenlight, the code and the contract documents; the pull request above it holds the other documents that described the commented line
**Approved review shape:** a stack of two pull requests — the owner approved it by merging #12 on 2026-12-16
**Decomposition rationale:** the code, the check and the contract that fixes their texts are one change and are checked against each other ([000a](../000a-two-repositories/README.md)'s reason for one pull request, which stands here); the other documents that describe the commented line, the fifteen of [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table, are each revised whole as the first commit of their own branch, so here they take a dated note and nothing more. Together the two are about seventy-five files, over the owner's cap of about fifty. The lower is about sixty: thirty-nine of code, seven of this record and fourteen of the contract, which [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where) makes one change with the code. Its body says so, as the owner's rule of 2026-12-16 asks of a pull request over the cap. Rejected: one pull request, over the cap for a reason the owner would have to take on trust; three, the code apart from the contract.
**Integration branch:** `main`. The branch is made from `phase-2-foundation-first` at `90be499`, the plan's branch, because [the plan's section 4](../../project/implementation-plan.md#4-step-2--the-services-in-parallel) asks for the mechanism of the switch to be settled in a decision record of its own and is on the pull request above it (#11); when that pull request is merged and its branch deleted, GitHub moves this one onto `main`. So it was: the record's branch merged as #12 and was deleted, and the code's branch was made from `main` at `603f657` on 2026-12-16.
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges, the lower pull request first.
**Drafted:** 2026-12-16, by the lead, on the owner's words of that day, from the handoff the lead before wrote at 16:10Z. The mechanism was proven before a line of this was written, in a scratch module outside the tree ([part 4, §8.2](04-execution-sequence.md#82-the-proof-as-it-ran)).
**Shared run log:** `.zazz/ephemeral/001-foundation-run-log.md` and `.zazz/ephemeral/000-plan-and-port-map-run-log.md` (local only, ignored by Git; the two logs every lead session writes).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker.
**Implementation coordination:** the lead, with one Contributor Agent at a time (the owner's word of 2026-12-16: "ideally work more serially").
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `pr-review`, `doc-check`

**Greenlight.** Drafted 2026-12-16; the owner merged its pull request, #12, the same day between 21:48Z and 21:50Z, and wrote nothing in the console on L1 to L7 or on the four open questions: the merge is the record's yes, L1 to L7 stand as its defaults and were built so, and OQ-1, the reading of the Switch column, is unanswered still ([part 5](05-completion-and-prompt.md#10-open-questions)). (2026-12-17: after the merge the owner's word of that day, in the console, took the place of their word of 2026-12-16 on the default — unset means vulnerable, as [§0](#0-capability) and [the change log](06-change-log.md#13-implementation-and-review-change-log) say — and it answers the last clause of L1 and OQ-2 otherwise.) The code was built from 2026-12-16 22:53Z to 2026-12-17 00:24Z, in six commits on `phase-1a-the-switch-code`, and this record is corrected against what was built in [its change log](06-change-log.md#13-implementation-and-review-change-log). What is the owner's and what is the lead's is written as such throughout.

---

## 0. Capability

The decision record of the switch, and the change that carries it. **The owner's words of 2026-12-16:** in the key the safe route is the default, and the vulnerable one is switched on as a whole — not route by route — by an environment variable, in the place of commented lines; by their word of 2026-12-17, in the console, which takes the place of the first of these, the vulnerable route is the default and the safe one is switched on. **What this record settles:** the variable and its two values; that the vulnerable path is the code the application is built on, in the files the publication keeps, and that every safe path is in files only the key has; that each process joins its safe paths at its start, on **one live line** — the switch line, in its new form — which the publication removes; what the publication removes and what its check proves; that both modes are proven by two runs of the lab, so the harness's copy of the tree is no longer made; and what each document that described the commented line says instead.

The application built today has no weakness, so nothing changes in what it answers. The change is in how the key is built and run, and it must be in `main` before the first weakness of Step 2b is written: every weakness takes the form this record fixes.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | The owner's words, required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | The twelve decisions, with the exact texts; the agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | Acceptance criteria — twelve for this stack, two carried into later steps — and the test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The proof as it ran; the first failing test; the phases with code skeletons; what each revised document says |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | For the owner; 9 to 12 | The owner's words, and the lead's choices that await the owner's yes; definition of done; open questions; run log protocol; agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log, whole |
