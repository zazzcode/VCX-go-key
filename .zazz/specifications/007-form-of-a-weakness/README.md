# The form of a weakness — Deliverable Specification

**Worktree / branch:** this specification's branch is `phase-7-specification`. The work of Step 2b is nine branches, each with one pull request of about ten to fifteen scenarios, named in [§3](01-reading-and-scope.md#3-scope-and-review-shape).
**Feature:** VCX-go, the deliberately vulnerable Go lab, and its answer key
**Milestone:** M2 — the services (Step 2b, the second of the two halves of Step 2)
**Deliverable:** the form every weakness of the lab takes: one scenario in one commit, with its weak line, its safe path, its test in both modes, its write-up and its catalogue entry — and the write-up itself, which names the files and the lines and shows the fix as a code snippet, or the changed files when the fix is a big refactor
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** nine review units — three for `accounts`, two for each of `trading`, `notifications` and the `gateway` — each one scenario one commit, each begun when the one before it is in review
**Review artifact:** this pull request holds the specification; each unit's pull request holds its scenarios
**Approved review shape:** nine pull requests of about ten to fifteen commits, each commit one scenario and about six files, many of them the same files from one commit to the next — the lead's proposal, awaiting the owner's greenlight
**Decomposition rationale:** a reviewer reads a scenario at a time, and the diff of one is a screen. A pull request of a whole service would be thirty commits over about eighty files; one a scenario would be a hundred and one openings. A group of ten to fifteen, by family, is read in a sitting and has one theme.
**Integration branch:** `main`. The specification's branch was made from `phase-2-foundation-first` at `90be499`, the plan's branch, whose pull request (#11) splits Step 2 in two halves and makes the specifications the first task; #11 was merged on 2026-12-16 and GitHub moved this one onto `main` at 21:48:38Z of that day.
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges.
**Drafted:** 2026-12-16, by the lead, on the owner's words of that day, from the handoff the lead before wrote at 16:10Z.
**Shared run log:** `.zazz/ephemeral/001-foundation-run-log.md` and `.zazz/ephemeral/000-plan-and-port-map-run-log.md` (local only, ignored by Git).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker.
**Implementation coordination:** the lead, with one `service-builder` at a time (the owner's word of 2026-12-16: "ideally work more serially")
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `pr-review`, `doc-check`

**Greenlight.** Drafted 2026-12-16, awaiting greenlight. It stands on two records drafted beside it: `001a-the-switch`, whose mechanism every weakness takes, merged on 2026-12-16 and named by text and not by link, for this branch was cut before that merge; and `006-foundation`, whose safe code every weakness changes, still a draft. No scenario is built before the owner approves this record; the rows it builds are the owner's tables'.

---

## 0. Capability

The one contract of every weakness of the lab, so that the builders of Step 2b need no other. **A weakness is one scenario in one commit**, which holds six things: the weak line, in the place the port map names, with its marker on it; the safe path, moved whole to a file only the key has; the test that proves the exploit with the lab vulnerable and the refusal with the lab safe; the write-up; the catalogue entry; and, only where the linter would warn, the silenced linter over the sink line. **The write-up** is the answer key's page for that weakness: what it is, the CWE, the files and the lines, how it is exploited, what defeats it, and the fix — a code snippet, or the changed files when the fix is a big refactor. It is the owner's words of 2026-12-16: "user documentation with an answer key for each vulnerability, pointing at the files, with code snippets of the fix, unless it's a big refactor, in which case just reference the changed files".

**What this step is not.** It does not choose the weaknesses: the scenario tables, the port map and the catalogue are the owner's. It does not fix one: a weakness once built stays (the first invariant).

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | The owner's words, required reading, invariants, the nine units |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | The thirteen decisions, with the write-up's sections; the agent implementation rules |
| [03-criteria-and-tests.md](03-criteria-and-tests.md) | 6 and 7 | What each scenario's commit shows, and each unit; the test strategy |
| [04-execution-sequence.md](04-execution-sequence.md) | 8 | The nine steps of a scenario, with skeletons: the weak line, the safe path, the test, the write-up, the entry |
| [05-completion-and-prompt.md](05-completion-and-prompt.md) | For the owner; 9 to 12 | The form in plain words; the lead's choices that await the owner's yes; definition of done; open questions; run log protocol; agent implementation prompt |
| [06-change-log.md](06-change-log.md) | 13 | The implementation and review change log, whole |
