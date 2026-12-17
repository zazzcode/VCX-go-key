# 005-release, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Cold caches](#d-1--cold-caches)
  - [D-2 — One command per criterion](#d-2--one-command-per-criterion)
  - [D-3 — Nothing left behind, shown](#d-3--nothing-left-behind-shown)
  - [D-4 — Documentation from the clone](#d-4--documentation-from-the-clone)
  - [D-5 — Step 4 recorded where it was delivered](#d-5--step-4-recorded-where-it-was-delivered)
  - [D-6 — The tag follows the merge](#d-6--the-tag-follows-the-merge)
  - [D-7 — SC8 by a deliberate breakage](#d-7--sc8-by-a-deliberate-breakage)
  - [D-8 — Outside tools brought in](#d-8--outside-tools-brought-in)
  - [D-9 — The publication is the lead's, after the merge, from a clean clone](#d-9--the-publication-is-the-leads-after-the-merge-from-a-clean-clone)
  - [D-10 — `VCX-go` is verified beside the key](#d-10--vcx-go-is-verified-beside-the-key)
  - [D-11 — The key is renamed, and nothing reaches `VCX-go` before the owner's yes](#d-11--the-key-is-renamed-and-nothing-reaches-vcx-go-before-the-owners-yes)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Cold caches

**Decision.** A new directory, `git clone` from the remote; `GOMODCACHE`, `GOCACHE` and the engine cache pointed at empty directories; NFR-7's timing measured in a second, warm run.

**Why.** A warm machine hides missing downloads and slow starts.

### D-2 — One command per criterion

**Decision.** Every SC has one command; its output goes in the PR as printed, with the exit code.

**Why.** A summary of output is a claim; the output is evidence.

### D-3 — Nothing left behind, shown

**Decision.** A listing of processes, temporary directories and certificate files before and after (SC1).

**Why.** The stop check runs inside the suite; the release shows it from outside.

### D-4 — Documentation from the clone

**Decision.** Every command in `docs/setup-and-testing.md` and `README.md` is the one the clone ran.

**Why.** Invariant 3.

### D-5 — Step 4 recorded where it was delivered

**Decision.** The specifications index points at the Step 2 PRs and the Step 3 summary.

**Why.** Step 4 has no PR of its own (004).

### D-6 — The tag follows the merge

**Decision.** By the owner's hand; the agent proposes the name.

**Why.** Tags are releases; releases are the owner's.

### D-7 — SC8 by a deliberate breakage

**Decision.** One counterpart per family "fixed" in a scratch branch, never pushed, makes a test fail; the run recorded.

**Why.** SC8 is a claim about refactors; only a refactor proves it.

### D-8 — Outside tools brought in

**Decision.** Newman through `npx`, and Semgrep CE if expected findings are scored, installed in the clone's environment, versions recorded.

**Why.** They are not files of the repository.

### D-9 — The publication is the lead's, after the merge, from a clean clone

**Decision.** `VCX-go` is produced from `VCX-go-key` by the publication: one run of the tool Step 1 builds, planned as `go tool publish`, which removes five things — every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each sink line — and nothing else. By the owner's decision of 2026-12-06, in chat, a publication reaches `VCX-go` as a branch pushed to it and one pull request there, which the owner merges: nothing is ever written to that repository's `main` directly, and `VCX-go` has no other branch and no other pull request. The pull request's body carries the check's result: what the publication removed, and that nothing of the five survived. That the publication is run by the lead, by a local command, after the owner merges this step's pull request, is the lead's default, awaiting the owner's yes: from a clean clone of the key at the tip of `main`, one publication, whose commit names the key's commit. The first publication was the exception to that default: made on 2026-12-08, by the owner's word of that day, from the key's branch `phase-1-foundation` and not from a clean clone at the tip of `main`, as [001](../001-foundation/06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github)'s §13 records. By the owner's decision of 2026-12-06 every test of `VCX-go` sends only safe inputs, and no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**One commit, and the rehearsal of that commit.** The publication takes the key's `main` at one commit, and the publication's own commit names it. A rehearsal made on another commit does not count: if `main` moves between the rehearsal and the publication, the publication waits for a new rehearsal and for the owner's word. So the tree that was verified is the tree that is published, and nothing is published on the strength of a rehearsal of another commit. This is the lead's default, awaiting the owner's yes, as [`000a-two-repositories`, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github) writes it. No command line is written here for the publication or for its check: neither has been run ([invariant 3](01-reading-and-scope.md#invariant-3--never-document-a-command-that-has-not-been-run)); each enters `AGENTS.md` "Repository commands" and this specification when it has.

It refuses, naming the file and the line, and writes nothing to any repository: when a key-only file's marker names another path; when the clone has a change to a tracked file; when a module does not build or a suite fails in the published tree; when the root module would gain or change a `require` line; and when the check finds any of the five things in what would be published. Two publications of one commit give byte-identical trees. A refusal here is a finding ([invariant 1](01-reading-and-scope.md#invariant-1--the-verification-changes-no-scenario-and-no-pin)): fixed in the key on a branch of its own with the owner's word, then published again — never mended in the published tree.

**Why.** One commit per publication, written by nothing else, is what makes "the tree of `VCX-go` is written by the publication, never by hand" (`AGENTS.md`, invariant 7) a thing a person can check: every pull request merged into that `main` is a publication's, whose commit names a commit of the key. Step 5 ends with one version number, by the owner's hand, on both repositories (D-6): `VCX-go`, the tree a scanner runs on, and `VCX-go-key`, the tree that scores it. The lead proposes the number; the key's tag message names the commit the publication took, so that the two trees the one tag points at can be shown to be one publication.

### D-10 — `VCX-go` is verified beside the key

**Decision.** On the branch, before the pull request is marked ready, the publication is proven: from the clean clone of the key at the commit under verification, into a directory. In that directory `VCX-go` is given the key's own record, with what the published tree holds: it passes the check; every module builds with `GOWORK=off`; it is started with one command on `127.0.0.1`, exercised and stopped, and nothing is left behind (SC1; the listing of D-3, before and after); VCX-nestjs's gateway collection passes against it (SC12, in the committed wiring, which is the published one); every suite its own workflow runs passes. Its documentation — `application/README.md` and `application/docs/setup-and-testing.md` — is rewritten from that run, as the key's is (D-4); the README's list of weaknesses is not, for the publication renders it from the catalogue, nor its first lines, which say that the answers are in `VCX-go-key` ([000a, D-18](../000a-two-repositories/02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)). The module path stays `github.com/zazzcode/VCX-go` in both. The owner created `VCX-go` on GitHub on 2026-12-08; the same is done again from a clean clone of it, and its own CI is green on its `main`. No scanner is run against `VCX-go` by this plan: what a scanner reports there is the student's work, not a check of the repository.

**Why.** What the publication removes is the plan's answers; that it removes nothing else is proven only by running what is left as a person will: built, started, exercised and stopped. That the application stays whole in `VCX-go` — the lead's default, awaiting the owner's yes — is what the one UI for both applications needs, and VCX-nestjs's collection passing against `VCX-go` is its proof at the edge.

### D-11 — The key is renamed, and nothing reaches `VCX-go` before the owner's yes

**Decision.** On GitHub the owner decided on 2026-12-06, in chat: the repository was renamed that day, `zazzcode/VCX-go` to `zazzcode/VCX-go-key`, and the key is public, by the owner's choice — "the answer-key repo can be public for now .. I can change later"; no document asks for private, and the owner may change it. **And the owner decided on 2026-12-06, in chat, how a publication reaches `VCX-go`:** "once all done we will need to push both the -go and -go-key branches to GH and create PRs for each repo with updates", as the lead reads it — a branch pushed to `VCX-go` and one pull request there, which the owner merges, its body carrying the check's result; nothing is ever written to that repository's `main` directly, and `VCX-go` has no other branch and no other pull request ([D-9](02-decisions-and-rules.md#d-9--the-publication-is-the-leads-after-the-merge-from-a-clean-clone)). The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1. What is still the lead's default, awaiting the owner's yes: that each publication waits for the owner's word, and until it is given the publication is proven into a directory and nothing is pushed: the evidence of this step is that proof. The evidence — the check's result, each suite's exit code, the two trees' hashes — goes in the key's run log and in this step's pull request.

**Why.** `VCX-go` must start with a history of its own: a repository whose history holds the answers holds the answers, however clean its files are. Rejected: publishing from CI, or on each merge by a hook — a job cannot be given the push to `main` without being given the repository.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-5-release-verify`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). In the clone, outside the working checkout:

```bash
git clone <remote> vcx-go-release && cd vcx-go-release
export GOMODCACHE=$PWD/.cold/mod GOCACHE=$PWD/.cold/cache VCX_ENGINE_CACHE=$PWD/.cold/engines
# then every command of AGENTS.md "Repository commands", in the order of SC1–SC13
```

The publication has no command line here ([D-9](#d-9--the-publication-is-the-leads-after-the-merge-from-a-clean-clone)). `VCX-go`, until it existed on GitHub — the owner created it on 2026-12-08 — is verified in the directory the publication wrote, made from the same cold clone; from then on from `git clone` of its own, with the same cold caches.

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the revised specification, each criterion's record, the documentation. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the success criteria SC1–SC13; the five things; the two repositories' names; the module path `github.com/zazzcode/VCX-go`, in both.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/005-release-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/005-release-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent working alone; two Verifier Agents (`service-reviewer`), one per axis of `pr-review`, read the result.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| Verification | Lead Agent | the clone; §3 | SC1–SC13 as printed |
| The publication, and the record of `VCX-go` | Lead Agent | the directory the publication writes; `application/` | AC5 to AC9 as printed |
| Review | Verifier Agents (two) | read only | one report per axis |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the project plan). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A success criterion fails.
10. The publication refuses, or its check fails on what would be published, and the file it names is not one this branch may change.
11. Two publications of one commit differ.
12. Anything would be pushed to `VCX-go`, or `VCX-go` created on GitHub, before the owner's yes.
