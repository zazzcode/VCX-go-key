# 002d-gateway, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 6. Acceptance Criteria

- **AC1** — **The mapping.** Every operation of the schema and every route calls the RPC its service specification names, with the request it names, and maps the reply and each error to VCX-nestjs's shape. Verified by: `gateway/test/mapping_test.go` against stub services, for the reply and for each error that a safe input of an entitled caller brings — a record that does not exist, a duplicate — and by a key-only file for a refusal's shape — a caller not entitled, an input rejected, an attack — since a test that asserts a refusal is key-only ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs); the lead's default reading of it, awaiting the owner's yes).
- **AC2** — **The helpers.** `graphCall` sends only `authorization` and `cookie` on a fresh context; `restCall` copies every incoming header on the request's context; neither copies an incoming `x-internal-token`. Verified by: `gateway/test/helpers_test.go`.
- **AC3** — **Own endpoints.** Each of the 14 safe endpoints of the service specification §3 does what its row says. Verified by: `gateway/test/own_test.go`.
- **AC4** — **Every scenario, both directions.** For each of the 26 rows of §6.1, the payload to the vulnerable operation (or the setting) and to each counterpart (or the hardened twin); each sink line carries its marker. Verified by: `gateway/test/scenarios/*_test.go`.
- **AC5** — **A flaw is load-bearing.** One scenario per family: removing the flaw in a scratch change fails its exploit test; reverted. Verified by: the run log.
- **AC6** — **Parity green at every commit.** `go tool parity check` exits 0 against a gateway on stub services. Verified by: `gateway/test/parity_test.go`; CI.
- **AC7** — **Races.** `SHARED-001`'s test fails under `-race` on `/api/v1/me/summary` and passes on `me`. Verified by: `scenarios/shared_test.go`.
- **AC8** — **Counts, documentation, catalogue.** 14 safe, 15 vulnerable, 8 settings and helpers (or the port map's recount); one documentation module and one catalogue entry per scenario; `go tool scenario check` on the fragment exits 0. Verified by: the command; `doc-check`.
- **AC9** — **Static and scope clean.** `gofmt`, `go vet`, `staticcheck`; `git diff main --stat` lists only §3. Verified by: the commands.
- **AC10** — **Every row has its switch line, where its cell says.** For each of the 26 rows, at each site its Sink cell names, one pair: a physical line of live code and, directly under it, one switch line in the form [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) fixes, in the function the [map's Switch column](../../project/port-map/gateway.md#2-rows) names; what the swapped line calls or applies is what the cell says (D-15): the counterpart, an adapter, a key-only copy, or a setting's hardened value. 29 pairs in all, three rows having two sites. One pair of another page's row stands in this module too, `XSS-001`'s second site, in `announcementHTML`, as D-15 says. In a file `VCX-go` keeps, by the owner's decision of 2026-12-06 as the lead reads it ([000a, D-1](../000a-two-repositories/02-decisions-and-rules.md#d-1--two-repositories-one-application)), a scenario's ID is written on a switch line or a sink line only. Verified by: `go tool scenario check`, which [`000a-two-repositories`](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps), AC16, which it extends to count a pair at each site a row's Sink cell names; and the verifier, each cell against the code.
- **AC11** — **Every key-only file begins with the marker.** Each file that exists only for the key has the marker [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker) fixes as its first line: each file of `gateway/test/scenarios/`, each adapter and each key-only copy D-15 names and each of their tests, each documentation module. A `//lint:ignore` stands over a sink line only. Verified by: the first line of each file, read by the verifier; the check over the tree that would be published ([`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-13--the-check)), in the key's CI.
- **AC12** — **A scenario's tests are in key-only files.** No test outside `gateway/test/scenarios/` sends a payload of §6.1 to a vulnerable operation or asserts a value only the attack obtains; `mapping_test.go`, `helpers_test.go`, `own_test.go`, `parity_test.go` and `app_test.go` stay in both repositories, name no scenario's ID and assert no refusal; the file that maps a refusal's shape asserts one, and is key-only (AC1). Verified by: the verifier, by a search of `gateway/` for each payload of §6.1.
- **AC13** — **Both wirings.** In the copy of the tree with every pair of lines swapped, which the harness makes and builds and tests with the build tag `swapped` ([`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy); the harness [003-integration](../../specifications/003-integration/README.md) describes): the module builds; each row's one test asserts, by the constant `Swapped` of `internal/labtest`, the refusal at the weak operation's own route and the operation's honest use there; the counterpart's own route answers as §6.1's column says, in both wirings; and the whole suite passes, the functional files and parity included. Verified by: the key's CI job that builds the copy, on every pull request from Step 1's phase 7 ([`000a-two-repositories`](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps), AC14); the suite in both wirings, which is Step 3's.
- **AC14** — **The map page's Switch column equals the code.** For each row, the file, the function and the call or the value of its Switch cell are what the code holds; a name the builder cannot keep is a halt (§5, 17), never a silent change. Verified by: the verifier, cell by cell; `git diff main --stat`.

### 6.1 Scenario matrix (26)

The operation, sink, CWE, OWASP and span of each row are the [service specification's](../../project/services/gateway.md#7-scenarios--26); the payloads are refined here and may be refined again in the revision. One both-directions test per row: the identical payload to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value.

| ID | Operation | Payload → gained | Counterpart refuses it | Test |
| --- | --- | --- | --- | --- |
| GQL-001 | `POST`, `GET /graphql` | the full schema read without a token | Hardened: both for the admin role only | `gateway/test/scenarios/gql_test.go` |
| GQL-002 | `POST /graphql` | a nested query of depth 20 answered | Hardened: a complexity limit and a depth rule | `gateway/test/scenarios/gql_test.go` |
| GQL-003 | `POST /graphql` | one hundred `signIn` operations in one array | Hardened: the array refused, aliased root fields capped | `gateway/test/scenarios/gql_test.go` |
| GQL-004 | `POST /graphql` | a stack in `extensions` | Hardened: the default presenter, the detail in the log | `gateway/test/scenarios/gql_test.go` |
| GQL-005 | `whoAmI: UserRecord` | `passwordHash` in `whoAmI` | `me: User`: a reply type with no hash field | `gateway/test/scenarios/gql_test.go` |
| GQL-006 | `giftOrder(toUserId, input)` | an order owned by Bob placed by Alice | `placeOrder`: the user is the token's | `gateway/test/scenarios/gql_test.go` |
| CONFIG-001 | `GET /api/v1/public/ticker` | `Origin: http://evil.example` echoed with credentials | `GET /api/v1/partner/ticker`: an allowlist | `gateway/test/scenarios/config_test.go` |
| CONFIG-002 | `GET /api/v1/public/status` | no CSP on the public page | `GET /api/v1/status`: CSP, `nosniff`, frame options | `gateway/test/scenarios/config_test.go` |
| CONFIG-003 | `GET /docs`, `GET /docs/json` | the OpenAPI document read without a token | `GET /api/v1/admin/openapi.json` | `gateway/test/scenarios/config_test.go` |
| CONFIG-004 | `GET /api/v1/debug`, `GET /debug/pprof/` | an environment variable named `ZAZZLES_LAB_MARKER` read, and `/debug/pprof/cmdline` | `GET /api/v1/admin/diagnostics`: an allowlist of keys; pprof on no listener | `gateway/test/scenarios/config_test.go` |
| REDIR-001 | `GET /api/v1/auth/redirect?next=` | `next=//evil.example` and `next=/\evil.example` | `/auth/continue`; `/auth/continue-allowlisted` | `gateway/test/scenarios/redir_test.go` |
| XSS-003 | `GET /api/v1/public/status?name=` | `<script>window.__zazzles='zazzles-lab-marker'</script>` in `name` | `GET /api/v1/status`: `html/template` | `gateway/test/scenarios/xss_test.go` |
| XSS-002 | `GET /api/v1/profile/documents/file/:name/view` | an uploaded `text/html` document rendered inline | `/documents/:id/view`: attachment, `nosniff`, a type from an allowlist | `gateway/test/scenarios/xss_test.go` |
| XSS-004 | `GET /api/v1/admin/users.html` | a display name with that script | `/admin/directory.html`: the same template, no conversion | `gateway/test/scenarios/xss_test.go` |
| COOKIE-001 | `POST /api/v1/auth/token` | the cookie read by script | `POST /api/v1/auth/sign-in`: `HttpOnly`, `Secure`, `SameSite=Lax` | `gateway/test/scenarios/cookie_test.go` |
| COOKIE-002 | `POST /api/v1/auth/remember` | thirty days and no `SameSite` | `POST /api/v1/auth/session` | `gateway/test/scenarios/cookie_test.go` |
| COOKIE-003 | `POST /api/v1/profile/preferences` | a cross-origin form changing a preference | `/preferences/json`; `/preferences/csrf` behind `http.CrossOriginProtection` (Go 1.25) | `gateway/test/scenarios/cookie_test.go` |
| INFO-002 | `GET /api/v1/public/diagnostics` | a stack in the 503 body | `GET /api/v1/markets/ticker`: masked | `gateway/test/scenarios/info_test.go` |
| GRPC-003 | Every pass-through | `x-user-id: u-admin` reaching `accounts` | An allowlist: `authorization`, `cookie` | `gateway/test/scenarios/grpc_test.go` |
| GRPC-007 | Every resolver | a call still running after the client went away | The request's own context | `gateway/test/scenarios/grpc_test.go` |
| TLS-001 | Every call to `notifications` | a server with a self-made certificate accepted for `notifications` | The clients for `accounts` and `trading`: the run's authority in `RootCAs`, `ServerName` set | `gateway/test/scenarios/tls_test.go` |
| ERR-002 | *Go only:* `DELETE /api/v1/admin/sessions/:userId` | a user's sessions revoked by a non-admin who received 403 | `GET /api/v1/admin/diagnostics`: the same check, with `return` | `gateway/test/scenarios/err_test.go` |
| SHARED-001 | *Go only:* `GET /api/v1/me/summary` | one user's summary answered with another's claims under concurrent requests, and `-race` failing | `me`: the claims carried in the request's context | `gateway/test/scenarios/shared_test.go` |
| ACCESS-011 | `checkAccount` (also `AUTH-005`) | a thousand guesses with a new `X-Forwarded-For` each | `requestPasswordReset`: keyed on `r.RemoteAddr` | `gateway/test/scenarios/access_test.go` |
| RES-003 | The gateway's listener | a slow-header connection held open | Hardened: an `http.Server` with its four timeouts | `gateway/test/scenarios/res_test.go` |
| RES-004 | `POST /api/v1/profile/documents/legacy` (also `FS-002`, `FS-003`) | a body past the limit read whole | `POST /api/v1/profile/documents/checked` | `gateway/test/scenarios/res_test.go` |

Rows whose technique crosses into a service (`GRPC-003` → `ACCESS-005`, `GQL-006`, `XSS-002`, `XSS-004`, `ERR-002`) are proven here against stub services and again end to end in Step 3. `GQL-005`, `ACCESS-011`, `COOKIE-001` and `RES-004` are counted in `accounts` (the counting rule) and built here.

### 6.2 The same test in both wirings

The matrix is what each row's one test asserts as committed. In the copy of the tree with every pair of lines swapped, the same test sends the same requests and asserts, by the constant `Swapped` of `internal/labtest`, the refusal at the weak operation's own route and the operation's honest use there; the counterpart's column holds in both wirings. So the whole suite passes in both. What each row answers swapped is the [map's §2a](../../project/port-map/gateway.md#2a-switch-lines), row by row. The matrix's lines are as they were.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- `internal/labdata` — the fixed users, balances, markets; the only fake data.
- The service specification §3 — the seed this service adds.
- Markers: `zazzles-lab-marker`, `42`, the repository's `go.mod`, a file the test creates in its temporary directory.
- The service specifications §4–§5 of `accounts`, `trading`, `notifications` — the RPC behind every operation.
- VCX-nestjs's gateway collection — the expected bodies and status codes where it has them.

Automated tests:

- `gateway/test/mapping_test.go` — AC1: table of operation → RPC → request → reply → body, grown service by service; the honest use of every operation, passing in both wirings (D-14). `VCX-go` keeps it. By the owner's decision of 2026-12-06 nothing in it says which operations are weak, and it sends only safe inputs ([D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). By the lead's default reading of that decision, awaiting the owner's yes, it asserts no refusal: every test that asserts a refusal is key-only, whoever's operation it is, and it keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer — the reply, and an error that such an input brings, as a record that does not exist or a duplicate, mapped to VCX-nestjs's shape (AC1).
- `gateway/test/errors_test.go` — AC1: the mapping of a refusal's shape to VCX-nestjs's — a caller not entitled, an input rejected, an attack — as the gateway maps each. A key-only file, since a test that asserts a refusal is key-only: its first line is the marker, and it exists in `VCX-go-key` alone. Its name is the builder's.
- `gateway/test/helpers_test.go` — AC2.
- `gateway/test/own_test.go` — AC3.
- `gateway/test/scenarios/<family>_test.go` — AC4, AC7, AC10 to AC13: each row's one test, passing in both wirings (D-14). A key-only file: its first line is the marker, and it exists in `VCX-go-key` alone, `VCX-go` being produced from the key by a tool that removes five things.
- `gateway/**/*_switch_test.go` — AC11: the test of each adapter and of each key-only copy, which calls it as committed, with its row's request and an honest one. Key-only files.
- `gateway/test/parity_test.go` — AC6.

Existing coverage intentionally reused:

- `app_test.go` from Step 1 — kept green; proves the service starts alone, mTLS, the pattern RPC.
- `internal/rpcauth` and `internal/labnet` unit tests — prove the counterparts' interceptors and guard; scenario tests assert behaviour through the service, not those units again.

Manual verification:

- A curl reproduction per scenario against the gateway on stub services (D-9), recorded; run again end to end in Step 3.
