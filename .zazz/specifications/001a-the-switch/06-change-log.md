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

---

*End of specification. Implementation proceeds from this specification and the run logs; no separate execution document is created.*
