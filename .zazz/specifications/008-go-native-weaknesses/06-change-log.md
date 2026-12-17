# 008-go-native-weaknesses, part 6 — change log

## Contents

- [13. Implementation And Review Change Log](#13-implementation-and-review-change-log)

## 13. Implementation And Review Change Log

Accepted steering, review findings, or a bug found in implementation that changes the contract update the affected sections in place, and each is recorded here. The current contract is the body of the specification; this log is how it came to be.

### 2026-12-16 — First draft

**Source.** The owner's words of 2026-12-16, between 21:44Z and 21:50Z, in the console ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)); the handoff the lead before wrote at 20:50Z of that day, its section 4, task 5; the lead's drafting, the same day.

**What it holds.** For each of the twelve candidates of `007-form-of-a-weakness`'s D-11, read against the port map's four pages, the four service specifications and the catalogue: eight rows written as they would stand, and four no rows; what the eight do to the counts; the order in which the owner's word is wanted. No table changed, and nothing built.

**Read on 2026-12-16 before the drafting.** The rows the eight stand beside, in the four service specifications and the four map pages; the counts of the catalogue's section 1 and of the port map's README; the CWE lists OWASP publishes for the thirteen categories a cell could name, between 23:19Z and 23:20Z, by which the Top 10 cells of the eight were chosen.

**Two choices made against the drafting's first shape, before any commit.** The record was first called `007a` and is `008`: the nine units of Step 2b own the branch names `phase-7a` to `phase-7i`, and a record of that name would be read as one of them ([D-8](02-decisions-and-rules.md#d-8--the-numbering)). A ninth row was drafted for the weak random source, on the remember cookie's value, and is not proposed: that value is signed before it is decoded, and a weak source under a signature shows nothing gained ([D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row)).

### 2026-12-17 — The owner's word: the six recommendations applied

**Source.** The owner's word of 2026-12-17, at about 00:35Z, in the console, as written: "just do you recomendation and don;t wait for me.... documenti your descion and reasoning in the PR... I am not available for question.. push through and try to complete the work and goal".

**What it settles.** The owner did not answer [OQ-1 to OQ-6](05-completion-and-prompt.md#10-open-questions) one by one: they said to do the lead's recommendation and not to wait. Each is answered as recommended, and each decision with its reason:

1. **The eight rows are added**, as [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) writes them. Reason: each is a class the tables do not hold, each stands where one line changes, and none turns a safe operation weak.
2. **The four no rows stand** ([D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row)). Reason: no cell changes, and each class is already a finding a scanner is asked for.
3. **`INT-002` is a second row** beside `INT-001`. Reason: 190 and 197 are two weaknesses, and a scanner is asked for two findings.
4. **Trading's second unit of Step 2b stays one**, of seventeen rows. Reason: one pull request fewer; a tenth unit would cost a run of the three checks, two readers and a pull request of its own.
5. **`REDIR-002` keeps the CWE 644.** Reason: it is the number the candidate list gave, already before the owner.
6. **The sign-in gains `Cache-Control: no-store`** in Step 2a, as `COOKIE-004`'s counterpart. Reason: it adds a header and turns no weak line.

By the same word the record is taken as greenlit, and the rows are written on `phase-8-the-rows`, the branch of the rows' pull request, whose first commit is this one. The owner merges; nothing is built before Step 2b.

**Changed sections.** [The README](README.md): its greenlight and its approved review shape. [Part 5](05-completion-and-prompt.md#10-open-questions): the state of the six questions.

**Verification impact.** None: documents only. No criterion changes.

### 2026-12-17 — The Go-only list is not the rows': a correction found while the rows were written

**Source.** The lead's reading of `tools/parity/routes_check.go` on 2026-12-17, before the eight rows were written: "A line of the list that explains nothing is a difference too: it names a route the gateway does not register, or one the snapshot has."

**Changed sections.** [Part 1](01-reading-and-scope.md#2-invariants): INVARIANT 5 says why a line comes with the commit that registers its route; the Go-only list leaves the In Scope table for the Out Of Scope list; the four parts 3 of `002a` to `002d` enter it, for one link each names the heading of scenarios whose number the rows change. [Part 2](02-decisions-and-rules.md#d-4--two-rows-need-an-operation-of-their-own): D-4, the commands and halt condition 3. [Part 3](03-criteria-and-tests.md#6-acceptance-criteria): AC7. [Part 4](04-execution-sequence.md#83-the-rows-pull-request): 8.3, and a sentence after the table of 8.4. [Part 5](05-completion-and-prompt.md#11-definition-of-done): the definition of done and the prompt.

**Verification impact.** AC7's verification moves from the rows' pull request to the units of Step 2a that register the four routes; no other criterion changes.
