# 003-integration, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [ ] All §10 Open Questions resolved with the Deliverable Owner and logged.
- [ ] End-to-end suite green as committed and against the swapped copy; both Newman runs green in the committed wiring, and against the copy failing only on the requests D-11 names; the summaries in the PR.
- [ ] Every VCX-nestjs collection request that failed listed with its resolution.
- [ ] Durable documents updated.
- [ ] Scope verification lists exactly the files in §3.
- [ ] PR shape matches the approved review shape in §3.
- [ ] All AC1–AC14 verified, with evidence cited.
- [ ] Run log for this specification is up to date, including Contributor Agent outcomes when Contributor Agents were used.
- [ ] Verifier sub-agent dispatched and returned all-pass.
- [ ] PR draft body links this specification, restates §2, and lists each AC's verification.

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — A request of VCX-nestjs's collection VCX-go cannot answer identically without changing a scenario — default: report to the owner, record in §13, never edit the collection.
- **OQ-2** — A6 — snapshots or a running VCX-nestjs: default snapshots, refreshed here.

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/003-integration-run-log.md`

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

Paste this into a fresh implementation session, **started after the Step 0 pull request (the plan and these specifications) is merged and the four Step 2 PRs are merged**:

```text
You are starting fresh in the worktree at <absolute path of the phase-3-integration worktree>, created from `main`.
Your task is to implement Step 3, integration of VCX-go.

Specification: .zazz/specifications/003-integration/README.md
Shared run log: .zazz/ephemeral/003-integration-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent working alone
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then the specification end to end, then the shared run log in full.
You are the Lead Agent of Step 3, working alone. Change no scenario; copy VCX-nestjs's collection unchanged.
Every scenario's test passes in both wirings (D-8). You write no switch line and no adapter: they are Step 2's.

FIRST COMMIT
- Revise this specification against what is now on `main` (the four merged services and their change logs). Commit it as the
  first commit on the branch, push, and open the pull request to `main` as a draft. Wait for the
  Deliverable Owner's greenlight in the PR before writing code.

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
7. A file that exists only for the key begins with its marker, on its first line, in the commit that creates it.
   In any other file a scenario ID is written nowhere but a switch line or a sink marker.

ORDER OF WORK
1. Read the specification, run log, required docs and code references.
2. Revise and commit the specification; open the draft PR; wait for the greenlight.
3. Resolve OQs.
4. Review ACs (§6) and Test Strategy (§7); start with the TDD entry point in §8.
5. Confirm the implementation still matches the approved review shape in §3.
6. Execute the specification's phases.
7. Run verification and complete the DoD (§9).
8. Dispatch a verifier sub-agent.
9. Prepare PR-ready output and mark the PR ready. Do not merge to `main`; the owner merges.

VERIFIER SUB-AGENT
After your own DoD checklist is green, dispatch a fresh sub-agent:

  "You are verifying Step 3, integration of VCX-go in <worktree path>. Read the
  specification at .zazz/specifications/003-integration/README.md and the shared run log at
  .zazz/ephemeral/003-integration-run-log.md. Follow the Implementation Rules. For each AC,
  independently verify it by running the cited test or command with GOWORK=off from its
  module. Read the suite's summaries in both wirings, the first line of every file that exists
  only for the key, and the recorded failing run of AC13. Cross-check deviations and QA findings logged in the run log against the code.
  Verify the branch matches its scope with `git diff main --stat`. Do not modify code or
  the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
