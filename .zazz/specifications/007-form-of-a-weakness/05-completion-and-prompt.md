# 007-form-of-a-weakness, part 5 — completion and prompt

## Contents

- [For the owner](#for-the-owner)
- [9. Definition Of Done](#9-definition-of-done)
- [10. Open Questions](#10-open-questions)
- [11. Run Log Protocol](#11-run-log-protocol)
- [12. Agent Implementation Prompt](#12-agent-implementation-prompt)

## For the owner

On 2026-12-16, in chat, you said:

> user documentation with an answer key for each vulnerability, pointing at the files, with code snippets of the fix, unless it's a big refactor, in which case just reference the changed files

> this is an intentionally vulnerable app and we do not want to fix vulnerabilities

**What a weakness is, in plain words.** One weakness is one commit in the key, and that commit holds everything about it:

1. **The weak line.** One line of the application's code, where your port map says it goes, with a short comment at its end naming the weakness and its CWE.
2. **The safe line.** The code that was there before — written by the foundation — moves, unchanged, into a file that only the key has. It is the fix. It is never lost, and the weak line is never replaced by it in the published code.
3. **The test.** It runs the lab twice: with the switch on "vulnerable" it shows what an attacker gains; with the switch on "safe" it shows the same request refused and the feature still working for an honest user.
4. **The write-up.** One page per weakness, always laid out the same way (below).
5. **The catalogue entry.** What the scoring tools read.
6. **A silenced linter warning**, only where the weak line would otherwise be flagged.

**What the write-up looks like.** Eight short sections, always in this order: what it is in plain words; its class (the CWE, the OWASP line); where (the route, the file, the function and the line); how it is exploited (the request in full, and the reproduction that ran); what defeats it (the safe twin); **the fix**; how to see both modes; and the evidence.

**The fix.** A code snippet — the weak line and the line that replaces it — copied from the safe code the key already holds, so it is a fix that has been run by tests. **When the fix is a big refactor** — it touches more than one function, changes a request or a reply, or runs past about forty lines — the page lists the changed files instead, with a line on what changes in each.

**What never happens.** A weakness is not made safe in `VCX-go`. The tests that ship with `VCX-go` are never changed by a weakness and keep passing in both modes: that is how we know an honest user still gets the same answers. `VCX-go` is produced from the key by a tool that removes five things, and this step adds to each of the five.

**The lead's choices, each awaiting your yes.** None is your word: each is the lead's default, and each is written as the lead's everywhere it appears.

| # | The choice | Recommend | The cost of no |
| --- | --- | --- | --- |
| W1 | The write-up has eight sections in a fixed order | yes | A hundred and one pages, each shaped its own way |
| W2 | "A big refactor" means: more than one function, a changed request or reply, or more than about forty lines | yes | Snippets of two hundred lines that nobody reads |
| W3 | The fix snippet is the key's own safe code, copied and never invented | yes | A fix on the page that no test has ever run |
| W4 | One weakness, one commit, holding the six things | yes | A page that describes a line which has since moved |
| W5 | Nine pull requests of about ten to fifteen weaknesses, in the order of your scenario tables | yes | Four pull requests of thirty commits, or a hundred and one of one |
| W6 | The classes of weakness that are Go's own come to you by a detailed specification first — when each is added and where it is implemented — and no row is written in a table before your yes to it | yes | A list of twelve names for a yes: nothing of when or where, which is what a builder needs |
| W7 | The numbering: `007-form-of-a-weakness`, its branch `phase-7-specification`, the units `phase-7a` to `phase-7i` | yes | A rename before anything builds on them |
| W8 | A weakness is hard for a static scanner to find, as your word of 2026-12-16 asks ([D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find)): it keeps its row, reads as a plain choice, and is quiet under `go vet` and `staticcheck` where the sink your row names allows | yes | Weaknesses in their textbook form, which the weakest scanner finds; and about as many silenced linter warnings as weak lines |

**The smallest reply:** "all yes" to W1 to W8. The owner merged #12 and #10 on 2026-12-16, whose bodies held the seven choices of `001a-the-switch` (L1 to L7) and the fifteen of pull request #10, each with what it trades; the six choices of `006-foundation` (F1 to F6) are in its own pull request, #13.

**Your two answers of 2026-12-16, in the console.** The share of safe routes stays about 60%, as the port map has it, because more examples are to be added; so no operation becomes weak to make a count. And the weaknesses of Go's own kind are added, each where a detailed specification says — when in Step 2b, and in which service, file and function; that specification comes first, as a draft of its own. The twelve candidates — a file written with permissions too open; a symbolic link followed out of its directory; a check and then a use in two steps; a decoder read into `any` without a limit; the `Host` header trusted in a link; a JWT header trusted to name its key; an error left unhandled after a write; an answer with a token left cacheable; a field name suggested in an error; an integer narrowed on the way; a slice cut by a caller's number; a token from a weak random source — are its material: the table of [D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first) has each with its CWE and where it could live. None is built until you say yes to its row.

**What W8 costs you.** A weakness hard for a scanner is hard for a person too. The write-up answers that — the file, the function and the line, the request that exploits it, and the fix — and the test holds the flaw whatever shape it takes.

## 9. Definition Of Done

- [ ] The detailed specification of the classes of Go's own ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first)) is before the owner before any row of them is built, and each row's answer is logged.
- [ ] Every weak line keeps [D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find)'s four points, or its raising is in the run log with the owner's word.
- [ ] The nine units are merged, each after its readers on both axes and its round.
- [ ] Each of the 109 scenarios is one commit holding its six things; [AC1](03-criteria-and-tests.md#61-every-scenarios-commit) to [AC8](03-criteria-and-tests.md#61-every-scenarios-commit) hold of each.
- [ ] Every scenario's test passes in both modes; every functional suite of `VCX-go` passes in both modes, with no published test changed.
- [ ] Every write-up has its eight sections, and its reproduction ran on the day it names.
- [ ] The merged catalogue validates, once the lead merges the fragments in Step 3, and the expected findings are written by command.
- [ ] On every unit's head the publication's dry run keeps the weakness and loses the answer; `publish check` exits 0.
- [ ] `go tool scenario check` and `go tool audit check` are green; no pin is touched in this step.
- [ ] The scenario tables and the port map cells are byte-equal to the base, except for a row the owner added by their word.
- [ ] A fresh verifier read this definition on a clean clone of the last unit's head and returned all-pass.
- [ ] The implementation plan's boxes of Step 2b are ticked, by the owner.

## 10. Open Questions

Resolve these before unit 1 is built. Log each answer in both run logs, verbatim.

- **OQ-1** — Has the write-up eight sections in the order of [D-5](02-decisions-and-rules.md#d-5--the-write-up-eight-sections-always-in-the-same-order), and is a big refactor what [D-6](02-decisions-and-rules.md#d-6--what-a-big-refactor-is) says? Default proposed: yes.
- **OQ-2** — Is the review shape nine units by the order of the scenario tables ([§3](01-reading-and-scope.md#3-scope-and-review-shape))? Default proposed: yes.
- **OQ-3** — Which of the twelve candidate classes of Go's own does the catalogue gain, each as a row of the owner's? Default proposed: none before the owner's word; the lead builds each that is said yes, after the 101. **Answered 2026-12-16, in the console, between 21:48Z and 21:50Z:** they are added, each where a detailed specification says — when in Step 2b, and in which service, file and function; that specification comes first as its own draft, and no row is written in a table before the owner's yes to it ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first)). **And on 2026-12-17:** the owner wrote in the console to do the lead's recommendation and not to wait, so the eight rows of `008-go-native-weaknesses` are written in the tables, on its pull request.
- **OQ-4** — Does "about 30% of all routes safe in both" stand over "about 60% safe is fine"? If the first: which operations carry a new row? Default proposed: the lead's list of sixty by service, for the owner's yes a row at a time. **Answered 2026-12-16, in the console, between 21:44Z and 21:48Z:** about 60% safe stays, as the port map has it, because more examples are to be added; no list is made and no operation becomes weak to make a count. The same answer asked that a weakness be hard for a static scanner to find: [D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find).
- **OQ-5** — Are `001a-the-switch` and `006-foundation` merged before unit 1? Default proposed: yes; both are small and unit 1 cannot be built without them. **In part, 2026-12-16:** the decision record of the switch is merged, #12 at 21:49:57Z; its code is the first code of Step 2 and is not built at this entry. The question stands for that code and for `006-foundation`.

## 11. Run Log Protocol

Both run logs of the repository, local only and ignored by Git: `.zazz/ephemeral/000-plan-and-port-map-run-log.md` and `.zazz/ephemeral/001-foundation-run-log.md`. The agent appends and never rewrites. Every commit and every push has its line in both, in the same shell command, and each scenario's lines begin with its ID.

The entries this specification needs: the owner's answer on each row of the classes of Go's own, verbatim and dated; each raising by [D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find) and the owner's word on it; each scenario's commit, with the test's words when it was red and the exit codes in both modes; each reproduction's output and day; each load-bearing reading; each reader's finding and how it was closed; the three checks on a clean clone of each unit's head.

Session start: read [parts 1](01-reading-and-scope.md) and [2](02-decisions-and-rules.md); read the last sixty lines of both logs; confirm the unit and the next scenario from the last entry that names one; begin.

## 12. Agent Implementation Prompt

Paste this into a fresh `service-builder` session for one unit, after the greenlight:

```text
You are starting fresh in the clone at /Users/michael/Dev/zazzcode/VCX-go-key, on the branch <the unit's branch>.
Your task is to build the weaknesses of <the unit: its service and the rows the lead's brief names>, one scenario in one
commit, in the form of 007-form-of-a-weakness.

Specification: .zazz/specifications/007-form-of-a-weakness/ — its six files
Beside it: 001a-the-switch, on main; 006-foundation, on its own branch until it merges
Run logs: .zazz/ephemeral/000-plan-and-port-map-run-log.md and .zazz/ephemeral/001-foundation-run-log.md
Execution tracking: local run log only
Implementation coordination: the lead dispatched you; you are the one builder at a time
Companion skills to load: spec-driven, pr-builder, doc-check

Read the specification before doing anything else; then the last sixty lines of both run logs; then, per scenario, its
three cells in the port map and its row in the service specification's scenario table; then AGENTS.md of the key.
After a restart a shell lacks go and node:
  export PATH="/usr/local/go/bin:$HOME/go/bin:$HOME/.nvm/versions/node/v24.21.0/bin:/opt/homebrew/bin:$PATH"

TRACKING SYSTEM
- Local run log only. Every commit and every push has its line in both logs, in the same shell command.

NON-NEGOTIABLE RULES
1. You add weaknesses; you never make one safe. A weakness that exists stays, in VCX-go and in the key.
2. You change no scenario table, port map cell or catalogue ID. A row that cannot be built as written is a question to
   the lead, who puts it to the owner.
3. One scenario, one commit, holding the six things of the specification's D-1 and nothing else. The weak line is hard
   for a static scanner to find, by D-13's four points.
4. The test is red first, in the vulnerable mode, before the weak line is written; its words go to the run log.
5. No published test file changes. Every functional suite passes in both modes after every commit.
6. In a published file the scenario's ID stands on the sink line's marker and on a lint:ignore alone. Nothing is renamed.
7. The exploit gains 42 or zazzles-lab-marker and nothing real; every outbound request goes through internal/labnet.
8. Every Go command with GOWORK=off, from the module it names. No command is written into a page before it has run.
9. You write only inside your service's module, its documentation folder and its catalogue fragment. For anything
   shared you stop and ask the lead.
10. You merge nothing and publish nothing. gh is signed in as the owner: post no words of theirs, no approval, no merge.
11. In a report, say "document correction" or "review finding", never "fix" or "cure".
12. Stop and surface to the lead on any halt condition of the specification's part 2.

ORDER OF WORK
1. Read; confirm the open questions are answered in the run logs and the units below yours are merged or in review.
2. The unit's first commit: the service's deliverable specification, revised against what the foundation delivered.
3. For each scenario the brief names, in order: the nine steps of part 4.
4. At the unit's end: verify AC1 to AC10, each with its evidence, and hand the head to the lead with the commits, the
   commands and their exit codes in both modes.
5. Prepare the pull request with pr-builder: a short body, the evidence in comments. Do not merge.

VERIFIER SUB-AGENT (the last unit only, after the definition of done is green; fifty tool calls)
  "You are verifying the weaknesses of VCX-go, 007-form-of-a-weakness, at the head named, in a clean clone. Read
  .zazz/specifications/007-form-of-a-weakness and the last sixty lines of both run logs. For each box of the definition
  of done in part 5, run what cites it and read the result. Do not modify code or the run logs. Return PASS or FAIL per
  box with the evidence. Say 'review finding', never 'fix'."
```
