# `gateway` — service specification

**Module:** `github.com/zazzcode/VCX-go/gateway` · **Listener:** HTTP/1.1, `127.0.0.1:3000` · **Store:** none
**Schema:** `gql/schema.graphql` + `gql/go-only.graphql` (the lead's), gqlgen, generated into `gateway/graph/generated/` · **Clients:** one gRPC client per service, over mutual TLS · **Builder:** Step 2d, branch `phase-2d-gateway`
**Status:** written in Step 0, 2026-12-03, from the owner's proposal §5.3. The scenario table is the proposal's; the endpoint and helper names are this specification's.

## Contents

- [1. What it owns](#1-what-it-owns)
- [2. What it holds](#2-what-it-holds)
- [3. Its own endpoints](#3-its-own-endpoints)
- [4. The operations it serves for a service](#4-the-operations-it-serves-for-a-service)
- [5. The call helpers and the clients](#5-the-call-helpers-and-the-clients)
- [6. Server settings](#6-server-settings)
- [7. Scenarios — 28](#7-scenarios--28)
- [8. Counts and pins](#8-counts-and-pins)
- [9. Tests](#9-tests)
- [10. Out of scope](#10-out-of-scope)

## 1. What it owns

The one door a client knows. It serves **the one GraphQL schema** (gqlgen) and **every REST route** of VCX-nestjs's gateway, its own and passed through, plus the Go-only operations ([ADR-009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md)). It writes **every HTTP response**, so every row whose sink is a header, a cookie, a redirect, a content type or an HTML page is its ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)). It verifies no token itself: it forwards `authorization` and `cookie`, and each service's `internal/rpcauth` decides. It calls services and never a store. It holds the only client certificate named `gateway`.

## 2. What it holds

| Thing | Where | Note |
| --- | --- | --- |
| The schema | `gql/` (the lead's) | gqlgen's config and resolvers in `gateway/graph/`; generated code committed |
| Resolvers | `gateway/graph/`, one file per service domain | Each calls one RPC through `graphCall`, sometimes two where it joins (`User.orders`, `User.alerts`) |
| REST handlers | `gateway/rest/`, one file per service domain, and the gateway's own | Each pass-through calls one RPC through `restCall` and maps the reply to VCX-nestjs's JSON body |
| The gRPC clients | `gateway/clients/` | Built from `internal/labtls`; `TLS-001` is the client for `notifications` |
| The OpenAPI document | `gateway/rest/openapi.json`, an `embed.FS` | Served on two routes: `CONFIG-003` and its counterpart |
| Templates | `gateway/rest/templates/`, `html/template` | The status page, the admin directory, the users page |
| A rate limiter | in memory, per process | `ACCESS-011` and its counterpart |

No data of its own: a reset of the lab (`POST /api/v1/lab/reset`) calls `Lab.Reset` on each service with `x-internal-token`.

## 3. Its own endpoints

Routes that call no service's RPC for their classification, or whose sink is the gateway's. **Kind**: S safe, V vulnerable. Callers: P public, U user, A admin.

| Route | Kind | Caller | Scenario | What it does |
| --- | --- | --- | --- | --- |
| `GET /api/v1/health` | S | P | | The gateway's liveness and each service's `Lab/Health` |
| `POST /api/v1/lab/reset` | S | P (lab only) | | `Lab.Reset` on each service, `x-internal-token` added |
| `GET /api/v1/admin/openapi.json` | S | A | | The OpenAPI document, the admin role checked (`CONFIG-003`'s counterpart) |
| `GET /api/v1/openapi.json` | S | P | | The public subset of the document |
| `GET /api/v1/status` | S | P | | `html/template`, CSP, `nosniff`, frame options (`CONFIG-002`, `XSS-003` counterparts) |
| `GET /api/v1/status.json` | S | P | | The same report as JSON |
| `GET /api/v1/auth/continue` | S | P | | Redirects only to a path parsed by `url.Parse` with no host and no backslash |
| `GET /api/v1/auth/continue-allowlisted` | S | P | | Redirects only to an allowlisted host |
| *Go only:* `POST /api/v1/auth/reset-link/checked` | S | P | REDIR-002's counterpart | The reset link built on the address the gateway listens on; `accounts.RecoverPassword` for the code |
| `GET /api/v1/profile/preferences/csrf` | S | U | | Hands out the form that `POST …/csrf` checks |
| `POST /api/v1/profile/preferences/json` | S | U | | JSON body only, the token required (`COOKIE-003`'s counterpart) → `accounts.UpdatePreferences` |
| `POST /api/v1/profile/preferences/csrf` | S | U | | Behind `http.CrossOriginProtection` → `accounts.UpdatePreferences` |
| `GET /api/v1/markets/ticker` | S | P | | `trading.ListMarkets`, a failure masked (`INFO-002`'s counterpart) |
| `GET /api/v1/partner/ticker` | S | P | | `trading.ListMarkets`, CORS from an allowlist (`CONFIG-001`'s counterpart) |
| `GET /api/v1/admin/diagnostics` | S | A | | An allowlist of keys; the role check followed by `return` (`CONFIG-004`, `ERR-002` counterparts) |
| `GET /api/v1/auth/redirect?next=` | V | P | REDIR-001 | |
| *Go only:* `POST /api/v1/auth/reset-link/legacy` | V | P | REDIR-002 | The reset link built on the request's own `Host` and forwarded scheme; `accounts.RecoverPassword` for the code |
| `POST /api/v1/profile/preferences` | V | U | COOKIE-003 | A form body on the cookie alone → `accounts.UpdatePreferences` |
| `GET /docs` | V | P | CONFIG-003 | |
| `GET /docs/json` | V | P | CONFIG-003 | |
| `GET /api/v1/debug` | V | P | CONFIG-004 | |
| *Go only:* `GET /debug/pprof/` and its sub-routes | V | P | CONFIG-004 | `net/http/pprof` on the public mux ([ambiguities note, A8](../notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)) |
| `GET /api/v1/public/status` | V | P | CONFIG-002, XSS-003 | |
| `GET /api/v1/public/ticker` | V | P | CONFIG-001 | `trading.ListMarkets` |
| `GET /api/v1/public/diagnostics` | V | P | INFO-002 | `trading.ListMarkets`; its failure answered with the stack |
| *Go only:* `DELETE /api/v1/admin/sessions/{userId}` | V | A | ERR-002 | `accounts.RevokeSessions` as the system, after a check that writes 403 and does not return |
| *Go only:* `GET /api/v1/me/summary` | V | U | SHARED-001 | `accounts.Me` through `restCall` (so `ACCESS-005` is reachable) and `trading.MyWallet`; the claims on a shared handler field |

### Operations served for a service whose sink is here

The service's specification lists the operation and marks it G; it counts here.

| Operation | Kind | Scenario | RPC |
| --- | --- | --- | --- |
| `giftOrder(toUserId, input): Order!` | V | GQL-006 | `accounts.GetUser` for `toUserId`, then `trading.PlaceOrder` as the system with `owner_id: toUserId` |
| `POST /api/v1/auth/remember` | V | COOKIE-002 | `accounts.Remember`; the cookie written for thirty days, no `SameSite` |
| `GET /api/v1/profile/documents/file/{name}/view` | V | XSS-002 | `accounts.DocumentFileView`; the uploader's type, inline |
| `GET /api/v1/admin/users.html` | V | XSS-004 | `accounts.ListUsers`; `template.HTML(u.DisplayName)` |

### Rows whose operation counts in a service

The sink is here; the operation's main sink is the service's, so the service counts it: `whoAmI` (`GQL-005`; `AUTH-001` in `accounts`), `checkAccount` (`ACCESS-011`; `AUTH-005`), `POST /api/v1/auth/token` (`COOKIE-001`; `INFO-001`), `POST /api/v1/profile/documents/legacy` (`RES-004`; `FS-002`, `FS-003`).

## 4. The operations it serves for a service

Every other operation of the schema and every other route belongs to a service: its specification names the operation, the RPC, and whether it is safe or vulnerable ([accounts](accounts.md#4-client-facing-operations-and-their-rpcs), [trading](trading.md#4-client-facing-operations-and-their-rpcs), [notifications](notifications.md#4-client-facing-operations-and-their-rpcs)). The gateway's part is the same for all of them:

1. **Decode** the GraphQL arguments or the REST path, query and body into the RPC's request message. No validation beyond the types: the service's `buf.validate` rules decide, so a payload reaches the vulnerable code unchanged.
2. **Call** the RPC through `graphCall` or `restCall`.
3. **Map** the reply to VCX-nestjs's shape: the same JSON field names, the same status codes, the same error body (`statusCode`, `message`, `error`) built from the `vcx.common.v1.ErrorDetail`. A gRPC code without a detail maps by the table of [service-communication §9](../../architecture/service-communication.md#9-deadlines-failures-and-errors).
4. **Write** the response, with the headers the route's row asks for.

Joins, as VCX-nestjs's supergraph resolves them: `User` from `accounts`; `User.orders` from `trading.UserOrders`; `User.alerts`, `User.webhookUrl` and `User.notificationSettings` from `notifications`. Each join passes the user's `id` to a gateway-only RPC with `x-internal-token`.

The Go-only operations of the three services are exposed here, listed in `gql/go-only.graphql` and `gql/go-only-routes.txt` (the lead writes them in Step 1 from the specifications; a builder adds none).

## 5. The call helpers and the clients

| Helper | Used by | Metadata out | Context | Scenario |
| --- | --- | --- | --- | --- |
| `graphCall` | Every resolver | `authorization`, `cookie`, and `x-internal-token` when calling as the system | `context.Background()` with the 10 s deadline | GRPC-007 |
| `restCall` | Every REST handler that calls a service | Every incoming header copied, and `x-internal-token` when calling as the system | The request's context with the 10 s deadline | GRPC-003 |

Each is the other's counterpart ([ambiguities note, A13](../notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)). `x-internal-token` is never copied from a client: `restCall` drops an incoming one before adding its own.

| Client | Trust | Scenario |
| --- | --- | --- |
| `accounts` | The run's authority in `RootCAs`, `ServerName: accounts.vcx.internal`, the `gateway` certificate | — |
| `trading` | The same, `trading.vcx.internal` | — |
| `notifications` | `InsecureSkipVerify: true`, the `gateway` certificate | TLS-001 |

## 6. Server settings

| Setting | Value here | Hardened value | Scenario |
| --- | --- | --- | --- |
| Introspection and playground | For any caller | For the admin role only | GQL-001 |
| Complexity and depth | No limit | `extension.FixedComplexityLimit`, a depth rule | GQL-002 |
| Batched operations | A transport that runs every operation of a JSON array; aliases uncounted | The array refused, aliased root fields capped | GQL-003 |
| Error presenter | `debug.Stack()` in `extensions` | The default presenter, the detail logged | GQL-004 |
| `http.Server` | `http.ListenAndServe`, no timeouts | `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` | RES-003 |
| Rate limiter key | `X-Forwarded-For` for `checkAccount` | `r.RemoteAddr` for `requestPasswordReset` | ACCESS-011 |
| Request bodies | `http.MaxBytesReader` on every route except `documents/legacy` | — | RES-004 |
| Public scope headers | None on `/api/v1/public/…` | CSP, `nosniff`, frame options on every other route | CONFIG-002 |

A hardened value is a test of its own: the test sends the payload to the operation with the hardened setting and sees it refused.

## 7. Scenarios — 28

The proposal's §5.3, with two rows added on the owner's word of 2026-12-17, by `008-go-native-weaknesses`.

| ID | Operation | Go sink | CWE | Top 10 | Span | Counterpart |
| --- | --- | --- | --- | --- | --- | --- |
| GQL-001 | `POST`, `GET /graphql` | gqlgen: `srv.Use(extension.Introspection{})` and `playground.Handler` mounted for any caller | 200 | A02 / A05 · API8 | set | Hardened: both for the admin role only |
| GQL-002 | `POST /graphql` | No `extension.FixedComplexityLimit`, no depth rule | 770 | A02 / A05 · API4 | set | Hardened: a complexity limit and a depth rule |
| GQL-003 | `POST /graphql` | A hand-written transport that accepts a JSON array and runs every operation. gqlgen has none, so the lab writes one, as teams do; repeated aliases are not counted either | 307 | A07 / A07 · API6 | set | Hardened: the array refused, aliased root fields capped |
| GQL-004 | `POST /graphql` | `srv.SetErrorPresenter` and `srv.SetRecoverFunc` that put `debug.Stack()` in `extensions` | 209 | A02 / A05 · API8 | set | Hardened: the default presenter, the detail in the log |
| GQL-005 | `whoAmI: UserRecord` | The resolver returns `rec.PasswordHash` from the `accounts` reply, which carries the hash | 200 | A01 / A01 · API3 | rpc | `me: User`: a reply type with no hash field |
| GQL-006 | `giftOrder(toUserId, input)` | The resolver places the order for `toUserId` and resolves that user from `accounts` | 639 | A01 / A01 · API1 | rpc | `placeOrder`: the user is the token's |
| CONFIG-001 | `GET /api/v1/public/ticker` | `Access-Control-Allow-Origin` set from `r.Header.Get("Origin")`, with `Access-Control-Allow-Credentials: true` | 942 | A02 / A05 · API8 | fn | `GET /api/v1/partner/ticker`: an allowlist |
| CONFIG-002 | `GET /api/v1/public/status` | The public scope's mux has no header middleware | 693 | A02 / A05 · API8 | set | `GET /api/v1/status`: CSP, `nosniff`, frame options |
| CONFIG-003 | `GET /docs`, `GET /docs/json` | The OpenAPI document served from an `embed.FS`, no check | 200 | A02 / A05 · API9 | set | `GET /api/v1/admin/openapi.json` |
| CONFIG-004 | `GET /api/v1/debug`, `GET /debug/pprof/` | `os.Environ()` and `debug.ReadBuildInfo()` answered; `import _ "net/http/pprof"` on the mux the public scope uses | 215 | A02 / A05 · API8 | fn | `GET /api/v1/admin/diagnostics`: an allowlist of keys; pprof on no listener |
| REDIR-001 | `GET /api/v1/auth/redirect?next=` | `http.Redirect(w, r, next, 302)` after `strings.HasPrefix(next, "/")`, which `//host` and `/\host` pass | 601 | A01 / A01 | fn | `/auth/continue`; `/auth/continue-allowlisted` |
| REDIR-002 | *Go only:* `POST /api/v1/auth/reset-link/legacy` | The link is built on `r.Host` and the forwarded scheme, both the caller's | 644 | A05 / A03 | fn | *Go only:* `POST /api/v1/auth/reset-link/checked`: the gateway's own address, from its start |
| XSS-003 | `GET /api/v1/public/status?name=` | `fmt.Fprintf(w, …, name)` into `text/html` | 79 | A05 / A03 | fn | `GET /api/v1/status`: `html/template` |
| XSS-002 | `GET /api/v1/profile/documents/file/:name/view` | `w.Header().Set("Content-Type", doc.MimeType)`: the uploader's type, inline, no `nosniff` | 79 | A05 / A03 | store, rpc | `/documents/:id/view`: attachment, `nosniff`, a type from an allowlist |
| XSS-004 | `GET /api/v1/admin/users.html` | `template.HTML(u.DisplayName)` inside `html/template` | 79 | A05 / A03 | store, rpc | `/admin/directory.html`: the same template, no conversion |
| COOKIE-001 | `POST /api/v1/auth/token` | `http.SetCookie` with the token as the value and `HttpOnly` false | 1004 | A02 / A05 | fn | `POST /api/v1/auth/sign-in`: `HttpOnly`, `Secure`, `SameSite=Lax` |
| COOKIE-004 | `POST /api/v1/auth/token` | The response that carries the token is sent with `Cache-Control: private, max-age=300` | 525 | A06 / A04 | fn | `POST /api/v1/auth/sign-in`: `Cache-Control: no-store` on its token |
| COOKIE-002 | `POST /api/v1/auth/remember` | `MaxAge: 30 * 24 * 3600`, no `SameSite` | 1275 | A02 / A05 | fn | `POST /api/v1/auth/session` |
| COOKIE-003 | `POST /api/v1/profile/preferences` | A form body accepted on the cookie alone: no token, no origin check | 352 | A02 / A05 | logic | `/preferences/json`; `/preferences/csrf` behind `http.CrossOriginProtection` (Go 1.25) |
| INFO-002 | `GET /api/v1/public/diagnostics` | `http.Error(w, err.Error()+string(debug.Stack()), 503)` when the `trading` call fails | 209 | A02 / A05 · API8 | fn | `GET /api/v1/markets/ticker`: masked |
| GRPC-003 | Every pass-through | The call helper copies every incoming header into the outgoing metadata | 807 | A01 / A01 · API8 | svc | An allowlist: `authorization`, `cookie` |
| GRPC-007 | Every resolver | The call helper calls on `context.Background()`, dropping the client's deadline | 400 | A02 / A05 · API4 | svc | The request's own context |
| TLS-001 | Every call to `notifications` | `InsecureSkipVerify: true` in the credentials built for `notifications` | 295 | A04 / A02 | set | The clients for `accounts` and `trading`: the run's authority in `RootCAs`, `ServerName` set |
| ERR-002 | *Go only:* `DELETE /api/v1/admin/sessions/:userId` | `http.Error(w, "forbidden", 403)` with no `return`: the pass-through runs anyway | 670 | A01 (A10) / A01 · API5 | fn | `GET /api/v1/admin/diagnostics`: the same check, with `return` |
| SHARED-001 | *Go only:* `GET /api/v1/me/summary` | The caller's claims stored on a field of a handler value every request shares | 488 | A06 / A04 · API1 | svc | `me`: the claims carried in the request's context |
| ACCESS-011 | `checkAccount` (also `AUTH-005`) | A rate limiter keyed on `X-Forwarded-For`, which the caller writes | 348 | A07 / A07 · API2 | fn | `requestPasswordReset`: keyed on `r.RemoteAddr` |
| RES-003 | The gateway's listener | `http.ListenAndServe`: no `ReadHeaderTimeout`, no timeouts at all | 400 | A02 / A05 · API4 | set | Hardened: an `http.Server` with its four timeouts |
| RES-004 | `POST /api/v1/profile/documents/legacy` (also `FS-002`, `FS-003`) | `io.ReadAll(r.Body)` with no `http.MaxBytesReader` | 770 | A02 / A05 · API4 | fn | `POST /api/v1/profile/documents/checked` |

**OWASP 2025, after Step 0's check.** The table above is the proposal's, unchanged. Checked against OWASP's published CWE lists for 2025, 10 rows take another 2025 category: `COOKIE-002` A02 → **A01** (CWE-1275); `COOKIE-003` A02 → **A01** (CWE-352); `CONFIG-002` A02 → **A06** (CWE-693); `CONFIG-003` A02 → **A01** (CWE-200); `CONFIG-004` A02 → **A10** (CWE-215); `INFO-002` A02 → **A10** (CWE-209); `GQL-001` A02 → **A01** (CWE-200); `GQL-004` A02 → **A10** (CWE-209); `GRPC-003` A01 → **A06** (CWE-807); `TLS-001` A04 → **A07** (CWE-295). The catalogue holds the checked value; the reasons are in the [port map](../port-map/README.md#5-owasp-2025-checked) and its [`gateway` page](../port-map/gateway.md).

**Payloads and markers**, as the deliverable specification refines them: the full schema read without a token (`GQL-001`); a nested query of depth 20 answered (`GQL-002`); one hundred `signIn` operations in one array (`GQL-003`); a stack in `extensions` (`GQL-004`); `passwordHash` in `whoAmI` (`GQL-005`); an order owned by Bob placed by Alice (`GQL-006`); `Origin: http://evil.example` echoed with credentials (`CONFIG-001`); no CSP on the public page (`CONFIG-002`); the OpenAPI document read without a token (`CONFIG-003`); an environment variable named `ZAZZLES_LAB_MARKER` read, and `/debug/pprof/cmdline` (`CONFIG-004`); `next=//evil.example` and `next=/\evil.example` (`REDIR-001`); `<script>window.__zazzles='zazzles-lab-marker'</script>` in `name` (`XSS-003`); an uploaded `text/html` document rendered inline (`XSS-002`); a display name with that script (`XSS-004`); the cookie read by script (`COOKIE-001`); thirty days and no `SameSite` (`COOKIE-002`); a cross-origin form changing a preference (`COOKIE-003`); a stack in the 503 body (`INFO-002`); `x-user-id: u-admin` reaching `accounts` (`GRPC-003`); a call still running after the client went away (`GRPC-007`); a server with a self-made certificate accepted for `notifications` (`TLS-001`); a user's sessions revoked by a non-admin who received 403 (`ERR-002`); one user's summary answered with another's claims under concurrent requests, and `-race` failing (`SHARED-001`); a thousand guesses with a new `X-Forwarded-For` each (`ACCESS-011`); a slow-header connection held open (`RES-003`); a body past the limit read whole (`RES-004`).
The payloads of the rows that `008-go-native-weaknesses` added are named in [its part 3](../../specifications/008-go-native-weaknesses/03-criteria-and-tests.md#7-the-test-of-each-row-in-both-modes), and their builder may refine them.

## 8. Counts and pins

**Counts (Step 0's port map, 2026-12-03; two rows more on 2026-12-17).** 28 scenarios on 16 vulnerable operations (8 own routes, 4 Go-only own routes, `giftOrder` and 3 routes marked G in a service) and 8 settings or helpers (`GQL-001` to `GQL-004`, `GRPC-003`, `GRPC-007`, `TLS-001`, `RES-003`). 15 safe operations, its own endpoints. **0.94 safe for every vulnerable one**: most of its counterparts are counted in the service whose RPC does their work ([services README](README.md#how-operations-are-counted); [ambiguities note, A15](../notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)).

**Pins.** None of the six candidates. `github.com/99designs/gqlgen` at a current version; `golang.org/x/net` at the current version (the gateway requires `proto/` and the shared modules only, never a service module, so it inherits no service's pin). Confirmed in Step 4 ([004](../../specifications/004-dependency-pins/README.md)).

## 9. Tests

`gateway/test/`. The gateway is tested against **stub services**: a gRPC server per service, built from the generated code, over the harness's certificates, answering fixed replies and recording the metadata and context each call arrived with. No real service and no store runs.

| Suite | What it proves |
| --- | --- |
| Mapping | Every operation of the schema and every route calls the RPC its service specification names, with the request it names, and maps the reply and each error to VCX-nestjs's shape |
| Helpers | `graphCall` sends only the allowlist and a fresh context; `restCall` copies every header and the request's context; neither copies `x-internal-token` |
| Own endpoints | Each safe endpoint does what its row says |
| Scenario, both directions | For each of the 28: one payload to the vulnerable operation and to each counterpart, or to the hardened setting |
| Races | `SHARED-001` fails under `-race`; `me` does not |
| Parity | `tools/parity` against a started gateway: schema and routes equal the snapshots plus the Go-only lists (the lead's check, run in this branch's CI) |

The end-to-end suite (`tests/e2e/`, Step 3) runs the rows whose technique crosses into a service (`GRPC-003` → `ACCESS-005`, `GQL-006`, `XSS-002`, `ERR-002`) against the whole lab.

## 10. Out of scope

Verifying tokens (the services do), a cache, persisted queries, subscriptions, federation: the schema is one file and the gateway its only server.
