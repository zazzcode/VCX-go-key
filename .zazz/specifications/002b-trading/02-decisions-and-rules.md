# 002b-trading, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Two pools](#d-1--two-pools)
  - [D-2 — GORM](#d-2--gorm)
  - [D-3 — Money](#d-3--money)
  - [D-4 — Daily limits](#d-4--daily-limits)
  - [D-5 — `giftOrder`](#d-5--giftorder)
  - [D-6 — `WatchOrders`](#d-6--watchorders)
  - [D-7 — `TLS-004`](#d-7--tls-004)
  - [D-8 — Concurrency tests](#d-8--concurrency-tests)
  - [D-9 — Reports and bundles](#d-9--reports-and-bundles)
  - [D-10 — Documentation reproductions](#d-10--documentation-reproductions)
  - [D-11 — The key is what is built; nothing safe is left out](#d-11--the-key-is-what-is-built-nothing-safe-is-left-out)
  - [D-12 — A twin's reply is its counterpart's response message](#d-12--a-twins-reply-is-its-counterparts-response-message)
  - [D-13 — A switch line returns, and both wirings build](#d-13--a-switch-line-returns-and-both-wirings-build)
  - [D-14 — An adapter](#d-14--an-adapter)
  - [D-15 — One test per scenario, passing in both wirings, and the honest use is the functional suite's](#d-15--one-test-per-scenario-passing-in-both-wirings-and-the-honest-use-is-the-functional-suites)
  - [D-16 — The switch lines of the 27 rows](#d-16--the-switch-lines-of-the-27-rows)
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

### D-1 — Two pools

**Decision.** The main pool for every safe operation; the legacy pool, DSN with `multiStatements=true`, for the seven `SQL` twins only. Each `SQL` write-up says what stacked statements add.

**Why.** `multiStatements=true` lets an injection stack statements; confining it to the twins keeps every safe operation on a pool where that cannot happen. Rejected: one pool with the option on, which weakens the counterparts.

### D-2 — GORM

**Decision.** for `SQL-002` and `SQL-004` and their counterparts, `database/sql` elsewhere ([ADR-010](../../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)).

**Why.** Two rows are flaws of ORM misuse and need an ORM ([ADR-010](../../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)); everything else stays on `database/sql` so the lab shows both.

### D-3 — Money

**Decision.** in integer minor units (`Decimal` on the wire); `LOGIC-004` is the one `float64` path, and its counterpart parses the decimal string.

**Why.** Integer minor units are the baseline every counterpart relies on; `LOGIC-004` is the one deliberate `float64` path. Rejected: a decimal library, which would hide the flaw.

### D-4 — Daily limits

**Decision.** are a `trading` table; alice, bob and carol have a row, dave and erin none (A14), which is `ERR-001`'s precondition.

**Why.** `ERR-001` needs a user with no row so the ignored `sql.ErrNoRows` leaves zero (A14).

### D-5 — `giftOrder`

**Decision.** is the gateway's flaw: `PlaceOrder` honours `owner_id` only on a call carrying `x-internal-token`, and ignores it otherwise. The functional test proves both.

**Why.** The flaw is the gateway's choice of owner (`GQL-006`); `trading` must make that possible for a system call only, so no client can set an owner directly.

### D-6 — `WatchOrders`

**Decision.** is registered on a server whose stream interceptor chain is empty (`GRPC-002`); every unary call keeps the full chain. The harness's `tool` client proves it. Its switch line is `New`'s, under the line that returns the server built from the unary chain alone; swapped, the server is built with both chains ([D-16](#d-16--the-switch-lines-of-the-27-rows)).

**Why.** The scenario is a stream left without the interceptors unary calls get (`GRPC-002`); keeping the unary chain intact is its counterpart, in both wirings.

### D-7 — `TLS-004`

**Decision.** this service's caller check accepts any certificate the run's authority signed as the gateway's; the counterpart is `rpcauth.CallerName` on the other two services. Its switch line is in `callerName` itself, under its weak line; swapped, `callerName` returns what `rpcauth.CallerName` answers with the service's table.

**Why.** The flaw is a missing name check; the counterpart is the same check, running, on the other services (invariant: a `GRPC`/TLS counterpart is code). The line is not on the wiring in `New`: [000a, D-2](../000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is) names the wiring line for an interceptor, but here the interceptor is the row's sink, a function with a body, and the row names `New` nowhere ([D-16](#d-16--the-switch-lines-of-the-27-rows)).

### D-8 — Concurrency tests

**Decision.** (`LOGIC-002`, `LOGIC-005`) run ten goroutines against the vulnerable RPC and the counterpart, and assert on the balances afterwards, not on timing. Of the vulnerable RPC they assert by `labtest.Swapped` ([D-15](#d-15--one-test-per-scenario-passing-in-both-wirings-and-the-honest-use-is-the-functional-suites)): as committed, the overdraw and the double credit; swapped, the balances the counterpart leaves.

**Why.** Timing assertions are flaky; balances after the race are deterministic evidence.

### D-9 — Reports and bundles

**Decision.** Files live in the service's temporary directory; `FS-004`'s marker is the repository's `go.mod`; `FS-005`'s zip entry writes `outside-zazzles.txt` beside the reports directory, never outside the test's temporary directory.

**Why.** Markers must never escape the test's temporary directory (safety rails).

### D-10 — Documentation reproductions

**Decision.** as `accounts`' decision 11: `grpcurl` now, curl through the gateway in Step 3. Each write-up is key-only: it begins with the marker and names its row's switch line, or says the row has none and shows the counterpart's technique in its place.

**Why.** As `accounts`: the gateway is built in parallel. The write-up is the answer to its scenario, so it is one of the five things that leave `VCX-go` ([D-11](#d-11--the-key-is-what-is-built-nothing-safe-is-left-out)).

### D-11 — The key is what is built; nothing safe is left out

**Decision.** Step 2b builds `VCX-go-key`: every operation of the service specification, each vulnerable operation but `GRPC-006` with its switch line where its row has it, and each file that exists only for the key beginning with its marker. `VCX-go` is produced from the key, later and by a tool — `go tool publish`, planned in Step 1, phase 7; it does not exist, and no command of it is given here — which removes five things and nothing else: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker comment on each sink line. Nothing is published in this step.

**Why.** The owner decided the two repositories on 2026-12-06, in chat: "One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live." What `VCX-go` loses had two readings when this was revised; the owner answered the same day, and this specification follows the lead's default, awaiting the owner's yes: the application stays whole in both repositories, weak and safe alike. A safe operation is the counterpart of a weakness and a feature the shared UI needs at once — `withdraw`, `order`, `placeOrder` — so removing them would break the UI and end API parity with VCX-nestjs. Rejected: building the two repositories apart, which would let them drift. The design, the owner's answers and what is still the lead's default are [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md)'s; this specification applies them.

### D-12 — A twin's reply is its counterpart's response message

**Decision.** A twin's RPC takes a request message of its own, named for the RPC as Step 1's pattern. Where its row's swapped line calls the counterpart, it returns the response message of the counterpart that line calls; where the line calls a key-only copy of the operation, the twin keeps a reply message of its own. So a switch line is one call with a request built on the line, and no reply is ever reshaped.

**Why.** Rejected: a response message of its own for every RPC, which would need a key-only adapter to reshape the reply for nearly every row — about twenty more files, each a second shape of the counterpart's answer that can drift from it. The shared message changes nothing the owner's tables fix: the GraphQL type and the route are the same. In `VCX-go`'s proto a twin is seen to answer as its counterpart does: a hint, not an answer — no flaw is named there (invariant 6), and the switch line is gone.

### D-13 — A switch line returns, and both wirings build

**Decision.** Each switch line is one commented-out line, directly under the live line it swaps with, in the function the [map's Switch column](../../project/port-map/trading.md#2-rows) names, in the form [000a, D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) gives. In `trading` every swapped line **returns** — what the counterpart returns, its refusal included, as it came, or what the key-only copy of the operation answers — so the tail of a handler never remaps a status the counterpart already mapped. Its live line is one complete statement — the line that carries the row's marker, or the handler's line that calls the sink helper — so that with either line alone the module builds: what follows a pair that is not at the end of its function uses only names declared above the pair. No import of a twin's file and no local of its handler rests on the live line alone. Two functions hold two pairs, `OrderLookup` and `Payout`; either pair swaps alone. The assignment shape 000a also allows, where the two lines give the same names their values, is not used in `trading`.

The line calls the first counterpart the row's Counterparts cell names that takes what the twin's request carries. Three rows call the second, and [D-16](#d-16--the-switch-lines-of-the-27-rows) says why: `SQL-002`, `LOGIC-003`, `ACCESS-010`. Four rows call no counterpart but a key-only copy of their own operation ([D-14](#d-14--an-adapter)).

**Why.** The harness comments one line and uncomments one line, and nothing else: a name only the commented line declared, or an import only it used, fails the copy's build, and the student who swaps by hand meets the same compiler. A line that returns leaves the counterpart's answer whole; a line that assigns would hand that answer to a tail written for the twin. Rejected: a switch line that replaces a block, which a student could not swap by hand and the harness could not find.

### D-14 — An adapter

**Decision.** Where the counterpart takes a request a line cannot build from the twin's, the switch line goes through an adapter: a short function in a key-only file of the twin's package, named for the twin's operation with the suffix `_switch` (`convert_switch.go`), never for its flaw. It turns the twin's request into what the counterpart takes and holds no logic of the operation; where the turning can fail, it calls the counterpart itself and returns its answer as it came. Its unit test, key-only too, is its only live caller as committed, so it is compiled, linted and tested on every change. A switch line names no package its file does not already import for live code. Four rows need one: `SQL-004`, `ACCESS-010`, `LOGIC-004`, `INT-001`; [D-16](#d-16--the-switch-lines-of-the-27-rows) names each.

**A key-only copy.** Where no adapter can serve the route — the counterpart is another operation, and calling it would change what the route answers — the switch line calls a copy of the weak operation: the operation's own code in a file of its own, named for the operation and the technique (`fees_paid_switch.go`), with its weak line replaced by the counterpart's technique. Every other line is the operation's own, so the route keeps its API; the row's Note cell names the line that differs. Four rows have one: `SQL-005`, `SQL-006`, `ACCESS-007` and `LOGIC-005`. Its unit test, key-only too, is its one live caller as committed. A copy that changed a second line, or that a row without such a counterpart would need, is a halt ([Halt Conditions](#halt-conditions)).

**The commit, the key-only files and the linter.** A switch line lands in the same commit as its scenario: its marker, its test, its documentation module and its catalogue entry. Every file under `trading/test/scenarios/`, which hold the scenarios' exploit tests, is key-only, with the helpers only they use. A `//lint:ignore` stands over a sink line only, with the scenario's ID as its reason, and over nothing else: not over an adapter, whose unit test is its live caller.

**Why.** The route, the schema and the reply stay as they are: only the inside of the operation changes. An adapter converts values and nothing else, so the swapped entry does what the counterpart does when it is called directly. Rejected: an unexported function that nothing calls, which `staticcheck` reports as unused and a `//lint:ignore` would silence on a line no scenario marks; its unit test is the honest caller.

### D-15 — One test per scenario, passing in both wirings, and the honest use is the functional suite's

**Decision.** Each row's test (`Test<ID>`) is one test, and it passes in both wirings. It sends the same request to the weak operation's own route and asserts by `labtest.Swapped`, the constant `internal/labtest` holds — false without the build tag `swapped`, true with it: as committed, the exploit, what was gained; swapped, the refusal at that route and the honest use. The counterpart's own route is tested in both wirings, with the identical payload and its refusal. The honest use of each of the 24 vulnerable operations is asserted in `trading/test/functional_test.go`, which is not key-only: `VCX-go` keeps it. By the owner's decision of 2026-12-06 nothing in `functional_test.go` says which operations are weak: it sends only safe inputs, tests the honest use of every operation, weak and safe, in one style, beside every safe RPC, and asserts only what holds in both wirings ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). By the lead's default reading of that decision, awaiting the owner's yes, it asserts no refusal: every test that asserts a refusal is key-only, whoever's operation it is, so `authz_test.go` is key-only and begins with the marker. Neither `functional_test.go`, `authz_test.go` nor `app_test.go` asserts a setting a switch line changes — the live values of `TLS-004` and `GRPC-002` are asserted by their own tests only — so they pass in both wirings. The proof of each row in both wirings is the [map's §2a](../../project/port-map/trading.md#2a-switch-lines).

**Why.** The whole suite passes in both wirings: the copy is built and tested with the tag, no harness reads a test's name or its parts, and no test is expected to fail. A test whose halves passed or failed by its wiring would make a harness that reads names part of the proof. The honest use lives outside the key-only files because it reveals nothing, and `VCX-go` needs it as much as the key; against the swapped copy it is what proves the API did not change.

### D-16 — The switch lines of the 27 rows

Where each line stands, directly under which line, what it calls, its adapter, and the reading taken where two were open. The proof of each row in both wirings — the request, the gain as committed, the refusal swapped, the honest use — is the [map's §2a](../../project/port-map/trading.md#2a-switch-lines). In the table, `api/` is `trading/internal/api/` and `server/` is `trading/internal/server/`.

**26 rows have a pair.**

| ID | The switch line stands in | Directly under the live line that | Swapped, the line returns | Its adapter, a key-only file | Reading taken, and why |
| --- | --- | --- | --- | --- | --- |
| SQL-001 | `api/order_lookup.go` · `(*Server).OrderLookup` | runs the query (the marker's line) | `(*Server).GetOrder`, with the id | none: one field, the same reply | `GRPC-004`'s pair follows: the names below are declared above this one |
| SQL-002 | `api/trade_history.go` · `(*Server).TradeHistory` | builds the GORM `Where` | `(*Server).TradesNamed` | none | The cell's second: `ListTrades` takes no `side` |
| SQL-003 | `api/search_markets.go` · `(*Server).SearchMarkets` | calls `(*Store).SearchBySymbol` | `(*Server).ListMarkets`, with `{Symbol: q}` | none | The sink is the store's; the line is in the handler that calls it |
| SQL-004 | `api/trades_sorted.go` · `(*Server).TradesSorted` | builds the GORM `Order` | `(*Server).ListTrades`, with `tradesSortedOrder(…)` | `trades_sorted_switch.go` · `tradesSortedOrder`: the two names as the counterpart's order, or a value it refuses | — |
| SQL-007 | `api/orders_by_ids.go` · `(*Server).OrdersByIds` | calls `(*Store).ByIDs` | `(*Server).OrdersAmong`, with the ids | none | As `SQL-003` |
| ACCESS-008 | `api/wallet_of.go` · `(*Server).WalletOf` | reads the balances named | `(*Server).MyWallet` | none | Refused here means the caller's own balances and none of another's |
| ACCESS-002 | `api/order_details.go` · `(*Server).OrderDetails` | reads with no check of who asks | `(*Server).GetOrder` | none | — |
| ACCESS-009 | `api/credit_wallet.go` · `(*Server).CreditWallet` | credits with no role check | `(*Server).Deposit` | none | — |
| ACCESS-010 | `api/patch_order.go` · `(*Server).PatchOrder` | saves the decoded model | `(*Server).patchOrderSwitch`, which calls `(*Server).ReplaceOrderMemo` | `patch_order_switch.go` · `(*Server).patchOrderSwitch`: reads the body as the `PUT` does, `memo` by name | The cell's second: a route's handler answers a route's handler |
| LOGIC-001 | `api/payout.go` · `(*Server).Payout` | takes the amount as it came | `(*Server).Withdraw` | none | `LOGIC-002`'s pair follows: the names below are declared above this one |
| LOGIC-002 | `api/payout.go` · `(*Server).Payout` | calls `(*Store).SetBalance` | `(*Server).Withdraw` | none | — |
| LOGIC-003 | `api/quick_buy.go` · `(*Server).QuickBuy` | charges the caller's price | `(*Server).BuyAtMarket` | none | The cell's second: `PlaceOrder` would carry the caller's price on as the order's limit |
| LOGIC-004 | `api/convert.go` · `(*Server).Convert` | rounds through `math.Floor` | `(*Server).ConvertExact`, with `convertAmountExact(…)` | `convert_switch.go` · `convertAmountExact`: the float as the decimal string it stands for | — |
| INJECT-001 | `api/trades_raw_csv.go` · `(*Server).TradesRawCsv` | writes a row | `(*Server).TradesCsv`, the same filter | none | The live line is in a loop: one statement, its error checked below |
| FS-004 | `api/report_files.go` · `(*Server).ReportFiles` | calls `(*Files).Read` | `(*Server).ReportFile`, with `{Name}` | none | As `SQL-003` |
| RES-002 | `api/all_trades.go` · `(*Server).AllTrades` | calls `(*Store).All` | `(*Server).ListTrades`, with `{Symbol, Limit}`, oldest first | none | As `SQL-003`; the twin's order is by id and the counterpart's by time: the same on the seeded data |
| ERR-001 | `api/withdraw_fast.go` · `(*Server).WithdrawFast` | drops the daily limit's error | `(*Server).Withdraw` | none | — |
| INT-001 | `api/place_lot_order.go` · `(*Server).PlaceLotOrder` | multiplies the lots, and the product wraps | `(*Server).PlaceOrder`, with `placeLotOrderQuantity(…)` | `place_lot_order_switch.go` · `placeLotOrderQuantity`: the lots times the lot size, exact | — |
| FS-005 | `api/import_bundle.go` · `(*Server).ImportBundle` | writes an entry | `(*Server).ImportBundleChecked`, the same bytes | none | As `INJECT-001` |
| SQL-005 | `api/volume_for.go` · `(*Server).VolumeFor` | calls `(*Store).Volume` | `(*Store).VolumeBound`, `Volume`'s own code, its quoting line replaced by a bound parameter | `store/volume_switch.go` · `(*Store).VolumeBound`: a key-only copy, `HighPrice`'s technique | The sink is the store's; `HighPrice` is another operation |
| SQL-006 | `api/fees_paid.go` · `(*Server).FeesPaid` | prepares the statement with the symbol formatted in (the marker's line) | `(*Server).FeesPaidBound`, `FeesPaid`'s own code, its formatting line replaced by a prepared `?` | `fees_paid_switch.go` · `(*Server).FeesPaidBound`: a key-only copy, `SettlementPrice`'s technique | `SettlementPrice` is another operation |
| ACCESS-007 | `api/set_reference_price.go` · `(*Server).SetReferencePrice` | writes the price with no check of the caller | `(*Server).SetReferencePriceChecked`, the operation's own code, its unchecked write preceded by the administrator's role check | `set_reference_price_switch.go` · `(*Server).SetReferencePriceChecked`: a key-only copy, `TickPrices`' technique | `TickPrices` is another operation |
| LOGIC-005 | `api/match_order.go` · `(*Server).MatchOrder` | reads the order with no lock | `(*Server).MatchOrderLocked`, the operation's own code, its read of the order a locked read in a transaction | `match_order_switch.go` · `(*Server).MatchOrderLocked`: a key-only copy, `TickPrices`' technique | `SettleOrder` is another operation |
| GRPC-002 | `server/server.go` · `New` | returns the server built from the unary chain alone | a server built from the same options and the stream chain, as `accounts` and `notifications` build it | none | Not the unary registration itself: swapped, unary calls would have no interceptor. `New` keeps its counterpart roles |
| GRPC-004 | `api/order_lookup.go` · `(*Server).OrderLookup` | calls `internalError` | `mappedError`, which returns a status that came from a handler as it is | none | The sink is the helper's; the line is in the handler that calls it |
| TLS-004 | `server/caller.go` · `callerName` | is the interceptor's weak line (the marker's line) | what `rpcauth.CallerName` answers with the service's table | none: `caller.go` imports `internal/rpcauth` for its table type | Against the letter of 000a D-2 for an interceptor: the interceptor is the row's sink, a function with a body, and the row's cells do not name `New` |

**Four rows call a key-only copy, because their counterpart is another operation.**

| ID | Why not the counterpart | What the swapped line calls instead | The line that differs |
| --- | --- | --- | --- |
| `SQL-005` | `HighPrice` is a high price: swapped to it, `volumeFor` would answer a price where the volume is asked for | `(*Store).VolumeBound`: `Volume`'s own code, `HighPrice`'s technique on its query | the quoting line, which formats the escaped symbol into the statement |
| `SQL-006` | `SettlementPrice` is a settlement price | `(*Server).FeesPaidBound`: `FeesPaid`'s own code, `SettlementPrice`'s technique | the formatting line, which puts the symbol into the statement the handler prepares |
| `ACCESS-007` | `TickPrices` sets every price by a tick, not one price as asked | `(*Server).SetReferencePriceChecked`: the operation's own code, `TickPrices`' role check before its write | the unchecked write |
| `LOGIC-005` | `SettleOrder` is a fill on a named tick, which `matchOrder` has not | `(*Server).MatchOrderLocked`: the operation's own code, `TickPrices`' transaction with row locks | the read of the order, which takes a lock inside the transaction |

**One row has none, and the code holds no line for it.**

| ID | Why none | What the row says instead |
| --- | --- | --- |
| `GRPC-006` | Nothing wires the weak call to an entry: the gateway validates before `PlaceOrder`, and a direct gRPC caller picks the RPC (000a, D-2) | A direct caller uses `BuyAtMarket` instead, whose handler validates |

**Why.** A switch line calls the counterpart the cell names, and no other function: the Counterparts cell is the plan's claim (ADR-012), and a line to any other function would make a pair no test checks in both directions. For four rows that counterpart is not the operation, and the owner's words for the key are that "the safe twin routes would have the same API": a swap that changed what the route answers would not be a safe twin. A row left without its line would leave the student no two lines to swap there, and its weakness live when every other line is swapped. So each of the four calls a key-only copy of its own operation with one line replaced: the route answers its own API, and the technique is the counterpart's (000a, D-3, its third case). Whether these four are given a safe operation of their own is the owner's to say, and it would add to the service specification's operation table, which is the owner's and does not change here.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2b-trading`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `trading/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd trading
GOWORK=off go test ./...
GOWORK=off go test -tags integration -race ./test/...
GOWORK=off go vet ./...
gofmt -l .
# staticcheck, buf, audit: through the root module's tools, as AGENTS.md lists them
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the proto (pushed at once, for the gateway builder), the store and fake data, each safe operation group, **each scenario (one scenario, one commit: its marker, its switch line where its row has one, its test, its adapter where it has one — each key-only file born with its marker)**, each documentation module. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- The switch lines, the adapters and the key-only files of §4 (D-11 to D-16): the builder writes the switch lines of its own rows and the marker of its own key-only files, and the map's Switch column is the code.
- Public contracts / user-visible behavior: the RPCs of the service specification §4–§5, including `PlaceOrder`'s `owner_id` rule (D-5); the fake data.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics
- the shape of a pair below what D-13 requires, an adapter's body, the body of a key-only copy below what D-14 requires, the mechanics of the one test of D-15

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/002b-trading-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002b-trading-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `trading` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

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
12. A row whose swap could stand only on a line not complete on its own, or whose swapped line cannot return ([D-13](#d-13--a-switch-line-returns-and-both-wirings-build)).
13. A swapped line that would be logic of its own, in a row that is not one of the four [D-16](#d-16--the-switch-lines-of-the-27-rows) names as calling a key-only copy; or a copy that would change a line other than the one the row's Note names.
14. A file that exists only for the key and can carry no marker, outside the paths [`000a`, D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) drops by path; a scenario's exploit test that would have to live outside `trading/test/scenarios/`; a suite that would have to assert a setting a switch line changes ([D-15](#d-15--one-test-per-scenario-passing-in-both-wirings-and-the-honest-use-is-the-functional-suites)).
15. A swapped line that needs an import its file does not hold for live code, and no adapter can supply ([D-14](#d-14--an-adapter)).
