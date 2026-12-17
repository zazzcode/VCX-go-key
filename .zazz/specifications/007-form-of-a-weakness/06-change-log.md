# 007-form-of-a-weakness, part 6 — change log

## Contents

- [13. Implementation And Review Change Log](#13-implementation-and-review-change-log)
- [2026-12-16 — First draft](#2026-12-16--first-draft)
- [2026-12-16 — The first reading](#2026-12-16--the-first-reading)
- [2026-12-16 — The first reading, two places more](#2026-12-16--the-first-reading-two-places-more)
- [2026-12-16 — The plan and the switch's record are merged; this one's base is `main`](#2026-12-16--the-plan-and-the-switchs-record-are-merged-this-ones-base-is-main)
- [2026-12-16 — The owner's answers, in the console](#2026-12-16--the-owners-answers-in-the-console)
- [2026-12-16 — A setting's weakness keeps the sink the owner's table names](#2026-12-16--a-settings-weakness-keeps-the-sink-the-owners-table-names)

## 13. Implementation And Review Change Log

Accepted steering, review findings, or a bug found in implementation that changes the contract update the affected sections in place and are recorded here. The current contract is the body of the specification.

### 2026-12-16 — First draft

**Source.** The owner's words of 2026-12-16, in chat ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)); the lead's drafting, by the handoff the lead before wrote at 16:10Z of that day.

**Changed sections.** All: the specification is new.

**Rationale.** Step 2b writes 101 weaknesses, and its builders needed one contract: what a commit holds, where the safe code goes when the weak line takes its place, how one test proves both modes, and what the answer key's page for a weakness looks like. The owner's words fixed the page — the files, and the fix as a code snippet or as the changed files — and nothing else.

**Summary.** One scenario, one commit, holding six things ([D-1](02-decisions-and-rules.md#d-1--one-scenario-one-commit-holding-six-things)). The weak line takes the place of the safe line where the port map says ([D-2](02-decisions-and-rules.md#d-2--the-weak-line-takes-the-place-of-the-safe-line-where-the-port-map-says)); the safe path is moved, not rewritten ([D-3](02-decisions-and-rules.md#d-3--the-safe-path-is-moved-not-rewritten)); the test proves both modes and the functional tests are not touched ([D-4](02-decisions-and-rules.md#d-4--the-test-proves-both-modes-and-the-functional-tests-are-not-touched)); the write-up's eight sections ([D-5](02-decisions-and-rules.md#d-5--the-write-up-eight-sections-always-in-the-same-order)) and what a big refactor is ([D-6](02-decisions-and-rules.md#d-6--what-a-big-refactor-is)); the catalogue entry ([D-7](02-decisions-and-rules.md#d-7--the-catalogue-entry-the-fields-the-schema-asks-with-sites-naming-the-safe-path)); the flaw is load-bearing ([D-8](02-decisions-and-rules.md#d-8--the-flaw-is-load-bearing)); a setting's weakness on the start's own line, as the first draft wrote it ([D-9](02-decisions-and-rules.md#d-9--a-settings-weakness-the-value-on-the-starts-line-the-marker-on-the-sinks), corrected below); nine units ([D-10](02-decisions-and-rules.md#d-10--nine-units-by-the-order-of-the-scenario-tables)); the rows are the owner's, and two lists went to them before the first weakness, as the first draft wrote it ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first), rewritten below by the owner's answers); the exploit request and the end-to-end test are Step 3's ([D-12](02-decisions-and-rules.md#d-12--the-exploit-request-and-the-end-to-end-test-are-step-3s)).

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

### 2026-12-16 — The plan and the switch's record are merged; this one's base is `main`

**Source.** GitHub, read by the lead at 21:53Z: the owner merged #10 at 21:48:18Z, #11 at 21:48:34Z and #12 at 21:49:57Z, the last after marking it ready at 21:49:51Z; GitHub moved this record's base onto `main` at 21:48:38Z. The owner wrote no comment and no review on any of the five.

**Changed sections.** The README: its integration branch and its greenlight. [Part 1](01-reading-and-scope.md): the line of §1.c on `001a-the-switch`. [Part 5](05-completion-and-prompt.md): the smallest reply, OQ-5, the prompt's line beside it.

**Rationale.** Two lines said this record waits on a merge that happened, and one named a branch a sibling that is merged.

**Summary.** `001a-the-switch` is on `main`; this record still names it by text, for its branch was cut before that merge. Its code is not built at this entry. No scenario is built before the owner approves this record.

**Verification impact.** None. The workflow ran no job on this branch while its base was the plan's branch; its five jobs run on its next push.

### 2026-12-16 — The owner's answers, in the console

**Source.** The owner's two answers of 2026-12-16, in the console, to the two questions the lead put there with this record's first draft; the words are in [§1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle), as written.

**Changed sections.** [Part 1](01-reading-and-scope.md): §1.b and §3's paragraph before any row is added. [Part 2](02-decisions-and-rules.md): D-11, a new D-13, halt condition 8. [Part 4](04-execution-sequence.md): steps 3 and 6, the paragraph before any row is added, the skeleton's weak line and the entry's flow. [Part 5](05-completion-and-prompt.md): the table — W6 rewritten, W8 added — and its paragraphs, the definition of done, OQ-3 and OQ-4, the run log protocol, the prompt. The README: its line for part 2.

**Rationale.** A reading is written as open only until the owner answers it. The first answer settles the share of safe routes and asks that a weakness be hard for a static scanner to find; the second asks for a detailed specification of the classes of Go's own before any row is added. To keep the two lists of the first draft would ask the owner a question already answered; and the owner said that a weakness be hard, not how — so the shape is the lead's choice, W8, with its trade, and D-13 is written as the lead's reading of the requirement.

**Summary.** The share of safe routes stays about 60%, 117 of 191 operations safe: no list of operations that would become weak is made. The classes of Go's own are added by a detailed specification first — when each is added and where it is implemented — and no row is written in a table before the owner's yes to it ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first)). A weakness is hard for a static scanner to find ([D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find)): it keeps its row, reads as a plain choice, travels as the code already moves values, keeps a check that looks whole where the counterpart checks, and is quiet under `go vet` and `staticcheck` where the sink allows; one that cannot keep the four is raised in the console. The trade is written with it. The skeleton's weak line no longer calls a helper whose name tells.

**Verification impact.** Nothing in this entry was run on a weakness; the step is checked by [AC1 to AC10](03-criteria-and-tests.md#6-acceptance-criteria) once the owner gives the greenlight. D-13's fourth point is read at the sixth step of each scenario, and the definition of done has a box for it.

### 2026-12-16 — A setting's weakness keeps the sink the owner's table names

**Source.** The lead's reading of the code on `main` against this record and the port map, before the switch's code was built: the Sink cells of the fifteen rows whose weakness is a setting name a function inside a package, and D-9 as first written put the marker on the start's line.

**Changed sections.** [Part 2](02-decisions-and-rules.md): the first of D-1's six things, and D-9. [Part 3](03-criteria-and-tests.md): the boundaries of AC1 and AC2. This log: its first entry's link.

**Rationale.** The owner's tables are the owner's: a decision that moved a sink to another file would make a cell untrue. The switch reaches a setting only through the assembled value of its process, so the value travels from the start's line to the sink's, and each line keeps its cell true.

**Summary.** For a setting's weakness the weak value is set on the start's line, the sink reads it where the owner's Sink cell says, and the marker stands on that line; the commit holds the start's file too. The safe path puts the hardened value back on the assembled value. The foundation builds each setting that has a row as a field of the assembled value (`006-foundation`).

**Verification impact.** None: nothing was run on a weakness. A scenario's test in both modes holds it as it holds every row.

### 2026-12-17 — Eight rows of Go's own kind are added, by `008-go-native-weaknesses`

**Source.** The owner's word of 2026-12-17, at about 00:35Z, in the console, as written: "just do you recomendation and don;t wait for me.... documenti your descion and reasoning in the PR... I am not available for question.. push through and try to complete the work and goal". The record `008-go-native-weaknesses`, which answers [OQ-3](05-completion-and-prompt.md#10-open-questions): eight of the twelve candidates are rows, four are no row.

**Changed sections.** [Part 1](01-reading-and-scope.md#3-scope-and-review-shape): the nine units count the eight where they stand — accounts 12 / 11 / 9, trading 14 / 17, notifications 10 / 8, gateway 14 / 14 — and say why trading's second unit stays one. [Part 2](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first): D-11 names the specification and its eight rows and four no rows; the share of safe routes with them, 119 of 195. [Part 4](04-execution-sequence.md#8-tdd-entry-point--prescriptive-execution-sequence): the paragraph before any row is added. [Part 5](05-completion-and-prompt.md#11-definition-of-done): the definition of done counts 109; OQ-3's answer of 2026-12-17.

**Verification impact.** None on a criterion: AC1 to AC8 hold of each of the 109 as of each of the 101. No weakness is built by this entry.

---

*End of specification. Implementation proceeds from this specification and the run logs; no separate execution document is created.*
