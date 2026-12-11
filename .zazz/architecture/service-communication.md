# Service communication

**Status:** written in Step 0, 2026-12-03. Step 1 proves it by running it and corrects what it gets wrong.

## Contents

- [1. Principles](#1-principles)
- [2. The edge: HTTP/1.1](#2-the-edge-http11)
- [3. Inside: gRPC over mutual TLS](#3-inside-grpc-over-mutual-tls)
- [4. The run's authority and its certificates](#4-the-runs-authority-and-its-certificates)
- [5. The protos](#5-the-protos)
- [6. Metadata and identity](#6-metadata-and-identity)
- [7. Interceptors and server options](#7-interceptors-and-server-options)
- [8. The gateway's call helpers](#8-the-gateways-call-helpers)
- [9. Deadlines, failures and errors](#9-deadlines-failures-and-errors)
- [10. Outbound requests](#10-outbound-requests)
- [11. Startup order](#11-startup-order)

## 1. Principles

1. **A star.** The gateway talks to every service. Services never call each other ([ADR-002](decisions/ADR-002-star-services-never-call-each-other.md)).
2. **Clients see one address**, `127.0.0.1:3000`, and one protocol, HTTP/1.1.
3. **gRPC carries everything inside.** No service speaks HTTP; there is no GraphQL inside a service; the subgraphs and the relays of VCX-nestjs are gone.
4. **TLS inside, mutual.** Every service asks every caller for a certificate the run's authority signed, and reads its name where the method has one caller.
5. **One listener per service**, `3101` to `3103`.
6. **Identity is verified at every hop.** A service does not take the gateway's word for who the caller is; it treats its incoming metadata as the request — the caller's, whatever the gateway meant to send.

Deliberately absent: retries, circuit breakers, tracing, queues, caching, load balancing, service discovery. The registry in `internal/labconfig` is a map of four fixed addresses.

## 2. The edge: HTTP/1.1

| Property | Value | Why |
| --- | --- | --- |
| Protocol | HTTP/1.1, cleartext | As VCX-nestjs: curl, Postman, Newman and Burp work without a TLS setup |
| Server | `net/http`; one `http.ServeMux` with Go 1.22 method and wildcard patterns ([ADR-014](decisions/ADR-014-one-http-idiom.md)) | One idiom |
| Bind | `127.0.0.1:3000` | Loopback only |
| Endpoints | `POST`, `GET /graphql`; `/api/v1/*`; `/docs`, `/docs/json` | [api-design.md](api-design.md) |
| Timeouts | **None**, `http.ListenAndServe` (`RES-003`); the hardened value is an `http.Server` with `ReadHeaderTimeout` 5 s, `ReadTimeout` 15 s, `WriteTimeout` 30 s, `IdleTimeout` 60 s | A scenario of the gateway |
| Body limit | `http.MaxBytesReader` at 5 MiB on every route that reads a body, except `RES-004`'s | The baseline |
| Response headers | `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` and `Content-Security-Policy: default-src 'self'; frame-ancestors 'none'` on every route, set by `secureHeaders` | The baseline. `CONFIG-002` departs from it: the public scope is served with no header middleware |
| The playground page's own policy | `GET /graphql` alone, when it serves the page to an administrator, carries `Content-Security-Policy: default-src 'self'; script-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; style-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'` in place of the policy above; a refusal on that route keeps the one above | gqlgen's GraphiQL page loads React, its script and its stylesheet from a content delivery network and runs a script inline: under the policy of every other route the page stays at its loading message, and no test drives a browser to see it. The first lab serves GraphiQL's files from its own package, so the same policy costs it nothing; gqlgen's package ships none. Connections stay on the gateway's origin and no page may frame it. The lead's ruling of 2026-12-08, on the Standards review of Phase 5's second half |

## 3. Inside: gRPC over mutual TLS

| Property | Hardened value (the baseline) | Where a scenario departs from it |
| --- | --- | --- |
| Library | `google.golang.org/grpc`, unary calls; one server stream (`trading.WatchOrders`) | — |
| Transport | HTTP/2 over TLS, loopback | `TLS-003`: a cleartext listener beside the TLS one on `accounts` |
| TLS version | `MinVersion: tls.VersionTLS13` on every listener and every client | `TLS-005`: `accounts` listener at TLS 1.0 |
| Server certificate check by the client | The run's authority in `RootCAs`, `ServerName` set to the service's name | `TLS-001`: the gateway's client for `notifications` has `InsecureSkipVerify: true` |
| Client certificate | `ClientAuth: tls.RequireAndVerifyClientCert`, the run's authority in `ClientCAs` | `TLS-003`'s cleartext listener asks for none |
| Caller's name | Read from the verified certificate and checked against the method's callers (§7) | `TLS-004`: `trading` takes any certificate the authority signed for the gateway's |
| Key material | Made by the launcher at every start, in memory | `TLS-002`: `notifications` falls back to a committed authority, key and certificate under `notifications/deploy/` |
| Message size | grpc-go's defaults (4 MiB received) | `GRPC-005`: `accounts` at `MaxRecvMsgSize(1 << 30)`, no `MaxConcurrentStreams` |
| Reflection | Not registered | `GRPC-001`: `reflection.Register(s)` on `notifications` |

The gateway holds one `*grpc.ClientConn` per service, made at start with `grpc.NewClient` and the credentials of §4.

## 4. The run's authority and its certificates

`internal/labtls`, used by the launcher and by the test harness.

| Certificate | Key usage | Names (SAN) | Held by | May call |
| --- | --- | --- | --- | --- |
| The authority | Certificate signing | `VCX run authority` | The launcher, in memory | — |
| `accounts`, `trading`, `notifications` | Server | `<name>.vcx.internal`, `127.0.0.1` | The service | — |
| `gateway` | Client | `gateway.vcx.internal` | The gateway; the harness when it acts as the gateway | Every RPC |
| `launcher` | Client | `launcher.vcx.internal` | The launcher | `grpc.health.v1.Health` only |
| `tool` | Client | `tool.vcx.internal` | A person's `grpcurl` or Postman; the harness when it acts as a stranger | Nothing, by the baseline: it proves a stranger with a valid certificate is refused, except on `trading` (`TLS-004`) |

- ECDSA P-256 keys, valid for 24 hours from the start.
- The launcher hands each child its certificate, its key and the authority's certificate on a pipe at start; nothing is written to disk except what FR-7.8 names.
- For a person's client, the launcher writes the authority's certificate and the `tool` certificate and key to `<tmp>/vcx-run-<pid>/tls/`, prints the path, and removes it at stop. That the `tool` key is written is A3 of the [ambiguities note](../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md), approved by the owner on 2026-12-04.
- A row that no entry wires is reached by such a caller: it has no switch line, and its Switch cell names the counterpart RPC a caller uses instead ([000a-two-repositories, D-2](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is)).

## 5. The protos

`proto/` is one Go module, `github.com/zazzcode/VCX-go/proto` ([ADR-001](decisions/ADR-001-go-modules-one-per-service.md)).

```text
proto/
├── buf.yaml  buf.gen.yaml           the lead's
├── common/v1/                       the lead's: package vcx.common.v1
│   ├── decimal.proto                Decimal { string value }   — minor units as a decimal string, as the API carries it
│   ├── json.proto                   uses google.protobuf.Value for the JSON scalar
│   ├── error.proto                  ErrorDetail { int32 status_code; string message; string error; string code }
│   ├── lab.proto                    service Lab { Health; Reset }
│   └── page.proto                   Page { int32 limit; int32 offset }
├── accounts/v1/                     accounts builder: package vcx.accounts.v1, service Accounts
├── trading/v1/                      trading builder:  package vcx.trading.v1,  service Trading
└── notifications/v1/                notifications builder: package vcx.notifications.v1, service Notifications
```

- Generated code sits beside its `.proto` (`paths=source_relative`), so a builder owns its generated code too. Go packages are `commonv1`, `accountsv1`, `tradingv1`, `notificationsv1`.
- Each service implements its own service, `vcx.common.v1.Lab` and `grpc.health.v1.Health`.
- Validation rules are `buf.validate` annotations; a handler calls `protovalidate` on its request first. `GRPC-006` is the handler that does not.
- RPC names are the operation's name in `PascalCase` where one operation maps to one RPC; each service specification names every RPC.
- `go tool buf lint` and `go tool buf breaking` against `main` run in CI from Step 2 on.

## 6. Metadata and identity

| Metadata key | Set by the gateway from | Read by |
| --- | --- | --- |
| `authorization` | The client's `Authorization` header | Every service, through `internal/rpcauth` |
| `cookie` | The client's `Cookie` header | `accounts` (the session and remember cookies) |
| `x-internal-token` | The run's `INTERNAL_SERVICE_TOKEN`, for the system's calls (reset, health, gateway-only RPCs) | Every service, compared in constant time — except `notifications` (`CRYPTO-004`) |
| `x-forwarded-for` | Never, in the baseline | — |
| anything else | Never, in the baseline. `GRPC-003`: the REST call helper copies every header | `accounts.Me`, which believes `x-user-id` (`ACCESS-005`) |

| Call | Credential | How the receiver checks it |
| --- | --- | --- |
| Client → gateway → service | The client's token or cookie, in metadata; the `gateway` certificate | Certificate name, then the JWT and its session |
| Gateway → service, the system's | `x-internal-token`; the `gateway` certificate | Certificate name, then the token, in constant time |
| Launcher → service | The `launcher` certificate | Certificate name; health only |
| Harness → service | A `gateway` or `tool` certificate made for the test | As for its name |

## 7. Interceptors and server options

`internal/rpcauth` builds the hardened chains; a service registers them with `grpc.ChainUnaryInterceptor` **and** `grpc.ChainStreamInterceptor`.

| Order | Interceptor | Does |
| --- | --- | --- |
| 1 | `Recover` | Turns a panic into `codes.Internal`, logs the stack. It cannot catch a fatal error (`SHARED-003`) |
| 2 | `CallerName` | Reads the verified certificate's name and refuses a name the method's caller table does not list |
| 3 | `InternalToken` | Marks the call as the system's when `x-internal-token` matches, with `subtle.ConstantTimeCompare`; requires it on the methods the service lists as gateway-only |
| 4 | `Identity` | Verifies the JWT (`jwt.WithValidMethods([]string{"HS256"})`) and its session, and puts the claims in the context; lets through the methods the service lists as public |

Where a service departs from this, the scenario says so: `GRPC-002` (`trading`, no stream chain), `GRPC-008` (`notifications`, no `Recover`), `CRYPTO-004` (`notifications`, `==`), `TLS-004` (`trading`, no name check), `GQL-007` (`accounts` and `notifications`, gateway-only methods not listed).

## 8. The gateway's call helpers

Two helpers in the gateway, one per surface, so that two scenarios each have a counterpart on the other surface.

| Helper | Used by | Metadata | Context | Scenario |
| --- | --- | --- | --- | --- |
| `graphCall` | Every GraphQL resolver | An allowlist: `authorization`, `cookie` | `context.Background()` with the 10 s deadline | `GRPC-007`; its counterpart is `restCall`'s context |
| `restCall` | Every REST handler that calls a service | Every incoming header, copied | The request's own context with the 10 s deadline | `GRPC-003`; its counterpart is `graphCall`'s allowlist |

`x-internal-token` is added by both when the gateway calls as the system, and never copied from a client.

## 9. Deadlines, failures and errors

- **Deadline.** 10 seconds on every call, set in a client interceptor; no retry. `DeadlineExceeded` and `Unavailable` become `SERVICE_UNAVAILABLE` (GraphQL) and `503` (REST).
- **A service's error** is a gRPC status with a `vcx.common.v1.ErrorDetail` attached. The gateway answers REST with the detail's NestJS body and the detail's status code, and GraphQL with `extensions.code` mapped from the status:

| gRPC code | `extensions.code` | HTTP |
| --- | --- | --- |
| `Unauthenticated` | `UNAUTHENTICATED` | 401 |
| `PermissionDenied` | `FORBIDDEN` | 403 |
| `InvalidArgument` | `BAD_USER_INPUT` | 400 |
| `NotFound` | `NOT_FOUND` | 404 |
| `AlreadyExists`, `FailedPrecondition` | `CONFLICT` | 409 |
| `Unavailable`, `DeadlineExceeded` | `SERVICE_UNAVAILABLE` | 503 |
| `ResourceExhausted` | `INTERNAL_SERVER_ERROR` | 429 |
| anything else | `INTERNAL_SERVER_ERROR` | 500 |

Confirmed on 2026-12-08 against VCX-nestjs at `fbf436a` (`libs/graphql/src/errors.ts` `CODE_BY_STATUS` and `apps/gateway/src/edge/edge.ts`): REST rate limits answer HTTP 429 with `{ statusCode: 429, error: "Too Many Requests", message }`, whereas GraphQL's `CODE_BY_STATUS` has no 429 entry and maps 429 to `INTERNAL_SERVER_ERROR` (both 400 and 422 map to `BAD_USER_INPUT`). `GRPC-004` is the one place a driver's text reaches the status message, and the gateway passes it on.

## 10. Outbound requests

Every outbound request a service makes — a webhook, an avatar, an alert feed — goes through `internal/labnet`:

- **The recorded dialer and resolver.** Every service's `http.Client` and every `net.Dialer` comes from `labnet`, which records each address dialed and each name looked up. The record is read at stop.
- **The record comes back on a pipe** (built in Step 1, 2026-12-09). A process of the lab keeps its recorder and, at its stop, after its server has stopped and its store is closed, writes what the recorder holds to the launcher once, as one line of JSON: the addresses dialed, in order, and the names looked up (`labconfig.HandBack`). It writes on the write end of a second pipe, which the launcher gives it beside its settings as file descriptor 3 (`labconfig.RecordFD`). The launcher reads each pipe to its end and keeps the last line; `Stop` reads them once every process has stopped, and answers an error naming the process (`launcher.ErrRecord`) when a process of the lab gave no record, when an address dialed is not on the loopback, or when a name was looked up. The engines are given no pipe: the records of the probes that waited for them, and of the probe that waits for the services, are read by the same stop. A process started by hand has no such descriptor, writes nothing and fails nothing.
- **The guarded client** (the baseline): `http` or `https`; the address checked **in the dialer's `Control`**, on the address actually dialed, against loopback and the allowlist of `WEBHOOK_ALLOWED_ORIGINS` (by default the test receiver on `4010`, never the lab's own ports); no redirects; a 5 second timeout. `SSRF-004` is a guard that checks one lookup and dials after another.
- **Delivery signing**: `X-VCX-Signature`, HMAC-SHA256 of the body.
- Tests make the resolver answer differently on a second lookup to prove `SSRF-004` without a network.

## 11. Startup order

| Constraint | Consequence |
| --- | --- |
| The engines need their binaries | The launcher downloads and checks both before anything listens (FR-7.7) |
| The gateway calls services at start (health) and at every request | The three services start first, in parallel; the launcher waits for each to answer `grpc.health.v1` over mTLS with the `launcher` certificate; then the gateway starts |
| A service that is down | Every call to it fails with `SERVICE_UNAVAILABLE`; the others are unaffected |
| Stop | The gateway first, then the services, then the engines, then the temporary directory and the certificate files |
| Read at the stop | Once every process has stopped, and before the directory goes, the launcher reads the outbound records: those the processes handed back on their pipes, and those of its probes. A record that is missing or is not the loopback's alone is named with the stop's error (§10) |
| As built (Step 1, 2026-12-09) | The lab's start is written once, in `tools/start/labstart` of the root module, and used by `go tool start` and by the end-to-end suite: `Begin`; the four binaries built by the launcher into the run's directory; both engines fetched, checked and started before any listener of the lab opens; the three services started together and each waited for by the probe (`grpc.health.v1` over mutual TLS with the `launcher` certificate, through a dialer of `internal/labnet`); then the gateway, waited for until `GET /api/v1/health` answers 200; then a person's files, when they are asked for. Every process is given the lab's four addresses, which each reads as its registry. A failure at any point stops what was started |
