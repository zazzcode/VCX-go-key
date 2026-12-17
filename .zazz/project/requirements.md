# Requirements

Numbered so that specifications can cite them and tests can name them. The last column is the step that delivers the requirement, as numbered in the [implementation plan](implementation-plan.md). The functional requirements FR-1 to FR-5 are those of VCX-nestjs, word for word where the behaviour is the same, because the client-facing API is the contract.

Since the owner's decision of 2026-12-06 there are two repositories: `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things ([ADR-015](../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md)). Every requirement below is met in the key, where the catalogue, the documentation of a scenario, the ground truth and the exploit tests are. `VCX-go` keeps the application whole, so FR-1 to FR-7 hold in it as in the key, and holds none of what says where a flaw is (FR-9.9). That it keeps the whole application is the lead's default, awaiting the owner's yes.

## Functional requirements

### Accounts and identity — `accounts`

| ID | Requirement | Step |
| --- | --- | --- |
| FR-1.1 | The administrator creates a user account with an email address, a display name and a password | 2 |
| FR-1.2 | A user signs in with email and password, through the GraphQL mutation `signIn` and through `POST /api/v1/auth/sign-in`, which also sets a session cookie | 2 |
| FR-1.3 | A user signs out, and the session is revoked | 2 |
| FR-1.4 | A user reads and updates a limited set of own profile fields, and own preferences | 2 |
| FR-1.5 | The administrator reads any user and lists users | 2 |
| FR-1.6 | A user uploads a document and downloads own documents | 2 |

### Money — `trading`

| ID | Requirement | Step |
| --- | --- | --- |
| FR-2.1 | Every user has a wallet: a dollar balance and a balance for each of the five coins | 2 |
| FR-2.2 | The administrator credits a user's dollar wallet with an amount greater than zero | 2 |
| FR-2.3 | A user reads own balances and own ledger | 2 |
| FR-2.4 | A user withdraws dollars from own wallet, within the available balance and the daily limit | 2 |
| FR-2.5 | Every balance change writes a ledger entry with its kind, asset, amount and reference | 2 |

### Markets — `trading`

| ID | Requirement | Step |
| --- | --- | --- |
| FR-3.1 | Five markets exist: BTC, ETH, SOL, XRP and DOGE against USD | 2 |
| FR-3.2 | Each market has a reference price that moves on a price tick | 2 |
| FR-3.3 | The administrator triggers a price tick. The same number of ticks always gives the same prices | 2 |

### Trading — `trading`

| ID | Requirement | Step |
| --- | --- | --- |
| FR-4.1 | A signed-in user places a market order, which fills immediately at the reference price | 2 |
| FR-4.2 | A signed-in user places a limit order. Its funds are taken at once. It is filled by a tick that crosses its price. Cancelling it refunds the funds | 2 |
| FR-4.3 | A user cancels an own open order | 2 |
| FR-4.4 | Any caller reads the markets and the recent trades of a market | 2 |
| FR-4.5 | A user reads own orders and trades, through `orders`, `trades` and `User.orders` in the graph | 2 |
| FR-4.6 | Placing an order is one transaction in one service. It needs no other service | 2 |

### Notifications — `notifications`

| ID | Requirement | Step |
| --- | --- | --- |
| FR-5.1 | A user creates, lists and deletes a price alert: a market, a direction and a threshold | 2 |
| FR-5.2 | A user sets a webhook URL and can send a test delivery to it | 2 |
| FR-5.3 | `evaluateAlerts(prices)` evaluates every enabled alert against the prices it is given, and delivers to a crossed alert's webhook. The client calls it after a price tick | 2 |
| FR-5.4 | Every delivery attempt is recorded with its status and error | 2 |
| FR-5.5 | The administrator creates and sends an announcement | 2 |

### API surface

