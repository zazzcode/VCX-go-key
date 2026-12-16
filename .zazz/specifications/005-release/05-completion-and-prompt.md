# 005-release, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [ ] All §10 Open Questions resolved with the Deliverable Owner and logged.
- [ ] Every criterion met, or recorded as not met with the owner's word.
- [ ] The PR body holds the full record; nothing left running.
- [ ] The record of `VCX-go` beside the key's: the diff of the two trees, the failing run, the two hashes, and the tree built, started, exercised and stopped (AC5 to AC9).
- [ ] Scope verification lists exactly the files in §3.
- [ ] PR shape matches the approved review shape in §3.
- [ ] All AC1–AC9 verified, with evidence cited.
- [ ] Run log for this specification is up to date, including Contributor Agent outcomes when Contributor Agents were used.
- [ ] Verifier sub-agent dispatched and returned all-pass.
- [ ] PR draft body links this specification, restates §2, and lists each AC's verification.

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- None at drafting. The revision lists any the merged steps before it raised.
- **OQ-3** (2026-12-06) — Which success criteria of the project plan are recorded of `VCX-go` as well as of the key. Default: SC1 and SC12 (AC9), the two a person meets in the published application; the others read the catalogue, the expected findings or the exploit tests, which exist only in the key.
- **OQ-4** (2026-12-06) — The second reading of `000a-two-repositories`: when `VCX-go` is created on GitHub, and whether the key is private. **Answered 2026-12-06, in chat:** the owner renamed the repository that day, chose that the key be public for now, and decided that a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges. When `VCX-go` is created was the lead's default — new, empty and public, at the first publication, when the lead asks — awaiting the owner's yes; the owner answered by their act of 2026-12-08, creating `zazzcode/VCX-go` on GitHub themselves, by their word of that day, a `LICENSE` of theirs under the publication's commits, as [001](../001-foundation/06-change-log.md#2026-12-08--a-comment-of-a-kept-go-file-calls-no-function-a-counterpart-the-first-publication-is-brought-forward)'s §13 records, in its entries of 2026-12-08: the question is answered, and the default's other clauses stand as what was proposed. Each publication is still proven into a directory before anything is pushed, and nothing is pushed without the owner's word ([D-11](02-decisions-and-rules.md#d-11--the-key-is-renamed-and-nothing-reaches-vcx-go-before-the-owners-yes)).

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/005-release-run-log.md`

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

Paste this into a fresh implementation session, **started after the Step 0 pull request (the plan and these specifications) is merged, Steps 1–3 are merged and Step 4 is summarized**:

```text
You are starting fresh in the worktree at <absolute path of the phase-5-release-verify worktree>, created from `main`.
Your task is to implement Step 5, verification from a clean clone and release of VCX-go.

Specification: .zazz/specifications/005-release/README.md
Shared run log: .zazz/ephemeral/005-release-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent working alone; two Verifier Agents (`service-reviewer`), one per axis of `pr-review`, read the result
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then the specification end to end, then the shared run log in full.
You are the Lead Agent of Step 5, working alone. Change no scenario and no pin.
You publish into a directory and push nothing to VCX-go until the owner says so (D-11).

FIRST COMMIT
- Revise this specification against what is now on `main` (everything merged). Commit it as the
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
7. The publication and its check have no command line in this specification until they have been run; read each of their exit codes. Nothing is pushed to VCX-go, and `VCX-go` is not created on GitHub, without the owner's word.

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

  "You are verifying Step 5, verification from a clean clone and release of VCX-go in <worktree path>. Read the
  specification at .zazz/specifications/005-release/README.md and the shared run log at
  .zazz/ephemeral/005-release-run-log.md. Follow the Implementation Rules. For each AC,
  independently verify it by running the cited test or command with GOWORK=off from its
  module. Cross-check deviations and QA findings logged in the run log against the code.
  Verify the branch matches its scope with `git diff main --stat`. Read the diff of the two trees, the
  recorded failing run of the check and the two hashes. Do not modify code or
  the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
