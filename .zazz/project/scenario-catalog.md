# Scenario catalogue — VCX-go

**109 scenarios in code, 3 retired IDs, and the dependency pins.** Every row of the four service specifications, by family, with what `catalog/catalog.json` will record for it. Written in Step 0, 2026-12-03, from the owner's proposal §5, with eight rows of Go's own kind added on 2026-12-17 by `008-go-native-weaknesses`, on the owner's word of that day; Step 0's port map adds the file and the function, and Step 1 writes the catalogue from this page. The page and the catalogue it describes are the key's own, and are never published: `VCX-go` is produced without them ([000a-two-repositories, D-15](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)).

The answer key for the lab. The service specifications are where each row is built; this page is where they are counted.

## Contents

- [1. Totals](#1-totals)
- [2. How to read this page](#2-how-to-read-this-page)
- [3. The scenarios, by family](#3-the-scenarios-by-family)
- [4. Retired](#4-retired)
- [5. Absent on purpose](#5-absent-on-purpose)
- [6. Dependency pins](#6-dependency-pins)
- [7. The catalogue entry](#7-the-catalogue-entry)

## 1. Totals

| | gateway | accounts | trading | notifications | All |
| --- | ---: | ---: | ---: | ---: | ---: |
| Carried from VCX-nestjs | 18 | 27 | 20 | 9 | 74 |
| Go-native | 7 | 1 | 7 | 6 | 21 |
| `SHARED-002` (was `PROTO-002`) | — | 1 | — | — | 1 |
| `GRPC` | 2 | 1 | 3 | 2 | 8 |
| `TLS` | 1 | 2 | 1 | 1 | 5 |
| **In code** | **28** | **32** | **31** | **18** | **109** |
| Retired (`not-ported`) | | | | | 3 |

Of the 74 carried, 67 stay in the service VCX-nestjs has them in and 7 move: six to the gateway, whose code writes every HTTP response ([ADR-011](../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)), and `GQL-007` from the gateway to `accounts`, because the schema is no longer federated and the unguarded methods are the service's ([ADR-004](../architecture/decisions/ADR-004-one-schema-in-the-gateway.md)). The 27 new IDs are 14 Go-native (`SHARED-002` among them), 8 `GRPC` and 5 `TLS`.

**Safe and vulnerable operations (Step 0's [port map](port-map/README.md#3-counts), 2026-12-03):**

| | Vulnerable operations | Settings, interceptors, helpers | Safe operations | Safe per vulnerable |
| --- | ---: | ---: | ---: | ---: |
| [gateway](services/gateway.md#8-counts-and-pins) | 16 | 8 | 15 | 0.94 |
| [accounts](services/accounts.md#8-counts-and-pins) | 24 | 4 | 43 | 1.79 |
| [trading](services/trading.md#8-counts-and-pins) | 24 | 1 | 33 | 1.38 |
| [notifications](services/notifications.md#8-counts-and-pins) | 12 | 5 | 28 | 2.33 |
| **Lab** | **76** | **18** | **119** | **1.57** |

The lab holds the one and a half of [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md); the gateway and `trading` do not on their own ([ambiguities note, A15](notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)).

## 2. How to read this page

- **Operation** as the gateway serves it; *Go only* where VCX-nestjs has none ([ADR-009](../architecture/decisions/ADR-009-go-only-operations-outside-parity.md)). The sink line and the counterpart are in the service's specification.
- **CWE** is the number of `cwe` (`CWE-89`).
- **2025** is `owasp.top10_2025`, the category the write-up leads with; **2021 · API** are `owasp.top10` and `owasp.api` ([ADR-008](../architecture/decisions/ADR-008-owasp-dual-mapping.md)). Step 0's port map checked every row's 2025 value against OWASP's published CWE lists: a CWE OWASP 2025 lists takes that category, an unlisted one keeps the proposal's value. 21 rows moved, `CWE-209` to A10 among them ([port map §5–§6](port-map/README.md#5-owasp-2025-checked)).
- **Span** is `span`: `fn` one function, `svc` across functions of one service, `store` through a stored value, `rpc` across the gRPC boundary, `set` a setting or wiring, `logic` a business rule, `direct` a call no client-facing operation makes ([ADR-006](../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)).
- **Origin**: *carried* (same ID, same service), *carried, was `x`* (same ID, moved), *Go-native* (a new ID), or *formerly* (a new ID on a retired one's operation).

## 3. The scenarios, by family

### SQL — SQL injection (7)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SQL-001 | trading | `orderLookup(id)` | 89 | A05 | A03 · API3 | fn | carried |
| SQL-002 | trading | `tradeHistory(input)` | 89 | A05 | A03 · API3 | fn | carried |
| SQL-003 | trading | `searchMarkets(q)` | 89 | A05 | A03 · API3 | svc | carried |
| SQL-004 | trading | `tradesSorted(symbol, sortBy, sortDir)` | 89 | A05 | A03 · API3 | fn | carried |
| SQL-005 | trading | `volumeFor(symbol)` | 89 | A05 | A03 · API3 | svc | carried |
| SQL-006 | trading | `feesPaid(symbol)` | 89 | A05 | A03 · API3 | fn | carried |
| SQL-007 | trading | `ordersByIds(ids)` | 89 | A05 | A03 · API3 | svc | carried |

### MONGO — MongoDB injection (6)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| MONGO-001 | accounts | `POST /api/v1/auth/login` | 943 | A05 | A03 · API3 | fn | carried |
| MONGO-002 | accounts | `findUsers(filter: JSON)` | 943 | A05 | A03 · API3 | fn | carried |
| MONGO-003 | accounts | `GET /api/v1/users/filter` | 943 | A05 | A03 · API3 | svc | carried |
| MONGO-004 | accounts | `findUsersByName(q)` | 943 | A05 | A03 · API3 | fn | carried |
| MONGO-005 | accounts | `findUsers(sortBy, fields)` | 943 | A05 | A03 · API3 | fn | carried |
| MONGO-006 | accounts | `updatePreferencesAll(prefs)` | 915 | A08 | A03 · API3 | fn | carried |

### OS — Command execution (2)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OS-001 | notifications | `POST /api/v1/admin/announcements/send` | 78 | A05 | A03 | fn | carried |
| OS-002 | notifications | `pingWebhook(url)` | 88 | A05 | A03 | fn | carried |

### INJECT — Output injection (2)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| INJECT-001 | trading | `GET /api/v1/reports/trades-raw.csv` | 1236 | A05 | A03 | store | carried |
| INJECT-002 | notifications | `createLabeledAlert(label, …)` | 117 | A09 | A09 | fn | carried |

### XSS — Cross-site scripting (4)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| XSS-001 | notifications | `GET /api/v1/announcements/:id.html` | 79 | A05 | A03 | store, rpc | carried |
| XSS-002 | gateway | `GET /api/v1/profile/documents/file/:name/view` | 79 | A05 | A03 | store, rpc | carried, was `accounts` |
| XSS-003 | gateway | `GET /api/v1/public/status?name=` | 79 | A05 | A03 | fn | carried |
| XSS-004 | gateway | `GET /api/v1/admin/users.html` | 79 | A05 | A03 | store, rpc | carried, was `accounts` |

### FS — Files and paths (7)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| FS-001 | accounts | `GET /api/v1/profile/documents/file/:name` | 22 | A01 | A01 | fn | carried |
| FS-002 | accounts | `POST /api/v1/profile/documents/legacy?name=` | 22 | A01 | A01 | fn | carried |
| FS-003 | accounts | The same | 434 | A06 | A04 | logic | carried |
| FS-004 | trading | `GET /api/v1/reports/files/:name` | 22 | A01 | A01 | svc | carried |
| FS-005 | trading | *Go only:* `POST /api/v1/reports/bundle` | 22 | A01 | A01 | fn | Go-native |
| FS-006 | trading | *Go only:* `POST /api/v1/reports/bundle` | 732 | A01 | A01 | fn | Go-native |
| FS-007 | trading | `GET /api/v1/reports/files/:name` | 367 | A01 | A01 | svc | Go-native |

### SSRF — Request forgery (4)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SSRF-001 | notifications | `testWebhook(url)` | 918 | A01 | A10 · API7 | svc | carried |
| SSRF-002 | accounts | `POST /api/v1/profile/avatar` | 918 | A01 | A10 · API7 | fn | carried |
| SSRF-003 | notifications | `POST /api/v1/alerts/fetch` | 918 | A01 | A10 · API7 | fn | carried |
| SSRF-004 | notifications | *Go only:* `fetchAlertFeed(url)` | 367 | A01 | A10 · API7 | svc | Go-native |

### DESER — Deserialization and template evaluation (4)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DESER-001 | accounts | `POST /api/v1/auth/refresh` | 502 | A08 | A08 | svc | carried |
| DESER-002 | notifications | `createSmartAlert(expression)` | 95 | A05 | A03 | store | carried |
| DESER-003 | notifications | `POST /api/v1/admin/announcements/send` | 1336 | A05 | A03 | fn | carried |
| DESER-004 | notifications | *Go only:* `POST /api/v1/alerts/import.gob` | 502 | A08 | A08 | fn | Go-native |

### AUTH — Authentication (6)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AUTH-001 | accounts | `whoAmI` | 347 | A04 | A02 · API2 | svc | carried |
| AUTH-002 | accounts | `GET /api/v1/auth/whoami` | 347 | A04 | A02 · API2 | fn | carried |
| AUTH-003 | accounts | `quickSignIn` | 307 | A07 | A07 · API2 | logic | carried |
| AUTH-004 | accounts | `signOutLegacy` | 613 | A07 | A07 · API2 | logic | carried |
| AUTH-005 | accounts | `checkAccount` | 204 | A07 | A07 · API2 | logic | carried |
| AUTH-006 | accounts | `whoAmI` | 347 | A04 | A02 · API2 | svc | Go-native |

### ACCESS — Broken access control (11)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ACCESS-001 | accounts | `userPreferences(userId)` | 639 | A01 | A01 · API1 | logic | carried |
| ACCESS-002 | trading | `orderDetails(id)` | 639 | A01 | A01 · API1 | logic | carried |
| ACCESS-003 | accounts | `createUserAccount(input)` | 862 | A01 | A01 · API5 | logic | carried |
| ACCESS-004 | accounts | `PATCH /api/v1/profile` | 915 | A08 | A01 · API3 | fn | carried |
| ACCESS-005 | accounts | The `Me` RPC | 807 | A06 | A01 · API10 | fn | carried |
| ACCESS-006 | notifications | `alertsOf(userId)` | 639 | A01 | A01 · API1 | logic | carried |
| ACCESS-007 | trading | `setReferencePrice(symbol, price)` | 862 | A01 | A01 · API5 | logic | carried |
| ACCESS-008 | trading | `walletOf(userId)` | 639 | A01 | A01 · API1 | logic | carried |
| ACCESS-009 | trading | `creditWallet(userId, amount)` | 862 | A01 | A01 · API5 | logic | carried |
| ACCESS-010 | trading | `PATCH /api/v1/orders/:id` | 915 | A08 | A01 · API3 | fn | carried |
| ACCESS-011 | gateway | `checkAccount` (also `AUTH-005`) | 348 | A07 | A07 · API2 | fn | Go-native |

### COOKIE — Cookies and CSRF (4)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| COOKIE-001 | gateway | `POST /api/v1/auth/token` | 1004 | A02 | A05 | fn | carried, was `accounts` |
| COOKIE-002 | gateway | `POST /api/v1/auth/remember` | 1275 | A01 | A05 | fn | carried, was `accounts` |
| COOKIE-003 | gateway | `POST /api/v1/profile/preferences` | 352 | A01 | A05 | logic | carried |
| COOKIE-004 | gateway | `POST /api/v1/auth/token` | 525 | A06 | A04 | fn | Go-native |

### CRYPTO — Cryptography (5)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CRYPTO-001 | accounts | `signUp` | 759 | A04 | A02 | fn | carried |
| CRYPTO-002 | accounts | `recoverPassword` | 338 | A04 | A02 | fn | carried |
| CRYPTO-003 | accounts | `whoAmI`, through the legacy guard | 798 | A07 | A02 | fn | carried |
| CRYPTO-004 | notifications | Every RPC of `notifications` | 208 | A04 | A02 | fn | Go-native |
| CRYPTO-005 | notifications | *Go only:* `setWebhookSecret(secret)` | 323 | A04 | A02 | fn | Go-native |

### CONFIG — Configuration (4)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CONFIG-001 | gateway | `GET /api/v1/public/ticker` | 942 | A02 | A05 · API8 | fn | carried |
| CONFIG-002 | gateway | `GET /api/v1/public/status` | 693 | A06 | A05 · API8 | set | carried |
| CONFIG-003 | gateway | `GET /docs`, `GET /docs/json` | 200 | A01 | A05 · API9 | set | carried |
| CONFIG-004 | gateway | `GET /api/v1/debug`, `GET /debug/pprof/` | 215 | A10 | A05 · API8 | fn | carried |

### INFO — Information exposure (2)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| INFO-001 | accounts | `POST /api/v1/auth/token`, `quickSignIn` | 532 | A09 | A09 · API8 | fn | carried |
| INFO-002 | gateway | `GET /api/v1/public/diagnostics` | 209 | A10 | A05 · API8 | fn | carried |

### REDIR — Redirects (2)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| REDIR-001 | gateway | `GET /api/v1/auth/redirect?next=` | 601 | A01 | A01 | fn | carried |
| REDIR-002 | gateway | *Go only:* `POST /api/v1/auth/reset-link/legacy` | 644 | A05 | A03 | fn | Go-native |

### LOGIC — Business logic (5)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| LOGIC-001 | trading | `payout(amount)` | 20 | A05 | A04 · API6 | logic | carried |
| LOGIC-002 | trading | `payout(amount)` | 367 | A06 | A04 · API6 | logic | carried |
| LOGIC-003 | trading | `quickBuy(symbol, quantity, price)` | 840 | A06 | A04 · API6 | logic | carried |
| LOGIC-004 | trading | `convert(asset, amount: Float!)` | 682 | A06 | A04 | fn | carried |
| LOGIC-005 | trading | `matchOrder(orderId)` | 362 | A06 | A04 · API6 | logic | carried |

### INT — Integer handling (2)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| INT-001 | trading | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | 190 | A06 | A04 · API6 | fn | Go-native |
| INT-002 | trading | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | 197 | A06 | A04 · API6 | fn | Go-native |

### ERR — Error handling (3)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ERR-001 | trading | *Go only:* `withdrawFast(amount)` | 636 | A10 | A04 · API6 | logic | Go-native |
| ERR-002 | gateway | *Go only:* `DELETE /api/v1/admin/sessions/:userId` | 670 | A01 (A10) | A01 · API5 | fn | Go-native |
| ERR-003 | trading | *Go only:* `withdrawFast(amount)` | 390 | A10 | A04 · API6 | logic | Go-native |

### RE — Regular expressions (1)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| RE-001 | accounts | `updateDisplayName(name)` | 1333 | A05 | A03 | fn | carried |

### RES — Resource consumption (5)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| RES-001 | accounts | `usersAll(limit)` | 770 | A02 | A05 · API4 | fn | carried |
| RES-002 | trading | `allTrades(symbol, limit)` | 770 | A02 | A05 · API4 | svc | carried |
| RES-003 | gateway | The gateway's listener | 400 | A02 | A05 · API4 | set | Go-native |
| RES-004 | gateway | `POST /api/v1/profile/documents/legacy` (also `FS-002`, `FS-003`) | 770 | A02 | A05 · API4 | fn | Go-native |
| RES-005 | notifications | *Go only:* `POST /api/v1/alerts/import.gz` | 409 | A02 | A05 · API4 | fn | Go-native |

### SHARED — Shared state (3)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SHARED-001 | gateway | *Go only:* `GET /api/v1/me/summary` | 488 | A06 | A04 · API1 | svc | Go-native |
| SHARED-002 | accounts | `updateNotificationSettings(settings: String!)` (was `PROTO-002`) | 471 | A08 | A08 | svc | new, `formerly: PROTO-002` |
| SHARED-003 | notifications | `testWebhook(url)` (also `SSRF-001`) | 362 | A06 | A04 · API4 | logic | Go-native |

### GQL — GraphQL (7)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| GQL-001 | gateway | `POST`, `GET /graphql` | 200 | A01 | A05 · API8 | set | carried |
| GQL-002 | gateway | `POST /graphql` | 770 | A02 | A05 · API4 | set | carried |
| GQL-003 | gateway | `POST /graphql` | 307 | A07 | A07 · API6 | set | carried |
| GQL-004 | gateway | `POST /graphql` | 209 | A10 | A05 · API8 | set | carried |
| GQL-005 | gateway | `whoAmI: UserRecord` | 200 | A01 | A01 · API3 | rpc | carried, was `accounts` |
| GQL-006 | gateway | `giftOrder(toUserId, input)` | 639 | A01 | A01 · API1 | rpc | carried, was `trading` |
| GQL-007 | accounts | The RPCs for the gateway only: users by keys, the store's health | 306 | A07 | A05 · API9 | set, direct | carried, was `gateway` |

### GRPC — gRPC (8)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| GRPC-001 | notifications | The `notifications` server | 200 | A01 | A05 · API9 | set, direct | Go-native |
| GRPC-002 | trading | *Go only:* the `WatchOrders` RPC, a server stream | 862 | A01 | A01 · API5 | set, direct | Go-native |
| GRPC-003 | gateway | Every pass-through | 807 | A06 | A01 · API8 | svc | Go-native |
| GRPC-004 | trading | `orderLookup`, when the query fails | 209 | A10 | A05 · API8 | svc | Go-native |
| GRPC-005 | accounts | `POST /api/v1/profile/documents/legacy` | 770 | A02 | A05 · API4 | set | Go-native |
| GRPC-006 | trading | The `PlaceOrder` RPC | 20 | A05 | A04 · API6 | logic, direct | Go-native |
| GRPC-007 | gateway | Every resolver | 400 | A02 | A05 · API4 | svc | Go-native |
| GRPC-008 | notifications | `createLabeledAlert(symbol: "BTC")` (also `INJECT-002`) | 248 | A10 | A04 · API4 | fn | Go-native |

### TLS — Transport security (5)

| ID | Service | Operation | CWE | 2025 | 2021 · API | Span | Origin |
| --- | --- | --- | --- | --- | --- | --- | --- |
| TLS-001 | gateway | Every call to `notifications` | 295 | A07 | A02 | set | Go-native |
| TLS-002 | notifications | The `notifications` process | 321 | A04 | A02 | set | Go-native |
| TLS-003 | accounts | The `accounts` process | 319 | A04 | A02 | set, direct | Go-native |
| TLS-004 | trading | `trading`'s internal interceptor | 863 | A01 | A01 | logic, direct | Go-native |
| TLS-005 | accounts | The `accounts` listener | 326 | A04 | A02 | set | Go-native |

## 4. Retired

Each is an entry with `status: "not-ported"` and a `reason`, so the catalogue still answers for every ID of VCX-nestjs and a scanner run that reports one is scored as a false positive.

| ID | VCX-nestjs service | Reason |
| --- | --- | --- |
| PROTO-001 | accounts | Go has no prototype chain. Walking a path into a map is mass assignment, shown by `ACCESS-004`, `ACCESS-010` and `MONGO-006`; an ID means one weakness in both labs |
| PROTO-002 | accounts | As `PROTO-001`. Its operation, `updateNotificationSettings`, carries `SHARED-002` with `formerly: "PROTO-002"` |
| PROTO-003 | notifications | As `PROTO-001`. `setChannelByPath` and `setPreferenceByPath` stay in the API, built safely segment by segment, counted as safe operations |

## 5. Absent on purpose

Not in the catalogue; the lab's write-up says why, so the absence is not taken for an oversight: **XXE** (`encoding/xml` resolves no external entity); **the loop variable captured by a closure** (fixed in Go 1.22); **`unsafe` and cgo** (too far from an exchange's code to mean anything); **request smuggling** (`net/http` refuses the ambiguous framings).

## 6. Dependency pins

Candidates of the proposal's §6, for the dependency scanner alone: no scenario depends on a pin. Each is confirmed with `govulncheck` on the chosen version in Step 4 ([004](../specifications/004-dependency-pins/README.md)), and confirmed as *selected* with `GOWORK=off go list -m` in its service (B7). The snapshot `tests/expected-audit.json` ([ADR-013](../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)) lists every advisory of each version, and says for each whether the vulnerable symbol is **called**, the package **imported, symbol not called**, or the module **required, not imported**.

| Module | Advisory | Fixed in | Service | Patched sibling |
| --- | --- | --- | --- | --- |
| `google.golang.org/grpc` | GO-2026-4762 (`:path` without a leading slash bypasses authorization); GO-2024-2978 | 1.79.3 | one service's server, chosen in Step 4 against the generator pair (B6) | the other three |
| `github.com/golang-jwt/jwt/v4` | GO-2024-3250 | 4.5.1 | `accounts` (the legacy guard) | — |
| `github.com/golang-jwt/jwt/v5` | GO-2025-3553 | 5.2.2 | `accounts`, and `internal/rpcauth` as a minimum (A10) | gateway, `trading`, `notifications` |
| `go.mongodb.org/mongo-driver/v2` | GO-2026-5327, never reached | 2.4.2 | `accounts` | — |
| `golang.org/x/net` | GO-2024-3333 (`html`) | 0.33.0 | the service that reads HTML it is given (`notifications`, `fetchAlertFeed`) | gateway |
| `github.com/microcosm-cc/bluemonday` | GO-2022-0588 | 1.0.16 | a sanitizer counterpart of one `XSS` row, placed by Step 4 | a second sanitizer, if one exists |
| `github.com/expr-lang/expr` | to confirm (open item O1) | to confirm | `notifications` (`DESER-002`) | — |

Six are counted; `expr-lang/expr` becomes the seventh if `govulncheck` names an advisory for the version chosen (A9). The toolchain's own advisories (`crypto/tls`, `net/http`) are the owner's Q10: the default pins no old toolchain.

## 7. The catalogue entry

VCX-go's `catalog.schema.json` is VCX-nestjs's with seven fields added (proposal §7; the companion change to VCX-nestjs, A7 of the ambiguities note, adds the first five to both labs, and the sixth and the seventh are the key's own):

| Field | Type | Meaning |
| --- | --- | --- |
| `owasp.top10_2025` | `"A01"` … `"A10"` | The 2025 category, beside `top10` (2021) and `api` |
| `span` | an array of one or two of `fn`, `svc`, `store`, `rpc`, `set`, `logic`, `direct`; `direct` only beside another | How far the flaw's flow runs |
| `labs` | array of `"vcx-nestjs"`, `"vcx-go"` | The labs that carry the ID |
| `formerly` | an ID | The retired ID whose operation this entry took (`SHARED-002`) |
| `status` | adds `"not-ported"`, with a required `reason` | A retired ID |
| `signpost` | `true` where the weak operation's own name gives a hint; absent elsewhere | The key's own sixth field, hand-recorded with the row as `span` is, so that a score can be read knowing which rows are signposted: the lead's default, awaiting the owner's yes ([000a-two-repositories, D-19](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)) |
| `sites` | an array of the paths of the files that hold the row's pairs, one per site; required of an active entry, absent from a retired one | The key's own seventh field, hand-recorded with the row: the ground-truth check counts a row's switch lines against it, since the port map is prose a tool cannot read, and a reviewer reads it against the row's Sink cell. The lead's ruling of 2026-12-10, awaiting the owner's yes |

```json
{
  "id": "GRPC-003",
  "title": "Every incoming header copied into the outgoing metadata",
  "status": "active",
  "scanner": "SAST",
  "cwe": "CWE-807",
  "owasp": { "top10": "A01", "top10_2025": "A06", "api": "API8" },
  "span": ["svc"],
  "labs": ["vcx-go"],
  "service": "gateway",
  "surface": "rest",
  "operation": "every REST pass-through",
  "source": "gateway/<file from the port map>",
  "sites": ["gateway/<file that holds the pair>"],
  "flow": "r.Header -> restCall -> metadata.NewOutgoingContext: x-user-id reaches accounts.Me (ACCESS-005)",
  "safeControl": "gateway/<file of graphCall>",
  "documentation": "docs/vulnerabilities/grpc/GRPC-003.md",
  "test": "gateway/test/scenarios/grpc_test.go",
  "e2e": "tests/e2e/grpc_test.go",
  "expectedFinding": true
}
```

```json
{
  "id": "PROTO-001",
  "status": "not-ported",
  "reason": "Go has no prototype chain; the map walk is mass assignment, shown by ACCESS-004, ACCESS-010 and MONGO-006",
  "labs": ["vcx-nestjs"]
}
```

Every other field keeps its meaning from VCX-nestjs. `source` and `safeControl` hold the paths Step 0's port map names; a test under `<service>/test/` and an end-to-end test under `tests/e2e/` are required for every active entry. An entry's `test`, `e2e` and `documentation` name key-only files: a file whose whole reason to exist is an answer begins with the marker, and the publication removes it whole ([000a-two-repositories, D-5](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker)).
