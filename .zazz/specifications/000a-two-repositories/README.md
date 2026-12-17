# Two repositories — Deliverable Specification

**Worktree / branch:** `phase-0a-two-repositories`
**Feature:** VCX-go, the deliberately vulnerable Go lab, and its answer key
**Milestone:** M0 — Plan
**Deliverable:** Step 0a, two repositories: the answer key and the weak application
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** single-deliverable branch
**Review artifact:** one PR for this specification and the documents it governs
**Approved review shape:** one PR — the lead's proposal, awaiting the owner's greenlight
**Decomposition rationale:** one PR, because one design is said by a dozen documents: a builder's switch line, the tool that removes it, the map's Switch column, the invariants and the agent definitions are each checked against the others, and in two pull requests they could disagree without anyone seeing it. Rejected: one pull request for the contract (this specification, the decision record, `AGENTS.md`) and one for the documents that apply it
**Integration branch:** `main` (confirmed: VCX-go's only long-lived branch)
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges
**Drafted:** 2026-12-06, on `phase-0a-two-repositories`, from `main` at `2e95588`, on the owner's decision of that day. The lead drafted it with Contributor Agents, each writing only its files in one worktree.
**Shared run log:** `.zazz/ephemeral/000a-two-repositories-run-log.md` (local only, ignored by Git).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker
**Implementation coordination:** the lead, with Contributor Agents; this change writes documents only
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `doc-check`

**Greenlight.** Drafted 2026-12-06 on the owner's decision of that day, awaiting greenlight. Two readings of that decision were open when the drafting began: what `VCX-go` loses, and what changes on GitHub. The owner answered the same day, in chat; the words are in [part 1](01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it). What goes beyond them is the lead's default, awaiting the owner's yes, and is put to the owner first, in [part 5](05-completion-and-prompt.md#for-the-owner).

---

## 0. Capability

The contract of the two repositories. `VCX-go-key` is the answer key: everything the plan describes today, plus, for every row a client can reach, a **safe path** in a file only the key has, which the key runs with `VCX_LAB_MODE=safe`, and one **switch line** in each process's start joins — since [001a-the-switch](../001a-the-switch/README.md) (2026-12-16), where before it was a commented-out line directly under the weak operation's live line. `VCX-go` is the weak application with no answers in it: produced from the key by a tool, planned as `go tool publish`, that removes five things, and guarded by a check that fails the build if any survives. This step writes no code and moves no row. It records what the owner decided that day, in chat, and what the owner answered the same day; what goes beyond the owner's words is written as the lead's default. It fixes the texts a builder and the tool share — the switch line, the safe path, the marker of a key-only file, what the publication does and what it checks, and what the README of `VCX-go` names — and it is the standard every document of the change is held to: `AGENTS.md`, a decision record, the plan, the architecture, the port map's Switch column, the deliverable specifications of Steps 1 to 5, the root `README.md` and the agent definitions.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | The owner's words, required reading, invariants, scope |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | The twenty decisions, with the exact texts; the agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | Acceptance criteria — nine for this pull request, ten carried into later steps — and the test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | This pull request's commits; where each later step lands; what every revised document says |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | For the owner; 9 to 12 | The owner's answers, and the lead's defaults that await the owner's yes; definition of done; open questions; run log protocol; agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log, whole |
