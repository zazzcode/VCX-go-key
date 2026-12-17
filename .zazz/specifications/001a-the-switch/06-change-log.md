# 001a-the-switch, part 6 — change log

## Contents

- [13. Implementation And Review Change Log](#13-implementation-and-review-change-log)

## 13. Implementation And Review Change Log

Accepted steering, review findings, or a bug found in implementation that changes the contract update the affected sections in place, and each is recorded here. The current contract is the body of the specification; this log is how it came to be.

### 2026-12-16 — First draft

**Source.** The owner's words of 2026-12-16, 15:30Z to 16:05Z, in chat ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)); the lead's drafting, by the handoff the lead before wrote at 16:10Z of that day.

**Changed sections.** All: the specification is new.

**Rationale.** The plan's Step 2 is delivered in two halves, and what the switch is had to be settled before the first weakness is written. The commented line of 000a — a statement under the weak line, swapped by a copy of the tree — could not become an environment variable as it stood: Go has no way to change what a method does once the program is linked, and a line that says "if vulnerable" in the published code would be the clue the owner ruled out.

**Summary.** One variable, `VCX_LAB_MODE`, read once at the start of each process by code only the key has ([D-1](02-decisions-and-rules.md#d-1--one-variable-read-once-at-the-start-of-each-process)). The vulnerable path is the code the application is built on; every safe path is a method or a setting in a key-only file ([D-2](02-decisions-and-rules.md#d-2--the-vulnerable-path-is-the-code-the-application-is-built-on-every-safe-path-is-in-files-only-the-key-has), [D-4](02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names), [D-5](02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)). One live switch line in each process's start joins them, and the publication removes it whole ([D-3](02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)). Both modes are proven by two runs of every suite; the harness's copy is no longer made ([D-6](02-decisions-and-rules.md#d-6--both-modes-are-proven-by-two-runs)). What the publication removes, what its check proves, where an ID is written, what the catalogue's `sites` name, the reading of the port map's Switch column and the list of revised documents follow ([D-7](02-decisions-and-rules.md#d-7--what-the-publication-removes-and-what-its-check-proves) to [D-12](02-decisions-and-rules.md#d-12--no-command-that-has-not-been-run-is-documented)).

**Verification impact.** The mechanism was proven on a toy before the draft ([part 4, §8.2](04-execution-sequence.md#82-the-proof-as-it-ran)): both trees clean under `gofmt`, `go build`, `go vet` and `staticcheck`; the key safe by default and weak with the variable; the published tree weak in every case and holding none of the key's words. The implementation is checked by [AC1 to AC12](03-criteria-and-tests.md#61-this-stack) once the owner gives the greenlight; [AC13](03-criteria-and-tests.md#62-carried-into-later-steps) and [AC14](03-criteria-and-tests.md#62-carried-into-later-steps) are carried into Step 2b and Step 3.

**The owner's answers.** None yet: the four open questions of [part 5](05-completion-and-prompt.md#10-open-questions) wait.

### 2026-12-16 — The first reading

**Source.** One reader over the three specifications of the day, each finding read against the tree before anything was changed; the findings are the pull request's first comment and the remediation its second.

**Changed sections.** The README (the decomposition, the integration branch, the drafting); [§1.c](01-reading-and-scope.md#1c-prior-specifications-in-this-delivery-effort) and the [review shape](01-reading-and-scope.md#approved-review-shape) in part 1; [AC5](03-criteria-and-tests.md#61-this-stack); this log's first entry.

**Rationale.** A citation gave a section number that is not there; a criterion said five names and named four; a count of documents was an estimate beside a table that counts; and the plan was said to name this record where it asks for one.

**Summary.** Part 1 cites 001-foundation's part 4 by its section 8 and its step 7.6, where the pattern switch line is, and no longer by a §8.2 that file does not have. AC5 names its five: `VCX_LAB_MODE`, `labmode`, `WithSafePaths`, `safeServer` and `safe_paths`. The documents of the upper pull request are the fifteen of [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table, where the README said about eighteen and part 1 about eighteen files. The plan's section 4 asks for a decision record of its own and does not name this one; the README and part 1 said that it did. The handoff is named by what it is and by its time.

**Verification impact.** None: documents only. No criterion, no test and no count the proof stands on is changed.

### 2026-12-16 — The first reading, one place more

**Source.** The lead's own reading of the three tables of choices, for the owner's report, after the corrections above were pushed: the third finding had one more place.

**Changed sections.** The choice L6 in [the table](05-completion-and-prompt.md#for-the-owner): the upper pull request's documents were counted there as about 18. They are fifteen, as [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table and the README say.

**Verification impact.** None: one number in the text of a choice.

### 2026-12-17 — The record corrected against what was built, phases 1 to 6

**Source.** The builder's report of the run of 2026-12-16 22:53Z to 2026-12-17 00:24Z, `.zazz/ephemeral/switch-run-1/REPORT.md` in the builder's worktree (local only), read whole by the lead; the lead's brief of 2026-12-16 for that run, whose rulings this entry records; and the code at `6c0e7c8` on `phase-1a-the-switch-code`, six commits: `824291a`, `2934d76`, `a4d324e`, `c97320c`, `9bdac58` and `6c0e7c8`.

**The rulings of the brief, recorded.**

- *The branch.* The record's own branch, `phase-1a-the-switch`, was deleted when #12 merged. The code and the contract are built on `phase-1a-the-switch-code`, cut from `main` at `603f657`; the upper branch keeps its name, `phase-1a-the-switch-documents`.
- *Phase 6*, the catalogue's schema and the count, was built by the Contributor Agent of phases 1 to 5, in the same run, and not by the lead: the coordination table of [part 2](02-decisions-and-rules.md#lead-agent--contributor-agent-coordination) is corrected.
- *The workflow's job* is `vulnerable-mode`, "The lab vulnerable: every suite again", where `swapped-copy` stood. It was changed in phase 3, where its command is, and not in phase 5 as [part 4](04-execution-sequence.md#83-the-phases) first wrote.
- *The gateway's key-only file* holds `WithSafePaths` alone, which places no safe path today and writes the line that names the mode: the dependencies hold nothing a safe path takes the place of, and the gateway's handlers and its resolver are made in `NewMux`. [D-4](02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names) gains its passage; the foundation gives each safe path its place (`006-foundation`, its D-10).
- *No helper of `tests/labharness/`* was needed: a start the variable refuses ends inside the suite's `start`, and the second test of `tests/e2e/mode_test.go` begins the lab by `labstart.Start` and reads the stop itself.

**Changed sections.** [The README](README.md): its branch, its greenlight, its decomposition rationale (the lower pull request is about sixty files). [Part 1](01-reading-and-scope.md#3-scope), §3: the review unit's name and four rows of the scope table. [Part 2](02-decisions-and-rules.md): D-4's passage as built, D-6's job, the coordination table, and a scope read against `main`. [Part 3](03-criteria-and-tests.md#6-acceptance-criteria): AC2, for the gateway is never started by a start the variable refused; AC4, for the gateway's file declares the function alone; [§7](03-criteria-and-tests.md#7-test-strategy), for how the test knows the key-only type and for the second test of each service. [Part 4](04-execution-sequence.md#83-the-phases): 3.1, 3.2, 4.4, 5.1, phase 6 as built, and the skeleton's passage as built. [Part 5](05-completion-and-prompt.md#10-open-questions): the state of L1 to L7 and of the four open questions; the prompt's first line.

**Review findings of the run, and what the lead does with each.**

- *The launcher's words after a start the variable refused.* After the three ends, the stop says of each service that it "gave no record": `Run.Stop` marks a process as told before it reads whether it ended, and `readRecord` names it, where the comment of `record.go` says that an end at the start leaves none to give. The stop check holds and the lab stops cleanly; a person who starts the lab with a misspelt value reads three lines that are not the cause. The files are outside this record's scope: the correction is a small change of the launcher's, for a pull request of its own after this stack.
- *The count of the ground truth never reached the command's words* on `main`: closed in phase 6, with a test.
- *Two findings on a script of the lead's folder*, `commit-in-worktree.sh`: its output folder was rooted at the worktree, and `git add` fails on a deleted path already staged, in every form (git 2.54, probed on 2026-12-17). Both are corrected in it and in `commit-wt.sh`; no commit and no line of the run was lost, as both run logs were read to confirm.
- *`go tool each -- gofmt -l .` walks the ignored folder* `.zazz/ephemeral/`, so a Go draft there that is not formatted fails the format check of the repository. On a clean clone there is no such folder; a builder's brief says now that a Go draft under the ignored folder is formatted or kept outside the tree.

**Verification impact.** None on a criterion's command: AC2 and AC4 read as built, and each criterion's verification stands. No weakness, no scenario table, no port map cell, no catalogue entry, no pin and no module file is touched.

### 2026-12-17 — The key runs vulnerable by default, by the owner's word

**Source.** The owner's words of 2026-12-17, at 00:59:17Z, in the console: "I thin the switch should be vuln by default"; and the second line of the same message: "VCX-go I believe has no vulns implemented - is that correct... we wnated VCX-go to not have the answers and provide the behavior when the key is set to vulnerable" ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)). The first takes the place of the owner's word of 2026-12-16, "for the -key repo I'm good with the not vulnerable (safe) route being the default"; the second says of `VCX-go` what the publication makes: no answer in it, and the behaviour of the key set to vulnerable. The code says so since `97c8981` on `phase-1a-the-switch-code`, and the documents are corrected by the writer of documents, by the lead's brief of 2026-12-17.

**Changed sections.** [The README](README.md): the deliverable line, the greenlight and §0. [Part 1](01-reading-and-scope.md): §1.b, the word of 2026-12-17 quoted and "What they settle"; §3's row of the workflow. [Part 2](02-decisions-and-rules.md): D-1's values, its demo and its Why; D-6's two runs and its job; D-7's last sentence. [Part 3](03-criteria-and-tests.md): AC1, AC2's boundary, AC8, and in §7 the lines of `TestParse`, `TestWithSafePaths` and the test of the harness. [Part 4](04-execution-sequence.md): phase 3's job, test and command; phase 7's demos; the skeleton of the variable's package. [Part 5](05-completion-and-prompt.md): the word of 2026-12-17 beside those of 2026-12-16, "What you will see", the proof's sentence, L1, L2, OQ-2 and the state of the questions.

**Rationale.** The code was reversed before the documents were: a page that still said the key runs safe unless it is told otherwise, or that named the test and the job of the mode that is now the default, described a repository that is not this one. The entries above stay as the record of their days.

**Summary.** Unset, or `vulnerable`: the key runs as `VCX-go` does. `safe`: it runs safe, as a whole. Any other value is still refused, and a process ends with the status 1 after one line. The harness's test of the other mode is `TestEverySuitePassesWithTheLabSafe`, which sets `VCX_LAB_MODE=safe` in its own environment, and the workflow's job is `safe-mode`, "The lab safe: every suite again". Told vulnerable or told nothing, `WithSafePaths` answers the value it was given; told safe, the key-only type over the very handlers given. The proof's table in [part 4, §8.2](04-execution-sequence.md#82-the-proof-as-it-ran) is left as it is: it is the record of a run of 2026-12-16.

**Verification impact.** AC1 and AC2 read as the code has them, and are verified again on the code of `97c8981`, all on 2026-12-17: from `tests/e2e`, `GOWORK=off go test -race -count=1 -tags e2e -run 'TestTheLabNamesItsModeAtStart|TestAValueThatIsNeitherEndsTheLab' -v ./...`, exit 0 in 28 seconds — nothing in the variable names vulnerable in four lines, `safe` names safe, `vulnerable` names vulnerable, and `bogus` and `Vulnerable` end the lab. AC8: `cd internal/labtest && GOWORK=off go test -count=1 -timeout 90m -run '^TestEverySuitePassesWithTheLabSafe$' -v .`, exit 0 from 17:16:13Z to 17:24:39Z, in 504.5 seconds — each module built, its unit tests with and without the race detector, each integration suite, the end-to-end suite and the suite of the API collections, each exit 0, with the lab told safe. And the two starts, from 01:54:45Z to 01:54:57Z: `GOWORK=off go tool start` names `mode=vulnerable` in four lines and `VCX_LAB_MODE=safe GOWORK=off go tool start` names `mode=safe` in four; each had the lab up in about six seconds, and ended by SIGINT, as Ctrl-C ends it, with exit 0 and the last line "the lab stopped; no process, no directory and no certificate file is left." No weakness, no scenario table, no port map cell, no catalogue entry, no pin and no module file is touched.

---

*End of specification. Implementation proceeds from this specification and the run logs; no separate execution document is created.*
