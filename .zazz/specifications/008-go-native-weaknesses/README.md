# The weaknesses of Go's own kind — Deliverable Specification

**Worktree / branch:** this specification's branch is `phase-8-go-native-weaknesses`. The rows it proposes are written in one pull request of their own, `phase-8-the-rows`, after the owner's word on each; each weakness is then built as one commit in the unit of Step 2b that holds its service, named in [§3](01-reading-and-scope.md#3-scope-and-review-shape).
**Feature:** VCX-go, the deliberately vulnerable Go lab, and its answer key
**Milestone:** M2 — the services (Step 2b, the second of the two halves of Step 2)
**Deliverable:** a detailed answer, for each of the twelve candidate classes of weakness that are Go's own, to "when is it added, and where is it implemented": the step and the unit, the service, the file and the function, the operation it stands beside, its protected counterpart, what it trades and what makes it hard for a static scanner — and each row written out as it would stand in the owner's three tables, for the owner's word
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** one branch for this specification; one branch for the rows, when the owner has said yes to them; then the units of Step 2b as `007-form-of-a-weakness` fixes them
**Review artifact:** this pull request holds the specification; the rows' pull request holds the owner's tables as the owner's word made them
**Approved review shape:** two small pull requests of documents — this one, and the rows' — then nothing new to review until Step 2b's units; the owner's word of 2026-12-17 in the console applied the lead's recommendations, which takes this record as greenlit
**Decomposition rationale:** in [§3](01-reading-and-scope.md#3-scope-and-review-shape), under Approved Review Shape.
**Integration branch:** `main`.
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges.
**Drafted:** 2026-12-16, by the lead, on the owner's word of that day in the console, by the handoff the lead before wrote at 20:50Z. The owner said then that the model called neon might write it; no model of that name was found in the harness, and the lead wrote it as every other specification was.
**Shared run log:** `.zazz/ephemeral/000-plan-and-port-map-run-log.md` and `.zazz/ephemeral/001-foundation-run-log.md` (local only, ignored by Git).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker.
**Implementation coordination:** the lead, with one `service-builder` at a time in Step 2b, as `007-form-of-a-weakness` says
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `pr-review`, `doc-check`

**Greenlight.** Drafted 2026-12-16; taken as greenlit on the owner's word of 2026-12-17 in the console — "just do you recomendation and don;t wait for me" — by which the lead's six recommendations are applied as written and the eight rows are said yes. It stands on three records: `001a-the-switch`, merged; `006-foundation` and `007-form-of-a-weakness`, drafts on `main`, each named by text and not by link until they merge. Nothing in it is built before Step 2b, and the tables change in the pull request of the rows, on `phase-8-the-rows`.

---

## 0. Capability

The owner's word of 2026-12-16, in the console, asked that the classes of weakness that are Go's own be added, each where a detailed specification says — when in Step 2b, and in which service, file and function — and that the specification come first. This is that specification. It reads the twelve candidates of `007-form-of-a-weakness` against the port map and the four service specifications, and it answers each one three ways: **a row**, written out as it would stand in the owner's tables, with its protected counterpart, the two units that build it and what makes it quiet; **no row**, where a weakness that exists today is already the same line or the same class, and the write-up of that weakness names it; and what each costs. `VCX-go` is produced from the key by a tool that removes five things, and every row proposed here adds to those five in the form `007-form-of-a-weakness` fixes.

**What it comes to.** Eight rows are proposed and four candidates are no row. With all eight the catalogue holds 109 rows and the lab 195 operations, 119 safe and 76 weak, the share of safe 61.0%. The owner's word was asked for each row, in the console; it came on 2026-12-17, by their word to do the lead's recommendation, and the tables change in the rows' pull request.

**What this specification is not.** It is not a change to the owner's tables: it proposes each row, in the console, and a row is written only on the owner's word. It chooses no weakness the tables do not lead to: every row stands beside one that exists, or on a new operation with its safe twin.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | The owner's words, required reading, invariants, scope and review shape |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | The eight decisions, with each proposed row written out; the agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | What this specification shows to be done, and what each row's test will assert |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The order: this draft, the owner's word, the rows' pull request, Step 2a, Step 2b |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | For the owner; 9 to 12 | The twelve in plain words; the lead's choices; definition of done; open questions; run log protocol; the prompt of the rows' pull request |
| [06-change-log.md](06-change-log.md) | 13 | The change log, whole |
