# `gateway` — Deliverable Specification

**Worktree / branch:** `phase-2d-gateway`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M2 — Services
**Deliverable:** Step 2d, the `gateway` service complete against its service specification
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch, one of four parallel Step 2 branches
**Review artifact:** one PR for this specification
**Approved review shape:** one PR
**Decomposition rationale:** one PR per service, because each service is built and tested alone and its scenarios prove each other only through its own tests; the four Step 2 PRs are siblings with no shared files. Rejected: one PR per scenario family (each family needs the same store, fake data and safe operations), one PR for all four services (unreviewable, and serializes four builders)
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. Revised on `phase-0a-two-repositories`, 2026-12-06, for the two repositories ([§13](06-change-log.md)). Revised again as the first commit of `phase-2d-gateway`, against the merged Step 1 (its commands, paths and pattern), the port map and [`000a-two-repositories`](../000a-two-repositories/README.md); approved there.
**Shared run log:** `.zazz/ephemeral/002d-gateway-run-log.md` (local only, ignored by Git) (`gateway` section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** Lead Agent (the `gateway` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Drafted with the plan on `phase-0-plan-and-port-map`, awaiting greenlight. Approval of the revised specification in this deliverable's own PR is the greenlight to implement.

---

## 0. Capability

The `gateway` of VCX-go as its service specification defines it: every resolver of the one schema and every REST route — its own, the services', the Go-only ones — calling the RPC its service specification names and answering in VCX-nestjs's shape; the two call helpers; the three gRPC clients; and each of its 26 scenarios exploitable with a harmless marker and refused by its protected counterparts or its hardened setting, with tests, documentation modules and catalogue entries. The owner decided on 2026-12-06 that VCX-go becomes two repositories. This deliverable builds in `VCX-go-key`, the answer key: each vulnerable operation with its switch line, each file that exists only for the key marked as such. `VCX-go` is produced from the key by a tool that removes five things (that it keeps the application whole is the lead's default, awaiting the owner's yes; [Two Repositories](01-reading-and-scope.md#two-repositories)). Parity stays green.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | Required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | Decisions, D-1 to D-15, and the agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | Acceptance criteria, AC1 to AC14; the scenario matrix; the same test in both wirings; the test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The TDD entry point and the execution sequence |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | 9 to 12 | Definition of done, open questions, run log protocol, agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log, whole |