| ID | Requirement | Step |
| --- | --- | --- |
| FR-6.1 | The gateway serves one GraphQL schema at `POST` and `GET /graphql`, owned by the gateway and resolved by calls to the services over gRPC | 1 |
| FR-6.2 | `User` carries the fields VCX-nestjs's composed schema gives it: those of `accounts`, `orders` from `trading`, and `alerts`, `webhookUrl` and `notificationSettings` from `notifications`. The gateway resolves each from the service that owns it | 1, 2 |
| FR-6.3 | The gateway serves under `/api/v1` every REST route VCX-nestjs serves, its own and those it passed through, with the same path, method, status, headers that matter (cookies, content type, content disposition) and JSON shape | 1, 2 |
| FR-6.4 | The services listen on loopback only, speak gRPC over TLS only, and ask every caller for a certificate the run's authority signed, except where a scenario says otherwise | 1 |
| FR-6.5 | The gateway serves an OpenAPI document for its REST routes | 2 |
| FR-6.6 | **No service calls another service.** The gateway talks to every service | 1 |
| FR-6.7 | **Schema parity.** The schema VCX-go serves equals the one VCX-nestjs serves, type for type and argument for argument, once the operations listed as Go only are set aside by name | 1 |
| FR-6.8 | **Route parity.** The REST routes VCX-go serves equal those of VCX-nestjs, once the routes listed as Go only are set aside by name | 1 |
| FR-6.9 | Every RPC is defined once, in `proto/`, and its Go code is generated by `buf` and committed | 1 |
| FR-6.10 | Every gateway call to a service carries a deadline of 10 seconds and no retry; a service that does not answer is `SERVICE_UNAVAILABLE` | 1 |
| FR-6.11 | A service's error reaches the client in the shape VCX-nestjs gives it: the NestJS body in REST, `extensions.code` in the graph | 1 |

### Lab operations

| ID | Requirement | Step |
| --- | --- | --- |
| FR-7.1 | One command makes the run's authority and certificates, starts both engines, the three services and the gateway in order, and stops all of them | 1 |
| FR-7.2 | `POST /api/v1/lab/reset` returns every store to its fake data | 1 |
| FR-7.3 | `GET /api/v1/health` reports each service and each store | 1 |
| FR-7.4 | Ports, the engines' cache and the run's secrets come from environment variables, with defaults that are safe on loopback. The start command generates the secrets and the certificates for a run, in memory | 1 |
| FR-7.5 | Fake data: the administrator, five users with starting balances, five markets with reference prices, and enough orders, trades and alerts for every query to return something. The fake users have fixed identifiers shared by every service through `internal/labdata` | 1, 2 |
| FR-7.6 | After the stop, no engine process, no temporary data directory and no certificate file remain | 1 |
| FR-7.7 | The launcher downloads and checks both engine binaries before it opens any listener | 1 |
| FR-7.8 | For a person's gRPC client, the launcher writes the run's authority certificate and the `tool` client certificate and key (A3, approved by the owner on 2026-12-04) beside its temporary directory, and removes them at stop | 1 |

### Lab content

| ID | Requirement | Step |
| --- | --- | --- |
| FR-8.1 | Every deliberate weakness is a scenario with an ID in the catalogue, with its span | 2 |
| FR-8.2 | Every vulnerable operation has a protected counterpart that receives the identical payload and stays inert; a second one wherever a second technique exists. A setting has its hardened value | 2 |
| FR-8.3 | About one and a half safe operations for every vulnerable one. At least one | 2 |
| FR-8.4 | Every category of OWASP Top 10:2025, Top 10:2021 and API Security Top 10:2023 is covered | 2, 4 |
| FR-8.5 | Vulnerable module versions are pinned in one service each, with patched versions in other services as controls where the lab has a use for the module | 4 |
| FR-8.6 | Every scenario has documentation: the flaw explained, reproduction with curl or Postman (or `grpcurl` for a `direct` row), the counterparts compared, and the tests | 2 |
| FR-8.7 | Ground truth is generated: source hashes and scanner expectations from the catalogue, the audit snapshot from `govulncheck -json` | 1, 4 |
| FR-8.8 | Every family of three or more whose weakness is a data flow (`SQL`, `MONGO`, `XSS`, `FS`, `SSRF`, `DESER`, `RES`) keeps at least one `fn` row and at least one `svc`, `store` or `rpc` row | 0, 2 |
| FR-8.9 | The three retired IDs are catalogue entries with `status: "not-ported"` and the reason | 1 |
| FR-8.10 | Every row a client can reach has its pair in the key, where its row of the port map says: one commented-out switch line under a live line, at each site the row names, that swaps the weak operation for its protected counterpart; none is allowed only where nothing wires the weak operation to an entry (`GRPC-006`). Every file that exists only for the key begins with the key-only marker; in a file the publication keeps, a scenario's ID is written on its switch line and its sink marker only | 2, 3 |

