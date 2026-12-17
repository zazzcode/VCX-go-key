# 008-go-native-weaknesses, part 1 — reading and scope

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
- [2. Invariants](#2-invariants)
- [3. Scope And Review Shape](#3-scope-and-review-shape)

## 1. Required Reading For The Implementor

Read these before opening an editor: the common reading, then the row being written or built.

### 1.a This Specification

Read [part 2](02-decisions-and-rules.md) whole: it holds the eight decisions — each of the twelve candidates answered, each proposed row written out — and the rules of the rows' pull request.

### 1.b The Owner's Words, And What They Settle

The owner's words of 2026-12-16, in the console, to two questions the lead put there, as written:

> we are going ot add more examples so staying arounf 60% sefe routes in fine, and we need to make it triickey for the SAST to find the vulnerable code or pattern

between 21:44Z and 21:48Z; and

> this whould be in the hand off as a task to srec a detailed spec of when to do and where to implement, and you can use neon for the spec until the other models credits run out

between 21:48Z and 21:50Z.

**What they settle.** The classes of weakness that are Go's own are added: a detailed specification says when each is added and where it is implemented, and it comes first. The share of safe routes stays about 60%, as the port map has it. A weakness is written so that a static scanner finds its code or pattern hard to find.

**What they do not settle, and this specification does.** Which of the twelve become rows and where each stands; which are shown in the write-up of a weakness that exists; what each costs. The lead's choices are in [part 5](05-completion-and-prompt.md#for-the-owner).

### 1.c Prior Specifications In This Delivery Effort

- `007-form-of-a-weakness` — its D-1 to D-4 and D-9 (the form of a weakness, the safe path, the test in both modes, a setting's two lines), its D-11 (the twelve candidates), its D-13 (a weakness hard for a static scanner), its section 3 (the nine units of Step 2b). Drafted on a sibling branch, `phase-7-specification`, and named by text and not by link until it merges.
- `006-foundation` — its D-1 (the safe line in the shape the weak line will take), its D-2 and D-10 (each setting on the assembled value), and its four schedules: which unit builds each operation this record names. Drafted on a sibling branch, `phase-6-specification`.
- `001a-the-switch` — its D-4 and D-5: where a safe path stands and what it calls. On `main`.
- [The scenario catalogue](../../project/scenario-catalog.md) — section 3 (the families and their rows), section 5 (what is absent on purpose), section 7 (the entry).
- [The port map](../../project/port-map/README.md), its section 2 (how a row is read) and its four pages; [the service specifications](../../project/services/README.md), their sections 4 and 7 and the README's "How operations are counted".
- [ADR-006](../../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md) (the spans), [ADR-008](../../architecture/decisions/ADR-008-owasp-dual-mapping.md) (the two OWASP lines), [ADR-009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md) (a Go-only operation), [ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md) (a sink that writes the response), [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) (the counterpart and the ratio).

### 1.d Standards

This repository has no `standards/` directory: none adopted. Its conventions are in [AGENTS.md](../../../AGENTS.md) and in the architecture pages under `.zazz/architecture/`.

### 1.e Existing Code References

No code file this record names exists on `main` today: the map gives every one of them to Step 2a, and the files a row names as new are named in the row. What exists and is read is the map's page of each service, the scenario table of each service specification and the Go-only lists under `gql/`, which name the two pairs a new operation here is modelled on: `POST /api/v1/alerts/import.gz` beside `POST /api/v1/alerts/import/gzip`, and `POST /api/v1/reports/bundle` beside `POST /api/v1/reports/bundle/checked`.

### 1.f Project Orientation

[AGENTS.md](../../../AGENTS.md) — the fifteen invariants, above all the second, the fourth, the tenth and the fourteenth, and the rule that every commit and every push has its line in the run log.

## 2. Invariants

The fifteen of `AGENTS.md` hold. These are the ones a row of this record touches.

### INVARIANT 1 — The owner's tables are the owner's

No row is written in a scenario table, a map page or the catalogue page before the owner's word on that row, verbatim and dated in the run logs. A row is proposed in the console in the form [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) writes it.

### INVARIANT 2 — No weakness is added here

Nothing is built by this specification or by the rows' pull request. A row's weakness is built in Step 2b, as one commit in the form `007-form-of-a-weakness` fixes, in the unit its service has. `VCX-go` is produced from the key by a tool that removes five things, and a weakness that is not in the key reaches nothing.

### INVARIANT 3 — Every row has a protected counterpart, and the ratio holds

Each proposed row names a counterpart a client can reach, and after all the rows the lab keeps about one and a half safe operations for every weak one ([ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md)). The count is in [D-5](02-decisions-and-rules.md#d-5--what-the-rows-do-to-the-counts).

### INVARIANT 4 — No safe operation turns weak

A row stands beside a weakness that exists today, or on a new operation whose safe twin is built with it. No operation safe today loses that.

### INVARIANT 5 — A new operation is Go only and listed

An operation VCX-nestjs does not have is listed in `gql/go-only-routes.txt` before the gateway first registers it, or schema and route parity fails ([AGENTS.md](../../../AGENTS.md), invariant 14). The list is the lead's. The parity check refuses a line that names a route the gateway does not register, so a line comes in the commit that registers its route, and not before.

### INVARIANT 6 — A weakness is hard for a static scanner to find

Each row names its quiet shape, by the four points of `007-form-of-a-weakness`'s D-13, and its weak line is quiet under `go vet` and `staticcheck` where the sink allows.

### INVARIANT 7 — The rails stay

Every exploit gains `42` or `zazzles-lab-marker` and nothing real: no file outside the lab's own folders, no credential, nothing off the loopback.

## 3. Scope And Review Shape

### Approved Review Shape

Three steps, each with its own review:

1. **This specification**, one branch and one draft pull request: seven files and one row of the index.
2. **The rows**, one branch and one draft pull request, opened after the owner's word on each row: the owner's tables and the pages that count them. About sixteen documents, no code.
3. **Step 2b's units**, as `007-form-of-a-weakness` has them: each row's weakness is one commit in the unit its service has.

**Rationale.** In [the README](README.md), under Decomposition rationale. Rejected: one pull request for the rows and their weaknesses — it would put code before the foundation has built the operations, and the tables would be reviewed with a hundred diffs around them.

**Review units owned by this specification.**

- `phase-8-go-native-weaknesses` — this record.
- `phase-8-the-rows` — [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand)'s rows the owner said yes to, in the four scenario tables, the four map pages and the catalogue's section 3; the Go-only lists; the counts the pages give; one clause in each of `006-foundation` and `007-form-of-a-weakness`.

### Strict Scope Constraint

The rows' pull request changes only the files of [In Scope](#in-scope), and only the rows the owner said yes to. This pull request changes only `.zazz/specifications/008-go-native-weaknesses/` and the index. A need to touch anything else is a halt.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `.zazz/project/services/accounts.md`, `trading.md`, `notifications.md`, `gateway.md` | Modified | Their scenario tables gain the rows said yes, at the end of the row's family |
| `.zazz/project/port-map/accounts.md`, `trading.md`, `notifications.md`, `gateway.md`, `README.md` | Modified | Each row's line; in each page's section 1, the files a new row names; the README's counts |
| `.zazz/project/scenario-catalog.md`, `.zazz/project/services/README.md` | Modified | Section 3's rows, its family headings and its count of those new in Go; the counts of operations |
| `002a-accounts`, `002b-trading`, `002c-notifications`, `002d-gateway` — part 3 of each | Modified | The link to the service specification's heading of scenarios, whose number the new rows change; one anchor in each |
| `.zazz/specifications/README.md` | Modified | This record's row, its status when the rows are written |

### Out Of Scope

- Any weakness's code, its test, its write-up and its catalogue entry: Step 2b, one commit a row.
- The clauses in `006-foundation` and `007-form-of-a-weakness` that the rows ask for: each on its own branch, in a commit of the lead's, for those records are not on `main`.
- `gql/go-only-routes.txt`: its four lines come with the commits of Step 2a that register the routes, for the parity check refuses a line that names a route the gateway does not register.
- `catalog/catalog.json` and `tests/expected-*.json`: written by command in Step 3, as every row's are.
- A row the owner did not say yes to; any cell of a row that exists.
- A class of weakness the twelve do not name.
- The publications of `VCX-go`.
