# 002d-gateway, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Built against pushed protos and stub services](#d-1--built-against-pushed-protos-and-stub-services)
  - [D-2 — `graphCall` and `restCall`](#d-2--graphcall-and-restcall)
  - [D-3 — `GET /api/v1/me/summary`](#d-3--get-apiv1mesummary)
  - [D-4 — `DELETE /api/v1/admin/sessions/{userId}`](#d-4--delete-apiv1adminsessionsuserid)
  - [D-5 — `giftOrder`](#d-5--giftorder)
  - [D-6 — The batch transport](#d-6--the-batch-transport)
  - [D-7 — `/debug/pprof/`](#d-7--debugpprof)
  - [D-8 — Error mapping](#d-8--error-mapping)
  - [D-9 — Documentation reproductions](#d-9--documentation-reproductions)
  - [D-10 — The key is what is built; nothing safe is left out](#d-10--the-key-is-what-is-built-nothing-safe-is-left-out)
  - [D-11 — A switch line swaps one line, and both wirings build](#d-11--a-switch-line-swaps-one-line-and-both-wirings-build)
  - [D-12 — A direct call, an adapter, or a key-only copy](#d-12--a-direct-call-an-adapter-or-a-key-only-copy)
  - [D-13 — A counterpart's protection is inside its function](#d-13--a-counterparts-protection-is-inside-its-function)
  - [D-14 — One test per scenario, passing in both wirings](#d-14--one-test-per-scenario-passing-in-both-wirings)
  - [D-15 — The switch lines of the 26 rows](#d-15--the-switch-lines-of-the-26-rows)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Built against pushed protos and stub services

**Decision.** Each service builder pushes its `.proto` first; until a service's proto is pushed, its resolvers stay stubs. Unit and gateway tests run against stub gRPC servers built from the generated code, recording the metadata and context each call arrived with. A later RPC change reaches this branch through the lead.

**Why.** Four builders work at once; the protos are the contract between them. Stub services let the gateway prove its mapping without a running service.

### D-2 — `graphCall` and `restCall`

**Decision.** become what the service specification §5 says: `graphCall` the allowlist and `context.Background()` (`GRPC-007`); `restCall` every header copied and the request's context (`GRPC-003`). Neither copies an incoming `x-internal-token`.

**Why.** Each helper is the other's counterpart, so `GRPC-003` and `GRPC-007` each have one on the other surface (A13).

### D-3 — `GET /api/v1/me/summary`

**Decision.** (Go only) calls `accounts.Me` through `restCall`, so a client's `x-user-id` reaches it (`ACCESS-005`), and `trading.MyWallet`; its handler keeps the claims on a field of a shared value (`SHARED-001`).

**Why.** VCX-nestjs has no edge route to its internal `me`; a Go-only route is the only honest way to reach `ACCESS-005` from the edge (A11, A13).

### D-4 — `DELETE /api/v1/admin/sessions/{userId}`

**Decision.** (Go only) calls `accounts.RevokeSessions` as the system after a role check that writes 403 and does not return (`ERR-002`).

**Why.** `ERR-002` is the missing `return` after `http.Error`; it needs a route where the call after the check does harm.

### D-5 — `giftOrder`

**Decision.** calls `accounts.GetUser` for `toUserId`, then `trading.PlaceOrder` as the system with `owner_id: toUserId` (`GQL-006`).

**Why.** The flaw is choosing the owner from an argument; `trading` honours `owner_id` only for system calls (002b D-5).

### D-6 — The batch transport

**Decision.** (`GQL-003`) is a hand-written `graphql.Transport` that accepts a JSON array; its counterpart refuses arrays and caps aliased root fields.

**Why.** gqlgen has no batch transport; teams write one, which is the flaw (`GQL-003`).

### D-7 — `/debug/pprof/`

**Decision.** is mounted on the public mux by a blank import (`CONFIG-004`); the counterpart, `/api/v1/admin/diagnostics`, is on no pprof listener. The route list already names it (A8).

**Why.** A blank import on the public mux is the Go form of `CONFIG-004`; it is listed as Go only so parity holds (A8).

### D-8 — Error mapping

**Decision.** as [service-communication §9](../../architecture/service-communication.md#9-deadlines-failures-and-errors); the REST body is VCX-nestjs's (`statusCode`, `message`, `error`), checked against the VCX-nestjs collection's expectations where they exist.

**Why.** The VCX-nestjs collection must pass unchanged in Step 3 (SC12); the error body is part of that contract.

### D-9 — Documentation reproductions

**Decision.** with curl against `go tool start` once the services a row needs are merged; until then against the gateway started with stub services by the harness, recorded in the run log, and run again in Step 3.

**Why.** The services are built in parallel; stub services let the reproduction run now, and Step 3 runs it against the real lab.

### D-10 — The key is what is built; nothing safe is left out

**Decision.** Step 2d builds `VCX-go-key`: every operation of the service specification, each vulnerable operation with its switch line, each file that exists only for the key marked as such. `VCX-go` is produced from the key, later and by a tool that removes five things and nothing else; nothing is written twice and nothing is left out here. This deliverable writes the switch lines of its 26 rows, and a row is this deliverable's where its sink is. The switch lines of the rows sunk in `accounts`, `trading` and `notifications` stand in those services' own handlers and are their builders' to write, in the same commit as each row: the gateway builder does not expect to write them, and writes none. One pair of a `notifications` row stands in this module all the same, at `XSS-001`'s second site, and is this deliverable's (D-15).

**Why.** The owner decided the two repositories on 2026-12-06; what `VCX-go` loses had two readings; the owner answered the same day, and what goes beyond the owner's words is the lead's default, awaiting the owner's yes. The gateway's counterparts are the exchange's ordinary features — `signIn` at its own route, `me`, `placeOrder`, `status` — so building the weak application without them would break the shared UI and end API parity with VCX-nestjs. Rejected: building the two repositories apart, which would let them drift; and the gateway builder's writing a line inside a service's handler, which is that service's file.

### D-11 — A switch line swaps one line, and both wirings build

**Decision.** Each row has its switch line: one comment line in the form [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) fixes — the prefix `//switch`, the row's ID, a colon, one statement — directly under one physical line of live code, in the function the [map's Switch column](../../project/port-map/gateway.md#2-rows) names. The line above it is never blank or a comment, and the swap keeps the function valid Go. A row whose Sink cell names two sites has a pair at each, and the publication removes all of them: `GQL-004`, `CONFIG-003` and `CONFIG-004`. One pair of another page's row stands in this module: `XSS-001`'s second site, in `announcementHTML`, under the line that writes the page bytes as `text/html`; the swapped line writes them as `announcementPage` writes its own, with the CSP that counterpart adds (below the table). A line inside a call's argument list is allowed; a line of a composite literal is not one of the two, so a row's weak value is one value, set by one statement. `CONFIG-004`'s second site is a blank import: its pair stands on the import line, and the switch line's statement is empty. Illustrative:

```go
	http.Redirect(w, r, next, http.StatusFound) // REDIR-001 / CWE-601: //host and /\host pass the check
	//switch REDIR-001: continueTo(w, r, next)
```

```go
	return http.ListenAndServe(addr, s.handler) // RES-003 / CWE-400: no timeout of any kind
	//switch RES-003: return strictServer(addr, s.handler).ListenAndServe()
```

Swapped, the statement does one of two things: it returns the counterpart's answer, and every name the lines below it use is declared above the live line; or it declares the same names as the live line, and the lines below are the same in both wirings. So a twin's weak answer is made through one statement — a call to a function of the twin's own file where that answer takes more than one line — and nothing only the weak path uses is computed above it. A row's weak value is one value, set by one statement. A twin's file keeps a live use of each package its swapped line uses, and its handler keeps every local in use; where no honest second use exists, the builder stops and asks (halt 15). In a file `VCX-go` keeps, a scenario's ID is written on a switch line or a sink line only.

**Why.** The harness comments one line and uncomments one line, and nothing else: a name only the commented line declared, or an import only it used, fails the copy's build. Rejected: a switch line that replaces a block, which a student could not swap by hand and the harness could not find.

### D-12 — A direct call, an adapter, or a key-only copy

**Decision.** What the swapped line calls follows from whether the counterpart can serve the route:

- **The counterpart directly**, where the request and the reply are the route's own, or are made the same by the services' protos — a twin RPC may reuse its counterpart's request and reply messages, which is preferred. Twelve rows: `GQL-006`, `CONFIG-001`, `CONFIG-003`, `CONFIG-004`, `REDIR-001`, `XSS-003`, `XSS-004`, `COOKIE-001`, `COOKIE-003`, `INFO-002`, `ACCESS-011`, `RES-004`.
- **A short adapter**, a key-only file named for its operation, where the counterpart serves the route once the request or the reply is converted. It composes existing safe operations and holds no logic of its own. Two rows: `GQL-005`, `XSS-002`.
- **A key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique**, where the counterpart cannot serve the route through a short adapter. Five rows: `GRPC-003`, `GRPC-007`, `ERR-002`, `SHARED-001`, `COOKIE-002`. It is changed in the same commit as its twin, and the row's note in the map names the line that differs.
- For a setting, **the hardened value the counterpart holds**: seven rows.

Each key-only file a swapped line calls has a test of its own, a key-only file beside it: as committed its only caller is a comment, so that test is its one live use, and no `//lint:ignore` is written over it. A `//lint:ignore` stands over a sink line only. A switch line names no package its file does not already import for live code.

**Why.** The routes, the schema and the replies stay as they are: only the inside of the operation changes. The counterpart is already written, tested and claimed in its own right, so it is called wherever it can serve the route; an adapter only converts, so the swapped entry does what the counterpart does when it is called directly; where neither can serve the route, one line of the weak operation's own code is replaced rather than a new safe operation written. Rejected: a second implementation inside the switch line, which would be safe code no scenario tests; a twin and its counterpart given one request or one reply message at the gateway, which would change the API; an unexported key-only function no test calls, which the linter would report as unused in the key.

### D-13 — A counterpart's protection is inside its function

**Decision.** A swapped line calls the counterpart's function directly, and a direct call does not pass through the middleware on its route. So each counterpart's protection is its own code, in the function the Counterparts cell names: the role check of `adminOpenAPI` and of `diagnostics` is one function of `admin.go`, which writes the 403 and says false; the limit is applied in `uploadChecked`; the cookie attributes are `signIn`'s own; the check of `http.CrossOriginProtection` is the first statement of `updatePreferencesChecked`, so that the direct call of `COOKIE-003`'s swapped line is refused as its route is. A counterpart written so that its protection lives only on its route is rewritten, never the switch line.

**Why.** A counterpart whose protection sat only in middleware would be called swapped and refuse nothing, and the copy with every switch line swapped would still answer the attack — found in Step 3, on a row built in Step 2. Writing the protection where the function is costs nothing as committed, since each route registers the function as it is. Rejected: an adapter that wraps every counterpart in its route's middleware — one per row, each restating the route table.

### D-14 — One test per scenario, passing in both wirings

**Decision.** Each row has one test, `Test<ID>`, in `gateway/test/scenarios/<family>_test.go`, and it passes in both wirings. It sends the same request to the weak operation's own route and asserts by the constant `Swapped` of `internal/labtest` — false as committed, true in the copy the harness builds with the build tag `swapped` ([`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)): as committed, the exploit, naming what was gained; swapped, the refusal, naming why, and the operation's honest use at that same route. The counterpart's own route is tested in both wirings with the identical payload. So the whole suite passes in both wirings, and no harness reads a test's name. The honest use is also `gateway/test/mapping_test.go`'s, which `VCX-go` keeps: every route and field with an honest request, as committed asserting the RPC behind it and the reply. That file sends no scenario's payload, asserts no value only the attack obtains — not `whoAmI`'s `passwordHash`, not the cookie's missing `HttpOnly` — and names no scenario's ID. By the owner's decision of 2026-12-06 nothing in `mapping_test.go` says which operations are weak: it sends only safe inputs, tests the honest use of every operation, weak and safe, in one style, beside every safe RPC, and asserts only what holds in both wirings ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). It maps, beside the reply, each error that a safe input of an entitled caller brings — a record that does not exist, a duplicate — and no refusal: a refusal's shape is mapped in a key-only file, by the lead's default reading of that decision, awaiting the owner's yes (AC1). In the copy it passes: at a twin's route it asserts the same request and the same reply at the API.

**Why.** One test that passes in both wirings is one test to maintain, and the copy's suite is read like any other: green or not. The honest use lives also outside the key-only files because it reveals nothing — a test of honest use is not an exploit test — and `VCX-go` needs it as much as the key: the functional suites are what prove the copy still answers the same API.

### D-15 — The switch lines of the 26 rows

Where each line stands, under which live line, what it does swapped, the key-only file it names, what the operation answers swapped, and the reading taken where two were open. The proof of each row in both wirings is the [map's §2a](../../project/port-map/gateway.md#2a-switch-lines); the payloads are [§6.1](03-criteria-and-tests.md#61-scenario-matrix-26)'s, as they were. In the table, `server/`, `graph/`, `rest/` and `clients/` are under `gateway/`. Three rows have a pair at each of two sites, and five call a key-only function. Below the table, the one pair of another page's row that stands in this module.

| ID | The switch line stands in | Directly under the live line that | Swapped, the line | Its key-only file | Swapped, the operation answers | Reading taken, and why |
| --- | --- | --- | --- | --- | --- | --- |
| GQL-001 | `server/graphql.go` · `defaultSettings` | opens introspection and the playground to any caller | sets the value `strictSettings` holds | none | introspection for the admin role only | One statement per row, not one line for the four GraphQL settings: swapping this row's must not harden the other three |
| GQL-002 | `server/graphql.go` · `defaultSettings` | sets no complexity limit and no depth rule | sets the limits `strictSettings` holds | none | a depth-20 query refused | The row's weak value is one value, set by one statement |
| GQL-003 | `server/batch.go` · `(batchTransport).Do` | takes every operation of a JSON array | hands the body to the batch rule `strictSettings` holds | none | the array refused, aliases capped | The sink's own line: a Switch cell names a function of its row's cells, and one line there covers every operation the array runs |
| GQL-004 | `server/graphql.go` · `presentError`; `recoverPanic` | puts `debug.Stack()` in `extensions`; keeps the stack in the error it recovers | presents the error as `strictSettings` holds; returns the recovered error as it holds it | none | no stack in `extensions`; the detail in the log | One pair at each of the row's two sites, each on the sink's own line, as the row names no wiring function |
| GQL-005 | `graph/who_am_i.go` · `(*Resolver).whoAmI` | returns the record of the `accounts.WhoAmI` reply | returns `whoAmIFromMe(ctx)` | `graph/who_am_i_switch.go` · `whoAmIFromMe`, an adapter that calls `(*Resolver).me` and shapes its `User` as a `UserRecord` | a `UserRecord` with no hash | An adapter: the request is the same and the reply type differs |
| GQL-006 | `graph/gift_order.go` · `(*Resolver).giftOrder` | places the order as the system, with `owner_id: toUserId` | returns `(*Resolver).placeOrder(ctx, input)` | none | the caller's own order | Direct: the same `input`, the same `Order`; `placeOrder` is the counterpart the cell names |
| CONFIG-001 | `rest/public.go` · `publicTicker` | echoes `Origin`, credentials allowed | calls `partnerTicker(w, r)` | none | the ticker, `Origin` not echoed | — |
| CONFIG-002 | `server/server.go` · `publicMux` | gives the public scope back with no header middleware | gives it back behind `secureHeaders` | none | the public page with CSP, `nosniff`, frame options | — |
| CONFIG-003 | `rest/docs.go` · `docs`; `docsJSON` | serves the document with no check, in each handler | calls `adminOpenAPI(w, r)`, in each | none | the document to an admin only, on both routes | One pair at each of the row's two sites |
| CONFIG-004 | `rest/debug.go` · `debugInfo`; the pprof import in `server/server.go` | answers `os.Environ()` and the build info; registers pprof on the public scope | calls `diagnostics(w, r)`; has an empty statement | none | the allowlist to an admin and a refusal to others; pprof on no listener | One pair at each of the row's two sites; the second stands on an import line (D-11) |
| REDIR-001 | `rest/redirect.go` · `redirect` | `http.Redirect(w, r, next, 302)` | calls `continueTo(w, r, next)` | none | a refusal of a `next` with a host or a backslash | `continueTo`, the first of the cell's two; `continueAllowlisted` stays its own route |
| XSS-003 | `rest/public.go` · `publicStatus` | writes the page with `name` unescaped | calls `status(w, r)` | none | the page escaped | — |
| XSS-002 | `rest/document_file_view.go` · `documentFileView` | answers with the uploader's type, inline | calls `documentFileViewByID(w, r)` | `rest/document_file_view_switch.go` · `documentFileViewByID`, an adapter that finds the document by its stored name and calls `documentView` | an attachment, `nosniff`, an allowlisted type | An adapter: the keys differ, a stored name and an `id` |
| XSS-004 | `rest/users_html.go` · `usersHTML` | converts the display name with `template.HTML` | calls `directoryHTML(w, r)` | none | the page escaped | — |
| COOKIE-001 | `rest/issue_token.go` · `issueToken` | answers the sign-in and sets the cookie with `HttpOnly` false | calls `signIn(w, r)` | none | `HttpOnly`, `Secure`, `SameSite=Lax` | Direct: the same credentials and the same payload. Swapped, the route calls `SignIn`; GraphQL `quickSignIn` remains `AUTH-003`'s and `INFO-001`'s operation |
| COOKIE-002 | `rest/remember.go` · `remember` | sets the remember cookie, thirty days, no `SameSite` | calls `rememberAsSession(w, r)` | `rest/remember_switch.go` · `rememberAsSession`: `remember`'s own code, its cookie line replaced by `createSession`'s | the session's cookie attributes; `Remember`'s reply as before | A key-only copy: the two routes call two RPCs whose replies differ, so `createSession` cannot serve this one. A direct call if the accounts builder makes `Remember` reuse `CreateSession`'s messages |
| COOKIE-003 | `rest/update_preferences_form.go` · `updatePreferencesForm` | takes the form on the cookie alone | calls `updatePreferencesChecked(w, r)` | none | 403 to a cross-origin form | Direct: the same form and the same reply, the protection being inside the counterpart (D-13) |
| INFO-002 | `rest/public.go` · `publicDiagnostics` | answers a failure with the stack | calls `ticker(w, r)` | none | the masked 503 | — |
| GRPC-003 | the handler of `GET /api/v1/profile/me`, in `rest/profile.go` | calls `RestCall` | calls `restCallAllowlisted` on the same arguments | `clients/rest_call_switch.go` · `restCallAllowlisted`: `RestCall`'s own code, its header line replaced by `GraphCall`'s allowlist | the allowlist, on the request's context | One caller of every pass-through; a key-only copy, because `GraphCall` calls on a fresh context. Below |
| GRPC-007 | the resolver of `User.orders`, in `graph/trading.go` | calls `GraphCall` | calls `graphCallOnRequest` on the same arguments | `clients/graph_call_switch.go` · `graphCallOnRequest`: `GraphCall`'s own code, its context line replaced by `RestCall`'s, the request's own | the request's context, the allowlist kept | One caller of every resolver; a key-only copy, because `RestCall` copies every header. Below |
| TLS-001 | `clients/dial.go` · `dialNotifications` | builds the credentials with `InsecureSkipVerify: true` | builds them as `dialVerified` does | none | a self-made certificate refused | The sink's own statement, not the wiring in `main`, which the row's cells do not name |
| ERR-002 | `rest/revoke_sessions.go` · `revokeSessions` | writes 403 and does not return | calls `revokeSessionsChecked(w, r)` | `rest/revoke_sessions_switch.go` · `revokeSessionsChecked`: `revokeSessions`'s own code, its check line replaced by `diagnostics`', with `return` | 403, and no revocation | A key-only copy: `diagnostics` cannot serve a `DELETE`; its check is what the cell's "the same check, with `return`" names |
| SHARED-001 | `rest/summary.go` · `(*summary).ServeHTTP` | keeps the claims on the shared value | calls `summaryForCaller(s, w, r)` | `rest/summary_switch.go` · `summaryForCaller`: `ServeHTTP`'s own code, its claims line replaced by `me`'s, the request's own | the caller's own claims | A key-only copy: `me` answers a `User`, not the summary, so it cannot serve the route |
| ACCESS-011 | `graph/check_account.go` · `(*Resolver).checkAccount` | calls `forwardedKey` | calls `remoteKey` | none | limited by the connection's address | The handler's statement: the sink is a helper the row says the resolver calls |
| RES-003 | `server/server.go` · `Run` | `http.ListenAndServe` | serves on the server `strictServer` builds | none | a slow-header connection closed | — |
| RES-004 | `rest/upload_legacy.go` · `uploadLegacy` | `io.ReadAll(r.Body)` with no limit | calls `uploadChecked(w, r)` | none | 413 past the limit | — |

**The two helper rows, exactly.** `RestCall` is `GRPC-003`'s sink and `GRPC-007`'s counterpart; `GraphCall` is `GRPC-007`'s sink and `GRPC-003`'s counterpart ([the map's README, §2](../../project/port-map/README.md#2-how-to-read-a-row)). A switch line is in the handler that calls a helper, not in the helper; for a helper that every handler of its surface calls, one caller is named, so that each line is in a function of its own. Neither `rest_call.go` nor `graph_call.go` holds a switch line, and neither function is other than it is today in either wiring. So:

- `GRPC-003`'s switch line is in the handler of `GET /api/v1/profile/me` (`rest/profile.go`), under its statement that calls `RestCall`. Swapped, the statement calls `restCallAllowlisted` on the same arguments.
- `GRPC-007`'s switch line is in the resolver of `User.orders` (`graph/trading.go`), under its statement that calls `GraphCall`. Swapped, the statement calls `graphCallOnRequest` on the same arguments.
- Neither swapped line calls the other helper. `GraphCall`, called from a REST route, would drop the request's context, and `RestCall`, from a resolver, would copy every header: each would carry the other row's flaw to that caller, and a switch line inside a helper that called the other would switch off its counterpart role for the other row. Each swapped line calls a key-only copy of its own helper with its one weak line replaced by the other's technique (D-12), and the copy takes its helper's arguments, so that the one line swaps.
- So a swapped line defeats its own row at its caller and nothing else changes there: no test is kept away from either caller, and the tests of the helpers themselves (AC2) are the same in both wirings.
- The two callers are named by route and field, which parity fixes; their function names are the builder's.

**Why.** The rule puts a helper's switch line in the handler, where the student sees the difference at an entry. Inside the helper it would be one line for every route of the gateway, and a line that swapped one helper for the other would take the counterpart from the other row: each is weak where the other is strong.

**`XSS-001`'s second site has its pair here.** The row is the `notifications` page's, catalogued once there, and its Sink cell names two sites: `notifications` building the page bytes with `text/template`, and this module writing them as `text/html`. The first pair is in `notifications`, under `AnnouncementHtml`'s call to `pages.Text`. The second stands in `rest/announcement_html.go`, under the line of `announcementHTML` that writes the bytes as `text/html`; swapped, that line writes them as `announcementPage` writes its own, with the CSP that counterpart adds, and no adapter. The builder of this module writes the line, the file being its module's; the row's first pair, its test and its write-up are [`002c`](../002c-notifications/02-decisions-and-rules.md#d-15--the-17-switch-lines)'s, one end-to-end test covering both sites ([000a-two-repositories, D-2](../000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is): a pair at each site). Committed, the route answers the bytes as `text/html` with no CSP; swapped, with the CSP of `announcementPage`'s own route.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2d-gateway`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `gateway/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd gateway
GOWORK=off go tool gqlgen generate
GOWORK=off go test -race ./...
GOWORK=off go vet ./...
gofmt -l .
go tool parity check   # from the root, against a gateway on stub services
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the proto (pushed at once, for the gateway builder), the store and fake data, each safe operation group, **each scenario (one scenario, one commit: its marker, a pair of lines at each site of its sink, the adapter or the key-only copy the row has, with its test, its own test, its documentation module, its catalogue entry)**, a documentation module finished after its scenario — and every file that exists only for the key begins with the marker from its first commit. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: VCX-nestjs's client schema and routes (parity); its JSON shapes, status codes and error body; the RPCs the three service builders push.
- Conventions in §1.d.
- Acceptance criteria in §6.
- The switch lines of the 26 rows: their form, the function each stands in and what each statement calls (D-11, D-15), and with them the pair of `XSS-001`'s second site, in `announcementHTML`; the key-only marker on every file that exists only for the key.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization — and, of the switch lines, only the function names of the two callers the helper rows name by route and field, and the name inside an adapter or a key-only copy
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry. A name the map's Switch column uses and the builder cannot keep is not adapted: it is a halt (below, 17), because the map is the lead's file and AC14 reads the column against the code.

### Run Log

Maintain the run log at `.zazz/ephemeral/002d-gateway-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002d-gateway-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `gateway` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent (the builder) | §3 | AC1–ACn, each exit code |
| Shared files, catalogue merge | Step 2 coordinator (the lead) | everything shared | merged catalogue; answers to halts |
| Review | Verifier Agents | read only | PASS/FAIL per AC and per axis |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the service specification). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each. A fresh verifier sub-agent also runs §12's per-AC check.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A shared file blocks a scenario (ask the lead; do not edit it).
10. A row cannot be built where the port map places it.
11. A count of the service specification §8 cannot hold.
12. A service's pushed RPC differs from its service specification (tell the lead; build against the specification's shape until resolved).
13. Parity cannot stay green without editing `gql/`.
14. A counterpart cannot be swapped in directly, through a short adapter, or through a key-only copy with its weak line replaced: a row whose weak line cannot be named, or whose copy would differ from its twin by more than that line.
15. A row's swap cannot be one line under the live one, or the swap would not leave the function valid Go; or a swap leaves the copy with every switch line swapped not building for a reason the twin's file cannot honestly repair — an import or a local the live line alone uses.
16. A key-only file would have to be one that can carry no marker, outside the paths [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) lists.
17. A switch line of one of this deliverable's rows would have to stand outside `gateway/`, in a shared file or in a service's handler; a name the map's Switch column uses cannot be kept; or a scenario's test would have to live outside `gateway/test/scenarios/`.
