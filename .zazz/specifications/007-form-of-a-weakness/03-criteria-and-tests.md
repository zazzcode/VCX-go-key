# 007-form-of-a-weakness, part 3 — criteria and tests

## Contents

- [6. Acceptance Criteria](#6-acceptance-criteria)
- [7. Test Strategy](#7-test-strategy)

## 6. Acceptance Criteria

Each criterion names the behaviour, the boundary, the expected result and how it is verified. The first eight hold of every scenario's commit; the next two, of every unit; the last two are carried into later steps.

### 6.1 Every scenario's commit

- **AC1** — **The commit holds the six things and nothing else.** `git show --stat <commit>` lists the sink's file, the key-only file of the safe path (new, or grown by a method), the key-only test file, the write-up, the catalogue fragment, and a `//lint:ignore` line only where the linter warned before it was written. Boundary: where the row's sink is a setting, the start of its process is in the list too, for the weak value. Verified by: the stat; the lead's reading of the commit against the row's three cells.
- **AC2** — **The weak line is where the row says.** In the file and the function of the Sink cell, at each site it names; the marker holds the ID, the CWE and a few words; nothing else in a published file names the scenario; nothing is renamed. Boundary: for a setting, the marker stands on the sink's line, which reads the value, and the weak value is on the start's line ([D-9](02-decisions-and-rules.md#d-9--a-settings-weakness-the-value-on-the-starts-line-the-marker-on-the-sinks)). Verified by: `git diff <commit>^ <commit> -- <the module>` read by the lead; the publication's dry run on the unit's head.
- **AC3** — **The test is red first and green in both modes.** Before the weak line is written, the exploit half of the test, run with the lab vulnerable, fails: its words are in the run log. After the commit, the whole test passes with the lab safe and with it vulnerable: the exploit and what was gained in one, the refusal at the same entry and the honest use answering the same API in the other; the counterpart's entry answers the same in both. Boundary: the payload is harmless and gains `42` or `zazzles-lab-marker`. Verified by: the test's command in each mode; the run log's lines.
- **AC4** — **The honest use is unchanged.** No published test file is in the commit; the service's integration tests, the gateway's, the end-to-end suite and the collections pass in both modes after it. Verified by: `git show <commit> --stat` naming no functional test; the suites' exit codes in both modes, in the run log.
- **AC5** — **The write-up holds its eight sections**, in the order of [D-5](02-decisions-and-rules.md#d-5--the-write-up-eight-sections-always-in-the-same-order), each holding what it asks; its reproduction was run on the day it names; its snippet, or its list of changed files, is the safe path's own. Verified by: `doc-check` on the file, clean; the lead's reading of each section against the code; the reproduction's output in the run log.
- **AC6** — **The catalogue entry validates**, in a scratch copy of the catalogue, with every field the schema asks but `e2e`; `source` is the sink's file with its function; `sites` the key-only file of each site. Verified by: the lead's reading with the tool's own validation on the scratch copy, its output in the run log.
- **AC7** — **The publication keeps the weakness and loses the answer.** On the unit's head, the lead's dry run: the published tree holds the weak line without its marker and no key-only file; it builds, passes every suite its own workflow runs, and `publish check` exits 0. Verified by: the third of the lead's three checks on a clean clone.
- **AC8** — **The flaw is load-bearing**, for one scenario a family ([D-8](02-decisions-and-rules.md#d-8--the-flaw-is-load-bearing)). Verified by: the lead's scratch reading in the run log, with the test's words when it failed.

### 6.2 Every unit

- **AC9** — **The unit is clean.** 006-foundation's C1 to C6 hold of it: static clean, the rails, nothing else moved, the three checks on a clean clone 0, 0 and 0, the readers on both axes, every command run before it is written.
- **AC10** — **The unit builds its rows and only its rows.** Each scenario of the brief is one commit; the scenario tables and the port map cells are byte-equal to the base; the service's deliverable specification, revised as the unit's first commit, says what Step 2a delivered. Verified by: `git log --oneline <base>..HEAD`, one commit a row of the brief; `git diff <base> --stat -- .zazz/project`; the lead's reading.

### 6.3 Carried into later steps

- **AC11** — **Step 3**: a request a scenario in the collection of the exploit requests, which is key-only; an end-to-end test a scenario; the entry's `e2e` filled; the fragments merged into `catalog/catalog.json`; the expected findings written by command.
- **AC12** — **Step 5**: the whole lab read against the plan's success criteria, SC8 among them: no scenario can be removed by a well-meaning refactor without a test failing.

## 7. Test Strategy

Every test below proves a criterion, an invariant or a named risk.

**Reference data.**

- `internal/labdata` and each service's seed — the fake data every honest answer is read against.
- The row's cells — the payload's shape and what is gained; the counterpart's entry.
- The harmless markers `42` and `zazzles-lab-marker` — the only thing an exploit gains.

**Key-only tests**, one file a family under `<service>/test/scenarios/` and under `tests/e2e/scenarios/` from Step 3:

- `Test<ID>`, one a scenario — verifies [AC3](#61-every-scenarios-commit) by running two subtests, `vulnerable` and `safe`, each starting the service or the lab in that mode through the harness's key-only helper: the first asserts what was gained, named; the second that the same request at the same entry is refused, and that the honest use of the operation answers the same API. The counterpart's own entry is asked with the identical payload in both.
- A setting's test asserts the exploit in the vulnerable mode and the hardened value in the safe one: the message over the limit answered, then refused; the stream from a certificate not listed answered, then refused.
- A row of two sites asserts each site, in the mode that leaves it weak, and names in its comment which site it is.

**Existing coverage, reused on purpose.**

- Every functional suite of `VCX-go`, run in both modes after each commit — already proves [AC4](#61-every-scenarios-commit); no test is added to it, by the owner's decision of 2026-12-06.
- The lead's dry run of the publication on each unit's head — already proves [AC7](#61-every-scenarios-commit).

**Read by the lead, not by a test.**

- [AC8](#61-every-scenarios-commit), the load-bearing reading: a scratch change per family, discarded.
- [AC5](#61-every-scenarios-commit) and [AC6](#61-every-scenarios-commit): a page and an entry are read against the code.

**Omitted on purpose.** No unit test of a marker's text or of a switch line's count: `tools/scenario` reads them once the fragments are merged, and `doc-check` reads every page. No test asserts that a write-up's snippet compiles: the snippet is copied from code that the suites run.
