# 007-form-of-a-weakness, part 1 — reading and scope

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
- [2. Invariants](#2-invariants)
- [3. Scope And Review Shape](#3-scope-and-review-shape)

## 1. Required Reading For The Implementor

Read these before opening an editor: the common reading, then the row being built.

### 1.a This Specification

Read [part 2](02-decisions-and-rules.md) and [part 4](04-execution-sequence.md) whole: the first settles what a commit holds, the second the order it is made in.

### 1.b The Owner's Words, And What They Settle

The owner's words of 2026-12-16, in chat, as they ended the session that had merged Step 1:

> user documentation with an answer key for each vulnerability, pointing at the files, with code snippets of the fix, unless it's a big refactor, in which case just reference the changed files

> with no clues or answers in the code, so only the vulnerable code for the unsafe route is in that repo

> there should also be routes and resolvers that are safe in both repos … about 30% of all routes should be safe in both cases, so NOT all ingress result in a vuln.

> this is an intentionally vulnerable app and we do not want to fix vulnerabilities

And asked whether, where two paths differ by one line, that line alone should be switched or the whole safe path, the owner agreed to both: the line where one line makes the difference, the whole path where the two differ more.

The owner's words of the same day in the console, to two questions the lead put there, as written:

> we are going ot add more examples so staying arounf 60% sefe routes in fine, and we need to make it triickey for the SAST to find the vulnerable code or pattern

between 21:44Z and 21:48Z, to the question whether the share of safe routes is 30% or 60%; and

> this whould be in the hand off as a task to srec a detailed spec of when to do and where to implement, and you can use neon for the spec until the other models credits run out

between 21:48Z and 21:50Z, to the question whether weaknesses of Go's own kind are added.

**What they settle.** Every weakness has a write-up that points at the files and shows the fix, unless the fix is a big refactor. `VCX-go` holds the vulnerable code and no answer. Some operations are safe for good. A weakness is never made safe in the weak application. The share of safe routes stays about 60%, as the port map has it. A weakness is written so that a static scanner finds its vulnerable code or pattern hard to find ([D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find)). The weaknesses that are Go's own kind are added, each where a detailed specification says, and that specification comes first ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first)).

**What they do not settle, and this specification does.** What a commit holds; where the safe code goes when the weak line takes its place; how a test proves both modes; what the write-up's sections are and in what order; what a big refactor is; how the scenarios are grouped for review. The lead's choices are in [part 5](05-completion-and-prompt.md#for-the-owner).

### 1.c Prior Specifications In This Delivery Effort

- `001a-the-switch` — its decisions D-2 to D-9, on `main` since its merge on 2026-12-16 and named by text, not by link, for this branch was cut before that merge: the vulnerable path is the code the application is built on; the safe path is in a key-only file; the switch line; both modes by two runs; what the publication removes; where an ID is written; what the catalogue's `sites` name.
- `006-foundation` — its D-1 and D-2: every operation built as its safe path, every setting at its hardened value. This step is their undoing, one line at a time, on purpose.
- [The implementation plan](../../project/implementation-plan.md#4-step-2--the-services-in-parallel) — section 4, "Step 2b, the weaknesses", and "Order of work inside a service", its fourth and fifth items.
- [The scenario catalogue](../../project/scenario-catalog.md) — section 7, the catalogue entry; section 5, what is absent on purpose.
- [The security model](../../architecture/security-model.md#5-how-a-deliberate-flaw-is-added) — how a deliberate flaw is added; [the testing strategy](../../architecture/testing-strategy.md), its section 3.
- **The row being built**: its line of the scenario table of its [service specification](../../project/services/README.md), and its row of [the port map](../../project/port-map/README.md) — the Sink cell for the file and the function, the Counterparts cell for what defeats it, the Switch cell for what the safe path calls.
- The service's deliverable specification as Step 0 wrote it — [002a](../002a-accounts/README.md), [002b](../002b-trading/README.md), [002c](../002c-notifications/README.md), [002d](../002d-gateway/README.md) — revised as the first commit of this step's branch for that service, against what Step 2a delivered.
- **`VCX-nestjs-key`**, the first lab's key repository, read only: how the same weakness is exploited and written up there.

### 1.d Standards

This repository has no `standards/` directory: none adopted. Its conventions are in [AGENTS.md](../../../AGENTS.md) and in the architecture pages under `.zazz/architecture/`.

### 1.e Existing Code References

- The safe path of the operation being made weak: the code Step 2a wrote, where the port map puts it. It is what moves, and it is the fix the write-up shows.
- The key-only file of the package — the type that embeds the handlers and the function the switch line names — as `001a-the-switch` builds it in each process.
- `catalog/catalog.schema.json` and `tools/scenario/` — the fields of an entry and the check that reads them.
- `docs/vulnerabilities/` — the write-ups' folder; [the skeleton of part 4](04-execution-sequence.md#skeleton-the-write-up) is the first page's shape.

### 1.f Project Orientation

[AGENTS.md](../../../AGENTS.md) — the fifteen invariants, above all the first and the tenth, and the rule that every commit and every push has its line in the run log.

## 2. Invariants

The fifteen of `AGENTS.md` all hold. These are the ones a builder of a weakness touches with every commit.

### INVARIANT 1 — Never "fix" a vulnerable operation

A test that proves a flaw stopped being exploitable, in the vulnerable mode, is a regression: the flaw is restored and the test is not weakened. A commit of this step adds a weakness and never removes one.

### INVARIANT 2 — The owner's tables are not edited

A scenario is built as its row says. A row that cannot be built as written is a question to the owner, through the lead; the builder edits no cell.

### INVARIANT 3 — Names in code stay neutral

In a file the publication keeps, the ID of a scenario is written in two places only: the sink line's marker and the `//lint:ignore` over it. Nothing is renamed for a weakness; the weak operation is called what the API calls it.

### INVARIANT 4 — One scenario, one commit

The marker, the safe path, the test, the write-up and the catalogue entry of a scenario are in one commit. No commit holds half a scenario, and none holds two.

### INVARIANT 5 — The honest use does not change

The functional tests of `VCX-go` are not touched by a scenario's commit and stay green in both modes. A weakness that changes what an honest request gets back is not the row's weakness: stop.

### INVARIANT 6 — Every outbound request goes through `internal/labnet`, and the rails stay

A weakness may send a request to a URL a user chose; it may not leave the loopback, use a real credential or file, or send telemetry. The harmless markers are `42` and `zazzles-lab-marker`.

### INVARIANT 7 — The flaw is load-bearing

For one scenario a family, the lead removes the flaw in a scratch change and the exploit test fails in the vulnerable mode; the scratch change is discarded ([D-8](02-decisions-and-rules.md#d-8--the-flaw-is-load-bearing)).

## 3. Scope And Review Shape

### Approved Review Shape

Nine units, in this order, after `006-foundation` is merged and `001a-the-switch` with it. Each is one branch and one pull request; each commit is one scenario; a unit is begun when the one before it is in review.

| # | Branch | What it holds | Scenarios |
| --- | --- | --- | --- |
| 1 | `phase-7a-accounts-1` | `accounts`: the first twelve rows of its scenario table | 12 |
| 2 | `phase-7b-accounts-2` | `accounts`: the next eleven | 11 |
| 3 | `phase-7c-accounts-3` | `accounts`: the last nine | 9 |
| 4 | `phase-7d-trading-1` | `trading`: the first fourteen of its thirty-one | 14 |
| 5 | `phase-7e-trading-2` | `trading`: the last seventeen | 17 |
| 6 | `phase-7f-notifications-1` | `notifications`: the first ten of its eighteen | 10 |
| 7 | `phase-7g-notifications-2` | `notifications`: the last eight | 8 |
| 8 | `phase-7h-gateway-1` | `gateway`: the first fourteen of its twenty-eight | 14 |
| 9 | `phase-7i-gateway-2` | `gateway`: the last fourteen | 14 |

The scenario table of each service specification orders its rows by family. Where its order puts the end of a family a row or two from a group's end, the group takes the family whole and the count moves by that much: a builder builds the rows its branch is named for, and the lead names them in the brief.

**Before any row is added**, the classes of weakness that are Go's own go to the owner by a detailed specification, and no row is written in a table before the owner's yes to it ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first)). The share of safe routes is settled at about 60%, so no operation becomes weak to make a count. None of it blocks the 101 rows: they are built as they stand, and a row the owner adds is built after, in the same form. On 2026-12-17 eight rows were added by `008-go-native-weaknesses`, by the owner's word to do the lead's recommendation: each stands beside a row of its service, and the counts above are with them. Trading's second unit holds seventeen, two over the about fifteen, and stays one unit, for a tenth would cost a run of the three checks, two readers and a pull request of its own.

**Rationale.** In [the README](README.md), under Decomposition rationale.

### Strict Scope Constraint

A scenario's commit changes only what [D-1](02-decisions-and-rules.md#d-1--one-scenario-one-commit-holding-six-things) lists, inside the service's module, its documentation folder and its catalogue fragment. A need to touch `internal/`, `gql/`, `catalog/`, `tests/expected-*.json`, another service or the port map is a halt.

### Out Of Scope

- The exploit requests of the Postman collections and the first lab's collection: Step 3.
- The end-to-end tests of the scenarios and the filling of each entry's `e2e`: Step 3, by [D-12](02-decisions-and-rules.md#d-12--the-exploit-request-and-the-end-to-end-test-are-step-3s).
- The pins: Step 4.
- The publication of `VCX-go`: the owner's word.
- Any row the owner has not said yes to.
