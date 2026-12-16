# 007-form-of-a-weakness, part 6 — change log

## Contents

- [13. Implementation And Review Change Log](#13-implementation-and-review-change-log)

## 13. Implementation And Review Change Log

Accepted steering, review findings, or a bug found in implementation that changes the contract update the affected sections in place and are recorded here. The current contract is the body of the specification.

### 2026-12-16 — First draft

**Source.** The owner's words of 2026-12-16, in chat ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)); the lead's drafting, by the handoff the lead before wrote at 16:10Z of that day.

**Changed sections.** All: the specification is new.

**Rationale.** Step 2b writes 101 weaknesses, and its builders needed one contract: what a commit holds, where the safe code goes when the weak line takes its place, how one test proves both modes, and what the answer key's page for a weakness looks like. The owner's words fixed the page — the files, and the fix as a code snippet or as the changed files — and nothing else.

**Summary.** One scenario, one commit, holding six things ([D-1](02-decisions-and-rules.md#d-1--one-scenario-one-commit-holding-six-things)). The weak line takes the place of the safe line where the port map says ([D-2](02-decisions-and-rules.md#d-2--the-weak-line-takes-the-place-of-the-safe-line-where-the-port-map-says)); the safe path is moved, not rewritten ([D-3](02-decisions-and-rules.md#d-3--the-safe-path-is-moved-not-rewritten)); the test proves both modes and the functional tests are not touched ([D-4](02-decisions-and-rules.md#d-4--the-test-proves-both-modes-and-the-functional-tests-are-not-touched)); the write-up's eight sections ([D-5](02-decisions-and-rules.md#d-5--the-write-up-eight-sections-always-in-the-same-order)) and what a big refactor is ([D-6](02-decisions-and-rules.md#d-6--what-a-big-refactor-is)); the catalogue entry ([D-7](02-decisions-and-rules.md#d-7--the-catalogue-entry-the-fields-the-schema-asks-with-sites-naming-the-safe-path)); the flaw is load-bearing ([D-8](02-decisions-and-rules.md#d-8--the-flaw-is-load-bearing)); a setting's weakness on the start's own line ([D-9](02-decisions-and-rules.md#d-9--a-settings-weakness-stands-on-the-starts-own-line)); nine units ([D-10](02-decisions-and-rules.md#d-10--nine-units-by-the-order-of-the-scenario-tables)); the rows are the owner's, and two lists go to them before the first weakness ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-two-lists-before-the-first-weakness)); the exploit request and the end-to-end test are Step 3's ([D-12](02-decisions-and-rules.md#d-12--the-exploit-request-and-the-end-to-end-test-are-step-3s)).

**Verification impact.** Every skeleton of [part 4](04-execution-sequence.md) is illustrative and no scenario is written: nothing in this draft was run on a weakness. What was read on 2026-12-16: the catalogue's 101 rows by family and its 27 rows new in Go; the four map pages; the port map's counts of 117 safe and 74 weak operations. The step is checked by [AC1 to AC10](03-criteria-and-tests.md#6-acceptance-criteria) once the owner gives the greenlight, and as a whole by [part 5](05-completion-and-prompt.md#9-definition-of-done).

**The owner's answers.** None yet: the five open questions of [part 5](05-completion-and-prompt.md#10-open-questions) wait, and the seven choices of [its table](05-completion-and-prompt.md#for-the-owner).

### 2026-12-16 — The first reading

**Source.** One reader over the three specifications of the day, each finding read against the tree before anything was changed; the findings are the pull request's first comment and the remediation its second.

**Changed sections.** The README (the drafting); this log's first entry.

**Summary.** The handoff this specification was drafted from is named by what it is and by its time, 16:10Z: a reader could not tell which note that was. The reader's one other finding on this specification does not hold and nothing changed for it: the owner's words on working serially, quoted in the README, are in the handoff's section 2 and its section 9.

**Verification impact.** None: a wording in two places.

### 2026-12-16 — The first reading, two places more

**Source.** The lead's own search of the three branches for what the first reading corrected, after its corrections were pushed.

**Changed sections.** The README's integration branch: it said pull request #11 names this record, as the two other specifications had said of theirs; it splits Step 2 in two halves and makes the specifications the first task. Part 1, its line on what parts 2 and 4 hold: "settles" for a word the owner reads as mending a weakness.

**Verification impact.** None: two wordings.

---

*End of specification. Implementation proceeds from this specification and the run logs; no separate execution document is created.*
