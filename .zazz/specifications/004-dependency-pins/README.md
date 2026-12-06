# The dependency pins — Deliverable Specification

**Worktree / branch:** `phase-2a-accounts, phase-2b-trading, phase-2c-notifications (no branch of its own)`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M2 — Services
**Deliverable:** Step 4, the dependency pins and the `govulncheck` snapshot
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** milestone slice inside the Step 2 branches: each pin rides the branch of the service that receives it
**Review artifact:** the Step 2 PR of each service that receives a pin; the lead's summary in the Step 3 PR
**Approved review shape:** large exception: no PR of its own
**Decomposition rationale:** A pin is installed with the first operation that imports its module, so it belongs to that service's Step 2 PR; a separate pins PR would install modules no code imports and lose the `called`/`imported` reachability. This is how VCX-nestjs delivered its Step 4. Rejected: a Step 4 branch after Step 2
**Integration branch:** `main` (confirmed: `VCX-go-key`'s only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. Revised on `phase-0a-two-repositories`, 2026-12-06, for the two repositories ([§13](06-change-log.md)). Revised again by the lead after Step 1 records the generator pair and before any builder installs a pin; approved in the Step 2 coordination.
**Shared run log:** `.zazz/ephemeral/004-dependency-pins-run-log.md` (local only, ignored by Git) (Pins section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** The Step 2 builders install pins in their services; the lead owns the snapshot tool, `internal/rpcauth`'s minimums and the summary
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Drafted with the plan on `phase-0-plan-and-port-map`, awaiting greenlight. Approval of the revised specification in this deliverable's own PR is the greenlight to implement.

---

## 0. Capability

About eight vulnerable module versions, each pinned in one service's `go.mod` and never upgraded, four with a patched version in a sibling service as the control, and one snapshot, `tests/expected-audit.json`, listing every advisory of every chosen version with whether the vulnerable symbol is **called**, the package **imported and the symbol not called**, or the module **required and not imported** — at least one of each. A target for the dependency scanner alone: no scenario depends on a pin.

The owner decided on 2026-12-06 that VCX-go becomes two repositories. The pins are the application's own dependencies, so they are in both: `VCX-go`, the weak application, is produced from `VCX-go-key`, the answer key, by a tool that removes five things, and of this step only the pins reach it. The snapshot `tests/expected-audit.json` and the audit tool that writes and checks it exist only for the key ([D-7](02-decisions-and-rules.md#d-7--the-same-pins-in-both-repositories-the-snapshot-and-the-tool-are-the-keys)).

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
