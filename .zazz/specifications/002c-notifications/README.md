# `notifications` — Deliverable Specification

**Worktree / branch:** `phase-2c-notifications`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M2 — Services
**Deliverable:** Step 2c, the `notifications` service complete against its service specification
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch, one of four parallel Step 2 branches
**Review artifact:** one PR for this specification
**Approved review shape:** one PR
**Decomposition rationale:** one PR per service, because each service is built and tested alone and its scenarios prove each other only through its own tests; the four Step 2 PRs are siblings with no shared files. Rejected: one PR per scenario family (each family needs the same store, fake data and safe operations), one PR for all four services (unreviewable, and serializes four builders)
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. Revised on `phase-0a-two-repositories`, 2026-12-06, for the two repositories ([§13](06-change-log.md)). Revised again as the first commit of `phase-2c-notifications`, against the merged Step 1 (its commands, paths and pattern), the port map and `000a-two-repositories`; approved there.
**Shared run log:** `.zazz/ephemeral/002c-notifications-run-log.md` (local only, ignored by Git) (`notifications` section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** Lead Agent (the `notifications` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Drafted with the plan on `phase-0-plan-and-port-map`, awaiting greenlight. Approval of the revised specification in this deliverable's own PR is the greenlight to implement.

---

## 0. Capability

The `notifications` service of VCX-go as its service specification defines it: its gRPC server over mutual TLS on SQLite in memory, alerts, webhook deliveries through `internal/labnet`, sealed webhook secrets, announcements, and each of its 17 scenarios exploitable with a harmless marker and refused by its protected counterparts, with tests, documentation modules and catalogue entries. The owner decided on 2026-12-06 that VCX-go becomes two repositories. This deliverable builds in `VCX-go-key`, the answer key: each vulnerable operation with its switch line, each file that exists only for the key marked as such. `VCX-go` is produced from the key by a tool that removes five things (that it keeps the application whole is the lead's default, awaiting the owner's yes; [Two Repositories](01-reading-and-scope.md#two-repositories)).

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
