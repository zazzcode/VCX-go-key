# 000a-two-repositories, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md). What the owner is asked comes first.*

## Contents

- [For the owner](#for-the-owner)
- [9. Definition Of Done](#9-definition-of-done)
- [10. Open Questions](#10-open-questions)
- [11. Run Log Protocol](#11-run-log-protocol)
- [12. Agent Implementation Prompt](#12-agent-implementation-prompt)

## For the owner

On 2026-12-06 you decided, in chat, that `VCX-go` becomes two repositories: `VCX-go-key`, the answer key, where a student swaps two lines and sees the difference; and `VCX-go`, the same application without the answers, for training and for testing scanners. That decision is the plan's, and every document follows it.

Two questions were asked of you that day and had no answer when the documents were written. Each follows the lead's default until you say otherwise, and each is settled by one line.

**1. What `VCX-go` loses.**

You wrote that in `VCX-go` "we would not even have the safe twin routes and code". Read to the letter, that takes about 60 of the 117 safe operations out of `VCX-go`: every safe operation that is the protected counterpart of a flaw.

The default keeps them all. What is removed is only what tells which operation is weak: the switch lines, the catalogue and the expected findings, the write-ups, the exploit tests and requests, and the markers on the weak lines.

*The lead recommends the default.* Those 60 are also the exchange's ordinary features: the ordinary sign-in, `signIn`, is the protected counterpart of the quick sign-in's flaw. Without them `VCX-go` no longer serves the API that `VCX-nestjs` serves, which the one UI for both applications needs, and the check that `VCX-nestjs`'s own collection passes against `VCX-go` cannot hold. A student learns nothing about where a flaw is from the fact that its safe counterpart sits beside it.

*One line settles it:* "keep every safe operation in `VCX-go`" (the default), or "remove the safe twin routes from `VCX-go` too".

**2. GitHub.**

The default is that nothing changes on GitHub until you say so. Before the first publication, you rename today's `zazzcode/VCX-go` to `VCX-go-key`. `VCX-go` is then created new and empty, and the publication writes its first commit.

*The lead recommends this, and recommends that the key be private.* `VCX-go` must start with a history of its own: today's repository already holds the whole catalogue in its history, and a repository whose history holds the answers holds the answers, however clean its files are.

*One line settles it:* "rename to `VCX-go-key`, private, and create `VCX-go` new when the lead asks", or your own instruction.

Until you answer, both are written in every document as the lead's default. Neither is written as your decision.

---

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [ ] Both Open Questions of §10 put to the owner in the pull request; neither written as decided.
- [ ] AC1 to AC9 verified, each with the evidence §7 names, in the run log.
- [ ] The script of AC8 exits 0 on every document of §3; its output is in the run log.
- [ ] `git diff main --stat` lists exactly the paths of §3, all Markdown.
- [ ] The branch's first five commits are those of [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order), in its order, the first alone with this specification.
- [ ] The run log has a line for every commit, written in the same command as the commit.
- [ ] AC10 to AC18 are carried, by number, into the specifications named in [§8.2](04-execution-sequence.md#82-where-later-work-lands) and [§8.3](04-execution-sequence.md#83-what-each-revised-specification-carries); the edits of [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns) are written for the Step 1 branch.
- [ ] Two fresh-context reviewers, one per axis of `pr-review`, have reported, and no finding of theirs stands.
- [ ] Nothing was pushed, renamed or created on GitHub in the drafting run; the lead pushed the branch and opened the draft when the documents were in.
- [ ] The PR body links this specification, restates §2, lists each AC's verification, and puts the two readings to the owner as [above](#for-the-owner).

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — What `VCX-go` loses: every safe operation stays, or the safe operations that are counterparts go too. It blocks nothing in this step; it blocks the first publication, and every document that would state the owner's word. Default: [D-1](02-decisions-and-rules.md#d-1--two-repositories-one-application). Put to the owner [above](#for-the-owner).
- **OQ-2** — GitHub: when the repository is renamed to `VCX-go-key`, whether the key is private, and when `VCX-go` is created. It blocks the first publication, and any push. Default: [D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github).

---

## 11. Run Log Protocol

This specification uses the shared run log:

`.zazz/ephemeral/000a-two-repositories-run-log.md`

It lives under `.zazz/ephemeral/`, which `.gitignore` excludes; this repository does not use Zazz Board or another tracker, so `ephemeral/` is the exclusive record surface for run logs, handoff notes, QA findings and related execution records.

The agent appends entries; it does not rewrite prior entries. A line begins with the time of `date`, in UTC, and a tag in brackets, and it is appended in the same command as the commit or the check it records.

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
3. Confirm what is written from the run log and `git status --short`, not from memory: several agents write in one worktree.
4. Confirm no Open Question has been written as decided.
5. Continue with the next commit of [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order).

---

## 12. Agent Implementation Prompt

Paste this into a fresh implementation session, **started on the Step 1 branch after this specification's pull request has been seen by the owner**:

```text
You are starting fresh in the worktree at <absolute path of the phase-1-foundation worktree>, on
`phase-1-foundation`, where Step 1 is being built.
Your task is Step 1's phase 7 as 000a-two-repositories extends it: the publication tool, the pattern
switch line, the swapped copy in the harness — built and tested with the build tag `swapped`, which the
constant `Swapped` of `internal/labtest` names — and CI for both trees.

Specification: .zazz/specifications/000a-two-repositories/README.md (its §4, §6.2 and §8), read with
  .zazz/specifications/001-foundation/README.md as it stands on the branch
Shared run log: .zazz/ephemeral/001-foundation-run-log.md
Execution tracking: local run log only
Implementation coordination: Lead Agent working alone
Companion skills to load: `spec-driven`, `pr-builder`, `doc-check`

Read AGENTS.md first, then 000a end to end, then 001 and the shared run log in full.
You are the Lead Agent of Step 1. Add no scenario and no pin. Invariant 1 of 001 holds as it did:
no marker, no vulnerable line, no catalogue entry but the three retired ones. A pattern switch line
is none of these: no ID, and both its lines safe.

FIRST COMMIT
- Revise 001 as 000a §8.4 lists, in place, with the entry in its §13. In the same commit, make the
  edits 000a §8.4 lists for the seven documents of that branch and for the specifications index.
  Push, and put the change before the owner in pull request #3: it changes a contract they approved
  on 2026-12-05. Wait for their word in the pull request before writing code.

TRACKING SYSTEM
- Local run log only. Keep the run log and the PR's evidence current.

LEAD AGENT OPERATING MODEL
- Work in the single active worktree named above, on its branch only.
- You are a designated Contributor Agent. You are responsible for file-conflict serialization,
  integration, evidence quality, run-log updates, and PR-ready output.
- If you delegate bounded tasks, each Contributor Agent writes only the files you name, in the
  order of 000a §8.2, and returns changed-file summaries, commands run with exit codes, evidence,
  risks, and open questions. If Contributor Agents are not available, do the work yourself and
  record it in the run log.

FRESH-CONTEXT QA / VERIFICATION
- Use the fresh-context verifiers named in 001 §5 (.zcode/agents/service-reviewer.md, one per axis
  of the pr-review skill). They read the specification, the run log, the evidence and the focused
  code scope; they do not modify code.

NON-NEGOTIABLE RULES
1. Follow 001's Agent Implementation Rules (§5) and AGENTS.md's invariants.
2. The texts are fixed by 000a D-5 and D-6. Do not reword the marker, its forms, or the switch
   line's prefix. Do not coin a word: 000a D-10.
3. The flaws are the product. Nothing weak is made safe, and no safe code is commented out.
4. Every Go command runs with GOWORK=off from the module it names.
5. No command line for the publication, the check or the swapped copy enters AGENTS.md or any
   document until it has been run, with its output read.
6. Nothing is published to another repository. Nothing is renamed or created on GitHub.
7. Tests and verification are not optional. Every AC has evidence; every exit code is read.
8. Commit and push at every green checkpoint; nothing red is pushed.

ORDER OF WORK
1. Read the specifications, the run log, and the documents both name as required reading.
2. Revise 001 and the seven documents; push; wait for the owner's word.
3. Review 000a §6.2 and 001's acceptance criteria together; start with the harness's function and
   the pattern switch line, which is the entry point of this half.
4. Build in the order of 000a §8.2: the harness's function and the pattern switch line; the tool,
   its publication first and then its check; application/ and its five files; the marker on every
   file that exists only for the key; CI's two jobs and the application's own workflow.
5. Run the verification: 000a's AC10 to AC14 by the tests 000a §7 names, and 001's own.
6. Complete 001's DoD, then dispatch a verifier sub-agent.
7. Update the pull request's evidence and leave it ready for the owner. Do not merge; the owner
   merges.

VERIFIER SUB-AGENT
After your own DoD checklist is green, dispatch a fresh sub-agent:

  "You are verifying Step 1's phase 7 as 000a-two-repositories extends it, in <worktree path>. Read
  .zazz/specifications/000a-two-repositories/README.md (§4, §6.2, §8), .zazz/specifications/001-foundation/
  README.md and the shared run log at .zazz/ephemeral/001-foundation-run-log.md. For each of 000a's
  AC10 to AC14 and each of 001's acceptance criteria of phase 7, independently verify it by running
  the cited test or command with GOWORK=off from its module, and read every exit code. Read the
  first line of every key-only file and every switch line against 000a D-5 and D-6. Confirm that
  the tree the tool published into a temporary directory passes the check, and that the temporary
  directory is gone. Verify the branch matches its scope with `git diff main --stat`. Do not modify
  code or the run log. Return PASS/FAIL per AC with evidence."

Only declare done after the verifier reports all-pass.
```
