# ADR-002 — The star: services never call each other

**Status:** Decided by the owner on 2026-12-03
**Date:** 2026-12-03

## Context

VCX-nestjs is a star ([its ADR-010](https://github.com/zazzcode/VCX-nestjs-key/blob/main/.zazz/architecture/decisions/ADR-010-services-never-call-each-other.md)): the gateway talks to every service, and no service talks to another. gRPC makes a call between services cheap to write, and the proposal asked whether to keep the star.

## Decision

The star is kept. The gateway holds a generated client for each service; no service holds a client for another, requires another's module, or imports another's generated package. A flow that needs two services is two calls made by the client.

The owner's reason: the gateway's API is all a client ever needs.

## Options considered

| Option | Why not |
| --- | --- |
| Calls between services over gRPC | A client would need to know nothing of them, but a service could no longer be built and tested alone, and four builders could not work in parallel |
| The gateway orchestrating multi-service flows | It resolves fields that cross services (`User.orders`), which is a join, not an orchestration. A flow with an order (tick, then alerts) stays the client's |

## Consequences

- Each service is built and tested alone, with its own store, by a gRPC client in the test.
- `accounts` owns identity; `trading` owns money; `notifications` owns alerts. The fake users' fixed identifiers live in `internal/labdata`.
- No transaction crosses stores.
- Every scenario that might have needed a call between services lives at the gateway-to-service boundary, or on a direct call with a certificate (`direct`).
- A test over every `go.mod` and every import fails a service that requires or imports another (SC10).
