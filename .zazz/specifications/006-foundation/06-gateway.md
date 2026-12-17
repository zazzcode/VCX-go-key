# 006-foundation, part 6 — the `gateway` schedule

## Contents

- [12. The `gateway` schedule: what is built and how it is checked](#12-the-gateway-schedule-what-is-built-and-how-it-is-checked)
- [13. The sequence, with skeletons](#13-the-sequence-with-skeletons)

Read [parts 1](01-reading-and-scope.md) and [2](02-decisions-and-rules.md) first; this part adds what is the gateway's own. Its contract is [the service specification](../../project/services/gateway.md), sections 1 to 6 and 8 to 10, and [its map page](../../project/port-map/gateway.md).

## 12. The `gateway` schedule: what is built and how it is checked

### 12.1 In numbers

Measured on 2026-12-16 at 15:59Z by the parity tool: **81 REST routes and 93 GraphQL operations** (41 queries, 52 mutations), beside the Go-only operations and routes of `gql/go-only.graphql` and `gql/go-only-routes.txt`. Of the routes, **26 are the gateway's own** — 14 safe and 12 that carry a scenario — and four operations served for a service have their sink here. With the reset-link pair of `008-go-native-weaknesses` (2026-12-17): 83 routes, **28 the gateway's own** — 15 safe and 13 that carry a scenario. The rest belong to the three services: 69 operations of `accounts`, 56 of `trading` and 38 of `notifications`. Today 97 of the 103 resolver functions answer `NOT_IMPLEMENTED`.

The gateway is built in **three slices, one a service**, each with the collection of the operations it lights. Its own endpoints and its settings are the last slice's. **Its start assembles what a row replaces**: `server.Dependencies` take the REST handlers and the GraphQL resolver through interfaces, made in the start, and each setting that has a row as a field, so that the switch line can put a safe path in its place ([D-10](02-decisions-and-rules.md#d-10--a-start-assembles-what-a-row-replaces-the-operations-and-the-settings)). The first slice builds the interfaces and the last the settings.

**What every resolver and every handler does** ([the service specification, section 4](../../project/services/gateway.md#4-the-operations-it-serves-for-a-service)): it decodes the arguments or the path, query and body into the RPC's request, with no validation of its own beyond the types; it calls the RPC through `graphCall` or `restCall`; it maps the reply and each error to VCX-nestjs's shape — the field names, the status codes, the error body `statusCode`, `message`, `error`; and it writes the response with the headers its row asks for. The joins pass the user's `id` to a gateway-only RPC with `x-internal-token`: `User.orders` from `trading.UserOrders`; `User.alerts`, `User.webhookUrl` and `User.notificationSettings` from `notifications`.

**Settings at their hardened value** (section 6, the third column), as plain code: introspection and the playground for the admin role alone; a fixed complexity limit and a depth rule; a JSON array refused, aliased root fields capped; the default error presenter, the detail logged; `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout` on the `http.Server`; the limiter keyed by `r.RemoteAddr`; `http.MaxBytesReader` on every route; CSP, `nosniff` and frame options on every route; and the client of every service verifying its certificate. Step 1 wrote each of these beside its plain form (`server_strict.go`, `graphql_strict.go`, `dial_verified.go`); the start uses the hardened one of each.

### 12.2 Unit 7 — `phase-6g-gateway-accounts`: the operations of `accounts`

| Path | New / Modified | Reason |
| --- | --- | --- |
| `gateway/graph/accounts.go`, `gateway/graph/schema.resolvers.go` | Modified | The 36 fields of `accounts`: each calls the RPC its row names through `graphCall`; `me` by the verified claims |
| `gateway/rest/auth.go`, `documents.go`, `profile.go`, `remember.go`, `issue_token.go`, `upload_legacy.go`, `document_file_view.go`, `users.go` | New / Modified | The 33 routes of `accounts` through `restCall`; the cookies, the content types and the attachment their rows ask for, each at its counterpart's technique: the sign-in cookie's attributes and `Cache-Control: no-store` on its token (`COOKIE-004`'s counterpart, by `008-go-native-weaknesses`), attachment and `nosniff` on a document's view |
| `gateway/test/` — the stub of `accounts`, the mapping tests | Modified / New | The stand-in answers a fixed reply an RPC, by the fake data, and records the request, the metadata and the context each call arrived with |
| `gateway/cmd/gateway/main.go`, `gateway/server/server.go`, `gateway/server/graphql.go` | Modified | `Dependencies` take the REST handlers and the GraphQL resolver through interfaces, both made in the start; `NewMux` registers what the value holds ([D-10](02-decisions-and-rules.md#d-10--a-start-assembles-what-a-row-replaces-the-operations-and-the-settings)) |
| `tests/e2e/accounts_test.go` | New, the lead's | Every operation of `accounts` through the whole lab |
| `postman/accounts/VCX-go.accounts.postman_collection.json` | Modified | A request an operation — 69 — each asserting the honest answer |

About nineteen to twenty-three files. **Criteria**, with [C1 to C6](02-decisions-and-rules.md#what-every-unit-shows-to-be-done):

- **AC-G1** — **Every operation calls the RPC its row names**, with the request it names, and maps the reply and each error to VCX-nestjs's shape. Verified by: the mapping tests of `gateway/test/`, `cd gateway && GOWORK=off go test -race -count=1 -tags integration ./...`, exit 0 — one test an operation, each reading the request the stub recorded and the body written.
- **AC-G2** — **Through the whole lab**, each operation answers with the fake data. Verified by: `GOWORK=off go test -race -count=1 -tags e2e ./tests/e2e/...`, its `accounts_test.go`.
- **AC-G3** — **The collection**: a request for each of the 69 operations, each with a test asserting the honest answer; no request names a weakness and none sends an attack. Verified by: `GOWORK=off go test -count=1 -tags collections ./tests/collections/...`, exit 0.
- **AC-G4** — **The seven operations of `accounts` whose scenario has its sink in the gateway** answer in this slice by their counterpart's technique ([D-1](02-decisions-and-rules.md#d-1--every-operation-is-built-safe-one-that-will-carry-a-scenario-is-built-as-its-safe-path)), as the service does for its own: the four with a sink in each, the service and the gateway — `whoAmI`, `checkAccount`, `POST /api/v1/auth/token`, `POST /api/v1/profile/documents/legacy` — and the three whose sink is the gateway's alone — `POST /api/v1/auth/remember`, `GET /api/v1/profile/documents/file/{name}/view`, `GET /api/v1/admin/users.html`. Verified by: the mapping tests and the end-to-end tests of the seven.
- **AC-G14** — **The gateway's value takes its handlers through interfaces.** A handler replaced on the value is the one that answers, for a route and for a GraphQL field; no handler is made inside `NewMux`. Verified by: a key-only test of `gateway/server` that puts a stand-in on the value and asks the mux for both.

### 12.3 Unit 8 — `phase-6h-gateway-trading`: the operations of `trading`

| Path | New / Modified | Reason |
| --- | --- | --- |
| `gateway/graph/trading.go`, `gateway/graph/schema.resolvers.go` | Modified | The 42 fields of `trading`, `User.orders` by the join; `placeOrder` validates nothing the service does not |
| `gateway/rest/trading.go`, `markets.go`, `reports.go` | New / Modified | The 14 routes of `trading`: the deposits and the ticks, the withdrawal, the two orders, the six reports, the two bundles |
| `gateway/test/` — the stub of `trading`, the mapping tests | Modified / New | As unit 7 |
| `tests/e2e/trading_test.go` | New, the lead's | Every operation of `trading` through the whole lab |
| `postman/trading/VCX-go.trading.postman_collection.json` | Modified | A request an operation — 56 |

About eleven to fourteen files. **Criteria**: [AC-G1](#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts) to [AC-G3](#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts) for the 56 operations of `trading`, each with its own number; and:

- **AC-G5** — **`giftOrder` is served for `trading` and its sink is here**: it calls `accounts.GetUser` for `toUserId` and then `trading.PlaceOrder` as the caller, never as the system — the counterpart's technique of its row. Verified by: its mapping test, reading the metadata the stub recorded.

### 12.4 Unit 9 — `phase-6i-gateway-rest`: the rest, and nothing left unimplemented

| Path | New / Modified | Reason |
| --- | --- | --- |
| `gateway/graph/notifications.go`, `gateway/graph/schema.resolvers.go`, `go-only.resolvers.go` | Modified | The 24 fields of `notifications`, the three joins by `user_id` with `x-internal-token`, and every Go-only field |
| `gateway/rest/notifications.go`, `announcements.go`, `announcement_html.go` | New / Modified | The 16 routes of `notifications`, the `gob` pair of `008-go-native-weaknesses` among them; their two lines in `gql/go-only-routes.txt` come with them |
| `gateway/rest/admin.go`, `continue.go`, `status.go`, `lab.go`, `public.go`, `debug.go`, `docs.go`, `redirect.go`, `revoke_sessions.go`, `summary.go`, `update_preferences_form.go`, `ratelimit.go`, `forwarded_key.go`, `reset_link.go`, `reset_link_legacy.go`, and the files the map names for them | New / Modified | The 28 routes of its own: the fifteen safe ones by their rows, the checked reset link of `008-go-native-weaknesses` among them; the thirteen that carry a scenario by their counterpart's technique; the reset-link pair's two lines in `gql/go-only-routes.txt` come with them |
| `gateway/server/server.go`, `graphql.go`, `headers.go`, `batch.go` | Modified | The settings at their hardened value, the start using the hardened form of each; each a field of `Dependencies`, set in the start and read where its Sink cell names ([D-10](02-decisions-and-rules.md#d-10--a-start-assembles-what-a-row-replaces-the-operations-and-the-settings)) |
| `gateway/graph/errors.go`, `gateway/rest/rest.go` | Modified | `notImplemented` and `NotImplemented`, and every use of them, go |
| `gateway/test/` — the stub of `notifications`, the mapping tests, the tests of its own endpoints | Modified / New | As unit 7; each own endpoint against the handler alone |
| `tests/e2e/notifications_test.go`, `tests/e2e/lab_test.go` | New / Modified, the lead's | The operations of `notifications`; a query whose fields come from all three services; reset; a clean stop with the outbound record |
| `postman/notifications/VCX-go.notifications.postman_collection.json`, `postman/gateway/VCX-go.gateway.postman_collection.json` | Modified | A request an operation: 40, and the gateway's 28 and the Go-only routes |

About twenty-six to thirty files; over the usual size because the last slice carries its own endpoints. Its body says so. **Criteria**, with C1 to C6:

- **AC-G6** — [AC-G1](#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts) to [AC-G3](#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts) for the 40 operations of `notifications`, and for the gateway's own routes in the `gateway` collection.
- **AC-G7** — **The fifteen safe endpoints do what their rows say**: health with each service's `Lab/Health`; the reset of the lab; the OpenAPI document for the admin alone and its public subset; the status page and its JSON; the two redirects and the checked reset link, built on the address the gateway listens on, the two preference routes with the token and `http.CrossOriginProtection`; the two tickers, the first masking a failure, the second with CORS from an allowlist; the diagnostics by an allowlist of keys. Verified by: a test a route in `gateway/test/`.
- **AC-G8** — **The thirteen that carry a scenario answer by their counterpart's technique**: the redirect only to a path with no host and no backslash; the reset link built on the address the gateway listens on and never on the caller's `Host`; `/docs` and `/docs/json` for the admin role; `/api/v1/debug` by the allowlist; the three public routes with the security headers and with a failure masked; the form route with the token required; no route under `/debug/pprof/`; `GET /api/v1/me/summary` by the verified claims; `DELETE /api/v1/admin/sessions/{userId}` by a check that returns; the remember cookie for a session and with `SameSite`; the document view with attachment and `nosniff`; the users page with every name escaped. Verified by: a test a route.
- **AC-G9** — **The settings hold at their hardened value**, each by a key-only test: an introspection request from a user is refused and one from an admin answers; a query past the complexity limit and one past the depth rule are refused; a JSON array is refused; an error's `extensions` hold no stack; a body past the limit is refused; a request with `X-Forwarded-For` is keyed by its address. And each setting that has a row is a field of `Dependencies`: `WithSafePaths`, asked with the weak value, answers the hardened one ([D-10](02-decisions-and-rules.md#d-10--a-start-assembles-what-a-row-replaces-the-operations-and-the-settings)). Verified by: `gateway/test/refused_test.go`, `settings_refused_test.go`, `gateway/server/safe_paths_test.go`.
- **AC-G10** — **Nothing answers `NOT_IMPLEMENTED`.** Verified by: `grep -rn -i 'notimplemented\|NOT_IMPLEMENTED' gateway/graph gateway/rest gateway/server` printing nothing but the generated `Unimplemented` types gqlgen writes; and the count of resolvers: 103, each calling an RPC or a handler.
- **AC-G11** — **Parity.** Verified by: `(cd gateway && GOWORK=off go run ./cmd/gateway -print-routes) > <file>`, then from the root `GOWORK=off go tool parity check -dir gql -schema gql/schema.graphql -schema gql/go-only.graphql -routes <file>`, exit 0; `gql/` byte-equal to the base.
- **AC-G12** — **The whole lab.** A query whose fields come from all three services answers through the gateway; mutual TLS on every hop; the reset of the lab; a clean stop with the outbound record. Verified by: `tests/e2e/lab_test.go`, `graph_test.go`.
- **AC-G13** — **The collections, counted.** The four hold a request for each of the 81 routes and each of the 93 operations, and for every Go-only operation and route; one command runs them all. Verified by: the collections command, exit 0; a count by a script of the four files' requests against the two parity lists and the Go-only lists, read in the run log.

## 13. The sequence, with skeletons

The three units are one after another; each begins when the one before is in review.

**TDD entry point of unit 7.** `gateway/test/mapping_test.go`, its first new test: the field `me` calls `CurrentUser` with no argument and maps the reply to the `User` type's fields. Today the resolver answers `NOT_IMPLEMENTED`.

7.1. The stub of `accounts`: a fixed reply an RPC, by the fake data.
7.2. The fields of `accounts`, a group a commit, a mapping test before each.
7.3. The routes of `accounts`; the cookies and the headers their rows ask for.
7.4. The lead's end-to-end file; the collection; the collections command.
7.5. C1 to C6; ready.

**Units 8 and 9** take the same five steps for their operations; unit 9 adds:

9.4. The own endpoints, a file a commit, a test before each; then the settings at their hardened value, each a field of `Dependencies` set in the start, the hardened form of each used by the start.
9.5. `notImplemented` and its uses go; parity; the count of the resolvers.
9.6. A fresh verifier over [AC-G1](#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts) to [AC-G14](#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts) and the definition of done of the whole step.

### Skeleton: a resolver

`gateway/graph/accounts.go`. Load-bearing: a resolver decodes, calls through `graphCall`, maps; it validates nothing the service does not, so that a request reaches the service as it was sent.

```go
// Me is the caller, from the token the gateway forwarded.
func (r *Resolver) me(ctx context.Context) (*generated.User, error) {
	reply, err := graphCall(ctx, r.clients.Accounts, func(c accountsv1.AccountsClient) (*accountsv1.User, error) {
		return c.CurrentUser(ctx, &accountsv1.CurrentUserRequest{})
	})
	if err != nil {
		return nil, graphError(ctx, err)
	}
	return userOf(reply)
}
```

### Skeleton: a REST handler

`gateway/rest/profile.go`. Load-bearing: a handler decodes the path, the query and the body into the request with no validation of its own; maps the reply and each error; writes the headers its row asks for.

```go
// updatePreferencesJSON sets the caller's preferences from a JSON body, the token of the form required.
func (h *Handlers) updatePreferencesJSON(w http.ResponseWriter, r *http.Request) {
	var body updatePreferencesBody
	if err := decodeJSON(w, r, &body, h.maxBody); err != nil {
		return
	}
	reply, err := restCall(r, h.clients.Accounts, func(c accountsv1.AccountsClient) (*accountsv1.User, error) {
		return c.UpdatePreferences(r.Context(), preferencesRequest(body))
	})
	if err != nil {
		writeGRPCError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, userBody(reply))
}
```
