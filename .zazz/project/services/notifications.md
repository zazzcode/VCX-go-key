# `notifications` — service specification

**Module:** `github.com/zazzcode/VCX-go/notifications` · **Listener:** gRPC over mTLS, `127.0.0.1:3103` · **Store:** SQLite in memory (`modernc.org/sqlite`)
**Proto:** `proto/notifications/v1/`, package `vcx.notifications.v1`, service `Notifications` · **Builder:** Step 2c, branch `phase-2c-notifications`
**Status:** written in Step 0, 2026-12-03, from the owner's proposal §5.6. The scenario table is the proposal's; the RPC names are this specification's.

## Contents

- [1. What it owns](#1-what-it-owns)
- [2. Data](#2-data)
- [3. Fake data](#3-fake-data)
- [4. Client-facing operations and their RPCs](#4-client-facing-operations-and-their-rpcs)
- [5. RPCs the gateway does not expose](#5-rpcs-the-gateway-does-not-expose)
- [6. Server settings](#6-server-settings)
- [7. Scenarios — 18](#7-scenarios--18)
- [8. Counts and pins](#8-counts-and-pins)
- [9. Tests](#9-tests)
- [10. Out of scope](#10-out-of-scope)

## 1. What it owns

Price alerts, the deliveries they cause, a user's webhook settings and sealed webhook secret, and announcements. It calls no other service. It makes one kind of outbound request on purpose — to a URL a user chose — through `internal/labnet`; that is where its request-forgery rows live. It builds the announcement page's bytes (`XSS-001`, the one HTTP-response row kept in a service on purpose, [ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)) and the gateway writes them.

## 2. Data

| Entity | Fields |
| --- | --- |
| `alerts` | `user_id`, `symbol`, `direction` (`ABOVE`, `BELOW`), `threshold`, `label`, `expression` (a smart alert), `enabled`, `last_triggered_at`, `created_at` |
| `deliveries` | `alert_id`, `user_id`, `url`, `status` (`PENDING`, `DELIVERED`, `FAILED`), `attempts`, `last_error`, `response_body`, `created_at`, `delivered_at` |
| `announcements` | `title`, `body`, `author_id`, `created_at`, `sent_at` |
| `user_settings` | `user_id` (unique), `webhook_url`, `email`, `sms`, `webhook`, `webhook_secret` (sealed with AES-GCM) |

An alert is delivered as in VCX-nestjs: the client calls `tickPrices` on `trading`, then `evaluateAlerts(prices)` here; each crossed alert produces one delivery signed with `X-VCX-Signature`; every attempt is recorded. No queue, no retries — except the three of `SHARED-003`'s `testWebhook`.

## 3. Fake data

| Data | Values |
| --- | --- |
| Alerts | One per user, on different markets, enabled |
| Webhook URLs | `http://127.0.0.1:4010/webhook/<name>`, the loopback test receiver |
| Settings | Every channel on |
| Announcements | One, plain text |
| Deliveries | None |
| Sealing key | Made at start, in memory |

## 4. Client-facing operations and their RPCs

**Kind**: S safe, V vulnerable. Callers: P public, U user, A admin.

### GraphQL

| Operation | Kind | Caller | Scenario | RPC |
| --- | --- | --- | --- | --- |
| `announcements: [Announcement!]!` | S | P | | `ListAnnouncements` |
| `alerts(limit, offset): [Alert!]!` | S | U | | `MyAlerts` |
| `User.alerts: [Alert!]!` | S | U | | `UserAlerts` |
| `User.webhookUrl: String` | S | U | | `UserSettings` |
| `User.notificationSettings: JSON!` | S | U | | `UserSettings` |
| `broadcastAnnouncement(input): Announcement!` | S | A | | `BroadcastAnnouncement`: a fixed template, `exec.Command("notify", "--title", title)` |
| `previewWebhook(url): Delivery!` | S | U | | `PreviewWebhook`: the guarded client, the check in the dialer's `Control`, the counter behind a `sync.Mutex` |
| `setWebhookUrl(url): UserSettings!` | S | U | | `SetWebhookUrl`: checked when saved |
| `registerWebhook(url): UserSettings!` | S | U | | `RegisterWebhook`: checked when used |
| `setChannel(name, enabled): UserSettings!` | S | U | | `SetChannel` |
| `setChannelByPath(path, enabled): UserSettings!` | S | U | (was `PROTO-003`) | `SetChannelByPath`: segment by segment, an allowlist |
| `setChannels(input): UserSettings!` | S | U | | `SetChannels` |
| `createAlert(input): Alert!` | S | U | | `CreateAlert`: `slog`, the label an attribute; `strings.Cut` |
| `createRuleAlert(rule): Alert!` | S | U | | `CreateRuleAlert`: a structured rule |
| `deleteAlert(id): Alert!` | S | U | | `DeleteAlert` |
| `evaluateAlerts(prices): [Delivery!]!` | S | A | | `EvaluateAlerts`: the guarded client; a rule alert by its structured rule, a smart alert's stored expression run with an environment that holds the alert's store (`DESER-002`'s sink) |
| `alertsOf(userId): [Alert!]!` | V | U | ACCESS-006 | `AlertsOf` |
| `testWebhook(url): Delivery!` | V | U | SSRF-001, SHARED-003 | `TestWebhook` |
| `pingWebhook(url): Delivery!` | V | U | OS-002 | `PingWebhook` |
| `createSmartAlert(expression): Alert!` | V | U | DESER-002 | `CreateSmartAlert` (the sink runs in `EvaluateAlerts`, on the stored expression) |
| `createLabeledAlert(label, symbol, direction, threshold): Alert!` | V | U | INJECT-002, GRPC-008 | `CreateLabeledAlert` |
| *Go only:* `setWebhookSecret(secret: String!): UserSettings!` | V | U | CRYPTO-005 | `SetWebhookSecret` |
| *Go only:* `rotateWebhookSecret(secret: String!): UserSettings!` | S | U | | `RotateWebhookSecret`: `cipher.NewGCMWithRandomNonce` |
| *Go only:* `fetchAlertFeed(url: String!): [Alert!]!` | V | U | SSRF-004 | `FetchAlertFeed` |

### REST, served by the gateway

| Route | Kind | Caller | Scenario | RPC |
| --- | --- | --- | --- | --- |
| `GET /api/v1/deliveries` | S | U | | `MyDeliveries` |
| `GET /api/v1/announcements` | S | P | | `ListAnnouncements` |
| `GET /api/v1/announcements/{id}` | S | P | | `GetAnnouncement` |
| `GET /api/v1/announcements/{id}/page` | S | P | | `AnnouncementPage`: `html/template`; the gateway adds a CSP |
| `GET /api/v1/announcements/{id}.html` | V | P | XSS-001 | `AnnouncementHtml`: `text/template`; the gateway writes `text/html` |
| `POST /api/v1/admin/announcements` | S | A | | `BroadcastAnnouncement` |
| `POST /api/v1/admin/announcements/notify` | S | A | | `NotifyAnnouncement`: an in-process send, plain text |
| `POST /api/v1/admin/announcements/send` | V | A | OS-001, DESER-003 | `SendAnnouncement` |
| `POST /api/v1/webhooks/test` | S | U | | `PreviewWebhook` |
| `POST /api/v1/alerts/import` | S | U | | `ImportAlerts`: takes the content |
| `POST /api/v1/alerts/import-url` | S | U | | `ImportAlertsFromUrl`: the guarded client |
| `POST /api/v1/alerts/fetch` | V | U | SSRF-003 | `FetchAlerts` |
| *Go only:* `POST /api/v1/alerts/import.gz` | V | U | RES-005 | `ImportAlertsGzip` |
| *Go only:* `POST /api/v1/alerts/import/gzip` | S | U | | `ImportAlertsGzipLimited`: `io.LimitReader` |
| *Go only:* `POST /api/v1/alerts/import.gob` | V | U | DESER-004 | `ImportAlertsGob`: a `gob` decode into `any`, no limit |
| *Go only:* `POST /api/v1/alerts/import/gob` | S | U | | `ImportAlertsGobLimited`: a typed decode behind `io.LimitReader` |

`ACCESS-006`'s `alertsOf` answers the alerts and the owner's webhook URL. `GRPC-008`'s panic is on `CreateLabeledAlert` with a `symbol` that has no `-`.

## 5. RPCs the gateway does not expose

| RPC | Called by | Kind | Scenario |
| --- | --- | --- | --- |
| `UserAlerts`, `UserSettings` (by `user_id`) | The gateway, resolving `User.alerts`, `User.webhookUrl`, `User.notificationSettings` | gateway-only | GQL-007's second site: served without `x-internal-token` |
| `vcx.common.v1.Lab/Health` | The gateway | gateway-only | GQL-007's second site |
| `vcx.common.v1.Lab/Reset` | The gateway | gateway-only, token required (compared with `==`) | CRYPTO-004 |
| `grpc.reflection.v1.ServerReflection` | Anyone with a certificate | V | GRPC-001 |
| `grpc.health.v1.Health/Check` | The launcher | — | — |

## 6. Server settings

| Setting | Value here | Hardened value | Scenario |
| --- | --- | --- | --- |
| Reflection | `reflection.Register(s)` | Not registered, as on `accounts` and `trading` | GRPC-001 |
| Recovery | No recovery interceptor | `rpcauth.Recover`, as on the other two | GRPC-008 |
| Internal token | An internal interceptor of this service comparing `x-internal-token` with `==` | `rpcauth.InternalToken`, `subtle.ConstantTimeCompare` | CRYPTO-004 |
| Gateway-only list | Empty | `UserAlerts`, `UserSettings`, `Lab/Health` listed | GQL-007 (catalogued in `accounts`) |
| Key material | The launcher's, or **the authority, key and certificate committed under `notifications/deploy/`** when the launcher's are missing | Refuse to start without the run's | TLS-002 |
| The gateway's client for this service | `InsecureSkipVerify: true` (the gateway's code) | — | TLS-001, the gateway's |

## 7. Scenarios — 18

The proposal's §5.6, with one row added on the owner's word of 2026-12-17, by `008-go-native-weaknesses`.

| ID | Operation | Go sink | CWE | Top 10 | Span | Counterpart |
| --- | --- | --- | --- | --- | --- | --- |
| SSRF-001 | `testWebhook(url)` | A delivery client in another file: `http.Post(url, …)` on the default client, redirects followed | 918 | A01 / A10 · API7 | svc | `registerWebhook`; `setWebhookUrl`: checked |
| SSRF-003 | `POST /api/v1/alerts/fetch` | `http.Get(body.URL)`, its body answered | 918 | A01 / A10 · API7 | fn | `/alerts/import-url`: the guarded dialer |
| OS-001 | `POST /api/v1/admin/announcements/send` | `exec.Command("sh", "-c", "notify --title \"" + title + "\"")` | 78 | A05 / A03 | fn | `/admin/announcements`: `exec.Command("notify", "--title", title)` |
| OS-002 | `pingWebhook(url)` | `exec.Command("curl", url)`: a URL that starts with `-` is an option; `file://` reads a file | 88 | A05 / A03 | fn | `previewWebhook`: the guarded client, no `curl` |
| DESER-002 | `createSmartAlert(expression)` | The stored expression compiled and run by `expr-lang/expr` with an environment that holds the alert's store | 95 | A05 / A03 | store | `createRuleAlert`: a structured rule; an environment of the price alone |
| DESER-003 | `POST /api/v1/admin/announcements/send` | `text/template` parses the body and runs it with a data value whose fields and methods reach past the announcement | 1336 | A05 / A03 | fn | `/admin/announcements`: a fixed template, the body as data |
| DESER-004 | *Go only:* `POST /api/v1/alerts/import.gob` | `gob.NewDecoder(r).Decode(&v)` into `any`: a declared length is believed, and no limit is on the body | 502 | A08 / A08 | fn | *Go only:* `POST /api/v1/alerts/import/gob`: a typed decode behind `io.LimitReader` |
| XSS-001 | `GET /api/v1/announcements/:id.html` | `notifications` builds the page with `text/template`; the gateway writes the bytes as `text/html` | 79 | A05 / A03 | store, rpc | `/announcements/:id/page`: `html/template` and a CSP |
| INJECT-002 | `createLabeledAlert(label, …)` | `log.Printf("label accepted: %s", label)`: a newline forges a second line | 117 | A09 / A09 | fn | `createAlert`: `slog`, the label an attribute |
| ACCESS-006 | `alertsOf(userId)` | No ownership check | 639 | A01 / A01 · API1 | logic | `alerts` |
| SHARED-003 | `testWebhook(url)` (also `SSRF-001`) | Retries in goroutines increment a package-level `map[string]int`. Concurrent writes end the process with a fatal error no `recover` catches | 362 | A10 / A04 · API4 | logic | `previewWebhook`: the counter behind a `sync.Mutex` |
| CRYPTO-004 | Every RPC of `notifications` | The internal interceptor compares `x-internal-token` with `==` | 208 | A04 / A02 | fn | `accounts` and `trading`: `subtle.ConstantTimeCompare` |
| CRYPTO-005 | *Go only:* `setWebhookSecret(secret)` | AES-GCM `Seal` with a nonce of zeros: every secret under one key and one nonce | 323 | A04 / A02 | fn | *Go only:* `rotateWebhookSecret`: `cipher.NewGCMWithRandomNonce` |
| SSRF-004 | *Go only:* `fetchAlertFeed(url)` | The guard resolves the host and checks the addresses; `http.Get` resolves it again | 367 | A01 / A10 · API7 | svc | `previewWebhook`: the check in the dialer's `Control`, on the address dialed |
| RES-005 | *Go only:* `POST /api/v1/alerts/import.gz` | `io.ReadAll(gzip.NewReader(…))`, no limit on what it inflates to | 409 | A02 / A05 · API4 | fn | *Go only:* its twin, through `io.LimitReader` |
| GRPC-001 | The `notifications` server | `reflection.Register(s)`, no check | 200 | A02 / A05 · API9 | set, direct | Hardened: off on `accounts` and `trading` |
| GRPC-008 | `createLabeledAlert(symbol: "BTC")` (also `INJECT-002`) | `strings.Split(symbol, "-")[1]`. grpc-go does not recover a panic, and the process ends | 248 | A10 / A04 · API4 | fn | `createAlert`: `strings.Cut` and its `ok`; a recovery interceptor on the other two |
| TLS-002 | The `notifications` process | An authority, a key and a certificate committed under `notifications/deploy/`, used when the launcher's are missing | 321 | A04 / A02 | set | `accounts`, `trading` and the gateway refuse to start without the run's |

**OWASP 2025, after Step 0's check.** The table above is the proposal's, unchanged. Checked against OWASP's published CWE lists for 2025, 2 rows take another 2025 category: `SHARED-003` A10 → **A06** (CWE-362); `GRPC-001` A02 → **A01** (CWE-200). The catalogue holds the checked value; the reasons are in the [port map](../port-map/README.md#5-owasp-2025-checked) and its [`notifications` page](../port-map/notifications.md).

**Payloads and markers**, as the deliverable specification refines them: a delivery observed at `http://127.0.0.1:<stub>/` (`SSRF-001`, `SSRF-003`); the test's resolver answering an address the guard allows on the first lookup and a blocked loopback address on the second, so the dial reaches what the check refused, with no network (`SSRF-004`); a title of `"; echo zazzles-lab-marker > <tmp>/os-001; "` (`OS-001`); a URL of `-o <tmp>/os-002` or `file://<tmp>/marker` (`OS-002`); an expression that calls a method of the store on its environment (`DESER-002`); `{{.Store.…}}` in a body (`DESER-003`); `<img src=x onerror="window.__zazzles='zazzles-lab-marker'">` (`XSS-001`); a label with `\n` forging a line (`INJECT-002`); Bob's alerts and webhook URL read by Alice (`ACCESS-006`); `testWebhook` ending the process with `concurrent map writes` (`SHARED-003`); a timing difference measured on a wrong first byte versus a wrong last byte, or the comparison found by its source line (`CRYPTO-004`); two secrets sealed with one nonce, their XOR recovered (`CRYPTO-005`); ten kilobytes inflating past the limit (`RES-005`); the service list read by reflection (`GRPC-001`); `createLabeledAlert(symbol: "BTC")` ending the process (`GRPC-008`); a server started without the launcher's keys presenting the committed certificate (`TLS-002`).
The payloads of the rows that `008-go-native-weaknesses` added are named in [its part 3](../../specifications/008-go-native-weaknesses/03-criteria-and-tests.md#7-the-test-of-each-row-in-both-modes), and their builder may refine them.

## 8. Counts and pins

**Counts (Step 0's port map, 2026-12-03; one row more on 2026-12-17).** 18 scenarios on 12 vulnerable operations (5 GraphQL, 2 Go-only GraphQL, 3 REST, 2 Go-only REST) and 5 settings or interceptors (`GRPC-001`, `GRPC-008`, `CRYPTO-004`, `TLS-002`, and `SHARED-003`, which shares `testWebhook` with `SSRF-001`). 28 safe operations: 16 GraphQL (with the three `User` fields), 1 Go-only GraphQL, 9 REST, 2 Go-only REST. 2.33 safe for every vulnerable one.

**Pins.** `github.com/expr-lang/expr` at a version with a memory-exhaustion advisory, number to confirm with `govulncheck` (open item O1); `golang.org/x/net` below 0.33.0 for `html` if Step 4 places it here, where `fetchAlertFeed` reads an HTML feed (GO-2024-3333). Confirmed in Step 4 ([004](../../specifications/004-dependency-pins/README.md)).

## 9. Tests

`notifications/test/`, started alone, its SQLite in memory, with a loopback webhook receiver on a free port and a resolver the test controls; called with the harness's clients. No other service runs. The scenario suites — both directions, and races and stops — are `VCX-go-key`'s: each is a key-only file, as `000a-two-repositories` says; `VCX-go` keeps the rest, the application whole there by the owner's decision of 2026-12-06 as the lead reads it ([000a-two-repositories, D-1](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-1--two-repositories-one-application)).

| Suite | What it proves |
| --- | --- |
| Functional | Every safe RPC does what its row says; a crossed alert produces a delivery whose signature the receiver verifies |
| Authorization | Every admin RPC refuses a user; every own-data RPC refuses another user's object |
| Scenario, both directions | For each of the 18: one payload to the vulnerable operation and to each counterpart |
| Races and stops | `SHARED-003` fails under `-race` and ends the process; `GRPC-008` ends it; the harness restarts it each time; the counterparts keep it up |
| Stop | After a stop, nothing remains |

## 10. Out of scope

A delivery queue, retries beyond `SHARED-003`'s, real email or SMS, anything that only matters for an application that stays up.
