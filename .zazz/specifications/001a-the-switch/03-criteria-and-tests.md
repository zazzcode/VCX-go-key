# 001a-the-switch, part 3 — criteria and tests

## 6. Acceptance Criteria

Each criterion names the behaviour, the boundary, the expected result and how it is verified. The commands are those of [AGENTS.md](../../../AGENTS.md#repository-commands), each with `GOWORK=off`; one command is new and is named there only after it has run.

### 6.1 This stack

The lower pull request:

- **AC1** — **The key runs safe by default, and vulnerable by the variable.** The lab started with nothing in `VCX_LAB_MODE`, and with `safe`: each of its four processes writes, at its start, one line naming its mode `safe`, and serves with its key-only handlers in place. Started with `vulnerable`: each writes `vulnerable` and serves with the handlers the published files hold. Expected: three starts, four lines each, and the line read by the test. Verified by: `tests/e2e/mode_test.go` (key-only), its first test.
- **AC2** — **A value that is neither ends the process before it listens.** With `VCX_LAB_MODE=bogus` and with `Vulnerable` (a capital): every process ends with exit status 1, after one line that names the variable and the value; no port stays held and nothing is left running. Boundary: `safe` and `vulnerable` in lower case alone are accepted; unset is safe. Verified by: the same file, its second test; and the table of `internal/labconfig/labmode/mode_test.go`, seven values.
- **AC3** — **One switch line in each start, in the exact form.** In each of the four files `internal/launcher/marks` names: exactly one line whose line comment is exactly `//switch`; a plain assignment, never an `if`; naming no package its file does not already import for its own code; standing after the assembled value is made and before anything is built from it. No other file of the repository holds one, the tools' own tests apart. Verified by: `GOWORK=off go tool scenario check`, which counts them and exits 1 naming a file that holds one too many or too few; and the fixture test of `tools/scenario`.
- **AC4** — **The pattern's safe paths are key-only files.** `accounts/internal/api/safe_paths.go`, `trading/internal/api/safe_paths.go`, `notifications/internal/api/safe_paths.go` and `gateway/server/safe_paths.go` each begin with the marker naming their own path, and each declares the key-only type that embeds the handlers' type and the function `WithSafePaths`. Step 1's three pattern comments are gone from the files the publication keeps. Verified by: the first line of each of the four files, read; the unit test of each; and `git grep -n '//switch:' -- accounts trading notifications gateway` printing nothing.
- **AC5** — **The publication removes the four switch lines and every key-only file, and the tree it makes stands.** `GOWORK=off go tool publish make -commit <head> -out <a folder outside the repository>`: the written tree holds no line whose comment is `//switch`, no file of `internal/labconfig/labmode/`, and none of the five names — `VCX_LAB_MODE`, `labmode`, `WithSafePaths`, `safeServer` and `safe_paths`, the last the name of the key-only file; it builds, passes every suite its own workflow runs, and `GOWORK=off go tool publish check <the tree>` exits 0. Verified by: the lead's dry run of the publication, `read-published-tree.sh <head>`, among the three checks on a clean clone; and a grep of the written tree for the five names, exit 1.
- **AC6** — **A switch line that survives is refused.** A fixture tree whose published file still holds a line with that comment: the check exits 1 naming the file and the line. A fixture whose published file imports a key-only package: the make refuses at its build step, naming the file. Verified by: two tests of `tools/publish`, red first against the tool of today.
- **AC7** — **`VCX-go` holds no line that mentions a choice.** In the written tree no identifier, comment, setting or document names the variable, a mode of the lab, a safe path or a key-only identifier. Boundary: "safe" and "vulnerable" in their ordinary sense — a safe operation, the warning of the application's own `SECURITY.md` — are not a mention. Verified by: the grep of [AC5](#61-this-stack); and the reviewer's reading of the four starts as the publication leaves them, beside [the proof's](04-execution-sequence.md#82-the-proof-as-it-ran).
- **AC8** — **Both modes: every suite passes in each.** In the key: the unit tests under the race detector, the integration tests of each service and of the gateway, the end-to-end suite, the collections and parity — once as the key starts, safe, and once with `VCX_LAB_MODE=vulnerable` in the environment of every process the suites start. Expected: each exit code 0, twice. Verified by: the commands of [AGENTS.md](../../../AGENTS.md#repository-commands) for the first; one command of the harness for the second, which runs every suite with the variable set — its name is fixed in phase 3 and written into `AGENTS.md` after it has run.
- **AC9** — **The swapped copy is gone.** No Go file, workflow or document outside `.zazz/` holds the build tag `swapped`, the constant `Swapped` or the function that made the copy; the workflow has no job `swapped-copy` and has the job of the other mode in its place. Verified by: `git grep -n -i -E 'swapped' -- . ':!.zazz' ':!.agents'` printing nothing; and the workflow's run at the head, green in all its jobs.
- **AC10** — **The catalogue's `sites` and the count are checked.** `catalog/catalog.schema.json` describes `sites` as [D-9](02-decisions-and-rules.md#d-9--the-catalogues-sites-name-the-files-that-hold-the-safe-paths) says. On a fixture: an entry whose site file is key-only and holds its ID passes; one whose site file is not key-only, or does not hold the ID, fails naming the file; a switch line in a file `marks` does not name fails naming it. Verified by: the fixture tests of `tools/scenario`; `GOWORK=off go tool scenario check` exit 0 on the tree.
- **AC11** — **Nothing else changes.** No weakness, no pin, no module file: the catalogue holds its three retired entries; `go tool scenario check` and `go tool audit check` exit 0; no `go.mod` or `go.sum` differs from the base; and the application answers what it answered — the end-to-end suite and the collections are green in both modes. Verified by: `git diff phase-2-foundation-first --stat -- '*.mod' '*.sum' catalog/catalog.json` printing nothing; the two checks; [AC8](#61-this-stack).

The upper pull request:

- **AC12** — **The other documents say what a switch line is.** Each document of [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table carries the dated note at the head of the part the table names. No scenario table, port map cell or catalogue ID differs from the base. Verified by: `git diff phase-1a-the-switch --stat` listing only those documents; the cells byte-equal to the base by the script of Step 0's check of the Switch column; `doc-check` on each.

### 6.2 Carried into later steps

- **AC13** — **The first weakness proves the difference.** The first scenario of Step 2b, built in the form its own specification fixes: its test sends the same request to the same route with the lab vulnerable and asserts what was gained, and with the lab safe asserts the refusal; both green. Verified by: that scenario's test, in the key, in both modes.
- **AC14** — **The lab's start gains its switch line with the second site of `TLS-003`.** In Step 3: `tools/start/` holds one switch line, `marks` names its file, the count stays one in each; the probe dials the cleartext listener when the lab runs vulnerable and the TLS listener when it runs safe. Verified by: `GOWORK=off go tool scenario check`; the end-to-end suite in both modes.

## 7. Test Strategy

Every test below proves a criterion, an invariant or a named risk. The suites that exist already are the proof of the default mode, and nothing like them is written twice.

**Reference data.**

- `internal/labdata` — the fake data the lab loads; nothing new.
- The fixtures of `tools/publish` and `tools/scenario` — small trees the tools read in their tests; each gains what its new test needs.
- [The proof's output](04-execution-sequence.md#82-the-proof-as-it-ran) — what the four starts are held beside in review.

**Key-only tests** (each file begins with the marker; the publication removes it):

- `internal/labconfig/labmode/mode_test.go` — `TestParse` verifies [AC2](#61-this-stack) by asserting, for seven values — unset, `safe`, `vulnerable`, `Vulnerable`, ` vulnerable`, `vulnerable ` and `bogus` — the mode answered and that each but the first three is an error naming the value. `TestReadEndsTheProcess` verifies [D-1](02-decisions-and-rules.md#d-1--one-variable-read-once-at-the-start-of-each-process) on one value, in a subprocess the test starts (`go test -run` with an environment variable the test reads), asserting exit status 1 and the line written.
- `accounts/internal/api/safe_paths_test.go`, and the same file of `trading`, `notifications` and `gateway/server` — `TestWithSafePaths` verifies [AC4](#61-this-stack) by asserting: told not vulnerable, the function answers a value of the key-only type, known by an unexported method of that type through an interface of the test's own, and that value answers what the handlers answer for the same request; told vulnerable, it answers the very pointer it was given.
- `internal/labtest/both_modes_test.go` — `TestEverySuitePassesWithTheLabVulnerable` verifies [AC8](#61-this-stack): it sets the variable in its own environment, so that every process the suites start inherits it, and runs every suite in the list the harness already keeps for the copy — each command, each exit code read. It replaces the test that ran them in the copy.
- `tests/e2e/mode_test.go` — `TestTheLabNamesItsModeAtStart` verifies [AC1](#61-this-stack) over three starts, reading each process's line from what the lab writes; `TestAValueThatIsNeitherEndsTheLab` verifies [AC2](#61-this-stack) over two values, and that the stop check holds after each: no engine process, no temporary directory.
- `internal/launcher/marks/marks_test.go` — the table of `IsSwitch` verifies [D-3](02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it): `x = f(y) //switch` is one; `//switch: x = 2` and `//switch AUTH-001: x = 3` (the forms of the commented line) are not; `// switch`, `//switched` and `x //switchery` are not.
- `tools/publish/` — two fixture tests verify [AC6](#61-this-stack), red first; the fixture of a switch line gains the live line in each of the four starts' places.
- `tools/scenario/` — the fixture tests of the count verify [AC3](#61-this-stack) and [AC10](#61-this-stack), red first.

**Existing coverage, reused on purpose.**

- Every suite of the repository in the default mode — already proves the key starts and answers as it did; no test is added to a published file, because the published code gains one line in each of four starts and nothing else.
- The end-to-end suite's stop check and outbound record — already prove the rails after a start in either mode once [AC8](#61-this-stack) runs it twice.

**Manual verification.** None beyond the commands. What a person sees — the four lines naming the mode when the lab starts — is read by `TestTheLabNamesItsModeAtStart`, not by eye.
