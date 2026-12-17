# `trading` — service specification

**Module:** `github.com/zazzcode/VCX-go/trading` · **Listener:** gRPC over mTLS, `127.0.0.1:3102` · **Store:** MySQL, database `vcx_trading`
**Proto:** `proto/trading/v1/`, package `vcx.trading.v1`, service `Trading` · **Builder:** Step 2b, branch `phase-2b-trading`
**Status:** written in Step 0, 2026-12-03, from the owner's proposal §5.5. The scenario table is the proposal's; the RPC names are this specification's.

## Contents

- [1. What it owns](#1-what-it-owns)
- [2. Data](#2-data)
- [3. Fake data](#3-fake-data)
- [4. Client-facing operations and their RPCs](#4-client-facing-operations-and-their-rpcs)
- [5. RPCs the gateway does not expose](#5-rpcs-the-gateway-does-not-expose)
- [6. Server settings and the two pools](#6-server-settings-and-the-two-pools)
- [7. Scenarios — 31](#7-scenarios--31)
- [8. Counts and pins](#8-counts-and-pins)
- [9. Tests](#9-tests)
- [10. Out of scope](#10-out-of-scope)

## 1. What it owns

Markets and prices, wallets and the ledger, deposits and withdrawals with their daily limits, orders and trades, and the reports built from them. Money lives here, so that placing an order needs one service. It calls no other service. It builds the CSV and JSON bytes of a report; the gateway writes them.

## 2. Data

Tables in MySQL, reached through `database/sql` with `go-sql-driver/mysql`, and through GORM for `SQL-002`, `SQL-004` and their counterparts ([ADR-010](../../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)).

| Entity | Fields | Indexes |
| --- | --- | --- |
| `markets` | `symbol` (`BTC-USD`), `base_asset`, `quote_asset`, `reference_price`, `ticked_at` | unique `symbol` |
| `wallets` | `user_id`, `asset`, `balance` (`BIGINT`) | unique (`user_id`, `asset`) |
| `ledger_entries` | `user_id`, `asset`, `amount` (signed), `kind`, `reference`, `created_at` | (`user_id`, `created_at`) |
| `orders` | `user_id`, `symbol`, `side`, `type`, `limit_price`, `quantity`, `memo`, `status`, `created_at`, `updated_at` | (`symbol`, `status`), (`user_id`, `created_at`) |
| `trades` | `order_id`, `tick_id`, `user_id`, `symbol`, `side`, `price`, `quantity`, `fee`, `executed_at` | (`symbol`, `executed_at`), unique (`order_id`, `tick_id`) |
| `price_ticks` | `symbol`, `previous_price`, `new_price`, `created_at` | (`created_at`) |
| `reports` | `user_id`, `kind`, `stored_name`, `created_at` | `user_id` |
| `daily_limits` | `user_id`, `amount` | unique `user_id` |

How money moves is VCX-nestjs's: a deposit credits USD; a withdrawal debits it within the balance and the daily limit; a market order fills at the reference price; a limit order takes its funds at once and is filled by a tick that crosses it; a cancel refunds. Every change writes a ledger entry.

## 3. Fake data

| Data | Values |
| --- | --- |
| Starting dollars | alice 10,000.00, bob 5,000.00, carol 2,500.00, dave 1,000.00, erin 500.00; every coin 0 |
| Daily limits | alice, bob, carol 2,000.00; **dave and erin have no row** (`ERR-001`) |
| Markets | BTC-USD 65,000.00, ETH-USD 3,200.00, SOL-USD 150.00, XRP-USD 0.50, DOGE-USD 0.12 |
| Orders, trades | Two resting limit orders and three trades per market, from different users; one plain-text `memo` |
| Reports | One per user, under `REPORTS_DIR` in the run's temporary directory |

## 4. Client-facing operations and their RPCs

**Kind**: S safe, V vulnerable here, G its sink is the gateway's (counted there). Callers: P public, U user, A admin.

### GraphQL

| Operation | Kind | Caller | Scenario | RPC |
| --- | --- | --- | --- | --- |
| `markets(q): [Market!]!` | S | P | | `ListMarkets`: bound, wildcards escaped |
| `marketsByAssets(assets): [Market!]!` | S | P | | `MarketsByAssets` |
| `settlementPrice(symbol): Decimal!` | S | P | | `SettlementPrice`: `Prepare` with `?` |
| `highPrice(symbol): Decimal!` | S | P | | `HighPrice`: `?` placeholders |
| `trades(symbol, orderBy, limit, offset): [Trade!]!` | S | P | | `ListTrades`: GORM `Where("symbol = ?")`, `clause.OrderByColumn` from the enum, capped |
| `tradesNamed(symbol, side, limit, offset): [Trade!]!` | S | P | | `TradesNamed`: GORM with `sql.Named` |
| `wallet: [Wallet!]!` | S | U | | `MyWallet` |
| `ledger(asset, limit, offset): [LedgerEntry!]!` | S | U | | `MyLedger` |
| `wallets(userId): [Wallet!]!` | S | A | | `Wallets` |
| `orders: [Order!]!` | S | U | | `MyOrders` |
| `order(id): Order` | S | U | | `GetOrder`: ownership checked |
| `orderByReference(ref): Order` | S | U | | `OrderByReference`: `?`; a mapped status on error (`GRPC-004`'s counterpart) |
| `ordersAmong(ids): [Order!]!` | S | U | | `OrdersAmong`: one `?` per id, the caller bound |
| `User.orders: [Order!]!` | S | U | | `UserOrders` |
| `tickPrices: [Market!]!` | S | A | | `TickPrices`: a transaction with row locks |
| `deposit(userId, amount): [Wallet!]!` | S | A | | `Deposit` |
| `withdraw(amount): [Wallet!]!` | S | U | | `Withdraw`: a conditional `UPDATE`; no limit row is the default, any other error refuses |
| `placeOrder(input): Order!` | S | U | | `PlaceOrder` (the gateway validates; see `GRPC-006`) |
| `buyAtMarket(symbol, quantity): Order!` | S | U | | `BuyAtMarket`: the handler validates |
| `updateOrder(id, input): Order!` | S | U | | `UpdateOrder`: `memo` only |
| `cancelOrder(id): Order!` | S | U | | `CancelOrder` |
| `settleOrder(orderId, tickId): Order` | S | A | | `SettleOrder`: the unique key refuses a repeat |
| `convertExact(asset, amount): Decimal!` | S | U | | `ConvertExact`: a decimal type, a rounding mode |
| `orderLookup(id: String!): Order` | V | U | SQL-001, GRPC-004 | `OrderLookup` |
| `tradeHistory(input): [Trade!]!` | V | U | SQL-002 | `TradeHistory` |
| `searchMarkets(q): [Market!]!` | V | P | SQL-003 | `SearchMarkets` |
| `tradesSorted(symbol, sortBy, sortDir): [Trade!]!` | V | P | SQL-004 | `TradesSorted` |
| `volumeFor(symbol): Decimal!` | V | P | SQL-005 | `VolumeFor` |
| `feesPaid(symbol): Decimal!` | V | U | SQL-006 | `FeesPaid` |
| `ordersByIds(ids): [Order!]!` | V | U | SQL-007 | `OrdersByIds` |
| `walletOf(userId): [Wallet!]!` | V | U | ACCESS-008 | `WalletOf` |
| `orderDetails(id): Order` | V | U | ACCESS-002 | `OrderDetails` |
| `allTrades(symbol, limit: Int!): [Trade!]!` | V | P | RES-002 | `AllTrades` |
| `convert(asset, amount: Float!): Decimal!` | V | U | LOGIC-004 | `Convert` |
| `setReferencePrice(symbol, price): Market!` | V | U | ACCESS-007 | `SetReferencePrice` |
| `creditWallet(userId, amount): [Wallet!]!` | V | U | ACCESS-009 | `CreditWallet` |
| `payout(amount): [Wallet!]!` | V | U | LOGIC-001, LOGIC-002 | `Payout` |
| `quickBuy(symbol, quantity, price): Order!` | V | U | LOGIC-003 | `QuickBuy` |
| `matchOrder(orderId): Order!` | V | A | LOGIC-005 | `MatchOrder` |
| `giftOrder(toUserId, input): Order!` | G | U | (GQL-006 in the gateway) | `PlaceOrder` as the system, with `owner_id` set to `toUserId`: the RPC honours `owner_id` only on a call carrying `x-internal-token`, so the flaw is the gateway's choice of owner |
| *Go only:* `withdrawFast(amount: Decimal!): [Wallet!]!` | V | U | ERR-001 | `WithdrawFast` |
| *Go only:* `placeLotOrder(symbol: String!, side: Side!, lots: Int!): Order!` | V | U | INT-001 | `PlaceLotOrder` |

### REST, served by the gateway

| Route | Kind | Caller | Scenario | RPC |
| --- | --- | --- | --- | --- |
| `POST /api/v1/admin/deposits` | S | A | | `Deposit` |
| `POST /api/v1/admin/prices/tick` | S | A | | `TickPrices` |
| `POST /api/v1/wallets/withdraw` | S | U | | `Withdraw` |
| `PUT /api/v1/orders/{id}` | S | U | | `ReplaceOrderMemo`: `memo` copied by name |
| `PATCH /api/v1/orders/{id}` | V | U | ACCESS-010 | `PatchOrder`: the body as bytes |
| `GET /api/v1/reports` | S | U | | `ListReports` |
| `GET /api/v1/reports/{id}` | S | U | | `GetReport`: the name from the database |
| `GET /api/v1/reports/file/{name}` | S | U | | `ReportFile`: `os.Root` |
| `GET /api/v1/reports/files/{name}` | V | U | FS-004 | `ReportFiles` |
| `GET /api/v1/reports/trades.csv` | S | U | | `TradesCsv`: a leading `= + - @` prefixed with `'` |
| `GET /api/v1/reports/trades.json` | S | U | | `TradesJson` |
| `GET /api/v1/reports/trades-raw.csv` | V | U | INJECT-001 | `TradesRawCsv` |
| *Go only:* `POST /api/v1/reports/bundle` | V | U | FS-005 | `ImportBundle`: the zip as bytes |
| *Go only:* `POST /api/v1/reports/bundle/checked` | S | U | | `ImportBundleChecked`: `os.Root` |

## 5. RPCs the gateway does not expose

| RPC | Called by | Kind | Scenario |
| --- | --- | --- | --- |
| `WatchOrders` (server stream of the caller's order updates) | A gRPC client with a certificate | V | GRPC-002: no stream interceptor |
| `PlaceOrder`, called directly | A gRPC client with a certificate | V | GRPC-006: the handler never calls the validator |
| `vcx.common.v1.Lab/Health`, `Lab/Reset` | The gateway | gateway-only, `x-internal-token` **required** | `GQL-007`'s hardened value |
| `grpc.health.v1.Health/Check` | The launcher | — | — |

## 6. Server settings and the two pools

| Setting | Value here | Hardened value | Scenario |
| --- | --- | --- | --- |
| Interceptors | `internal/rpcauth`'s **unary** chain only: `grpc.ChainUnaryInterceptor(…)`, no `ChainStreamInterceptor` | Both chains, as `accounts` and `notifications` | GRPC-002 |
| Caller's name | An internal interceptor of this service that accepts any certificate the run's authority signed as the gateway's | `rpcauth.CallerName`, the name checked against the method's caller | TLS-004 |
| Internal token | `rpcauth.InternalToken`, constant time; gateway-only methods listed | — | `GQL-007`'s and `CRYPTO-004`'s hardened values |
| Recovery | `rpcauth.Recover` | — | `GRPC-008`'s hardened value |
| Errors | `status.Error(codes.Internal, err.Error())` in `OrderLookup` | A mapped status, the detail in the log | GRPC-004 |
| Pools | The main pool; a legacy pool with `multiStatements=true`, used by the seven `SQL` twins | The main pool only | (each `SQL` write-up says what stacked statements add) |

## 7. Scenarios — 31

The proposal's §5.5, with four rows added on the owner's word of 2026-12-17, by `008-go-native-weaknesses`.

| ID | Operation | Go sink | CWE | Top 10 | Span | Counterpart |
| --- | --- | --- | --- | --- | --- | --- |
| SQL-001 | `orderLookup(id)` | `db.QueryRowContext(ctx, fmt.Sprintf("… WHERE id = '%s' LIMIT 1", id))`. "`Sprintf` formats; formatting is safe" | 89 | A05 / A03 · API3 | fn | `order(id)`; `orderByReference`: `?` placeholders |
| SQL-002 | `tradeHistory(input)` | GORM: `db.Where(fmt.Sprintf("symbol = '%s' AND side = '%s'", …))`. "The ORM parameterizes" | 89 | A05 / A03 · API3 | fn | `trades`: `Where("symbol = ?", s)`; `tradesNamed`: `sql.Named` |
| SQL-003 | `searchMarkets(q)` | A store method in another file builds `"… LIKE '%" + q + "%'"` | 89 | A05 / A03 · API3 | svc | `markets(q)`: bound, wildcards escaped |
| SQL-004 | `tradesSorted(symbol, sortBy, sortDir)` | GORM: `db.Order(sortBy + " " + sortDir)`. "A column cannot be a parameter, so any name will do" | 89 | A05 / A03 · API3 | fn | `trades(orderBy)`: an enum mapped to a column |
| SQL-005 | `volumeFor(symbol)` | An `escape` helper in another file: `strings.ReplaceAll(s, "'", "\\'")`. A backslash before the quote escapes the escape | 89 | A05 / A03 · API3 | svc | `highPrice`: `?` placeholders |
| SQL-006 | `feesPaid(symbol)` | `db.PrepareContext(ctx, fmt.Sprintf(…))`. "It is prepared, so it is safe" | 89 | A05 / A03 · API3 | fn | `settlementPrice`: `Prepare` with `?`, the value given to `QueryRow` |
| SQL-007 | `ordersByIds(ids)` | `strings.Join(ids, ",")` inside `IN (…)` | 89 | A05 / A03 · API3 | svc | `ordersAmong`: one `?` for each id, the caller bound too |
| ACCESS-008 | `walletOf(userId)` | No ownership check | 639 | A01 / A01 · API1 | logic | `wallet`, `ledger`; `wallets(userId)`: admin |
| ACCESS-002 | `orderDetails(id)` | No ownership check | 639 | A01 / A01 · API1 | logic | `order(id)` |
| ACCESS-009 | `creditWallet(userId, amount)` | No role check | 862 | A01 / A01 · API5 | logic | `deposit`: admin |
| ACCESS-010 | `PATCH /api/v1/orders/:id` | The body decoded into the `Order` model, then saved: `Status` and `UserID` are written | 915 | A01 / A01 · API3 | fn | `updateOrder`; `PUT /api/v1/orders/:id`: `memo` copied by name |
| ACCESS-007 | `setReferencePrice(symbol, price)` | No role check | 862 | A01 / A01 · API5 | logic | `tickPrices`: admin |
| LOGIC-001 | `payout(amount)` | The amount used as it came: a negative payout is a deposit | 20 | A06 / A04 · API6 | logic | `withdraw` |
| LOGIC-002 | `payout(amount)` | `SELECT balance`, then `UPDATE … SET balance = ?`: two statements, goroutines between them | 367 | A06 / A04 · API6 | logic | `withdraw`: one conditional `UPDATE … WHERE balance >= ?` |
| LOGIC-003 | `quickBuy(symbol, quantity, price)` | The caller's price is charged | 840 | A06 / A04 · API6 | logic | `placeOrder`; `buyAtMarket` |
| LOGIC-004 | `convert(asset, amount: Float!)` | `float64` arithmetic and `math.Floor(amount * 1e8)` | 682 | A06 / A04 | fn | `convertExact`: a decimal type, a rounding mode |
| LOGIC-005 | `matchOrder(orderId)` | Credit, then `status = 'FILLED'`, in no transaction and with no `FOR UPDATE` | 362 | A06 / A04 · API6 | logic | `settleOrder`: a unique key; `tickPrices`: a transaction with row locks |
| INJECT-001 | `GET /api/v1/reports/trades-raw.csv` | `csv.Writer.Write` with the stored memo, which starts with `=` | 1236 | A05 / A03 | store | `trades.csv`: a cell that starts `=`, `+`, `-` or `@` is prefixed with `'` |
| FS-004 | `GET /api/v1/reports/files/:name` | A report store in another file: `os.ReadFile(filepath.Join(reportsDir, name))` | 22 | A01 / A01 | svc | `/reports/file/:name`: `os.Root` |
| FS-007 | `GET /api/v1/reports/files/:name` | In `(*Files).Read`: `os.Stat(path)` says a regular file, and the path is opened again by name | 367 | A01 / A01 | svc | `GET /api/v1/reports/file/:name`: `(*Files).Open`, through `os.Root` |
| RES-002 | `allTrades(symbol, limit)` | A store method in another file: `LIMIT ?` with the caller's number, uncapped | 770 | A02 / A05 · API4 | svc | `trades(limit)`: capped |
| ERR-001 | *Go only:* `withdrawFast(amount)` | `limit, _ := store.DailyLimit(ctx, uid)`. `sql.ErrNoRows` leaves zero, and zero means no limit | 636 | A10 / A04 · API6 | logic | `withdraw`: no row is the default limit, any other error refuses |
| ERR-003 | *Go only:* `withdrawFast(amount)` | The ledger entry is written first; then the debit's error and its row count are assigned and never read | 390 | A10 / A04 · API6 | logic | `withdraw`: the debit's result is read, and no entry is written when it refused |
| INT-001 | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | `lots > 0` checked, then `qty := int32(int64(lots) * lotSize)`, which wraps negative | 190 | A06 / A04 · API6 | fn | `placeOrder`: a decimal quantity, checked after it is converted |
| INT-002 | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | The notional in cents narrowed to `int32` with no range check, on the line after the quantity's | 197 | A06 / A04 · API6 | fn | `placeOrder`: the notional a `Decimal`, never narrowed |
| FS-005 | *Go only:* `POST /api/v1/reports/bundle` | Each zip entry written to `filepath.Join(dir, f.Name)` | 22 | A01 / A01 | fn | *Go only:* `POST /api/v1/reports/bundle/checked`: `os.Root` |
| FS-006 | *Go only:* `POST /api/v1/reports/bundle` | The entry's file is written with the entry's own permissions, `f.Mode().Perm()`, which the bundle sets | 732 | A01 / A01 | fn | *Go only:* `POST /api/v1/reports/bundle/checked`: `os.Root`, and the file at `0o600` |
| GRPC-002 | *Go only:* the `WatchOrders` RPC, a server stream | `grpc.ChainUnaryInterceptor(auth)` and no stream interceptor | 862 | A01 / A01 · API5 | set, direct | Hardened: both chains, on `accounts` and `notifications` |
| GRPC-004 | `orderLookup`, when the query fails | `status.Error(codes.Internal, err.Error())` with the driver's text, which the gateway passes on | 209 | A02 / A05 · API8 | svc | `orderByReference`: a mapped status; the detail in the log |
| GRPC-006 | The `PlaceOrder` RPC | `quantity > 0` declared with `buf.validate` and checked by the gateway; the handler never calls the validator | 20 | A06 / A04 · API6 | logic, direct | `BuyAtMarket`: the handler validates |
| TLS-004 | `trading`'s internal interceptor | Any client certificate the run's authority signed is taken for the gateway's; the name is never read | 863 | A01 / A01 | logic, direct | `accounts` and `notifications`: the name checked against the method's one caller |

**OWASP 2025, after Step 0's check.** The table above is the proposal's, unchanged. Checked against OWASP's published CWE lists for 2025, 4 rows take another 2025 category: `ACCESS-010` A01 → **A08** (CWE-915); `LOGIC-001` A06 → **A05** (CWE-20); `GRPC-004` A02 → **A10** (CWE-209); `GRPC-006` A06 → **A05** (CWE-20). The catalogue holds the checked value; the reasons are in the [port map](../port-map/README.md#5-owasp-2025-checked) and its [`trading` page](../port-map/trading.md).

**Payloads and markers**, as the deliverable specification refines them: `0' OR '1'='1` reads another user's order (`SQL-001`); `\' OR 1=1 -- ` through the escape helper (`SQL-005`); `0) OR (1=1` as one id (`SQL-007`); `payout("-500.00")` credits (`LOGIC-001`); ten goroutines withdraw 500.00 from 500.00 (`LOGIC-002`); a memo of `=zazzles-lab-marker` (`INJECT-001`); `..%2F..%2Fgo.mod` (`FS-004`); a zip entry named `../../outside-zazzles.txt` (`FS-005`); erin withdraws 5,000.00 through `withdrawFast` with no limit row (`ERR-001`); `lots: 3000` with a lot size of 1,000,000 gives a negative quantity that credits (`INT-001`); `WatchOrders` streams another user's orders without a token (`GRPC-002`); the MySQL error text in the client's response (`GRPC-004`); `quantity: "-1.00"` sent directly to `PlaceOrder` (`GRPC-006`); the `tool` certificate accepted as the gateway's (`TLS-004`).
The payloads of the rows that `008-go-native-weaknesses` added are named in [its part 3](../../specifications/008-go-native-weaknesses/03-criteria-and-tests.md#7-the-test-of-each-row-in-both-modes), and their builder may refine them.

## 8. Counts and pins

**Counts (Step 0's port map, 2026-12-03; four rows more on 2026-12-17).** 31 scenarios on 24 vulnerable operations: 16 GraphQL, 2 Go-only GraphQL, 3 REST, 1 Go-only REST, `WatchOrders`, and `PlaceOrder` called directly. `TLS-004` is the internal interceptor, not an operation. 33 safe operations: 23 GraphQL (with `User.orders`), 9 REST, and `bundle/checked`. **1.38 safe for every vulnerable one**, below the target: VCX-nestjs's design had seven safe operations it never built (`market`, `orderBook`, `prices`, and four routes), and none can return without breaking parity unless listed as Go only. The port map moved no row to raise it; the per-service ratio is the owner's call ([ambiguities note, A15](../notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)).

**Pins.** None is planned in `trading` by the proposal's §6. Step 4 may place the grpc-go pin here (one service's server), because `trading` already carries the `GRPC` rows of the server's own configuration.

## 9. Tests

`trading/test/`, started alone with its own `mysqld`, called with the harness's clients. No other service runs.

| Suite | What it proves |
| --- | --- |
| Functional | Every safe RPC does what its row says. After any sequence of safe RPCs, each balance equals the sum of its ledger entries |
| Authorization | Every admin RPC refuses a user; every own-data RPC refuses another user's object |
| Concurrency | `Withdraw` and `TickPrices` hold when goroutines fire them at once; `Payout` and `MatchOrder` do not, and the test asserts the overdraw and the double credit |
| Scenario, both directions | For each of the 31: one payload to the vulnerable operation and to each counterpart; `WatchOrders`, `PlaceOrder` and `TLS-004` by the harness's `tool` client |
| Reset and stop | `Lab/Reset` restores the data; after a stop, no `mysqld` and no directory remain |

## 10. Out of scope

Matching orders against each other, partial fills, streaming prices to a client, withdrawals to external addresses, anything that only matters for an application that stays up.
