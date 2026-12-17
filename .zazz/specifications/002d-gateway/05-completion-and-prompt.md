# 002d-gateway, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [9. Definition Of Done](#9-definition-of-done)
- [10. Open Questions](#10-open-questions)
- [11. Run Log Protocol](#11-run-log-protocol)
- [12. Agent Implementation Prompt](#12-agent-implementation-prompt)

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [ ] All §10 Open Questions resolved with the Deliverable Owner and logged.
- [ ] `gofmt -l` empty; `go vet`, `staticcheck` clean; unit and integration tests green with `-race`; each exit code read.
- [ ] The counts of the service specification §8 true in code and restated in the PR.
- [ ] No pin added (the gateway's specification §8).
- [ ] Every documentation module's reproduction run and recorded.
- [ ] The ephemeral catalogue complete, with `span` and `top10_2025` on every entry.
- [ ] After the service stops: no engine process, no temporary directory, no certificate file.
- [ ] Scope verification lists exactly the files in §3.
- [ ] PR shape matches the approved review shape in §3.
- [ ] Each row has its pair of lines at each site of its sink, where the map's Switch column says, and `XSS-001`'s second site has its pair in `announcementHTML`; every key-only file — a file of `VCX-go-key` alone, from which `VCX-go` is produced by a tool that removes five things — begins with its marker; no scenario's test is outside `gateway/test/scenarios/` (AC10 to AC12).
- [ ] The map page's Switch column equals the code, cell by cell (AC14).
- [ ] The pull request's CI job that builds the copy with every pair of lines swapped is green (§8, step 5.3); recorded in the run log.
- [ ] All AC1–AC12 and AC14 verified, with evidence cited; AC13's build half read from that CI job, its suite Step 3's.
- [ ] Run log for this specification is up to date, including Contributor Agent outcomes when Contributor Agents were used.
- [ ] Verifier sub-agent dispatched and returned all-pass.
- [ ] PR draft body links this specification, restates §2, and lists each AC's verification.

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — **A13** — the two helpers and the `/me/summary` route are this plan's answer to how `ACCESS-005` is reached; the owner may prefer another. **A15** — the gateway's ratio. Neither blocks the build.
- **OQ-2** — the two readings of the owner's words of 2026-12-06: what `VCX-go` loses, and what happens on GitHub. **Answered 2026-12-06, in chat:** the owner renamed the repository that day and chose that the key be public for now; that the application stays whole is the lead's default, awaiting the owner's yes ([D-10](02-decisions-and-rules.md#d-10--the-key-is-what-is-built-nothing-safe-is-left-out); [Two Repositories](01-reading-and-scope.md#two-repositories)). Not blocking: the application is built the same under either reading of what it loses.
- **OQ-3** — three swaps change what a functional request gets, though the shape of the API stays: `GQL-006` makes `giftOrder` place the caller's own order; `GQL-001` gives introspection and the playground to the admin role alone, so a client that introspects without an admin's token is refused in the copy; `GQL-003` refuses an array of operations. The functional suites, and `tools/parity` if it reads the schema through introspection, must ask none of them what only the weak operation answered. Where one does today, the change is the lead's, since `tools/` is the lead's; the builder reports it and halts nothing. Not blocking this build.

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/002d-gateway-run-log.md`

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

Paste this into a fresh implementation session, **started after the Step 0 pull request (the plan and these specifications) is merged**:

```text
You are starting fresh in the worktree at <absolute path of the phase-2d-gateway worktree>, created from `main`.
Your task is to implement Step 2d, the `gateway` service complete against its service specification of VCX-go.

Specification: .zazz/specifications/002d-gateway/README.md
Shared run log: .zazz/ephemeral/002d-gateway-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent (the `gateway` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then the specification end to end, then the shared run log in full.
You are the `gateway` builder (.zcode/agents/service-builder.md), the Lead Agent of this deliverable, in your own worktree. Three other builders work in parallel on their own branches; you share no file with them.

FIRST COMMIT
- Revise this specification against what is now on `main` (the merged Step 1 — its commands, paths and pattern — the
  port map, and `000a-two-repositories`). Commit it as the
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
7. With each vulnerable operation, in the same commit: its pair of lines at each site of its sink — one physical
   line of live code, and directly under it its switch line, where the map page's Switch column says — and the
   marker `000a-two-repositories` fixes as the first line of every file that exists only for the key. Nothing safe
   is commented out. The swap is made by the harness, in a copy of the tree, never by hand in the working tree.
8. Each scenario has one test, and it passes in both wirings: it asserts by the constant `Swapped` of
   `internal/labtest`. Do not write that an exploit fails in the copy.
9. You write the switch lines of the gateway's 26 rows only. The switch lines of the rows sunk in `accounts`,
   `trading` and `notifications` stand in those services' own handlers and are not yours.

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

  "You are verifying Step 2d, the `gateway` service complete against its service specification of VCX-go in <worktree path>. Read the
  specification at .zazz/specifications/002d-gateway/README.md and the shared run log at
  .zazz/ephemeral/002d-gateway-run-log.md. Follow the Implementation Rules. For each AC,
  independently verify it by running the cited test or command with GOWORK=off from its
  module. Cross-check deviations and QA findings logged in the run log against the code.
  Verify the branch matches its scope with `git diff main --stat`. Check each switch line against the port map's
  Switch column and the first line of each key-only file. Do not modify code or
  the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
