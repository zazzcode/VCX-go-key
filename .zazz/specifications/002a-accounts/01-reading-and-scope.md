# 002a-accounts, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [The service specification](../../project/services/accounts.md) — all of it: the contract. This specification never restates it.
- Its rows in the port map (`.zazz/project/port-map/accounts.md`) — the file and function of every sink and counterpart.
- [`implementation-plan.md`](../../project/implementation-plan.md) §4 — ownership, order of work, what done means.
- [data architecture](../../architecture/data-architecture.md) §4, §8; [service communication](../../architecture/service-communication.md) §3–7.
- [`security-model.md`](../../architecture/security-model.md) §4–§6; [`testing-strategy.md`](../../architecture/testing-strategy.md) §2; [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md).

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) — §4 (decisions, D-13 the commands) and §13 (what Step 1 changed).
- [`000a-two-repositories`](../000a-two-repositories/README.md) — the switch line ([D-2](../000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is), [D-3](../000a-two-repositories/02-decisions-and-rules.md#d-3--what-the-swapped-line-does), [D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form)), the key-only files ([D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker), [D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)), and both wirings ([D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). This specification carries its part: [D-13](02-decisions-and-rules.md#d-13--the-switch-line-of-each-row).

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size; its bullet on the switch line and the key-only marker |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- Step 1's pattern (`CurrentUser`, `GetUser`) — the shape every new RPC, handler, store method and test copies.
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

Every vulnerable operation has a protected counterpart that receives the identical payload and stays inert; a setting has its hardened value, proven by a test. "This pattern defeats this flaw for identical input" — never "secure in general". In the swapped copy the same request is refused at the weak operation's own route, and the counterpart's own route is tested in both wirings.

### INVARIANT 4 — Safety rails stay

Every listener binds `127.0.0.1`; fake data only; harmless markers (`42`, `zazzles-lab-marker`); no real credentials or files; no telemetry; every outbound request goes through `internal/labnet`, and its record holds only loopback at stop.

### INVARIANT 5 — Services never call each other

The gateway talks to every service. No service module requires another service module, and only the gateway holds generated clients.

### INVARIANT 6 — Names stay neutral

Identifiers, files, packages and RPCs describe the feature, never the flaw. The marker comment on the sink line (`// SQL-003 / CWE-89: …`) and the switch line under the live one are the two places a flaw is named in the key. A scenario ID is written in its switch line and its sink marker only; in a key-only file it may be written anywhere.

### INVARIANT 7 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 8 — A builder writes only what it owns

`accounts`'s builder writes only the paths of §3; everything shared is the lead's, and the shared changes it may make are made by command only. Of what is shared it writes two things and no more: the switch lines of its own rows and the marker of its own key-only files.

### INVARIANT 9 — Metadata is the request

A handler treats incoming gRPC metadata as the caller's, whatever the gateway meant to send; a value in it is trusted only as `internal/rpcauth` verified it.

### INVARIANT 10 — HTTP response sinks are the gateway's

A sink that writes the HTTP response is in the gateway; a scenario kept in a service across that boundary is named as such in its specification.

### INVARIANT 11 — Every weak operation has its switch line, and a key-only file begins with the marker

Each vulnerable operation has its switch line, in the form [`000a-two-repositories`, D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) fixes, where its Switch cell of [the port map](../../project/port-map/accounts.md#2a-switch-lines) says; as committed the weak operation is live, and only that line is a comment. A key-only file begins with the marker ([D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker)).

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR, a sibling of the other three Step 2 PRs. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The service is built and tested alone, so its PR can be reviewed alone: its scenarios, counterparts, safe operations and tests are all inside its module. Sibling PRs share no file; the lead merges the four catalogue fragments in Step 3.

**Review units owned by this specification.**

- The `accounts` PR — every scenario of §6 with its marker, its switch line, its test, its documentation module and its catalogue entry, and the marker on each key-only file; evidence: AC1–AC13 with exit codes, the counts, the regression checks.

### Strict Scope Constraint

Every file modification lives under `accounts/`, `proto/accounts/`, `postman/accounts/`, `docs/vulnerabilities/{access,auth,crypto,deser,fs,gql,grpc,info,mongo,re,res,shared,ssrf,tls}/`, this specification, and `.zazz/ephemeral/`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `accounts/` | New / Modified | Handlers, store (MongoDB), seed, listeners, tests; the switch line of each of the 31 rows ([D-13](02-decisions-and-rules.md#d-13--the-switch-line-of-each-row)) |
| `accounts/internal/api/*_switch.go`, `accounts/internal/tokens/legacy_switch.go` | New (key-only) | The adapters of the switch lines, and the two functions that stand in where the counterpart cannot serve the route ([D-13](02-decisions-and-rules.md#d-13--the-switch-line-of-each-row)) |
| `accounts/test/scenarios/` | New (key-only) | The 31 rows' tests and the helpers only they use |
| `proto/accounts/v1/` | Modified | Every RPC; generated code by command |
| `postman/accounts/` | New | Functional requests, in the functional collection; it is published as it is, so it holds no scenario's request |
| `accounts/go.mod`, `go.sum` | Modified (by command) | The pins of D-9 |
| `docs/vulnerabilities/{access,auth,crypto,deser,fs,gql,grpc,info,mongo,re,res,shared,ssrf,tls}/<ID>.md` | New (key-only) | One documentation module per scenario of §6.1 |
| `.zazz/specifications/002a-accounts/` | Modified | The revision; the change log |
| `.zazz/ephemeral/002a-accounts-catalogue.json` | New (ignored) | Catalogue entries, merged by the lead in Step 3 |

**Key-only files.** A key-only file is a file whose whole reason to exist is an answer ([`000a-two-repositories`, D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker)): here the files of `accounts/test/scenarios/`, the adapters and the two stand-in functions, and the documentation modules. Each begins with the marker as its first line and is removed whole from `VCX-go`. The scenario requests, which Step 3 writes in `postman/accounts/VCX-go.accounts.scenarios.postman_collection.json`, and the catalogue are key-only by their path.

### Out Of Scope

- Money, orders and alerts (the other services); the HTTP response of any route (the gateway's: `whoAmI`'s hash field is sent here, written there); anything that only matters for an application that stays up.
- Everything the lead owns: `internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, CI, `AGENTS.md`; `proto/`'s other directories. Among them the publication (`go tool publish`, planned for Step 1's phase 7) with its check, and the harness's swapped copy of the tree.
- A scenario's Postman request, and its entry in the merged catalogue: Step 3's. `GQL-007`'s second site, in `notifications`: that service's specification.
