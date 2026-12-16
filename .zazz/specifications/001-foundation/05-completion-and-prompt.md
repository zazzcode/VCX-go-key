# 001-foundation, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

## Contents

- [9. Definition Of Done](#9-definition-of-done)
- [10. Open Questions](#10-open-questions)
- [11. Run Log Protocol](#11-run-log-protocol)
- [12. Agent Implementation Prompt](#12-agent-implementation-prompt)

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [x] All §10 Open Questions resolved with the Deliverable Owner and logged.
- [x] Unit, integration, end-to-end, Newman and parity suites green, each exit code read.
- [x] `gofmt -l` empty; `go vet` and `staticcheck` clean in every module.
- [ ] Versions, generator pair, engine sizes and times recorded in repository-layout §3.
- [x] Nothing left running; no temporary directory left.
- [x] Scope verification lists exactly the files in §3.
- [ ] PR shape matches the approved review shape in §3.
- [x] All AC1–AC26 verified, with evidence cited.
- [ ] Run log for this specification is up to date, including Contributor Agent outcomes when Contributor Agents were used.
- [ ] Verifier sub-agent dispatched and returned all-pass.
- [x] The published tree's check green in CI.
- [x] The swapped copy's suites green in CI.
- [ ] PR draft body links this specification, restates §2, and lists each AC's verification.

The eight boxes ticked are what step 7.11 proved on 2026-12-16 from a clean clone of `2146c85` and what the workflow's run of that head showed on GitHub, and the box of the open questions, which [§10](#10-open-questions) shows all five resolved and logged; it was ticked with the record of the review of steps 7.5 and 7.11 ([§13](06-change-log.md#13-implementation-and-review-change-log)). The six left open are the lead's: the reading of §1, the record of §3 of the layout, the shape of the pull request and its body, the run log's last line and the verifier.

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — A1 — modules, `GOWORK=off`, `main` per service module (blocks Phase 1). **Resolved 2026-12-04:** the owner approved the default ("for the rest I approve"); [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md) is decided, and D-1 stands as written.
- **OQ-2** — A3 — the `tool` certificate's key written for a person (AC15, AC18). **Resolved 2026-12-04:** approved. The launcher writes the authority's certificate and one client certificate and key named `tool`, fake and made for the run, to its temporary directory, and removes them at stop ([D-9](02-decisions-and-rules.md#d-9--authority-and-secrets-handed-on-a-pipe), AC15).
- **OQ-3** — A6 — parity against a snapshot (Phase 5). **Resolved 2026-12-04:** approved. Parity is against a committed snapshot of VCX-nestjs's introspection result and route list, its source commit in the file, made by a tool from a VCX-nestjs started on other ports ([D-5](02-decisions-and-rules.md#d-5--the-schema-from-a-snapshot)).
- **OQ-4** — A7 — the companion PR on VCX-nestjs (Phase 7). **Resolved 2026-12-04:** approved. Step 1's lead opens a companion pull request on VCX-nestjs that adds the five fields to its schema and `top10_2025` to its 77 entries; VCX-go's schema is the superset until it merges ([D-12](02-decisions-and-rules.md#d-12--the-companion-change-to-vcx-nestjs)).
- **OQ-5** — the shape of two of the catalogue's five new fields (blocks Phase 7). [ADR-008](../../architecture/decisions/ADR-008-owasp-dual-mapping.md) and the catalogue's [§7](../../project/scenario-catalog.md#7-the-catalogue-entry) defined `span` and `labs` differently. **Resolved 2026-12-05:** the owner wrote "for OQ-5 I accept". The default as proposed is the decision. `span` is an array of one or two of [ADR-006](../../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)'s seven values, `fn`, `svc`, `store`, `rpc`, `set`, `logic`, `direct`, with `direct` only beside another: of the 101 rows, in the four service specifications' tables and in the catalogue alike, 92 carry one value and 9 carry two (`set, direct` in four, `store, rpc` in three, `logic, direct` in two), and none has `direct` alone or three. `labs` holds the catalogue's names, `vcx-nestjs` and `vcx-go`, the two repositories'. At `fbf436a` VCX-nestjs's catalogue has neither field, in its schema or in its 77 entries, and `vcx-go` appears nowhere in that repository, so the companion pull request of OQ-4 introduces both. Both documents were made to say so in the commit that recorded this answer ([§13](06-change-log.md#13-implementation-and-review-change-log)).

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/001-foundation-run-log.md`

It lives under `.zazz/ephemeral/`, which `.gitignore` excludes; this repository does not use Zazz Board or another tracker, so `ephemeral/` is the exclusive record surface for run logs, handoff notes, QA findings and related execution records.

The agent appends entries; it does not rewrite prior entries.

Required sections for this specification:

- Standards Verification (the §1.d conventions)
- OQ Resolutions
- Phase Completions
- Deviations
- Manual Evidence Locations
- QA Findings & Rework
- Issues & Recoveries
- Verifier Sub-Agent Report

Session start protocol:

1. Read this specification end to end.
2. Read the entire run log.
3. Confirm the next phase based on the most recent Phase Completion entry and the branch's commits.
4. Resolve open questions with the Deliverable Owner before writing code.
5. Begin implementation.

---

## 12. Agent Implementation Prompt

Paste this into a fresh implementation session, **started after the owner has given the greenlight in the `phase-1-foundation` pull request**. By then the specification's revision is the branch's first commit and its pull request is open, marked ready for review; this prompt repeats neither.

```text
You are continuing in the worktree at <absolute path of the phase-1-foundation worktree>, on branch
`phase-1-foundation`, created from `main`. The specification's revision is the branch's first commit
and its pull request to `main` is open, marked ready for review; the owner has approved the
specification there.
Your task is to implement Step 1, the foundation of VCX-go.

Specification: .zazz/specifications/001-foundation/README.md
The two repositories' plan: .zazz/specifications/000a-two-repositories/README.md — its §4 (the decisions), §6.2
  (the criteria Step 1 carries) and §8.4 (the edits made to this specification on 2026-12-06)
Shared run log: .zazz/ephemeral/001-foundation-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent working alone; the four services are Step 2, one builder each, after this PR lands
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then the specification end to end, then the shared run log in full.
You are the Lead Agent of Step 1, working alone. Add no scenario and no pin.

THE GREENLIGHT
- The greenlight is in the pull request. Read it first, with every change the owner asked for there.
  A change to the contract is made in the specification, in place, with an entry in §13, before
  any code depends on it.
- The worktree is the one the revision was made in. `.zazz/ephemeral/` is ignored by Git, so the
  run log exists there and nowhere else. If the worktree or its run log is missing, stop and say so
  before writing anything.
- If the pull request does not carry the greenlight, stop after step 1 of the order of work and say
  so. No code is written, and the specification is left as it is.

TRACKING SYSTEM
- Local run log only. Keep the run log and the PR's evidence current.

LEAD AGENT / CONTRIBUTOR AGENT OPERATING MODEL
- Work in the single active worktree named above, on its branch only.
- The Lead Agent is a designated Contributor Agent. It coordinates execution against the
  specification and is responsible for file-conflict serialization, integration,
  evidence quality, run-log updates, and final PR-ready output.
- Delegate only the phases/tasks listed in §5. Give each Contributor Agent its scope, ACs,
  required evidence, and halt conditions; require changed-file summaries, commands run with
  exit codes, evidence, risks, and unresolved questions back.
- If Contributor Agents are not available in the active harness, perform the phases directly
  and record that in the run log.

FRESH-CONTEXT QA / VERIFICATION
- Use the fresh-context verifiers named in §5 (.zcode/agents/service-reviewer.md, one per axis
  of the pr-review skill). They read the specification, the run log, the evidence and the
  focused code scope; they do not modify code.

NON-NEGOTIABLE RULES
1. Follow the specification's Agent Implementation Rules (§5) and AGENTS.md's invariants.
2. Resolve every Open Question before writing code; log answers in the run log.
3. Standards: none adopted; check the §1.d conventions against the file list in §3.
4. Every Go command with GOWORK=off from the module it names.
5. Tests and verification are not optional. Every AC must have evidence, every exit code read.
6. Commit and push at every green checkpoint; nothing red is pushed.

ORDER OF WORK
1. Read the specification, run log, required docs and code references.
2. Read the greenlight in the pull request, and make in the specification each change the owner asked for there.
3. Resolve OQs: all five are answered, and section 10 records each answer; say so in the run log. A question opened since stops the work until it is answered (halt condition 1).
4. Review ACs (§6) and Test Strategy (§7); start with the TDD entry point in §8.
5. Confirm the implementation still matches the approved review shape in §3.
6. Execute the specification's phases.
7. Run verification and complete the DoD (§9).
8. Dispatch a verifier sub-agent.
9. Prepare PR-ready output. The pull request is already marked ready for review, by the owner on
  2026-12-05; leave it so. Do not merge to `main`; the owner merges.

VERIFIER SUB-AGENT
After your own DoD checklist is green, dispatch a fresh sub-agent:

  "You are verifying Step 1, the foundation of VCX-go in <worktree path>. Read the
  specification at .zazz/specifications/001-foundation/README.md and the shared run log at
  .zazz/ephemeral/001-foundation-run-log.md. Follow the Implementation Rules. For each AC,
  independently verify it by running the cited test or command with GOWORK=off from its
  module. Cross-check deviations and QA findings logged in the run log against the code.
  Verify the branch matches its scope with `git diff main --stat`. Do not modify code or
  the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
