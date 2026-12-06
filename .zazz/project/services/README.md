# Service specifications

The contract for each service: what it owns, its data, its client-facing operations and the RPC behind each, and every deliberate weakness with its protected counterparts. Each service is built and tested against its own specification, on its own.

| Specification | Service | Listener | Store | Scenarios |
| --- | --- | --- | --- | --- |
| [gateway.md](gateway.md) | `gateway`: the one schema, REST, `/docs`, every HTTP response, the gRPC clients | HTTP/1.1, `127.0.0.1:3000` | none | 26 |
| [accounts.md](accounts.md) | `accounts`: users, sign-in, sessions, profile, preferences, documents | gRPC/mTLS, `127.0.0.1:3101` | MongoDB | 31 |
| [trading.md](trading.md) | `trading`: markets, prices, wallets, orders, trades, reports | gRPC/mTLS, `127.0.0.1:3102` | MySQL | 27 |
| [notifications.md](notifications.md) | `notifications`: alerts, webhook deliveries, announcements | gRPC/mTLS, `127.0.0.1:3103` | SQLite in memory | 17 |

**101 scenarios in code**, and three retired IDs ([scenario-catalog.md](../scenario-catalog.md)). The scenario table of each specification is that service's table from section 5 of the owner's proposal, **row for row and unchanged**; Step 0's port map adds the file and the function and does not add, drop or move a row without the owner.

## Where the API comes from

The client-facing operations are those VCX-nestjs serves today — its built schemas and its gateway's routes, read from `main` at `fbf436a` on 2026-12-03 — plus the Go-only operations of [ADR-009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md). Where VCX-nestjs's design documents named an operation that was never built, it is not here: parity compares with what VCX-nestjs serves.

## The shape every service follows

- **A star.** The gateway talks to every service; services never call each other.
- **One door per service:** a gRPC listener over mutual TLS. A client-facing operation is a gateway resolver or handler that calls one RPC (sometimes two, where the gateway joins).
- **One shared entity.** `User`, owned by `accounts`, keyed by `id`; `trading` and `notifications` hold rows for the same fixed identifiers.
- **Built and tested alone.** A service's integration tests start it with its own store and call its RPCs with a gRPC client over a certificate the harness made.

## Shared conventions

| Concern | Rule |
| --- | --- |
| Identifiers | Strings; the fixed users are `u-admin`, `u-alice`, … |
| Wire types | `vcx.common.v1.Decimal` for money, `google.protobuf.Timestamp` for time, `google.protobuf.Struct` / `Value` for the `JSON` scalar |
| Money | Integer minor units |
| Tokens | HS256 JWT, claims `sub`, `sid`, `role`, in `authorization` or the `vcx_session` cookie, forwarded in metadata |
| Authentication | `internal/rpcauth`'s interceptors; each service lists its public methods |
| Authorization | A role check for `ADMIN`; an ownership check inside the service for anything chosen by `id` or `userId` |
| Input | `buf.validate` rules in the `.proto`, called first by the handler |
| Errors | A gRPC status with `vcx.common.v1.ErrorDetail`; never a stack |
| Pagination | `limit` defaults to 50, capped at 200 |
| Gateway-only methods | Need `x-internal-token`: `Lab.Reset`, and each service's list. `GQL-007` is the list `accounts` and `notifications` leave empty |

## Safe and vulnerable operations

1. **A vulnerable operation has at least one protected counterpart**, receiving the identical payload and staying inert; a setting has its hardened value.
2. **About one and a half safe operations for every vulnerable one** ([ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md)).
3. **Names in code are neutral.** These tables are the answer key.
4. **The vulnerable line carries a marker**: `// SQL-003 / CWE-89: …`.
5. **In the key, each row a client can reach has its switch line.** On 2026-12-06 the owner decided that `VCX-go` becomes two repositories: `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things. A row's switch line is the one commented-out line at the weak operation's own entry that swaps the weak operation for its protected counterpart; the port map's **Switch** column says where it stands. `VCX-go` keeps the weak operation and the counterpart alike (the lead's default, awaiting the owner's yes), and carries neither the marker, the switch line nor these tables ([ADR-015](../../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md)).
6. **A vulnerability is never fixed.**

### How operations are counted

A client-facing operation is counted once in the lab. A **vulnerable** operation counts in the service whose code holds its sink; one with sinks in two places (`POST /api/v1/auth/token`: `INFO-001` in `accounts`, `COOKIE-001` in the gateway) counts in the service. A **safe** operation counts in the service whose RPC does its work, even where its counterpart technique is the gateway's (the sign-in cookie's attributes, the attachment of `/documents/{id}/view`). The gateway counts its own endpoints and the operations that call no service's RPC for their classification. An RPC the gateway does not expose (`WatchOrders`, `Me`) counts where it is served.

The consequence: most of the gateway's 26 rows have counterparts counted in a service, so **the gateway's own ratio is below one** and the lab's is what [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) holds. Whether that is acceptable, or the ratio is held per service as in VCX-nestjs, is the owner's call ([ambiguities note, A15](../notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)). Each specification's **Counts** line follows this rule; Step 0's [port map](../port-map/README.md#3-counts) recounted them from file and function.

## How to read a scenario row

The columns are the proposal's (its §5.1): **Operation** as the gateway serves it (*Go only* where VCX-nestjs has none); **Go sink**, the line that carries the marker; **CWE**; **Top 10** as `2025 / 2021 · API`; **Span** ([ADR-006](../../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)); **Counterpart**, the protected operation or hardened value. Step 0's [port map](../port-map/README.md#2-how-to-read-a-row) adds the file and the function of each and, since 2026-12-06, the **Switch** column, which says where the row's switch line stands.
