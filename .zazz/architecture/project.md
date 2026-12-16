# Architecture — project

**Status:** written in Step 0, 2026-12-03, from the owner's proposal. Nothing is built.

## Contents

- [1. What this system is](#1-what-this-system-is)
- [2. Context and constraints](#2-context-and-constraints)
- [3. System context](#3-system-context)
- [4. Processes](#4-processes)
- [5. Communication at a glance](#5-communication-at-a-glance)
- [6. Data ownership](#6-data-ownership)
- [7. Cross-cutting concerns](#7-cross-cutting-concerns)
- [8. The important flows](#8-the-important-flows)
- [9. Decisions](#9-decisions)
- [10. Risks](#10-risks)

## 1. What this system is

VCX, the fake exchange of VCX-nestjs, built again in Go behind the same client-facing API. Four processes on one machine: a gateway that is the only HTTP server, and three services that speak only gRPC over mutual TLS. It is started, seeded, exercised and stopped; nothing survives the stop.

What changes from VCX-nestjs, in one table (the proposal's section 4 has the full comparison):

| Area | VCX-nestjs | VCX-go |
| --- | --- | --- |
| Graph | Apollo gateway composing three subgraphs | gqlgen in the gateway, **one schema owned by the gateway**, resolvers that call RPCs |
| Inside | HTTP: `/graphql` and `/internal/*` on each service; HTTP/2 cleartext and HTTP/1.1 | **gRPC over TLS**, mutual, a certificate authority made at every start |
| HTTP responses | Written by the service that owns the data | Written only by the gateway ([ADR-011](decisions/ADR-011-http-response-sinks-in-the-gateway.md)) |
| Validation | `class-validator` DTOs | `buf.validate` rules in the `.proto`, called by the handler; typed Go structs; `DisallowUnknownFields` where JSON is decoded |
| Scenarios | 77 | 101: 74 carried, 14 Go-native, 8 `GRPC`, 5 `TLS`; `PROTO-001` to `003` retired |

## 2. Context and constraints

- The client-facing API is the contract: VCX-nestjs's gateway collection must pass against VCX-go unchanged, and schema parity is a build check.
- The star: no service calls another ([ADR-002](decisions/ADR-002-star-services-never-call-each-other.md)).
- TLS inside, mutual, per run ([ADR-003](decisions/ADR-003-grpc-over-mutual-tls-inside.md)).
- Go 1.27 and its toolchain; nothing installed by hand.
- Sample-sized and ephemeral ([ADR-005](decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md)).

## 3. System context

```text
                HTTP/1.1, cleartext, and only here
  client ───►  gateway   127.0.0.1:3000   /graphql · /api/v1/* · /docs
                  │   gRPC: HTTP/2 over TLS 1.3, mutual, loopback
        ┌─────────┼───────────────┐
   accounts     trading      notifications     one gRPC listener each: 3101, 3102, 3103
   MongoDB      MySQL        SQLite            engines started by the launcher, gone on stop

  launcher ── makes the run's authority and certificates, in memory; starts the engines, the services, the gateway
  harness  ── a gRPC client with its own certificate, for integration tests and `direct` scenarios
```

| Actor | Reaches | With |
| --- | --- | --- |
| A client (curl, Postman, Newman, a scanner, a test) | The gateway | HTTP/1.1; a bearer token or the `vcx_session` cookie |
| The gateway | Every service | gRPC over mTLS, the `gateway` certificate; the caller's `authorization` and `cookie` in metadata; `x-internal-token` for the system's calls |
| A local gRPC client (`grpcurl`, the harness) | A service, directly | A certificate the run's authority signed — the `direct` scenarios |
| `notifications` | A webhook URL a user chose | HTTP, through the shared guarded dialer |
| The launcher | The engines' download services, once | HTTPS, before any listener opens |

## 4. Processes

| Process | Module | Listener | Store | Owns |
| --- | --- | --- | --- | --- |
| `gateway` | `github.com/zazzcode/VCX-go/gateway` | `127.0.0.1:3000`, HTTP/1.1 | none | The schema, REST, `/docs`, every HTTP response, the gRPC clients |
| `accounts` | `…/accounts` | `127.0.0.1:3101`, gRPC/mTLS | MongoDB `vcx_accounts` | Users, sessions, profile, preferences, documents |
| `trading` | `…/trading` | `127.0.0.1:3102`, gRPC/mTLS | MySQL `vcx_trading` | Markets, prices, wallets, ledger, orders, trades, reports |
| `notifications` | `…/notifications` | `127.0.0.1:3103`, gRPC/mTLS | SQLite in memory | Alerts, deliveries, webhook settings, announcements |

Why three services, why these stores, why no calls between services: unchanged from VCX-nestjs and recorded in [ADR-002](decisions/ADR-002-star-services-never-call-each-other.md) and [ADR-005](decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md). The stores keep their engines so that the injection, race and transaction scenarios keep their meaning.

## 5. Communication at a glance

| From → to | Protocol | Defined in |
| --- | --- | --- |
| Client → gateway | HTTP/1.1: GraphQL at `/graphql`, REST at `/api/v1/*`, `/docs` | [api-design.md](api-design.md) |
| Gateway → service | gRPC unary over mTLS, one generated client per service | [service-communication.md](service-communication.md) |
| Harness → service | gRPC over mTLS, the harness's certificate | [testing-strategy.md](testing-strategy.md) |
| Service → service | **Never** | [ADR-002](decisions/ADR-002-star-services-never-call-each-other.md) |

## 6. Data ownership

`User` is owned by `accounts` and keyed by `id`. `trading` and `notifications` hold rows keyed by the same fixed `userId`s from `internal/labdata`, without asking `accounts`. The gateway joins: `User.orders` is a call to `trading` with the user's `id`; `Order.user` is a call to `accounts`. No row refers across stores with a foreign key.

## 7. Cross-cutting concerns

### Configuration

`internal/labconfig` reads a typed environment: the four ports, the engines' cache directory, `JWT_SECRET` and `INTERNAL_SERVICE_TOKEN` (made by the launcher per run), `PARTNER_ORIGINS`, `REDIRECT_ORIGINS`, `WEBHOOK_ALLOWED_ORIGINS`, `AVATAR_ALLOWED_ORIGINS`, and the run's certificates, which the launcher passes to each child on a pipe, never in a file or an environment variable. A process refuses to start on a non-loopback address.

### Authentication and authorization

HS256 JWT with claims `sub`, `sid`, `role`, sent as `Authorization: Bearer …` or the `vcx_session` cookie, carried into gRPC metadata by the gateway, verified by each service with `internal/rpcauth` and checked against the session. The gateway verifies too where it decides something itself (`SHARED-001`'s summary, the rate limits, the administrator's own endpoints). Authorization is a role check (`ADMIN`) and an ownership check inside the service.

### Developer conveniences are on

As in the first lab, the gateway's GraphQL introspection, playground, batching and stack traces are on: scenarios `GQL-001` to `GQL-004`, each with its hardened value recorded.

### Logging and errors

`log/slog`, JSON to stderr. A service answers an error with a gRPC status and a `vcx.common.v1.ErrorDetail` carrying the NestJS body; the gateway maps it to the first lab's shapes ([api-design.md §5](api-design.md#5-errors)). A stack is never in a response except where a scenario puts it.

### Process lifecycle

The launcher starts the engines, then the services in parallel, waits for each to report healthy over mTLS, then starts the gateway. Ctrl-C or the end of a test stops the gateway, the services, the engines, and removes the temporary directory and the certificate files. A service that panics or hits a fatal error ends; the harness restarts it where a test expects it (`GRPC-008`, `SHARED-003`).

### Telemetry and outbound traffic

None. Every service's HTTP client and resolver come from `internal/labnet`, which records every connection and name lookup; the end-to-end suite asserts at stop that the record holds loopback only ([testing-strategy.md §2](testing-strategy.md#2-layers)).

## 8. The important flows

### 8.1 A query that crosses services

`query { me { email orders { symbol status } alerts { symbol } } }`: the gateway's `me` resolver calls `accounts.CurrentUser` with the caller's metadata; the `User.orders` field resolver calls `trading.UserOrders(user_id)`; `User.alerts` calls `notifications.UserAlerts(user_id)`. Each service verifies the token itself. Three RPCs, one response.

### 8.2 Placing an order

`placeOrder(input)` → `trading.PlaceOrder`: one MySQL transaction moves the balances, writes the order, the trade and the ledger entries. No other service.

### 8.3 A price tick, then the alerts

The client calls `tickPrices` (→ `trading.TickPrices`), then `evaluateAlerts(prices)` (→ `notifications.EvaluateAlerts`), which delivers to each crossed alert's webhook through the guarded dialer. Two calls, made by the client.

### 8.4 Reset

`POST /api/v1/lab/reset` → `Lab.Reset` on every service with `x-internal-token`. Each clears and reseeds its store. The gateway answers one status per service.

## 9. Decisions

| Record | Decision |
| --- | --- |
| [ADR-001](decisions/ADR-001-go-modules-one-per-service.md) | One Go module per service, built with its own build list |
| [ADR-002](decisions/ADR-002-star-services-never-call-each-other.md) | The star: services never call each other |
| [ADR-003](decisions/ADR-003-grpc-over-mutual-tls-inside.md) | gRPC over mutual TLS inside; HTTP/1.1 cleartext at the edge |
| [ADR-004](decisions/ADR-004-one-schema-in-the-gateway.md) | One GraphQL schema, in the gateway, with gqlgen |
| [ADR-005](decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md) | Ephemeral stores, started by the lab's own launcher in Go |
| [ADR-006](decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md) | The scanners measured are Semgrep CE and zazzles; every row has a span |
| [ADR-007](decisions/ADR-007-proto-family-retired.md) | `PROTO-001` to `003` retired |
| [ADR-008](decisions/ADR-008-owasp-dual-mapping.md) | OWASP Top 10:2025 and 2021, and the API list |
| [ADR-009](decisions/ADR-009-go-only-operations-outside-parity.md) | Go-only operations, listed and set aside by schema and route parity |
| [ADR-010](decisions/ADR-010-gorm-for-sql-002-and-004.md) | GORM in `trading`, for `SQL-002` and `SQL-004` |
| [ADR-011](decisions/ADR-011-http-response-sinks-in-the-gateway.md) | A sink that writes the HTTP response is in the gateway; `XSS-001` crosses the boundary on purpose |
| [ADR-012](decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) | A counterpart for every vulnerable operation; about one and a half safe per vulnerable |
| [ADR-013](decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md) | Module pins, one service each, snapshotted by `govulncheck` with reachability |
| [ADR-014](decisions/ADR-014-one-http-idiom.md) | One HTTP idiom: `net/http` |
| [ADR-015](decisions/ADR-015-two-repositories-the-key-and-the-test.md) | Two repositories, by the owner's decision of 2026-12-06: `VCX-go-key`, the answer key; `VCX-go`, the weak application, produced from the key by a tool that removes five things and holding no answer; that the application stays whole in it is the lead's default, awaiting the owner's yes |

## 10. Risks

| ID | Risk | Mitigation |
| --- | --- | --- |
| T1 | A workspace's single build list collapses the pins | [ADR-001](decisions/ADR-001-go-modules-one-per-service.md) |
| T2 | gqlgen's schema and VCX-nestjs's composed schema differ in a detail (descriptions, directive order, scalar names) | Parity compares types, fields, arguments, nullability and enum values, not descriptions; Step 1 proves it on the full schema before any resolver |
| T3 | The engines' download services change or are slow | The launcher pins versions and digests, downloads before any listener, and CI caches the binaries |
| T4 | A fatal error or panic ends a service mid-suite | The harness restarts it and the scenario's test expects the stop |
| T5 | TLS hides the inside from a proxy | Intended. Every scenario is driven from the gateway or from a harness client with a certificate |
| T6 | A library brings its own dialer and escapes the outbound record | NFR-14: a check over imports, and the record asserted at stop |
| T7 | An answer survives the publication: a switch line, a marker, a catalogue ID or an exploit test left in `VCX-go` | The check, in the key's CI and in the publication itself: it fails the build, naming the file and the line ([000a-two-repositories, D-13](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-13--the-check)) |
