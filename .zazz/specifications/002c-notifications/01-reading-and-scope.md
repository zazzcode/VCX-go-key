# 002c-notifications, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
- [2. Invariants](#2-invariants)
- [3. Scope](#3-scope)

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [The service specification](../../project/services/notifications.md) — all of it: the contract. This specification never restates it.
- Its rows in the port map (`.zazz/project/port-map/notifications.md`) — the file and function of every sink and counterpart; its §2a — every switch line, its adapter and its key-only files.
- [`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md) — whole, and first after the service specification: the two repositories, what a switch line is, the key-only marker, the publication as planned. It fixes the texts this specification names.
- [`implementation-plan.md`](../../project/implementation-plan.md) §4 — ownership, order of work, what done means.
- [service communication](../../architecture/service-communication.md) §3–7, §10; [data architecture](../../architecture/data-architecture.md) §4, §8.
- [`security-model.md`](../../architecture/security-model.md) §4–§6; [`testing-strategy.md`](../../architecture/testing-strategy.md) §2; [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md).

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) — §4 (decisions, D-13 the commands) and §13 (what Step 1 changed).
- `000a-two-repositories` — when its phase 7 is built, what it says of `go tool publish` and of the check that nothing key-only survives publication.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- Step 1's pattern (`ListAnnouncements`) — the shape every new RPC, handler, store method and test copies.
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

`notifications`'s builder writes only the paths of §3; everything shared is the lead's, and the shared changes it may make are made by command only.

### INVARIANT 9 — A `GRPC` counterpart is code that runs

A `GRPC` scenario's counterpart is an interceptor or a server option, never a comment, and its test proves it.

### INVARIANT 10 — HTTP response sinks are the gateway's

A sink that writes the HTTP response is in the gateway; a scenario kept in a service across that boundary is named as such in its specification.

### INVARIANT 11 — Only the switch line is a comment

The safe counterpart's code is live in both repositories: compiled, linted and tested. Nothing safe is commented out; the one commented-out line of a row is its switch line.

### INVARIANT 12 — Each vulnerable operation has its switch line, and as committed the weak operation is live

Each vulnerable operation has its pair — the live line and the switch line directly under it — in the form [`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md) fixes, where its Switch cell says; and `GQL-007`, a row of the `accounts` page, has a pair at its second site, in this service. `XSS-001`'s second site is in the gateway, and its pair there is [`002d-gateway`](../002d-gateway/02-decisions-and-rules.md#d-15--the-switch-lines-of-the-26-rows)'s to write. As committed, the weak operation is live. One test per scenario passes in both wirings, asserting by the constant `Swapped` of `internal/labtest`. The swapped wiring is proven by the harness, in a copy of the tree built and tested with the build tag `swapped`, never by hand in the key's working tree; a student swaps the two lines in a tree of their own.

### INVARIANT 13 — A key-only file begins with its marker

A scenario's tests, its write-up, its adapter and the catalogue exist only for the key. Each key-only file begins, on its first line, with the marker [`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md) fixes — in a Go file `// key-only: <path>`, the file's own path from the repository root, a blank line after it; in a write-up the same words in an HTML comment. The publication removes them whole, and a check fails the build if any survives.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR, a sibling of the other three Step 2 PRs. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The service is built and tested alone, so its PR can be reviewed alone: its scenarios, counterparts, safe operations and tests are all inside its module. Sibling PRs share no file; the lead merges the four catalogue fragments in Step 3.

**Review units owned by this specification.**

- The `notifications` PR — every scenario of §6 with its marker, its switch line, its test, its documentation module and its catalogue entry, and the marker on each of its key-only files; evidence: AC1–ACn with exit codes, the counts, the regression checks.

### Two Repositories

The owner decided on 2026-12-06 that VCX-go becomes two repositories. How they are made is `000a-two-repositories`'s to say; the owner answered the two readings on 2026-12-06, and everything below that goes beyond the owner's words is the lead's default, awaiting the owner's yes.

- **This deliverable builds in the key, `VCX-go-key`**: everything the plan describes, and for each of the 17 rows its switch line. **`VCX-go` is produced from the key** by a tool that removes five things, later and never by writing less here: `go tool publish` (built on 2026-12-08, in Step 1 phase 7; its commands are written in the key's `AGENTS.md`, its section Repository commands, and in its `docs/setup-and-testing.md`, and none here, the tool being the key's alone) removes the switch lines, the catalogue and the expected findings, the write-ups, the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and requests, and the markers on the sink lines.
- **No safe code is written for the key alone, and none is removed from `VCX-go`.** Every operation of the service specification stays in both repositories, weak and safe alike. The literal reading, which would remove from `VCX-go` the safe operations that are counterparts too — `previewWebhook`, `rotateWebhookSecret`, `alerts` among them, each a feature of the shared UI — is the alternative the owner can still choose.
- **The module path stays `github.com/zazzcode/VCX-go`** in both repositories. Nothing is renamed here.
- **On GitHub the owner decided on 2026-12-06:** the repository was renamed that day, `zazzcode/VCX-go` to `zazzcode/VCX-go-key`, and the key is public by the owner's choice, who may change it. A publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1.

### Strict Scope Constraint

Every file modification lives under `notifications/`, `proto/notifications/`, `postman/notifications/`, `docs/vulnerabilities/{access,crypto,deser,grpc,inject,os,res,shared,ssrf,tls,xss}/`, this specification, and `.zazz/ephemeral/`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `notifications/` | New / Modified | Handlers, store (SQLite), deliveries, sealing, tests; each vulnerable operation's switch line |
| `notifications/internal/api/<operation>_switch.go`, `notifications/internal/server/<setting>_switch.go`, and `_test.go` beside each | New | The adapters of the switch lines and their tests (D-13, D-15); key-only files |
| `notifications/test/scenarios/*_test.go` | New | Every scenario's test; key-only files |
| `notifications/deploy/` | New | `TLS-002`'s fake authority, key and certificate |
| `proto/notifications/v1/` | Modified | Every RPC; generated code by command |
| `postman/notifications/` | New | Functional requests |
| `notifications/go.mod`, `go.sum` | Modified (by command) | `expr-lang/expr` |
| `docs/vulnerabilities/{access,crypto,deser,grpc,inject,os,res,shared,ssrf,tls,xss}/<ID>.md` | New | One documentation module per scenario of §6.1; key-only files |
| `.zazz/specifications/002c-notifications/` | Modified | The revision; the change log |
| `.zazz/ephemeral/002c-notifications-catalogue.json` | New (ignored) | Catalogue entries, merged by the lead in Step 3 |

### Out Of Scope

- A delivery queue, retries beyond `SHARED-003`'s, real email or SMS, writing the announcement page's HTTP response (the gateway's), and with it `XSS-001`'s second site, whose pair is [`002d-gateway`](../002d-gateway/02-decisions-and-rules.md#d-15--the-switch-lines-of-the-26-rows)'s; anything that only matters for an application that stays up.
- Everything the lead owns: `internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, CI, `AGENTS.md`; `proto/`'s other directories.
- The two repositories as such: `go tool publish`, the harness that swaps the switch lines and the check that nothing key-only survives publication (`000a-two-repositories`, Step 1 phase 7 and Step 3); the scenario requests of `postman/` (Step 3's); the creation of `VCX-go` on GitHub (the owner's, on the lead's ask).
