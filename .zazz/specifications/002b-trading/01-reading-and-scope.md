# 002b-trading, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [The service specification](../../project/services/trading.md) — all of it: the contract. This specification never restates it.
- Its rows in the port map (`.zazz/project/port-map/trading.md`) — the file and function of every sink and counterpart, and, in its Switch column and [§2a](../../project/port-map/trading.md#2a-switch-lines), every switch line: where it stands and what it calls.
- [`implementation-plan.md`](../../project/implementation-plan.md) §4 — ownership, order of work, what done means.
- [data architecture](../../architecture/data-architecture.md) §4–9; [service communication](../../architecture/service-communication.md) §3–7; [ADR-010](../../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md).
- [`security-model.md`](../../architecture/security-model.md) §4–§6; [`testing-strategy.md`](../../architecture/testing-strategy.md) §2; [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md).

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) — §4 (decisions, D-13 the commands) and §13 (what Step 1 changed).
- [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md) — [D-2](../000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is), [D-3](../000a-two-repositories/02-decisions-and-rules.md#d-3--what-the-swapped-line-does), [D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker) and [D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form): where a switch line is, what the swapped line does, the key-only marker and the line's form. A builder about to write a switch line or to mark a file reads these four and the map's Switch column, and nothing more of it.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- Step 1's pattern (`ListMarkets`) — the shape every new RPC, handler, store method and test copies.
- `internal/labtest` — the harness: start the service alone, the `gateway` and `tool` clients, the restart hook.
- `internal/rpcauth`, `internal/labnet` — the hardened interceptors and the guarded client every counterpart uses.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §4 (Step 2).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — A flaw is never fixed

Never "fix" a vulnerable operation. A test that proves a flaw stopped being exploitable is a regression: restore the flaw, do not weaken the test.

### INVARIANT 2 — A pin is never upgraded

Never upgrade or remove a vulnerable dependency pin. A shared module requires the oldest version any service pins, never a newer one.

### INVARIANT 3 — A counterpart is a scoped claim, on the identical payload

Every vulnerable operation has a protected counterpart that receives the identical payload and stays inert; a setting has its hardened value, proven by a test. "This pattern defeats this flaw for identical input" — never "secure in general".

### INVARIANT 4 — Safety rails stay

Every listener binds `127.0.0.1`; fake data only; harmless markers (`42`, `zazzles-lab-marker`); no real credentials or files; no telemetry; every outbound request goes through `internal/labnet`, and its record holds only loopback at stop.

### INVARIANT 5 — Services never call each other

The gateway talks to every service. No service module requires another service module, and only the gateway holds generated clients.

### INVARIANT 6 — Names stay neutral

Identifiers, files, packages and RPCs describe the feature, never the flaw. The marker comment on the sink line (`// SQL-003 / CWE-89: …`) and the switch line under the live one are the two places a flaw is named in the key.

### INVARIANT 7 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 8 — A builder writes only what it owns

`trading`'s builder writes only the paths of §3; everything shared is the lead's, and the shared changes it may make are made by command only.

### INVARIANT 9 — A `GRPC` counterpart is code that runs

A `GRPC` scenario's counterpart is an interceptor or a server option, never a comment, and its test proves it.

### INVARIANT 10 — A switch line where its cell says, and a marker on every key-only file

Each row but `GRPC-006` has its pair — the live line and the switch line directly under it — in the form fixed in [000a-two-repositories, D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form), where its Switch cell says; `GRPC-006` has none, because nothing wires it to an entry. As committed the weak operation is live: the switch line is the only thing commented out for a row, and the counterpart's code is live in both repositories, compiled, linted and tested. Each file that exists only for the key — a scenario's test, an adapter and its test, a key-only copy of an operation and its test, a write-up — begins with the marker. One test per scenario passes in both wirings, asserting by `labtest.Swapped`. In a file that stays in `VCX-go`, a scenario ID is on its switch line and on its sink line, nowhere else, and a `//lint:ignore` stands over a sink line only.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR, a sibling of the other three Step 2 PRs. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The service is built and tested alone, so its PR can be reviewed alone: its scenarios, counterparts, safe operations and tests are all inside its module. Sibling PRs share no file; the lead merges the four catalogue fragments in Step 3.

**Review units owned by this specification.**

- The `trading` PR — every scenario of §6 with its marker, its switch line where its row has one, its test, documentation module and catalogue entry; evidence: AC1–AC10 with exit codes, the counts, the regression checks, the swapped copy.

### Strict Scope Constraint

Every file modification lives under `trading/`, `proto/trading/`, `postman/trading/`, `docs/vulnerabilities/{access,err,fs,grpc,inject,int,logic,res,sql,tls}/`, this specification, and `.zazz/ephemeral/`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `trading/` | New / Modified | Handlers, store (two pools, GORM), seed, reports, tests; with each vulnerable operation its switch line, where its row has one; the four adapters and the four key-only copies of operations, with their unit tests, in `trading/internal/api/` and `trading/internal/store/`, and the scenario tests in `trading/test/scenarios/`, key-only, each file beginning with the marker (D-14, D-16) |
| `proto/trading/v1/` | Modified | Every RPC including `WatchOrders`; generated code by command. A twin returns its counterpart's response message (D-12) |
| `postman/trading/` | New | Functional requests. The scenario requests are Step 3's |
| `docs/vulnerabilities/{access,err,fs,grpc,inject,int,logic,res,sql,tls}/<ID>.md` | New | One documentation module per scenario of §6.1; key-only: each begins with the marker and names its row's switch line, or says the row has none |
| `.zazz/specifications/002b-trading/` | Modified | The revision; the change log |
| `.zazz/ephemeral/002b-trading-catalogue.json` | New (ignored) | Catalogue entries, merged by the lead in Step 3 |

### Out Of Scope

- Users and sessions (`accounts`), alerts (`notifications`), matching orders against each other, partial fills, anything that only matters for an application that stays up.
- Everything the lead owns: `internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, CI, `AGENTS.md`; `proto/`'s other directories.
- The publication (`go tool publish`, planned in Step 1, phase 7) and the harness's swapped copy (Step 1's and [003-integration](../003-integration/README.md)'s). This branch proves both wirings with a scratch copy that a script makes under `.zazz/ephemeral/` and deletes (AC10d); none of it is committed.