**A dated note, 2026-12-16: since [001a-the-switch](../specifications/001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this page describes a commented line, a pair or a swap — in FR-8.10 above, and in FR-9.5, FR-9.8 and FR-9.9 below — it has the form before that record. This page is revised whole as the first commit of its own branch.

### Tests and automation

| ID | Requirement | Step |
| --- | --- | --- |
| FR-9.1 | Unit tests sit beside the code as `*_test.go` and run with `go test` | 1 |
| FR-9.2 | **Each service has integration tests that start that service alone**, with its own store, and call it with a gRPC client over a certificate the harness makes: every operation of its specification, each scenario in both directions | 2 |
| FR-9.3 | End-to-end tests run through the gateway with all four processes up | 1, 3 |
| FR-9.4 | Postman collections cover the functional flows and one request per scenario, and run under Newman. Every request goes to the gateway | 1, 3 |
| FR-9.5 | CI runs format, vet, staticcheck, unit, integration, end-to-end, Newman, schema parity and the ground-truth checks on every pull request, in the key; from Step 1's phase 7, the published tree and the swapped copy as well | 1, 3 |
| FR-9.6 | `SHARED-001` and `SHARED-003` each have a test that fails under `-race` on the vulnerable operation and passes on the counterpart | 2 |
| FR-9.7 | The gateway collection of VCX-nestjs, as committed there, runs unchanged against VCX-go and passes | 3 |
| FR-9.8 | The suites pass in both wirings: as the key is committed, and against the swapped copy the harness makes, built and tested with the build tag `swapped` and never linted. One test per scenario passes in both | 1, 3 |
| FR-9.9 | `VCX-go` holds no answer. The publication removes the five things — every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each sink line — and nothing else, and a check fails the build if any survives | 1, 5 |

## Non-functional requirements

| ID | Requirement | Checked by |
| --- | --- | --- |
| NFR-1 | Every listener binds `127.0.0.1` | An end-to-end test and a startup assertion |
| NFR-2 | All data is synthetic. Exploit proofs use harmless markers | Review |
| NFR-3 | At runtime the lab depends on no external service; the two engine binaries are the only downloads | The outbound record, asserted at stop |
| NFR-4 | Given the same fake data and the same requests, every result is identical | An end-to-end test that runs the same script twice after reset |
| NFR-5 | The code is idiomatic Go 1.27: `gofmt`, `go vet` and `staticcheck` with zero warnings, outside the lines a scenario marks | CI, review; in `VCX-go`, where nothing marks a line and nothing silences the linter, `staticcheck`'s findings are information |
| NFR-6 | Every dependency is an exact version in its module's `go.mod`, with `go.sum` committed. Every tool is a `tool` directive of the root module | A test over the `go.mod` files |
| NFR-7 | After the binaries are cached, the lab is up in under 60 seconds; CI in under 10 minutes | Measured in CI |
| NFR-8 | In the functional baseline, bad input never ends a service, and logs carry no passwords or tokens | Tests, review |
| NFR-9 | No telemetry; no third-party call of the lab's own | Review; the outbound record |
| NFR-10 | Catalogue entries point at files that exist; registered files match their hashes | `go tool scenario check` |
| NFR-11 | Nothing is added that matters only for an application that stays up | Review |
| NFR-12 | A document or a code file stays under about 400 lines; generated code is exempt | `go tool size check` |
| NFR-13 | A service module requires no other service's module, and imports no other service's generated client; only the gateway holds clients | A test over `go.mod` files and imports |
| NFR-14 | A service brings no dialer or resolver of its own: its outbound traffic goes through the shared, recorded one | A test over imports and a review rule |
| NFR-15 | Generated code is committed, excluded from the size rule and the hash ground truth | `go tool size check`, `go tool scenario check` |

## Out of scope

- A user interface; persistence; deployment, scaling, monitoring
- Calls between services; HTTP on a service
- Matching orders against each other, partial fills, streaming prices to a client
- Real identity providers, email, a payment rail
