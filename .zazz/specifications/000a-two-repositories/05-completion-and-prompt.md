# 000a-two-repositories, part 5 — completion and prompt

*Sections 9 to 12 of the specification's [index](README.md). What the owner is asked comes first.*

## Contents

- [For the owner](#for-the-owner)
- [9. Definition Of Done](#9-definition-of-done)
- [10. Open Questions](#10-open-questions)
- [11. Run Log Protocol](#11-run-log-protocol)
- [12. Agent Implementation Prompt](#12-agent-implementation-prompt)

## For the owner

On 2026-12-06 you decided, in chat, that `VCX-go` becomes two repositories:

> the main change in philosophy is to have a completed separate answer-key repo and the base repo VCX-go is a test for AI agent or SAST or human

**What you decided and answered that day.** Each is written in every document as your decision, with its date, and as no more than your words say ([part 1](01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it)).

1. **`VCX-go` holds no answer, and is the test** — for an AI agent, a SAST tool or a person. `VCX-go-key` is the complete, separate answer key. The application is "1 gateway graphql microservice and 3 star pattern microservices".
2. **You renamed the repository:** `zazzcode/VCX-go` is `zazzcode/VCX-go-key`.
3. **The key is public, for now:** "the answer-key repo can be public for now .. I can change later". You may change it.
4. **The README of `VCX-go`** says in its first lines that it is a test with no answers in it and that the answers are in `VCX-go-key`; it names every weakness demonstrated, by class, with the CWE and a count, and beside that list nothing else of the flaws — no scenario ID, no file, no function and no route ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)).
5. **A publication is a branch and a pull request.** "once all done we will need to push both the -go and -go-key branches to GH and create PRs for each repo with updates". As the lead reads it: a branch pushed to `VCX-go` and one pull request there, which you merge; nothing is ever written to that repository's `main` directly, and `VCX-go` has no other branch and no other pull request. The pull request's body carries the check's result ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).
6. **The tests of `VCX-go` send only safe inputs.** "for VCX-go we will have tests in place that do not give clues to the vulnerabilities ... these tests should only be in the -key repo. we do not want the 'test' repo to give the student or agent how to find the flaws based on tests"; "tests in VCX-go should not pass in exploits ... only safe examples"; "there are tests in VCX-go but they do not demonstrate exploits ... only safe inputs payloads". So no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order, and the honest use of every operation is tested beside the safe ones, in one style ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**What is still the lead's default, and needs only your yes.** You asked for the lead's suggestion on the app's normal features staying beside the weak ones they were copied from; the second item is that suggestion. Each is written in every document as the lead's default, never as your decision.

**2026-12-16.** Your words of that day replace the mechanism of the first, the third and the fourth of these, and your word of 2026-12-17 in the console says which mode is the default: no line is commented and no pair stands; the key runs vulnerable by default, `VCX_LAB_MODE` unset or `vulnerable`, and safe as a whole with `VCX_LAB_MODE=safe`; and each row's safe path is in a file only the key has, joined by the switch line of each process's start — [001a-the-switch](../001a-the-switch/01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle), whose record you merged as its pull request #12. That a readiness signal rests on a weakness only when its safe path stands with it stays the lead's default. The items stand below as they were put to you on 2026-12-06.

1. **The launcher's probe is `TLS-003`'s second site.** As your proposal has it, the launcher's health check dials `TLS-003`'s cleartext listener — as committed, that is the weakness — and the probe's dial line in `tools/start` carries the row's second pair, whose switch line dials the TLS listener with the `launcher` certificate and is swapped with every other, so that the swapped lab is found ready: a readiness signal rests on a weakness only when its pair is swapped with it, and your table is true as it stands ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).
2. **The application stays whole in `VCX-go`.** The safe operations stay beside the weak ones: the one UI and the shared API call them; safe code beside weak code is the code under test, not an answer sheet; and the API names cannot change without ending parity with `VCX-nestjs`. You restated the architecture — one gateway, three services in a star — and did not contradict the reading when the lead stated it ([D-1](02-decisions-and-rules.md#d-1--two-repositories-one-application)).
3. **The switch line and its pair:** one commented-out line under the weak operation's live one, at each site the row names, which swapped calls the protected counterpart ([D-2](02-decisions-and-rules.md#d-2--where-a-switch-line-is), [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form)).
4. **The fixed copy for eleven rows**, where no short adapter can serve the route: the weak operation's own code with its weak line replaced ([D-3](02-decisions-and-rules.md#d-3--what-the-swapped-line-does)).
5. **The README's list is rendered from the catalogue** by the publication, so that no hand writes it ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)).
6. **The name-hint mark:** the catalogue says, per row, whether the weak operation's name gives a hint — `QuickSignIn`, `SignOutLegacy`, `WithdrawFast` — so that a score can be read knowing which rows are signposted — fifteen of the 101 on 2026-12-06 ([D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)).
7. **The publication is run by the lead**, by a local command, after each merge to the key's `main`; you created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1 ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).
8. **One version number tags both repositories**, by your hand, at Step 5 ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).
9. **The publication checks what it can.** It fails when a test file of `VCX-go` exercises weak operations and no safe one of the same package — the weak operations are the catalogue's sinks, which the tool reads in the key — and when a test file names a counterpart, a function a row's Counterparts cell names, and asserts a refusal — the cells are the four map pages', which the tool reads in the key too. What it cannot check — a test's name, a comment, a grouping; a refusal asserted without the counterpart's name; a containment — is the reviewer's ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).
10. **How the tests of `VCX-go` are read.** Every test that asserts a refusal of an operation is key-only, whoever's operation it is; `VCX-go` keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer. So no operation stands out in `VCX-go` ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). The thirteenth says the same of a counterpart's proof, and which tests may assert a refusal and stay.
11. **`VCX-go` carries its own warning.** `application/` holds six files, the sixth `SECURITY.md`, the application's own: do not deploy; loopback only; fake data; that the answers are in `VCX-go-key`; and no weakness named by file, function or route. The key's `SECURITY.md` is the key's own, and is never copied into `VCX-go` ([D-14](02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)).
12. **Which errors a test that stays in `VCX-go` maps.** A test that maps an error stays when its errors come from safe inputs of entitled callers — a record that does not exist, a duplicate, which are the honest answer to an honest request. A test that maps a refusal — a caller not entitled, an input rejected, an attack — is key-only. So 002d's AC1 is read, which asks that each error be mapped to VCX-nestjs's shape ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).
13. **A counterpart's proof is key-only too.** A test is key-only also when it asserts a refusal or a containment and the thing it tests is a counterpart — a function or a setting a row's Counterparts cell names, the shared libraries' among them — whoever wrote it: it is the counterpart's proof, and in `VCX-go` it would tell which technique guards which weakness. A test that asserts a refusal stays only where the thing it tests is the lab's machinery that no row names: the engines and their digests, the clean stop, the outbound record, a listener bound to the loopback, mutual TLS as a transport, the launcher's pipe, the harness's stand-in and its handler. The lead's default of 2026-12-07 ([D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)); 001's §7 names each test of Step 1 and where it lives.

*How to answer:* "approved", or the number of the item to change.

---

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the §1.d conventions checked against §3.
- [ ] Both Open Questions of §10 carry the owner's answers of 2026-12-06; the lead's defaults are put to the owner in the pull request, and none is written as the owner's decision.
- [ ] AC1 to AC9 verified, each with the evidence §7 names, in the run log.
- [ ] The script of AC8 exits 0 on every document of §3; its output is in the run log.
- [ ] `git diff main --stat` lists exactly the paths of §3, all Markdown.
- [ ] The branch's first five commits are those of [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order), in its order, the first alone with this specification.
- [ ] The run log has a line for every commit, written in the same command as the commit.
- [ ] AC10 to AC19 are carried, by number, into the specifications named in [§8.2](04-execution-sequence.md#82-where-later-work-lands) and [§8.3](04-execution-sequence.md#83-what-each-revised-specification-carries); the edits of [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns) are written for the Step 1 branch.
- [ ] Two fresh-context reviewers, one per axis of `pr-review`, have reported, and no finding of theirs stands.
- [ ] Nothing was pushed, renamed or created on GitHub in the drafting run; the lead pushed the branch and opened the draft when the documents were in.
- [ ] The PR body links this specification, restates §2, lists each AC's verification, and puts the owner's answers and the lead's defaults before the owner as [above](#for-the-owner).

---

## 10. Open Questions

Resolve these before code is written. Log each answer in the run log.

- **OQ-1** — What `VCX-go` loses: every safe operation stays, or the safe operations that are counterparts go too. **Answered 2026-12-06, in chat:** `VCX-go` holds no answer and is the test; the owner restated the architecture, one gateway and three services in a star, and asked for the lead's suggestion on the app's normal features staying beside the weak ones. That the application stays whole, with the name-hint mark, is the lead's default, awaiting the owner's yes ([D-1](02-decisions-and-rules.md#d-1--two-repositories-one-application)). Put to the owner [above](#for-the-owner).
- **OQ-2** — GitHub: when the repository is renamed to `VCX-go-key`, whether the key is private, and when `VCX-go` is created. **Answered 2026-12-06, in chat:** the owner renamed the repository that day, the key is public by the owner's choice, who may change it, and a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges. When `VCX-go` is created was the lead's default, awaiting the owner's yes ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)): new, empty and public, at the first publication, when the lead asks. **Answered by what the owner did, on 2026-12-08:** the owner created `zazzcode/VCX-go` on GitHub that day, by their word in chat — a `LICENSE` of theirs under the publication's three commits, and no change to it — as [001](../001-foundation/06-change-log.md#2026-12-08--a-comment-of-a-kept-go-file-calls-no-function-a-counterpart-the-first-publication-is-brought-forward)'s §13 records, in its entries of 2026-12-08. The question is answered; the default's other clauses stand as what was proposed.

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
4. Confirm that no lead's default has been written as the owner's decision, and no owner's decision as more than the owner's words say.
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
  edits 000a §8.4 lists for the seven other documents of that branch, the specifications index
  among them.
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
2. Revise 001 and the seven documents beside it, the specifications index among them; push; wait
   for the owner's word.
3. Review 000a §6.2 and 001's acceptance criteria together; start with the harness's function and
   the pattern switch line, which is the entry point of this half.
4. Build in the order of 000a §8.2: the harness's function and the pattern switch line; the tool,
   its publication first and then its check; application/ and its six files; the marker on every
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
