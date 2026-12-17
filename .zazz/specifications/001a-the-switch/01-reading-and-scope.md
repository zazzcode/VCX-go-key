# 001a-the-switch, part 1 — reading and scope

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
- [2. Invariants](#2-invariants)
- [3. Scope](#3-scope)

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repository.

### 1.a This Specification

Read this specification end to end first: [part 2](02-decisions-and-rules.md) fixes the texts a builder and the tool share.

### 1.b The Owner's Words, And What They Settle

The owner's words of 2026-12-16, from 15:30Z to 16:05Z, in chat, as they ended the session that had merged Step 1. They are the contract of everything that follows; where a document says otherwise, the document is revised, not the words.

> for the -key repo I'm good with the not vulnerable (safe) route being the default.

> instead of using comments … turn on and off 'it's vulnerable', 'it's safe' using a feature flag or ENV VAR, not per route, but either the key is vulnerable or the key app is safe when running.

> with no clues or answers in the code, so only the vulnerable code for the unsafe route is in that repo

> we want the test to make sure an agent can read the code and see what is safe and vulnerable

> this is an intentionally vulnerable app and we do not want to fix vulnerabilities

Asked whether, where two paths differ by one line, that line alone should be switched or the whole safe path, the owner agreed to both: the line where one line makes the difference, the whole path where the two differ more.

On 2026-12-17, at 00:59:17Z, in the console, the owner wrote:

> I thin the switch should be vuln by default

and, the second line of the same message:

> VCX-go I believe has no vulns implemented - is that correct... we wnated VCX-go to not have the answers and provide the behavior when the key is set to vulnerable

The first of the two takes the place of the owner's first words above, of 2026-12-16.

**What they settle.** The key runs vulnerable unless it is told safe — by the owner's word of 2026-12-17, in the place of their word of 2026-12-16. The switch is one variable for the whole application, read when the lab starts. `VCX-go` is plain code: what a reader sees there is the code that runs. A weakness is the product and is never changed into safe code in `VCX-go`.

**What they do not settle, and this record does.** The name of the variable and its values; where in a process the safe paths are joined; how a line can be switched when no line is commented; what the publication does with the old commented line; and how both modes are proven without a copy of the tree. Each is a decision of [part 2](02-decisions-and-rules.md#4-decisions), and what is no more than the lead's choice is put to the owner in [part 5](05-completion-and-prompt.md#for-the-owner).

### 1.c Prior Specifications In This Delivery Effort

- [000a-two-repositories](../000a-two-repositories/README.md) — [D-2 to D-7](../000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is) (where a switch line is, what the swapped line does, the exact form, the swapped copy), [D-9](../000a-two-repositories/02-decisions-and-rules.md#d-9--invariant-12-keeps-its-meaning), [D-12](../000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step), [D-13](../000a-two-repositories/02-decisions-and-rules.md#d-13--the-check), [D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) and [D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs). This record revises each where [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where) says; the rest of 000a stands.
- [001-foundation](../001-foundation/README.md) — [part 4](../001-foundation/04-execution-sequence.md#8-tdd-entry-point--prescriptive-execution-sequence), step 7.6 of its sequence (the pattern switch line of Step 1's second half), and its change log's entries on the pattern and the copy.
- [The implementation plan](../../project/implementation-plan.md#4-step-2--the-services-in-parallel) — section 4, "Two halves, by the owner's word of 2026-12-16", which asks for the mechanism of the switch to be settled in a decision record of its own: this one.

### 1.d Standards

This repository has no `standards/` directory: none adopted. Its conventions are in [AGENTS.md](../../../AGENTS.md) and in the architecture pages under `.zazz/architecture/`.

### 1.e Existing Code References

- `accounts/cmd/accounts/main.go`, `trading/cmd/trading/main.go`, `notifications/cmd/notifications/main.go`, `gateway/cmd/gateway/main.go` — the start of each process: the function that reads the settings and assembles what the process runs with. Each gains its switch line.
- `accounts/internal/server/server.go` — `server.Options`: the handlers are registered through an interface (`Accounts accountsv1.AccountsServer`). That is where a safe path is put in the handlers' place.
- `accounts/internal/api/users.go` line 30, `trading/internal/api/markets.go` line 20, `notifications/internal/api/announcements.go` line 23 — Step 1's pattern switch line: a comment whose statement is the same safe call as the line above it. Each is replaced by [the pattern's key-only file](04-execution-sequence.md#skeleton-a-services-key-only-file).
- `internal/launcher/marks/marks.go` — the patterns of the key, read once by the publication, the ground-truth check and the harness. `IsSwitch` changes.
- `tools/publish/`, `tools/scenario/switches.go`, `internal/labtest/swapped*.go` — the publication and its check, the count of the ground truth, the harness's copy.
- `internal/labconfig/config.go` — `Environ`, the process's environment by name: the variable is read from there.
- [The proof](04-execution-sequence.md#82-the-proof-as-it-ran) — a toy service built the way this record says, in both trees, with every command and what it printed.

### 1.f Project Orientation

[AGENTS.md](../../../AGENTS.md) — the fifteen invariants, the rules of Go in this repository, "Repository commands", and the rule that every commit and every push has its line in the run log.

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the pull request's body.

### INVARIANT 1 — No weakness is added, and none is changed

The application built today has none. The catalogue stays at its three retired entries; `go tool scenario check` and `go tool audit check` stay green; no pin is touched. The pattern's two paths are one safe call, before and after.

### INVARIANT 2 — No scenario table, port map cell or catalogue ID is edited

The owner's tables are the owner's. A change that would make a cell untrue is a question to the owner, never an edit ([OQ-1](05-completion-and-prompt.md#10-open-questions)).

### INVARIANT 3 — `VCX-go` holds no line that mentions a choice

No name, no comment and no setting of the published tree says that an operation has another path or that the lab has a mode. This is the owner's word of 2026-12-16 — "no clues or answers in the code" — and the measure is [AC7](03-criteria-and-tests.md#61-this-stack).

### INVARIANT 4 — The publication removes, and never rewrites a line of code

It drops files, paths and whole lines, strips the sink marker from a line, formats, and runs the commands it runs today. It changes no other token of a kept line.

### INVARIANT 5 — Both paths are code that always compiles, is linted and is tested

Nothing safe is commented out, and nothing is built only under a tag. `gofmt`, `go vet` and `staticcheck` are clean in the key, where both paths are present.

### INVARIANT 6 — Nothing changes on GitHub, and no command is documented that has not been run

The lead merges nothing and publishes nothing. Every command this record names was run, and the day is beside it.

## 3. Scope

### Approved Review Shape

A stack of two pull requests, one deep, made after the greenlight on the branches named below. The lower is reviewed while the upper is built; if a finding rebases the lower, it rebases one branch. If implementation shows the shape is wrong, stop for the owner's sign-off, update this section in place and record it in [part 6](06-change-log.md).

**Rationale.** In [the README](README.md), under Decomposition rationale.

**Review units owned by this specification.**

- `phase-1a-the-switch-code` — the code: the variable's package, the switch line in the four processes, the pattern's key-only files, the patterns, the publication and its check, the ground truth's count, the harness without its copy, the job of the other mode; this record, corrected against what was built; and the documents that are the contract: `AGENTS.md`, the key's `README.md`, the plan, the testing strategy, the security model, ADR-015, 000a, 001's record, the agent definitions and the catalogue's schema. About sixty files, and the body of its pull request says why ([the README](README.md), under Decomposition rationale). The record's own branch, `phase-1a-the-switch`, was deleted when #12 merged on 2026-12-16.
- `phase-1a-the-switch-documents`, on the lower — a dated note at the head of each other document that describes the commented line, saying what a switch line is since this record and that the document is revised whole as the first commit of its own branch. The fifteen documents of [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table, a note at the head of each part that describes the line; no code.

### Strict Scope Constraint

Every file the lower pull request changes is in the table below or under `.zazz/specifications/001a-the-switch/`; every file the upper changes is a document named in [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table. A need to touch anything else is a halt.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `internal/labconfig/labmode/` | New, key-only | The variable's name and its reading ([D-1](02-decisions-and-rules.md#d-1--one-variable-read-once-at-the-start-of-each-process)) |
| `accounts/cmd/accounts/main.go`, `trading/cmd/trading/main.go`, `notifications/cmd/notifications/main.go`, `gateway/cmd/gateway/main.go` | Modified | Each start names what it assembles and gains its one switch line ([D-3](02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)) |
| `accounts/internal/api/safe_paths.go`, `trading/internal/api/safe_paths.go`, `notifications/internal/api/safe_paths.go`, `gateway/server/safe_paths.go`, and a test of each | New, key-only | The pattern's safe paths: the key-only handlers of a package, and the function the switch line names ([D-4](02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names)) |
| `accounts/internal/api/users.go`, `trading/internal/api/markets.go`, `notifications/internal/api/announcements.go` | Modified | Step 1's pattern comment goes; the live line above it stays as it is |
| `internal/launcher/marks/` | Modified | `IsSwitch` reads the live line; the files that hold one are named there ([D-3](02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)) |
| `tools/publish/`, `tools/scenario/` | Modified; `tools/publish/switch_test.go` and `tools/scenario/switches_test.go` new, key-only | The line the publication drops, the rule that refuses one, the count of the ground truth ([D-7](02-decisions-and-rules.md#d-7--what-the-publication-removes-and-what-its-check-proves), [D-9](02-decisions-and-rules.md#d-9--the-catalogues-sites-name-the-files-that-hold-the-safe-paths)) |
| `internal/labtest/swapped.go`, `swapped_tag.go`, `swapped_copy.go`, `swapped_copy_test.go`, `swapped_test.go` | Deleted | The copy, the tag and the constant go ([D-6](02-decisions-and-rules.md#d-6--both-modes-are-proven-by-two-runs)) |
| `internal/labtest/both_modes_test.go` | New, key-only | One test runs every suite with the variable set, in the list the deleted test kept; no helper starts a process for it, for the suite's own start ends the test when the lab does not start ([D-6](02-decisions-and-rules.md#d-6--both-modes-are-proven-by-two-runs)) |
| `tests/e2e/` | New file, key-only | The lab started in each mode; the line each process writes |
| `.github/workflows/ci.yml` | Modified | The job `swapped-copy` becomes `safe-mode`, "The lab safe: every suite again", running phase 3's command: in phase 3, where the command is, and not in phase 5 as this record first wrote |
| `catalog/catalog.schema.json` | Modified | What `sites` names |
| `AGENTS.md`, `README.md`, `SECURITY.md`, `docs/setup-and-testing.md`, `.zcode/agents/` | Modified | The contract documents, as [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s first table says |
| `.zazz/project/implementation-plan.md`, `.zazz/architecture/testing-strategy.md`, `.zazz/architecture/security-model.md`, ADR-015, `.zazz/specifications/000a-two-repositories/`, `.zazz/specifications/001-foundation/06-change-log.md`, `.zazz/specifications/README.md` | Modified | The same |

### Out Of Scope

- Any weakness, any scenario, any catalogue entry, any pin. Step 2b writes them, in the form that the specification of a weakness (`007-form-of-a-weakness`, drafted beside this record) fixes on this one.
- Any operation's behaviour: the three services and the gateway answer what they answer today.
- The lab's start, `tools/start/`: it gains its switch line in Step 3, with the second site of `TLS-003` ([AC14](03-criteria-and-tests.md#62-carried-into-later-steps)).
- The cells of the port map and every scenario table.
- The documents of the upper pull request beyond the dated note each takes.
- Anything on GitHub.
