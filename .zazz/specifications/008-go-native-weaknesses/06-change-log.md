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
