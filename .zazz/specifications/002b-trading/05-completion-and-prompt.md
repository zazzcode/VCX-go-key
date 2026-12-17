# 002b-trading, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [ ] All §10 Open Questions resolved with the Deliverable Owner and logged.
- [ ] `gofmt -l` empty; `go vet`, `staticcheck` clean; unit and integration tests green with `-race`; each exit code read.
- [ ] The counts of the service specification §8 true in code and restated in the PR.
- [ ] Any pin Step 4 places here installed by command and confirmed selected.
- [ ] Every documentation module's reproduction run and recorded.
- [ ] Every key-only file begins with its marker; a `//lint:ignore` stands over a sink line only.
- [ ] The copy with every switch line swapped built and tested (AC10d); its lines in the run log, and the copy gone.
- [ ] The ephemeral catalogue complete, with `span` and `top10_2025` on every entry.
- [ ] After the service stops: no engine process, no temporary directory, no certificate file.
- [ ] Scope verification lists exactly the files in §3.
- [ ] PR shape matches the approved review shape in §3.
- [ ] All AC1–AC10 verified, with evidence cited.
- [ ] Run log for this specification is up to date, including Contributor Agent outcomes when Contributor Agents were used.
- [ ] Verifier sub-agent dispatched and returned all-pass.
- [ ] PR draft body links this specification, restates §2, and lists each AC's verification.

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — **A15**: whether `trading`'s ratio (1.4) must reach one and a half on its own. If it must, the owner chooses Go-only safe operations to add, and the gateway and parity lists change with the lead. Not blocking: the build starts with the default.
- **OQ-2** — **The two readings of the owner's words of 2026-12-06**: what `VCX-go` loses, and what changes on GitHub. **Answered 2026-12-06, in chat:** the owner renamed the repository that day and chose that the key be public for now; that the application stays whole in both repositories is the lead's default, awaiting the owner's yes, as [`000a-two-repositories`](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it) writes it. Not blocking: the build starts on the default. Whether the four rows whose counterpart is another operation ([D-16](02-decisions-and-rules.md#d-16--the-switch-lines-of-the-27-rows)) are given a safe operation of their own is the owner's too; until then each has its pair, calling a key-only copy.

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/002b-trading-run-log.md`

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
- Both wirings (the copy with every switch line swapped: AC10d)
- Verifier Sub-Agent Report

Session start protocol:

1. Read this specification end to end.
2. Read the entire run log.
3. Confirm the next phase based on the most recent Phase Completion entry and the branch's commits.
4. Resolve open questions with the Deliverable Owner before writing code.
5. Begin implementation.

---

## 12. Agent Implementation Prompt

Paste this into a fresh implementation session, **started after the Step 0 pull request (the plan and these specifications) is merged**:

```text
You are starting fresh in the worktree at <absolute path of the phase-2b-trading worktree>, created from `main`.
Your task is to implement Step 2b, the `trading` service complete against its service specification of VCX-go.

Specification: .zazz/specifications/002b-trading/README.md
Shared run log: .zazz/ephemeral/002b-trading-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent (the `trading` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then the specification end to end, then the shared run log in full.
You are the `trading` builder (.zcode/agents/service-builder.md), the Lead Agent of this deliverable, in your own worktree. Three other builders work in parallel on their own branches; you share no file with them.

FIRST COMMIT
- Revise this specification against what is now on `main` (the merged Step 1 — its commands, paths and pattern — and the port map). Commit it as the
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
7. Each vulnerable operation has its switch line where its row's Switch cell of the port map says, in the same commit as its marker, its test, its documentation and its catalogue entry. Every file that exists only for the key begins with the marker. A `//lint:ignore` stands over a sink line only. (002b, D-11 to D-16 and AC10; 000a-two-repositories, D-2 to D-6.)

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

  "You are verifying Step 2b, the `trading` service complete against its service specification of VCX-go in <worktree path>. Read the
  specification at .zazz/specifications/002b-trading/README.md and the shared run log at
  .zazz/ephemeral/002b-trading-run-log.md. Follow the Implementation Rules. For each AC,
  independently verify it by running the cited test or command with GOWORK=off from its
  module. Cross-check deviations and QA findings logged in the run log against the code.
  Verify the branch matches its scope with `git diff main --stat`. For AC10, search each row's
  function for its switch line against the map's Switch column, search for the marker as each
  key-only file's first line and for every `//lint:ignore`, and read the lines of the swapped
  copy in the run log. Do not modify code or
  the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
