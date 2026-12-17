# 002d-gateway, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
  - [1.a This Specification](#1a-this-specification)
  - [1.b Feature / Milestone Context](#1b-feature--milestone-context)
  - [1.c Prior Specifications In This Delivery Effort](#1c-prior-specifications-in-this-delivery-effort)
  - [1.d Standards](#1d-standards)
  - [1.e Existing Code References](#1e-existing-code-references)
  - [1.f Project Orientation](#1f-project-orientation)
- [2. Invariants](#2-invariants)
- [3. Scope](#3-scope)
  - [Approved Review Shape](#approved-review-shape)
  - [Strict Scope Constraint](#strict-scope-constraint)
  - [In Scope](#in-scope)
  - [Two Repositories](#two-repositories)
  - [Out Of Scope](#out-of-scope)

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [The service specification](../../project/services/gateway.md) — all of it: the contract. This specification never restates it.
- Its rows in the port map (`.zazz/project/port-map/gateway.md`) — the file and function of every sink and counterpart; its [§2a](../../project/port-map/gateway.md#2a-switch-lines): every switch line, its adapter and its key-only files.
- [`000a-two-repositories`](../000a-two-repositories/README.md) — its D-2, D-3, D-5, D-6 and D-15: where a switch line is, what its statement does, the key-only marker and which files exist only for the key. It fixes the texts this specification only names.
- [`implementation-plan.md`](../../project/implementation-plan.md) §4 — ownership, order of work, what done means.
- [API design](../../architecture/api-design.md), all; [service communication](../../architecture/service-communication.md) §2, §8, §9; [ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md), [ADR-014](../../architecture/decisions/ADR-014-one-http-idiom.md); the three other service specifications §4–5, for the RPC behind every operation.
- [`security-model.md`](../../architecture/security-model.md) §4–§6; [`testing-strategy.md`](../../architecture/testing-strategy.md) §2; [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md).

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) — §4 (decisions, D-13 the commands) and §13 (what Step 1 changed).
- The three sibling Step 2 specifications ([002a](../../specifications/002a-accounts/README.md), [002b](../../specifications/002b-trading/README.md), [002c](../../specifications/002c-notifications/README.md)) — §4, for what each service builds that the gateway calls.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- Step 1's pattern (the health route, the cross-service query, the stubbed resolvers and routes) — the shape every new RPC, handler, store method and test copies.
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

`gateway`'s builder writes only the paths of §3; everything shared is the lead's, and the shared changes it may make are made by command only.

### INVARIANT 9 — Metadata is the request

A handler treats incoming gRPC metadata as the caller's, whatever the gateway meant to send; a value in it is trusted only as `internal/rpcauth` verified it.

### INVARIANT 10 — HTTP response sinks are the gateway's

A sink that writes the HTTP response is in the gateway; a scenario kept in a service across that boundary is named as such in its specification.

### INVARIANT 11 — Go-only operations are listed

An operation VCX-nestjs does not have is listed in `gql/go-only.graphql` or `gql/go-only-routes.txt`, or schema and route parity fail.

### INVARIANT 12 — Only the switch line is a comment; as committed, the weak operation is live

Each vulnerable operation has its switch line — a pair at each site of its sink — in the form [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) fixes, where its Switch cell says: directly under the live line it swaps with. The counterpart's code is live in both repositories — compiled, linted and tested on every change — and nothing safe is commented out. A file that exists only for the key begins with the marker.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR, a sibling of the other three Step 2 PRs. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The service is built and tested alone, so its PR can be reviewed alone: its scenarios, counterparts, safe operations and tests are all inside its module. Sibling PRs share no file; the lead merges the four catalogue fragments in Step 3.

**Review units owned by this specification.**

- The `gateway` PR — every scenario of §6 with its marker, a pair of lines at each site of its sink, its test, its documentation module and its catalogue entry, the marker on each of its key-only files, and the pair of `XSS-001`'s second site, in `announcementHTML`; evidence: AC1–ACn with exit codes, the counts, the regression checks.

### Strict Scope Constraint

Every file modification lives under `gateway/`, `postman/gateway/`, `docs/vulnerabilities/{access,config,cookie,err,gql,grpc,info,redir,res,shared,tls,xss}/`, this specification, and `.zazz/ephemeral/`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `gateway/` | New / Modified | Resolvers, REST handlers, helpers, clients, templates, tests; the switch line of each of its 26 rows, each under the live line it swaps with, and the pair of `XSS-001`'s second site, in `rest/announcement_html.go` |
| `gateway/graph/who_am_i_switch.go`; `gateway/rest/document_file_view_switch.go`, `remember_switch.go`, `revoke_sessions_switch.go`, `summary_switch.go`; `gateway/clients/graph_call_switch.go`, `rest_call_switch.go`; each with its `_test.go` | New | The two adapters and the five key-only copies that switch lines call, where the counterpart cannot serve the route directly (D-12, D-15); key-only files |
| `gateway/test/scenarios/*_test.go` | New | The test of each row (§6.1); key-only files |
| `gateway/graph/generated/` | Modified (by command) | gqlgen output |
| `postman/gateway/` | New | Functional requests for its own endpoints, in the collection the publication keeps as it is; the scenario requests are Step 3's, in a collection of their own |
| `docs/vulnerabilities/{access,config,cookie,err,gql,grpc,info,redir,res,shared,tls,xss}/<ID>.md` | New | One documentation module per scenario of §6.1; key-only files |
| `.zazz/specifications/002d-gateway/` | Modified | The revision; the change log |
| `.zazz/ephemeral/002d-gateway-catalogue.json` | New (ignored) | Catalogue entries, merged by the lead in Step 3 |

### Two Repositories

The owner decided on 2026-12-06 that VCX-go becomes two repositories. How they are made is [`000a-two-repositories`](../000a-two-repositories/README.md)'s to say; the owner answered the two readings on 2026-12-06, and everything below that goes beyond the owner's words is the lead's default, awaiting the owner's yes.

- **This deliverable builds in the key, `VCX-go-key`**: everything the plan describes, and for each of its 26 rows its switch line. **`VCX-go` is produced from the key**, later and by a tool, never by writing less here: `go tool publish` (built on 2026-12-08, in Step 1's phase 7; its commands are written in the key's `AGENTS.md`, its section Repository commands, and in its `docs/setup-and-testing.md`, and none here, the tool being the key's alone) removes the switch lines, the catalogue and the expected findings, the write-ups, the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and requests, and the markers on the sink lines.
- **No safe code is written for the key alone, and none is removed from `VCX-go`.** Every operation of the service specification stays in both repositories, weak and safe alike: `signIn`, `me`, `placeOrder`, `status` and the other counterparts are features of the shared UI as much as answers. The literal reading, which would remove from `VCX-go` the safe operations that are counterparts too, would leave no normal sign-in, end API parity with VCX-nestjs (G1, SC12) and break the shared UI. It is the alternative the owner can still choose.
- **The module path stays `github.com/zazzcode/VCX-go`** in both repositories. Nothing is renamed here.
- **On GitHub the owner decided on 2026-12-06:** the repository was renamed that day, `zazzcode/VCX-go` to `zazzcode/VCX-go-key`, and the key is public by the owner's choice, who may change it. A publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1.

### Out Of Scope

- Verifying tokens (the services do), any service's store, a cache, persisted queries, subscriptions, anything that only matters for an application that stays up.
- The two repositories as such: `go tool publish`, the harness that makes the copy of the tree with every switch line swapped, and the check that nothing key-only survives the publication ([`000a-two-repositories`](../000a-two-repositories/README.md); Step 1's phase 7 and Step 3); the creation of `VCX-go` on GitHub (the owner's, on the lead's ask).
- The proof of both wirings. The copy with every switch line swapped is built by the key's CI job from Step 1's phase 7 and tested with the whole suite in Step 3 ([`003-integration`](../../specifications/003-integration/README.md)); this deliverable keeps each of its functions buildable in both wirings (D-11) and reads that job's result (AC13).
- The switch lines of the rows sunk in `accounts`, `trading` and `notifications`. They stand in those services' own handlers, and their builders write them, in the same commit as each row. The 26 rows sunk here are this builder's, whoever counts them: `GQL-005`, `ACCESS-011`, `COOKIE-001` and `RES-004` are counted in `accounts` and are this deliverable's. `XSS-001` is counted in `notifications` and its sink is in both modules: its first pair, its test and its write-up are [`002c`](../002c-notifications/02-decisions-and-rules.md#d-15--the-17-switch-lines)'s, and its second site, where `announcementHTML` writes the page bytes as `text/html`, is here, so that pair is this deliverable's (D-15). A switch line of one of this deliverable's rows that seems to need a line in a service or in a shared file is a halt (§5).
- Everything the lead owns: `internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, CI, `AGENTS.md`; `proto/` (built against the services' pushed protos); `gql/schema.graphql` is the parity contract and changes only with the lead.
