# Foundation — Deliverable Specification

**Worktree / branch:** `phase-1-foundation`
**Feature:** VCX-go, the deliberately vulnerable Go lab
**Milestone:** M1 — Running skeleton
**Deliverable:** Step 1, the foundation, and phase 7's second half: the publication, the swapped copy and CI for both trees
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch
**Review artifact:** one PR for this specification and its implementation ([#3](https://github.com/zazzcode/VCX-go-key/pull/3)), opened as a draft from the specification's first commit, marked ready for review by the owner on 2026-12-05 and approved by them there the same day, in [the comment the Greenlight line names](https://github.com/zazzcode/VCX-go-key/pull/3#issuecomment-7439299703)
**Approved review shape:** one PR
**Decomposition rationale:** one PR, because nothing in it can be reviewed on its own: a shared module is only proven by the service that uses it, a service only by the gateway that calls it, the launcher only by the four processes it starts. The PR body groups the diff by area so each area can be reviewed separately. Rejected: sibling PRs per module, a stack. Phase 7's second half — the publication, the swapped copy and CI for both trees — is this PR's as well: the publication imports from the harness the function that recognises a switch line, and both are proven by the suites this PR builds ([`000a-two-repositories`, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy))
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-03, on `phase-0-plan-and-port-map`. Revised 2026-12-04 as the first commit of `phase-1-foundation`, against `main` at `f415f90`: the merged Step 0 with its follow-up, the port map as it was re-filed that day, and the owner's answers of that day to the ambiguities note. [§13](06-change-log.md#13-implementation-and-review-change-log) says what the revision changed and why. Revised again on 2026-12-05, for the owner's answer to OQ-5, with `main` at `2e95588` merged into the branch.
**Shared run log:** `.zazz/ephemeral/001-foundation-run-log.md` (local only, ignored by Git) (Foundation section).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** Lead Agent working alone; the four services are Step 2, one builder each, after this PR lands
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Given, in the pull request. On 2026-12-05 the owner answered [OQ-5](05-completion-and-prompt.md#10-open-questions) and marked the pull request ready for review; at 14:06:49 UTC the same day they wrote "Approved" on [#3](https://github.com/zazzcode/VCX-go-key/pull/3#issuecomment-7439299703): a comment by `zazzcode`, id 7439299703, not a review, asking for no change, on the revision at `bf9eff2`. That is the word this specification waited for: the revision is approved to implement as it stands, and no code was written before it. [§13](06-change-log.md#13-implementation-and-review-change-log)'s last entry is the record.

---

## 0. Capability

The repository skeleton. Go modules — one per service, one per shared library, `proto/` and the root — in which the four processes start over mutual TLS, each service with its own store loaded with fake data, and the gateway answers a GraphQL query whose fields come from all three services and serves every operation and REST route of VCX-nestjs as a stub. The launcher fetches and checks both engines, makes the run's authority, starts everything in order and stops it leaving nothing behind. The shared modules, the three test layers, the ground-truth tools, the parity check, the outbound record, the Postman environment and CI exist and have been run. **No scenario is added**: the catalogue holds only the three retired entries and the baseline audits clean of any advisory the lab did not choose, which makes every later advisory attributable to a pin. By the owner's decision of 2026-12-06 there are two repositories, `VCX-go-key`, the answer key, and `VCX-go`, the weak application, produced from the key by a tool that removes five things ([ADR-015](../../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md)); phase 7's second half builds what produces the second from the first: the publication, `tools/publish`, which makes the tree of `VCX-go` from the key's and checks that no answer survives in it; one pattern switch line in each service's pattern RPC, which names no scenario; the swapped copy, which `internal/labtest` makes and Step 1's suites run against, built and tested with the build tag `swapped`; and `application/`, the six files of `VCX-go` that are not copied from the key's root ([`000a-two-repositories`](../000a-two-repositories/README.md)); their design is that specification's, and is written there as the lead's default, awaiting the owner's yes, where it goes beyond the owner's words.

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
