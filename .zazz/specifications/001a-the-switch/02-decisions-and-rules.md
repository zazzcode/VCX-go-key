# 001a-the-switch, part 2 — decisions and rules

## Contents

- [4. Decisions](#4-decisions)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)

## 4. Decisions

Each decision answers "why this over the obvious alternative?" Three terms are used throughout. A **switch line** is the one live line of a process's start that joins its safe paths ([D-3](#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)). A **safe path** is what an operation or a setting does in the key when the lab runs safe ([D-4](#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names)). The **start** of a process is the function of its `main` that reads the settings and assembles what the process runs with.

### D-1 — One variable, read once at the start of each process

**Decision.** The variable is `VCX_LAB_MODE`. Unset, or `vulnerable`: the key runs as `VCX-go` does. `safe`: it runs safe. Any other value, in any other case or spelling: the process ends before it listens, naming the value. Each process reads it once, at its start, from its own environment, through code only the key has. The launcher sets nothing: it starts a child with `exec.Command` and no environment of its own, so the child inherits the launcher's (`internal/launcher/process.go`), and the lab is one mode as a whole. A demo will be one command — `VCX_LAB_MODE=safe GOWORK=off go tool start` — which is written into the key's README only once it has run, in this change's phase 7.

Each process writes one line at its start naming its mode, from the key's code alone, so that a person who starts the lab sees which one runs. The name of the variable and its reading are in one package, `internal/labconfig/labmode`, which the publication drops; every module already requires `internal/labconfig`, so no module file changes.

**Why.** The owner's words of 2026-12-16: "a feature flag or ENV VAR, not per route, but either the key is vulnerable or the key app is safe when running"; and, of 2026-12-17 at 00:59:17Z, in the console: "I thin the switch should be vuln by default" — which takes the place of their words of 2026-12-16, "for the -key repo I'm good with the not vulnerable (safe) route being the default". Why the environment and not the launcher's pipe: the pipe carries what the launcher writes to it, the launcher is published, and a line of it that named the variable would be a line of `VCX-go` that mentions a choice. Why a value that is neither is refused and not read as safe: a misspelt value that quietly ran safe would have a student conclude that a weakness does not work; the refusal is one line. Rejected: a build tag, which makes two binaries of the key and a tag on every suite; a file read at start, which is a setting outside the code, as [000a, D-2](../000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is) refused for the counterpart.

### D-2 — The vulnerable path is the code the application is built on; every safe path is in files only the key has

**Decision.** In the files the publication keeps, each operation is written once, as `VCX-go` has it. Today that code is safe, because no weakness is written. From Step 2b a weakness is a change to that one copy: the weak line takes the place of the safe one, with the marker on it, and the safe line moves to a key-only file. The publication goes on removing files and lines, and nothing else.

**Why.** The owner's words: "only the vulnerable code for the unsafe route is in that repo" and "an agent can read the code and see what is safe and vulnerable". The alternative, both paths in the published code behind an `if`, is the loudest clue a tree can hold: every weak operation would say so inside its own function. A publication that rewrote lines would make `VCX-go` a program other than the one the key tests.

### D-3 — One switch line in the start of each process, and the publication removes it

**Decision.** A switch line is one physical line of live code: a plain assignment whose line comment is exactly `//switch`, with no space after the slashes. It stands in the start of a process, after the assembled value is made and before anything is built from it or any listener opens. Four today — the services and the gateway; the lab's start gains its own in Step 3. Illustrative, the start of `accounts`:

```go
	options := server.Options{Material: material, InternalToken: cfg.InternalToken, Accounts: handlers, Lab: handlers}
	options = api.WithSafePaths(options, labconfig.Environ()) //switch
	srv := server.New(options)
```

Three rules, each one the proof showed to be necessary ([§8.2](04-execution-sequence.md#82-the-proof-as-it-ran)):

1. **It names no package its file does not already import for its own code.** A published file cannot import a package only the key has: once the line is gone, `VCX-go` does not build.
2. **It uses no value that the start does not already hold and use.** A value only the line uses is declared and not used once the line is gone.
3. **It carries no error check of its own.** `gofmt` splits an `if` with a body over three lines, so a line that returns an error is not one line; the function it names ends the process itself when the value is wrong ([D-1](#d-1--one-variable-read-once-at-the-start-of-each-process)).

No scenario ID stands on a switch line: one line serves every row of its process. `marks` names the files that hold one; the ground-truth check counts exactly one in each and none anywhere else ([D-9](#d-9--the-catalogues-sites-name-the-files-that-hold-the-safe-paths)). The publication drops each line whole.

**Why.** Why a line at all: once a Go program is linked, nothing changes what a method does, so some line must put the safe paths in place before the process serves, and the place a program chooses its parts is its start. Why the line is removed and not guarded: a guard is a line of `VCX-go` that mentions a choice. Why one line for a process and not one for a row: a line per row would be a hundred and one places to get wrong, and a pattern in the key's published files that one slip away from `VCX-go` marks every weak operation. Rejected: an `init` function in a key-only file of the same package, which needs a value at package level in the published code that exists for it alone; a blank import the publication removes, which is two lines and names a key-only package.

### D-4 — What the switch line calls: the key-only function of a package the start already names

**Decision.** The function, `WithSafePaths`, is in a key-only file of a package the start already calls: for a service its handlers' package, `api`; for the gateway, `gateway/server`. It takes the assembled value, reads the variable, and answers the value as the process is to run with it — unchanged when the mode is vulnerable, and with every safe path of the process in place otherwise. A safe path is code that runs, in one of two forms:

- **An operation's safe path** is a method of a key-only type that embeds the handlers' own type and overrides the method of that operation. Every other method is reached through the embedding, untouched. The type and the function stand in one key-only file of the package; a safe path's method may stand in a key-only file of its own, named for its operation — the file the row's Switch cell names where it names one — so that no file outgrows the size the repository allows over a hundred and one scenarios. A service's server already takes its handlers through an interface (`server.Options.Accounts`), so the key-only type is put in their place on the assembled value.
- **A setting's safe path** is the hardened value put on the assembled value: an interceptor, a limit, a listener not opened, reflection not registered. The start sets each setting that has a row as `VCX-go` has it, and `WithSafePaths` changes it. So such a setting is read from the assembled value, and never decided inside a function the switch line cannot reach.

The function writes the line that names the mode.

**As built, and what waits for the foundation (2026-12-17).** In the three services the function is as the Decision says, and it copies the options it was given rather than naming each field: a field added later is carried as it came; handlers that are not the service's own, which no start gives, end the process with the status 1, naming the type found, before the line that names the mode is written. In the gateway it places no safe path today: the dependencies hold the three connections and nothing a safe path takes the place of, and the gateway's handlers and its resolver are made in `NewMux`, out of the switch line's reach; its key-only function writes the line that names the mode and answers the dependencies as they came, in both modes. A setting's safe path waits for the same: today the hardened settings are decided inside the functions that hold them. The foundation gives each its place — the operations' handlers and each setting a field of the value the start assembles, so that the switch line reaches them (`006-foundation`, its D-10, drafted beside this record) — and then each safe path joins with its row.

**Why.** Why embedding and not a copy of the handlers: one method per row, and an operation added later needs nothing key-only until it has a row. Why the function stands where it does: the proof's first rule ([D-3](#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)). Rejected: a field holding a function, one per operation — in `VCX-go` its presence would mark each weak operation and its absence each safe one, a map by structure; on every operation alike it would be noise with no purpose a reader could see.

### D-5 — The scale of a safe path: the operation, or the helper that holds the weak line

**Decision.** What a safe path does is what [000a, D-3](../000a-two-repositories/02-decisions-and-rules.md#d-3--what-the-swapped-line-does) says of the swapped line, in its three cases: the protected counterpart, called directly; the counterpart through a key-only adapter; and, where no short adapter can serve the operation, a key-only copy of its code with the weak line replaced by the counterpart's technique. Where the weak line is in a helper that the handler calls, the helper is what exists twice — published with the weak line, key-only with the safe one — and the handler is thin, as the package's own doc comment already asks: it validates the request, makes one call for the work, and maps what comes back.

A row whose sink has two sites has a safe path at each; the second site of `TLS-003` is the lab's start's, and Step 3 writes it. The one row that nothing wires to an entry, `GRPC-006`, has none, as its Switch cell says.

**Why.** The owner agreed to both forms: the line switched where one line makes the difference, the whole path where the two differ more. A function is the smallest thing Go can swap by name; a line inside one is not swapped. A large handler is not written twice, because a thin one is the rule of the house already.

### D-6 — Both modes are proven by two runs

**Decision.** In the key, every suite that starts the lab or a service runs twice: once as the key starts by default, vulnerable, and once with `VCX_LAB_MODE=safe` in the environment of the lab. The second is one command of the harness and one job of the workflow, `safe-mode` — "The lab safe: every suite again" — where the job `swapped-copy` stood. A scenario's test, which is key-only, starts the lab in each mode and asserts by the mode it asked for; no test reads a build tag. The tag `swapped`, the constant `Swapped`, the function that copies the tree and their tests go. `VCX-go` has one mode and runs each suite once.

The functional collections, the first lab's collection and the parity check run in both modes. The exploit requests run in the vulnerable mode only, as they ran "as committed" before.

**Why.** Both paths are compiled always, so the copy has nothing left to do: it was made to swap comments, and no comment is swapped now. It cost a build of every suite from a second root and a constant by which a test told the trees apart. Two files of the harness that the publication keeps today, `internal/labtest/swapped.go` and `swapped_tag.go`, describe the copy and the switch line in their comments and so reach `VCX-go`; they go with it.

### D-7 — What the publication removes, and what its check proves

**Decision.** The ten steps of [000a, D-12](../000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step) stay, in order. Step 4 becomes: drop every switch line — each line whose line comment is exactly `//switch` — whole; the `gofmt` of step 5 follows as it does. The check's rule 3 refuses a switch line, any line of the published tree whose comment is that. Rules 1, 2 and 4 to 8 do not change.

What proves that no safe path survives in `VCX-go`: the publication builds and tests the tree it makes (step 8), because a name declared only in a key-only file does not compile once the file is gone; and rules 1 and 2 refuse every key-only path and marker. And `VCX-go` is what the key's own suites ran against as the key starts ([D-6](#d-6--both-modes-are-proven-by-two-runs)), to the line.

**Why.** A check that parsed Go to find a surviving reference would be a second compiler, and slower; the compiler is the proof. Rule 3 stays because a line can be typed by hand into a file of the key.

### D-8 — Where a scenario's ID is written in a published file: on the sink marker alone

**Decision.** [000a, D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) named three places in a file the publication keeps. Two remain: the sink line's marker, and the `//lint:ignore` over a sink line. In a key-only file an ID may be written anywhere; by convention a safe path's method carries it on its first comment line.

**Why.** No line per row stands in a published file any more.

### D-9 — The catalogue's `sites` name the files that hold the safe paths

**Decision.** The field `sites` of an active entry names, for each site its Sink cell names, the key-only file that holds the row's safe path; it is empty where the row has none. The ground-truth check, for each active entry: each file of `sites` exists, begins with the key-only marker and holds the entry's ID as a whole word; the sink's file holds the marker on a line, as today; and the count of switch lines is one in each file `marks` names and none elsewhere. The schema's description of `sites` follows. The field is hand-recorded with the row, as it was.

**Why.** The count was the one machine check that a row's swap stood where its cell said. Its object is now the key-only file; the port map stays prose a tool cannot read.

### D-10 — The port map's Switch column keeps its cells; its reading changes

**Decision.** The owner's ([OQ-1](05-completion-and-prompt.md#10-open-questions)). If the owner says yes, a Switch cell is read as naming the operation whose safe path the row's method holds, and what that path calls — the counterpart, an adapter, or a copy with the weak line replaced — which is what the cell says today. The README of the port map says so in its section 2, with the date. No cell changes.

**Why.** The cells were written to say, row by row, which function is the swap's and what the swap does. Both are still true of the safe path. A cell is the owner's; the lead edits none.

### D-11 — What this record revises, and where

**Decision.** Two tables. The first is the lower pull request's; each row is done there. The second is the upper pull request's: each document takes a dated note at the head of the part that describes the commented line, and is revised whole as the first commit of its own branch.

| Document (the lower pull request) | What it says today | What it says after |
| --- | --- | --- |
| `AGENTS.md` | "Repository facts": the switch line of every row. Invariant 10: the marker and the switch line are the two places a flaw is named. Invariant 12: once its switch line is swapped. "Go in this repository": a switch line is one physical line under the live line. "Repository commands": the swapped copy | The safe path of every row. The marker is the one place in a file the publication keeps. Once the lab runs safe. The switch line's new form ([D-3](#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)). The other mode's command, run, with its day |
| The key's `README.md`, `docs/setup-and-testing.md`, `SECURITY.md` | A commented line under the weak one; a student swaps two lines; the swapped copy | The variable and its two values; the safe path in a file only the key has; the other mode's command |
| The implementation plan | Section 3's rows "Tests", "CI" and "Ground truth"; section 4's "Where a switch line stands and what it calls" and "What a service must show to be done"; section 5's "Both wirings" and "Every row's switch line" | The same rows and headings with both modes, the safe path and this record; the launcher's probe keeps its pair of sites, as safe paths |
| `testing-strategy.md` | Section 2 "The swapped copy"; section 3 "Both wirings"; sections 5, 6, 8 and 9 | Section 2 "The two modes"; both modes; the rule 3 that refuses a switch line; the job of the other mode |
| `security-model.md` | Section 5, how a deliberate flaw is added: the switch line | The safe path, the marker, the test in both modes |
| ADR-015 | The decision bullets on the switch line, the swapped line and a pair at each site; one option considered | A dated amendment of 2026-12-16 under the decision: the switch takes the place of the commented line, by this record. The owner's quoted words stay as they were said |
| `000a-two-repositories` | D-2 to D-7, D-9, D-12 step 4, D-13 rule 3, D-15's rows on the harness's copy and `marks`; part 1's INVARIANT 3; the criteria that name both wirings | Each revised in place, each with an entry of 2026-12-16 in its change log, saying this record is the reason |
| `001-foundation` | Its change log's entries on the pattern and the copy | One entry more, of 2026-12-16 |
| `catalog/catalog.schema.json` | `sites`: the files that hold the entry's pairs | [D-9](#d-9--the-catalogues-sites-name-the-files-that-hold-the-safe-paths) |
| `.zcode/agents/service-builder.md`, `service-reviewer.md` | A builder writes a switch line under the weak line | A builder writes the weak line in the published file and the safe path in a key-only file; the reviewer reads both |
| `.zazz/specifications/README.md` | Its rule: a weakness is not done until its marker, its switch line, its test… | Its safe path; and this record's row |

| Document (the upper pull request) | The note it takes |
| --- | --- |
| `002a-accounts`, `002b-trading`, `002c-notifications`, `002d-gateway` — parts 1 to 5 of each | A dated note: since this record a switch line is the one line of a process's start, and a row's swap is its safe path in a key-only file ([D-5](#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)); the specification is revised whole as the first commit of its own branch |
| `003-integration`, `005-release` — the parts that name both wirings | The same note |
| `.zazz/project/port-map/README.md` section 2 and the four map pages' prose on switch lines (never a cell) | The reading of the Switch column, once the owner answers [OQ-1](05-completion-and-prompt.md#10-open-questions) |
| `.zazz/architecture/repository-layout.md`, `.zazz/project/project.md`, `project-plan.md`, `requirements.md` | The same note, in the place each describes the line |

**Why.** The contract documents and the code are one change: a text fixed in one is read by the other. The other documents describe a mechanism in their own words, each for its own step, and each has a branch of its own on which it is revised against what the steps before delivered — the rule of [the specifications' index](../README.md). A note costs each a paragraph now and leaves the revision to the branch that can test it.

### D-12 — No command that has not been run is documented

**Decision.** The mechanism was proven before a line of this record was written, on a toy service, in both trees; the commands and what they printed are in [§8.2](04-execution-sequence.md#82-the-proof-as-it-ran). Every command the implementation writes into a document runs first, and the day is beside it.

**Why.** The ninth invariant of `AGENTS.md`.

## 5. Agent Implementation Rules

These rules apply throughout the implementation. They are [000a](../000a-two-repositories/02-decisions-and-rules.md#5-agent-implementation-rules)'s, with the changes this record makes.

### Team Integration

Commit and push only to the two branches named in [§3](01-reading-and-scope.md#3-scope). Do not merge; the owner merges, the lower pull request first. Nothing is published to `VCX-go` by this change.

### Command Working Directory

Every Go command with `GOWORK=off`, from the module it names. The commands are those of [AGENTS.md](../../../AGENTS.md#repository-commands), and the one the change adds is written there only after it has run.

### Commit And Push

One coherent green commit a phase, its line in both run logs in the same shell command. No commit is red; the first failing test of a phase is committed green, with what makes it pass.

### Scope Verification

`git diff main --stat` on each head lists only [§3](01-reading-and-scope.md#3-scope)'s paths for that pull request.

### Autonomy Boundaries

Hard constraints: [§3](01-reading-and-scope.md#3-scope)'s scope and review shape, [§2](01-reading-and-scope.md#2-invariants)'s invariants, the texts of [D-1](#d-1--one-variable-read-once-at-the-start-of-each-process) to [D-9](#d-9--the-catalogues-sites-name-the-files-that-hold-the-safe-paths), [§6](03-criteria-and-tests.md#6-acceptance-criteria)'s criteria, and the halt conditions. Adaptive guidance: the skeletons of [part 4](04-execution-sequence.md#8-tdd-entry-point--prescriptive-execution-sequence), helper names, test organisation. A deviation that changes a text, a criterion or the shape is a halt.

### Run Log

The two run logs of the repository, appended to, never rewritten: the commits with their hashes, each command's exit code, each answer of the owner, each deviation.

### Execution Tracking

Local run log only. No tracker is used.

### Lead Agent / Contributor Agent Coordination

One Contributor Agent at a time, on one phase or on two that touch no common file. The lead holds the clone for the checks and integrates; an agent that must edit while the lead checks works in a worktree, which the lead removes when its run ends.

| Phase | Responsible | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| 1 to 3: the variable's package, the patterns and the publication, the harness | Contributor Agent | `internal/labconfig/labmode/`, `internal/launcher/marks/`, `tools/publish/`, `tools/scenario/`, `internal/labtest/` | Each phase's tests green, red first; exit codes in the run log |
| 4 and 5: the four starts and the pattern's key-only files; the job of the other mode | Contributor Agent | The four `cmd/` files, the key-only files of [§3](01-reading-and-scope.md#3-scope), `tests/e2e/`, `.github/workflows/ci.yml` | The other mode's command, exit 0, on a clean clone |
| 6: the catalogue's schema and the count | Contributor Agent, in the run of phases 1 to 5, by the lead's brief of 2026-12-16 | `catalog/catalog.schema.json`, `tools/scenario/` | The fixture tests green, red first; exit codes in the run log |
| 7 and 8: the documents, the checks | The lead | [D-11](#d-11--what-this-record-revises-and-where)'s first table | The three checks of the lead on a clean clone of the head: 0, 0 and 0; a dry run of the publication |

### Independent QA / Verification Agents

One reader on each axis of `pr-review` over the range of each pull request, scoped to fifty tool calls each: the token cost of a reader of the whole branch was measured at thirteen to sixteen millions on 2026-12-16 and is not paid again.

### Halt Conditions

Stop and surface to the owner if any of these occurs:

1. [OQ-1](05-completion-and-prompt.md#10-open-questions) is unanswered when the port map's README is reached.
2. The same automated test fails three iterations in a row.
3. A file outside [§3](01-reading-and-scope.md#3-scope) needs a change, or a scenario table or a port map cell would be made untrue.
4. The publication would have to change a token of a kept line, or a safe path cannot be joined from the start of its process.
5. A published file would have to import a key-only package, or to hold a value only the switch line uses.
6. A weakness, a pin or a catalogue entry would change.
