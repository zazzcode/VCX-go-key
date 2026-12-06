# Plan and port map — Deliverable Specification

**Worktree / branch:** `phase-0-plan-and-port-map`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M0 — Plan
**Deliverable:** Step 0, the plan and the port map
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch
**Review artifact:** one PR for this specification, opened as a draft from its first checkpoint ([#1](https://github.com/zazzcode/VCX-go-key/pull/1), merged 2026-12-03); a second, `phase-0-plan-and-port-map-corrections` ([#2](https://github.com/zazzcode/VCX-go-key/pull/2), merged 2026-12-04), carries the corrections an independent verification found after the merge, and a third, `phase-0-a3-answered`, two sentences that still called an answered question open
**Approved review shape:** one PR for the plan and the port map, and one follow-up for its corrections, which the owner approved on 2026-12-04 ([§13](06-change-log.md#13-implementation-and-review-change-log)). A second follow-up of two sentences, `phase-0-a3-answered` ([#4](https://github.com/zazzcode/VCX-go-key/pull/4)), is outside that shape: the owner approves it by merging it, or drops it
**Decomposition rationale:** one PR, because the plan, the service specifications, the deliverable specifications and the port map describe one design and are reviewed against each other; splitting the port map off would leave the counts and OWASP values of the specifications unchecked when they merge. Rejected: a PR for the plan and a second for the port map
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. The plan part and the port map (`.zazz/project/port-map/`) are written.
**Shared run log:** `.zazz/ephemeral/000-plan-and-port-map-run-log.md` (local only, ignored by Git) (Port map section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** Lead Agent working alone
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** The plan part was written in this branch's first commits and the port map after it, on the same branch. The owner's review of the Step 0 PR is the greenlight. On 2026-12-04 the owner approved every default of the [ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)'s section A, which closes §10, and decided that a twin's code goes in files of its own.

---

## 0. Capability

The planning layer of VCX-go in VCX-nestjs's shape — project, requirements, implementation plan, architecture with fourteen decision records, the four service specifications, the scenario catalogue, the deliverable specifications of Steps 1 to 5, `AGENTS.md`, the vendored skills and agent definitions — and the **port map**: for each of the 101 scenarios, the Go file and function that will hold its sink and those that will hold its counterparts; each retired ID with its reason; the safe operations counted again; each row's OWASP 2025 category checked against OWASP's published CWE lists. No Go code is written.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | Required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | Decisions, agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | Acceptance criteria, test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The TDD entry point and the execution sequence |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | 9 to 12 | Definition of done, open questions, run log protocol, agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log, whole |
