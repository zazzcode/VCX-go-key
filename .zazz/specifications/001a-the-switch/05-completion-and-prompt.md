# 001a-the-switch, part 5 — completion and prompt

## Contents

- [For the owner](#for-the-owner)
- [9. Definition Of Done](#9-definition-of-done)
- [10. Open Questions](#10-open-questions)
- [11. Run Log Protocol](#11-run-log-protocol)
- [12. Agent Implementation Prompt](#12-agent-implementation-prompt)

## For the owner

On 2026-12-16, in chat, you said:

> for the -key repo I'm good with the not vulnerable (safe) route being the default.

> instead of using comments … turn on and off 'it's vulnerable', 'it's safe' using a feature flag or ENV VAR, not per route, but either the key is vulnerable or the key app is safe when running.

> with no clues or answers in the code, so only the vulnerable code for the unsafe route is in that repo

and on 2026-12-17, at 00:59:17Z, in the console:

> I thin the switch should be vuln by default

which takes the place of the first of the three above: the key runs vulnerable unless it is told safe. This record is how the lead proposes to build exactly that. In plain words:

1. **What you will see.** `go tool start` runs the key vulnerable. With `VCX_LAB_MODE=safe` before it, the whole lab runs safe — every route at once, not one route at a time. Each of the four processes prints one line at start saying which mode it is in. A misspelt value stops the lab before anything listens, and says what it read.
2. **What `VCX-go` is.** It is produced from the key by a tool that removes what only the key needs — the five things, in the form this record gives them: the files that hold every safe path, one line in the start of each process, the marker comment on each weak line, the catalogue and the write-ups. Nothing in it says that there is another way to run: no setting, no comment, no half-written alternative. A reader sees the code that runs.
3. **What a weakness looks like** once Step 2b writes one. The weak line is the code. The safe line sits in a file the key alone has. One test sends the same request twice, once with the lab safe and once vulnerable, and asserts the refusal and then the gain.
4. **What changes in how the key is checked.** The copy of the whole tree, made to swap commented lines, is no longer made. Every suite runs twice instead: once vulnerable, once safe. `VCX-go` has one mode and runs each once.

**The proof.** Before writing this, the lead built the mechanism as a small toy program outside the tree and ran it both ways: both trees build and lint clean, the key answers safe unless told otherwise (the default of that day, 2026-12-16; by your word of 2026-12-17 the key runs vulnerable unless it is told safe), the published tree answers weak whatever the variable says, and holds none of the key's words. Three things went wrong on the way, and each became a rule. The commands and what they printed are in [part 4, §8.2](04-execution-sequence.md#82-the-proof-as-it-ran).

**The lead's choices, each awaiting your yes.** None is your word: each is the lead's default, and each is written as the lead's everywhere it appears.

| # | The choice | Recommend | The cost of no |
| --- | --- | --- | --- |
| L1 | The variable is `VCX_LAB_MODE`; its values are `safe` and `vulnerable`; unset is vulnerable, by the owner's word of 2026-12-17 | yes | A rename later, in four starts and three documents |
| L2 | A value that is neither stops the lab before it listens, naming the value — rather than running vulnerable with a warning | yes | A misspelt mode runs vulnerable, and a student who meant safe sees every weakness working |
| L3 | Each process prints one line at start naming its mode | yes | Nobody can see which mode runs until a weakness answers differently |
| L4 | The Switch column's cells keep their text and are read as naming the operation whose safe path the key holds, and what that path calls | yes | A hundred and one cells rewritten by hand — and your table is yours |
| L5 | The catalogue's `sites` names the key-only file of each site, and the ground-truth check reads it there | yes | No machine check that a row's safe path exists |
| L6 | The work lands as a stack of two pull requests: the code and the contract (about 55 files), then the other documents (fifteen) | yes | One pull request over your cap, or three |
| L7 | The numbering: this record `001a`, its branch `phase-1a-the-switch`; the foundation's one specification `006-foundation`, its branch `phase-6-specification`; the form of a weakness `007` | yes | A rename before anything builds on them — cheap now, dear later |

**The smallest reply:** "all yes" to L1 to L7. The fifteen decisions of pull request #10 are separate and still wait.

**Asked beside this record, because it is your table:** you said about 30% of all routes are safe in both repositories. The port map today makes 117 of 191 operations safe (61%) and 74 weak (39%), and you said the same day that about 60% safe is fine. Both cannot hold. The lead's recommendation: keep the rows as they are for the foundation, which depends on none of this, and let the lead list candidate extra weaknesses for Step 2b, each for your yes. That question belongs to the specification of a weakness, not here.

## 9. Definition Of Done

- [ ] All §1 required reading consumed; the standards lookup answered "none adopted".
- [ ] All four open questions answered by the owner, each logged with their words.
- [ ] Every suite green in both modes: [AC8](03-criteria-and-tests.md#61-this-stack), each exit code in the run log.
- [ ] The publication's dry run read: [AC5](03-criteria-and-tests.md#61-this-stack), and its grep exit 1.
- [ ] `gofmt -l`, `go vet` and `staticcheck` print nothing in the key and in the written tree.
- [ ] The scope of each pull request is [§3](01-reading-and-scope.md#3-scope)'s, by `git diff --stat` against its base.
- [ ] Each criterion AC1 to AC12 verified, with the command or test cited beside it.
- [ ] The run logs hold every commit, every exit code and every answer of the owner.
- [ ] The readers on both axes returned; the round and the remediation are comments on each pull request.
- [ ] Each pull request's body is short and links this specification; the evidence is in its comments.
- [ ] No scenario table, port map cell, catalogue entry or module file differs from the base.

## 10. Open Questions

Resolve these before any code is written. Log each answer in both run logs, verbatim.

- **OQ-1** — May the Switch column's cells keep their text and be read as naming the operation whose safe path the row's key-only method holds, and what that path calls ([D-10](02-decisions-and-rules.md#d-10--the-port-maps-switch-column-keeps-its-cells-its-reading-changes))? Your table; the lead edits no cell. Default proposed: yes.
- **OQ-2** — Is the variable `VCX_LAB_MODE`, with `safe` and `vulnerable`, unset meaning safe ([D-1](02-decisions-and-rules.md#d-1--one-variable-read-once-at-the-start-of-each-process))? Default proposed: yes. **Answered 2026-12-17, at 00:59:17Z, in the console**, otherwise: "I thin the switch should be vuln by default" — unset means vulnerable, and the code says so since `97c8981`.
- **OQ-3** — Does a value that is neither stop the process before it listens, rather than run safe with a warning ([D-1](02-decisions-and-rules.md#d-1--one-variable-read-once-at-the-start-of-each-process))? Default proposed: yes.
- **OQ-4** — Is the review shape a stack of two pull requests, the lower first ([§3](01-reading-and-scope.md#3-scope))? Default proposed: yes.

**Their state on 2026-12-17.** The owner merged #12 on 2026-12-16 between 21:48Z and 21:50Z, and wrote nothing in the console on L1 to L7 or on these four. The merge is the record's yes. L1 to L7 stand as its defaults and were built so, and OQ-2, OQ-3 and OQ-4 were built as their defaults propose — until the owner's word of 2026-12-17, in the console, which answers the last clause of L1 and OQ-2 otherwise: unset means vulnerable, and the code says so since `97c8981`. OQ-1 is unanswered still, and the port map's cells and its prose on switch lines are not touched until it is. The owner may say otherwise to any of them. L6's count is corrected in [the README](README.md): the lower pull request is about sixty files, and its body says why.

## 11. Run Log Protocol

This specification uses the two run logs of the repository, local only and ignored by Git: `.zazz/ephemeral/000-plan-and-port-map-run-log.md` and `.zazz/ephemeral/001-foundation-run-log.md`. The agent appends; it never rewrites a line. Every commit and every push has its line in both, in the same shell command.

The entries this specification needs: the owner's answers, verbatim and dated; each phase's end, with the commit's hash and each command's exit code; each deviation from this specification with its reason; the readers' findings and how each was closed; and the three checks on a clean clone of each head.

Session start: read this specification end to end; read the last sixty lines of both logs; confirm the next phase from the last entry that names one; resolve any open question that is still open; begin.

## 12. Agent Implementation Prompt

Paste this into a fresh implementation session after the greenlight:

```text
You are starting fresh in the clone at /Users/michael/Dev/zazzcode/VCX-go-key, on the branch phase-1a-the-switch-code, in a worktree of the lead's; the record's own branch, phase-1a-the-switch, was deleted when #12 merged.
Your task is to implement the switch: 001a-the-switch.

Specification: .zazz/specifications/001a-the-switch/README.md and its six parts
Run logs: .zazz/ephemeral/000-plan-and-port-map-run-log.md and .zazz/ephemeral/001-foundation-run-log.md
Execution tracking: local run log only
Implementation coordination: the lead, with one Contributor Agent at a time
Companion skills to load: spec-driven, pr-builder, pr-review, doc-check

Read the specification end to end before doing anything else. Then read the last sixty lines of both run logs.
Read AGENTS.md of the key. After a restart a shell lacks go and node:
  export PATH="/usr/local/go/bin:$HOME/go/bin:$HOME/.nvm/versions/node/v24.21.0/bin:/opt/homebrew/bin:$PATH"

TRACKING SYSTEM
- Local run log only. Every commit and every push has its line in both logs, in the same shell command.

LEAD AGENT / CONTRIBUTOR AGENT OPERATING MODEL
- One Contributor Agent at a time, on the phases the specification's part 2 assigns. Give it its scope, its criteria,
  its evidence and its halt conditions. Require from it the files it changed, the commands it ran and their exit codes.
- The lead integrates, holds the clone for the checks, and removes any worktree it made when the run ends.
- Serialize anything that touches the same file.

NON-NEGOTIABLE RULES
1. No weakness is added, changed or made safe: the flaws are the product.
2. No scenario table, port map cell or catalogue ID is edited. A cell made untrue is a question to the owner.
3. The publication removes; it never rewrites a token of a kept line.
4. Every Go command with GOWORK=off, from the module it names.
5. No command is written into a document before it has run.
6. You merge nothing and publish nothing. gh is signed in as the owner: post no words of theirs, no approval, no merge.
7. In a report, say "document correction" or "review finding", never "fix" or "cure".
8. Stop and surface to the owner on any halt condition of the specification's part 2.

ORDER OF WORK
1. Read; confirm all four open questions are answered in the run logs.
2. Start with the TDD entry point of part 4; execute phases 1 to 8 in order, each green before the next.
3. Run the verification of part 3, criterion by criterion; complete the definition of done of part 5.
4. Dispatch the verifier below; then the two readers.
5. Open the upper branch for the dated notes when the lower is in review. Prepare the pull requests with pr-builder:
   short bodies, the evidence in comments. Do not merge.

VERIFIER SUB-AGENT
After the definition of done is green, dispatch a fresh sub-agent, scoped to fifty tool calls:

  "You are verifying the switch, 001a-the-switch, in /Users/michael/Dev/zazzcode/VCX-go-key at the head named. Read
  .zazz/specifications/001a-the-switch and the last sixty lines of both run logs. For each criterion AC1 to AC12 of
  part 3, independently verify it by running the cited test or command, in a clean clone. Do not modify code or the run
  logs. Return PASS or FAIL per criterion with the evidence. In a report, say 'review finding', never 'fix'."

Only declare done when the verifier reports all-pass.
```
