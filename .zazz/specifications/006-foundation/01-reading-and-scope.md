# 006-foundation, part 1 — reading and scope

## Contents

- [1. Required Reading For The Implementor](#1-required-reading-for-the-implementor)
- [2. Invariants](#2-invariants)
- [3. Scope And Review Shape](#3-scope-and-review-shape)

## 1. Required Reading For The Implementor

Read these before opening an editor: the common reading, then the schedule of the unit being built and nothing of the other three.

### 1.a This Specification

Read [part 2](02-decisions-and-rules.md) whole and the schedule of the unit, end to end.

### 1.b The Owner's Words, And What They Settle

The owner's words of 2026-12-16, in chat, as they ended the session that had merged Step 1:

> finish this (not vulnerable foundation), which should include tests and Postman collections to call the gateway services

> `VCX-nestjs` is our example: we want the gateway API to be the same GraphQL, and the other services just need to satisfy that outward-facing API.

> there should also be routes and resolvers that are safe in both repos … about 30% of all routes should be safe in both cases, so NOT all ingress result in a vuln.

> this is an intentionally vulnerable app and we do not want to fix vulnerabilities

**What they settle.** The foundation comes before any weakness, and it is finished with its tests and its collections. The API is VCX-nestjs's: the same schema and the same routes, checked by the parity tool; how the services divide the work behind the gateway is this lab's own, within the star. Some operations stay safe for good. A weakness is never written into a safe operation's place by mistake, and none is written in this step at all.

**What they do not settle, and this specification does.** How the work is split into review units; what an operation that will carry a scenario does in the meantime; what is taken from the specifications of Step 2 as first written; and which requests the collections hold. The lead's choices are in [part 7](07-completion-and-prompt.md#for-the-owner).

### 1.c Prior Specifications In This Delivery Effort

- [The implementation plan](../../project/implementation-plan.md#4-step-2--the-services-in-parallel) — section 4, "Step 2a, the not-vulnerable foundation": its five bullets are this deliverable's definition of done.
- `001a-the-switch` — its decisions D-2 to D-5, merged on 2026-12-16 and read on `main`: why an operation is built as its safe path now. It is named by text and not by link, for this branch was cut before that merge.
- The service specification of the unit's module — [`.zazz/project/services/`](../../project/services/README.md): its sections 1 to 6 and its sections 8 to 10. Its section 7, the scenario table, is not read in this step: it is the owner's table and it is Step 2b's contract.
- [The port map](../../project/port-map/README.md) of the unit's module — the file and the function of every operation, safe and vulnerable alike. It is read for where code goes, never for what a weakness is.
- The deliverable specification of the module as Step 0 wrote it — [002a](../002a-accounts/README.md), [002b](../002b-trading/README.md), [002c](../002c-notifications/README.md), [002d](../002d-gateway/README.md) — only as [D-6](02-decisions-and-rules.md#d-6--what-step-2a-takes-from-002a-to-002d-and-what-it-leaves) says.
- **`VCX-nestjs-key`**, the first lab's key repository, read only: what an operation does is what it does there. No file of it is changed, and none of its folders is entered beyond reading.

### 1.d Standards

This repository has no `standards/` directory: none adopted. Its conventions are in [AGENTS.md](../../../AGENTS.md) and in the architecture pages under `.zazz/architecture/`: [api-design.md](../../architecture/api-design.md), [data-architecture.md](../../architecture/data-architecture.md) and [service-communication.md](../../architecture/service-communication.md) for every unit.

### 1.e Existing Code References

- `accounts/`, `trading/`, `notifications/` — the skeleton each builder copies: `cmd/<service>/main.go` (the start, in the lab's order), `internal/api/api.go` (a handler is thin: it validates, makes one call, maps what comes back), `internal/server/server.go` (the gRPC server, its caller table, its chains), `internal/store/` (one collection or table, opened with the recorded dialer), `internal/seed/` (one record), `test/` (the service started alone through `internal/labtest`).
- `gateway/clients/{graph_call,rest_call}.go`, `gateway/rest/rest.go` (the error body), `gateway/graph/errors.go` — the pattern of a resolver and of a handler.
- `gateway/test/stubs_test.go`, `mapping_test.go` — the stand-in of a service and a mapping test.
- `tests/collections/` — the one command that runs every collection under Newman; `postman/<service>/VCX-go.<service>.postman_collection.json` — the four collections, empty today.
- `internal/labdata` — the fixed identifiers, the markets, the start of time.

### 1.f Project Orientation

[AGENTS.md](../../../AGENTS.md) — the fifteen invariants, the rules of Go in this repository, "Repository commands", and the rule that every commit and every push has its line in the run log.

## 2. Invariants

These are load-bearing and must hold verbatim. The fifteen of `AGENTS.md` all hold; the ones this step touches most are these.

### INVARIANT 1 — No weakness is in the code at the end of Step 2a

The catalogue holds its three retired entries and nothing active. `go tool scenario check` and `go tool audit check` exit 0. No pin is installed and none changes. No `//lint:ignore` is written, and no sink marker.

### INVARIANT 2 — The owner's tables are not edited

The scenario tables of the four service specifications, every cell of the port map, and the catalogue's IDs are byte-equal to the base at the end of every unit.

### INVARIANT 3 — The gateway's API is VCX-nestjs's

`GOWORK=off go tool parity check` is green at the head of every unit: the schema and the routes equal the snapshots plus the Go-only lists. Nothing is added to `gql/schema.graphql` or `gql/go-only.graphql`. `gql/go-only-routes.txt` gains four lines, each in the commit of the unit that registers its route: the two Go-only pairs of `008-go-native-weaknesses` (2026-12-17), for the parity check refuses a line that names a route the gateway does not register.

### INVARIANT 4 — Nothing answers `NOT_IMPLEMENTED`

At the head of the last unit, no resolver and no handler of the gateway answers it; every one calls the RPC its row names.

### INVARIANT 5 — The rails stay

Loopback only; fake data; harmless markers; no real credential or file; no telemetry; every outbound request through `internal/labnet`'s recorded dialer and resolver, and the record holds only loopback at stop; no service calls another; every listener binds `127.0.0.1`; after a stop no engine process, no temporary directory and no certificate file remains.

### INVARIANT 6 — A service is built and tested alone

Its integration tests start it with its own engine through `internal/labtest`, and no other service runs. The gateway is tested against stub services. The whole lab runs in one place: the end-to-end suite.

### INVARIANT 7 — Every test the publication keeps sends only safe inputs

By the owner's decision of 2026-12-06 and [000a, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): no test of `VCX-go` sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks an operation by its name, a comment, a file of its own, a grouping or an order. The honest use of every operation, safe or one that will carry a scenario, is tested in one style in the same files.

## 3. Scope And Review Shape

### Approved Review Shape

Nine review units, in this order. Each is one branch and one pull request of about fifteen to forty-eight files, a unit split in two before it is built if its count would pass forty-eight; each is made from the one below it until that has merged, then from `main`. A unit is begun when the one before it is in review, and never two beyond a pull request not yet reviewed ([AGENTS.md](../../../AGENTS.md), the owner's rules of 2026-12-16). If implementation shows the shape is wrong, stop for the owner's sign-off, update this section in place and record it in [part 8](08-change-log.md).

| # | Branch | What it holds | Depends on |
| --- | --- | --- | --- |
| 1 | `phase-6a-accounts-store` | `accounts`: the proto with every RPC, the store, the seed, reset | — |
| 2 | `phase-6b-accounts-operations` | `accounts`: every RPC answering, its tests | 1 |
| 3 | `phase-6c-trading-store` | `trading`: the proto, the store, the seed, reset | 2 |
| 4 | `phase-6d-trading-operations` | `trading`: every RPC answering, its tests | 3 |
| 5 | `phase-6e-notifications-store` | `notifications`: the proto, the store, the seed, reset | 4 |
| 6 | `phase-6f-notifications-operations` | `notifications`: every RPC answering, its tests | 5 |
| 7 | `phase-6g-gateway-accounts` | The gateway: the operations of `accounts`, against stub services and end to end; the `accounts` collection | 2 |
| 8 | `phase-6h-gateway-trading` | The gateway: the operations of `trading`; the `trading` collection | 7 |
| 9 | `phase-6i-gateway-rest` | The gateway: the operations of `notifications`, its own endpoints, the joins, the hardened settings; the two collections left; parity; no `NOT_IMPLEMENTED` | 8 |

**Rationale.** In [the README](README.md), under Decomposition rationale. Why a service is two and not one: the proto, the store and the seed are a contract the gateway builds on and are read as one thing; the operations are read against it. Why the store comes before the operations: a handler is one call to the store, and a store that is not there can only be mocked. Why the gateway is last and by service: its builder needs the protos pushed and its collections need the services answering; a slice by service keeps each collection with the handlers it asks.

### Strict Scope Constraint

A unit changes only what its schedule's scope table names, and the lead's shared changes are made by the lead before the unit that needs them. A builder makes the three shared changes `AGENTS.md` allows by command and never by editing a file; for anything else it stops and asks.

### Out Of Scope

- Any weakness, any scenario, any catalogue entry, any documentation module under `docs/vulnerabilities/`, any pin: Step 2b and Step 4.
- Any key-only file whose reason is an answer. One kind is written here, and it is not an answer: a test that asserts a refusal of an operation is key-only by [000a, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs) — the authorization tests.
- The exploit requests, and the first lab's collection: Step 3.
- `gql/`, `catalog/`, `tests/expected-*.json`: the lead's, and unchanged here.
- The cells of the port map and of every scenario table.
- Anything on GitHub beyond the nine pull requests.
