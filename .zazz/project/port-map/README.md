# Port map

**Where each of the 101 scenarios will live in Go**: for every row of the four [service specifications](../services/README.md), the file and function that will hold its sink, and those that will hold each counterpart or hardened value. Written in Step 0, 2026-12-03, on `phase-0-plan-and-port-map`, by [000-plan-and-port-map](../../specifications/000-plan-and-port-map/README.md) (AC4 to AC6), and re-filed on 2026-12-04, on `phase-0-plan-and-port-map-corrections`, so that every twin's code is in files of its own ([§2](#2-how-to-read-a-row)), and revised on 2026-12-06, on `phase-0a-two-repositories`, for the two repositories the owner decided on that day: each row now says where its switch line stands (the **Switch** column, [§2](#2-how-to-read-a-row)). No Go code exists yet: the map is the plan each Step 2 builder starts from.

## Contents

- [1. The four maps](#1-the-four-maps)
- [2. How to read a row](#2-how-to-read-a-row)
- [3. Counts](#3-counts)
- [4. Spans of the data-flow families](#4-spans-of-the-data-flow-families)
- [5. OWASP 2025, checked](#5-owasp-2025-checked)
- [5a. Retired IDs](#5a-retired-ids)
- [6. Change list](#6-change-list)
- [7. For the owner](#7-for-the-owner)
- [8. Checks run](#8-checks-run)

## 1. The four maps

| Map | Rows | Moved in 2025 | Vulnerable / safe | Safe per vulnerable |
| --- | ---: | ---: | ---: | ---: |
| [gateway.md](gateway.md) | 26 | 10 | 15 / 14 | 0.93 |
| [accounts.md](accounts.md) | 31 | 5 | 24 / 43 | 1.79 |
| [trading.md](trading.md) | 27 | 4 | 24 / 33 | 1.38 |
| [notifications.md](notifications.md) | 17 | 2 | 11 / 27 | 2.45 |
| **Lab** | **101** | **21** | **74 / 117** | **1.58** |

## 2. How to read a row

| Column | Meaning |
| --- | --- |
| **ID** | The scenario, as the service specification and the catalogue have it |
| **Sink** | `file` · `function`: the file from the repository root, and the function whose line carries the marker (`// SQL-001 / CWE-89: …`). A method is written `(*Type).Method`. Where the source is in another function (the handler that receives the payload), it follows as "called by" |
| **Counterparts** | The protected operation's handler, or the hardened value's file and function. `→` names the function in another file that does the protecting |
| **Switch** | `file` · `function` → what the swapped line calls or applies: where the row's pairs stand and what each statement does. It names a function or an RPC of the Counterparts cell, or the hardened value; an adapter, named as one, where the API gives the twin and the counterpart different requests or replies, or where the counterpart's package is not already imported; or a key-only function the cell introduces, a copy of the weak operation with its weak line replaced, where the counterpart cannot serve the route. **None**, with its reason, only where nothing wires the weak operation to an entry and a direct gRPC caller picks the RPC, and then the counterpart RPC a caller uses instead |
| **Span** | The specification's span; ✓ means the placement keeps it: an `fn` row's source and sink are in one function, an `svc` row's sink is in another file of the same process, a `store` row's value is written by one request and read by another, an `rpc` row's sink sits on the far side of a gRPC call from what makes it exploitable |
| **2025** | The category after Step 0's check ([§5](#5-owasp-2025-checked)): ✓ OWASP 2025 lists the CWE in it; **→ Ann** OWASP 2025 lists the CWE in another category, which replaces it; `kept` OWASP 2025 lists the CWE nowhere, and the proposal's value stays |
| **Note** | Anything the builder needs that the specification does not say |

**A dated note, 2026-12-16: since [001a-the-switch](../../specifications/001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): what this section says below of a switch line, a pair or a swap has the form before that record. **The Switch column keeps its cells.** Each cell keeps its text and is read as naming the operation whose safe path the key holds, and what that path calls — the counterpart, an adapter, or a copy with the weak line replaced — which is what each cell says; no cell changes. This reading is the lead's default, which the owner's word of 2026-12-17 in the console applies ([001a-the-switch, D-10](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-10--the-port-maps-switch-column-keeps-its-cells-its-reading-changes)). This page is revised whole as the first commit of its own branch.

**The Switch column.** On 2026-12-06 the owner decided that `VCX-go` becomes two repositories: `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things. In the key, a row's switch line is one commented-out line that swaps the weak operation for its protected counterpart at the weak operation's own entry. It stands directly under one physical line of live code: in the weak operation's own handler, or the handler the row says calls the sink, or, for a setting, an interceptor or an option, on the wiring line or the sink's own weak line, whichever the row's Sink or Counterparts cell names. The swap must keep the function valid Go, so each of the two lines is complete on its own. A pair may stand on an import line, alone, for the case where the weakness is the import itself; the switch statement is then empty. Every row a client can reach has its line; a cell says **none**, with its reason, only where nothing wires the weak operation to an entry and a direct gRPC caller picks the RPC. A row whose Sink cell names two sites has one pair per site, a live line and the switch line under it, and the publication removes all of them. Seven rows have two sites, and each names both in its Sink cell: `TLS-003`'s second site is the launcher's probe, its dial line in `tools/start`, and the lead writes its pair in Step 3 — the lead's default, awaiting the owner's yes.

What the swapped line calls or applies is what the Counterparts cell names: the counterpart's function or RPC — directly where the request and the reply are the same, or are made the same by the builder's proto, which is preferred — or the hardened value; through a short adapter where the API gives the two different requests or replies, or where the counterpart's package is not already imported; and, where the counterpart cannot serve the route through a short adapter, a key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique. An adapter and such a function exist only for the key. Each map's §2a says it row by row; the line's form and the marker are [000a-two-repositories](../../specifications/000a-two-repositories/README.md)'s.

A switch line is a comment, so **no file comes to hold both sides of a scenario** by it: the twin's file gains one commented line that calls the counterpart, and the counterpart stays where it is, live in both repositories. Nothing safe is commented out, and as committed the weak operation is live.

**A twin's code is in files of its own.** No file holds both sides of a scenario ([000, D-3](../../specifications/000-plan-and-port-map/02-decisions-and-rules.md#4-decisions)), so that the code used for training and the code used for remediation are in different files (the owner's decision of 2026-12-04). The vulnerable side of a row — its handler and every function only it calls — is written in files that hold no counterpart, inside the same package. The counterpart stays in the domain file: `accounts/internal/api/auth.go` holds `(*Server).SignIn`, `AUTH-003`'s. A twin's file is named for its operation, never for its flaw: `accounts/internal/api/quick_sign_in.go` holds `(*Server).QuickSignIn`. Where the twin keeps the domain file's name, the counterpart takes a file of its own instead: `gateway/rest/continue.go` holds `continueTo`, the counterpart of `redirect` in `redirect.go`. A hardened value is in a file of its own too: `gateway/server/graphql_strict.go` holds `strictSettings`, where `graphql.go` holds `defaultSettings`. Each map's §1 names every file of every package, the safe side's and the twins'.

**What binds the builder.** The package, the function, and therefore the span, are the plan's, and so is a twin's separation from its counterpart. A file's name inside its package and a helper's name may be refined in the builder's branch, as each deliverable specification allows, provided no file comes to hold both sides of a scenario; a change that moves a sink, or a switch line, to another function, file or package updates the row here in the same commit, and one that changes the span stops for the owner. Names stay neutral (`AGENTS.md`, invariant 10): no function here names its flaw.

**Six files are on both sides of the map as a whole**, the vulnerable side of one row and the counterpart side of another; no row names a file twice. In the first three, one function has two roles, in two or three scenarios, and sits in a file of its own; the last three are a server's wiring:

| File | Its two roles |
| --- | --- |
| `gateway/clients/rest_call.go` | `RestCall` is `GRPC-003`'s sink and `GRPC-007`'s counterpart |
| `gateway/clients/graph_call.go` | `GraphCall` is `GRPC-007`'s sink and `GRPC-003`'s counterpart |
| `trading/internal/api/place_order.go` | `PlaceOrder` is `GRPC-006`'s sink, when dialed directly, and the counterpart of `LOGIC-003` and `INT-001` |
| `accounts/internal/server/server.go` | Wiring: `gatewayOnly` is `GQL-007`'s sink and `New` is `GRPC-005`'s; `New` is also `GRPC-001`'s and `GRPC-002`'s counterpart |
| `trading/internal/server/server.go` | Wiring: `New` is `GRPC-002`'s sink and `GRPC-001`'s and `GRPC-005`'s counterpart; `gatewayOnly`, enforced, is `GQL-007`'s |
| `notifications/internal/server/server.go` | Wiring: `New` registers reflection, `GRPC-001`'s sink, and builds the chain `GRPC-008` leaves without recovery; `gatewayOnly` is `GQL-007`'s second site; `New` is also `GRPC-002`'s and `GRPC-005`'s counterpart |

The two sides of each row are still in different files: the counterpart of a row sunk in a `server.go` is another service's `server.go`.

Every handler of a service is a method of its `*api.Server`, named as its RPC (`(*Server).OrderLookup` serves `OrderLookup`). Each map's §1 lists the service's packages.

## 3. Counts

**The rule** is the one in the [services README](../services/README.md#how-operations-are-counted): a client-facing operation counts once, in the service whose code holds its sink if it is vulnerable, and in the service whose RPC does its work if it is safe; an RPC the gateway does not expose counts where it is served; a setting, interceptor or helper is not an operation. The map gives every operation one handler function, so the counts are read from the specifications' operation tables (§3 of the gateway's, §4 and §5 of each service's) by a script, row by row.

| | Vulnerable operations | Settings, interceptors, helpers | Safe operations | Safe per vulnerable |
| --- | ---: | ---: | ---: | ---: |
| gateway | 15 | 8 | 14 | 0.93 |
| accounts | 24 | 4 | 43 | 1.79 |
| trading | 24 | 1 | 33 | 1.38 |
| notifications | 11 | 5 | 27 | 2.45 |
| **Lab** | **74** | **18** | **117** | **1.58** |

One change from the provisional counts: **`accounts` gains a safe operation**, `POST /api/v1/auth/introspect`. VCX-nestjs's gateway serves it, `AUTH-002` names it as its counterpart, and the specification's §4 had left it out; the AC3 script found it.

Every vulnerable operation has at least one counterpart: each row's Counterparts cell names one. The lab keeps ADR-012's one and a half; the gateway and `trading` do not on their own (A15, [§7](#7-for-the-owner)).

## 4. Spans of the data-flow families

FR-8.8 and ADR-006: every data-flow family of three or more keeps an `fn` row and an `svc`, `store` or `rpc` row. All seven do, after placement:

| Family | `fn` | `svc`, `store` or `rpc` |
| --- | --- | --- |
| SQL (7) | SQL-001, 002, 004, 006 | SQL-003, 005, 007 (svc) |
| MONGO (6) | MONGO-001, 002, 004, 005, 006 | MONGO-003 (svc) |
| XSS (4) | XSS-003 | XSS-001, 002, 004 (store, rpc) |
| FS (5) | FS-001, 002, 005 | FS-004 (svc) |
| SSRF (4) | SSRF-002, 003 | SSRF-001, 004 (svc) |
| DESER (3) | DESER-003 | DESER-001 (svc), DESER-002 (store) |
| RES (5) | RES-001, 004, 005 | RES-002 (svc) |

## 5. OWASP 2025, checked

**Source.** The "List of Mapped CWEs" of each OWASP Top 10:2025 category page, read on 2026-12-03 from `top10.owasp.org/2025/` (`owasp.org/Top10/2025/` redirects there). No CWE is listed by two categories.

**Rule.** A row whose CWE OWASP 2025 lists takes the category that lists it. A row whose CWE it lists nowhere keeps the proposal's value, which is the category of its technique. The 2021 and API columns are not touched.

**Result.** Of the 101 rows, **53 are confirmed**, **21 move**, and **27 keep** the proposal's value (their CWE is unlisted: 943 for the five `MONGO` rows, 770 or 400 for `RES-001` to `RES-004`, `GQL-002`, `GRPC-005` and `GRPC-007`, and 190, 204, 208, 348, 367, 409, 471, 488, 670, 682, 840, 1236, 1333 and 1336 once or twice each).

**CWE-209 first (B1).** `GQL-004`, `INFO-002` and `GRPC-004` move from A02 to **A10**, Mishandling of Exceptional Conditions, which lists CWE-209; CWE-215 (`CONFIG-004`) goes with them.

**Where the change is written.** The catalogue's 2025 column holds the new values. Each service specification keeps its scenario table as the proposal wrote it (AC2 and invariant 2 of [000](../../specifications/000-plan-and-port-map/01-reading-and-scope.md#invariant-2--rows-are-the-owners)) and records the moves in a note under it. Step 1 writes `owasp.top10_2025` from the catalogue.

## 5a. Retired IDs

The three `PROTO` IDs have no sink to place. Their reasons are the [catalogue's §4](../scenario-catalog.md#4-retired); what became of each operation:

| ID | Reason, in short | Its operation now |
| --- | --- | --- |
| PROTO-001 | Go has no prototype chain; walking a path into a map is mass assignment, shown by `ACCESS-004`, `ACCESS-010`, `MONGO-006` | `setPreferenceByPath`, safe: `accounts/internal/api/preferences.go` · `(*Server).SetPreferenceByPath` |
| PROTO-002 | As `PROTO-001` | `updateNotificationSettings`, carrying `SHARED-002` (`formerly: "PROTO-002"`): `accounts/internal/api/update_notification_settings.go` · `(*Server).UpdateNotificationSettings` |
| PROTO-003 | As `PROTO-001` | `setChannelByPath`, safe: `notifications/internal/api/settings.go` · `(*Server).SetChannelByPath` |

## 6. Change list

| ID | Service | CWE | Proposal | 2025, checked | Lists it |
| --- | --- | ---: | --- | --- | --- |
| GQL-001 | gateway | 200 | A02 | **A01** | Broken Access Control |
| GQL-004 | gateway | 209 | A02 | **A10** | Mishandling of Exceptional Conditions |
| CONFIG-002 | gateway | 693 | A02 | **A06** | Insecure Design |
| CONFIG-003 | gateway | 200 | A02 | **A01** | Broken Access Control |
| CONFIG-004 | gateway | 215 | A02 | **A10** | Mishandling of Exceptional Conditions |
| COOKIE-002 | gateway | 1275 | A02 | **A01** | Broken Access Control |
| COOKIE-003 | gateway | 352 | A02 | **A01** | Broken Access Control |
| INFO-002 | gateway | 209 | A02 | **A10** | Mishandling of Exceptional Conditions |
| GRPC-003 | gateway | 807 | A01 | **A06** | Insecure Design |
| TLS-001 | gateway | 295 | A04 | **A07** | Authentication Failures |
| CRYPTO-003 | accounts | 798 | A04 | **A07** | Authentication Failures |
| GQL-007 | accounts | 306 | A02 | **A07** | Authentication Failures |
| MONGO-006 | accounts | 915 | A05 | **A08** | Software or Data Integrity Failures |
| ACCESS-004 | accounts | 915 | A01 | **A08** | Software or Data Integrity Failures |
| ACCESS-005 | accounts | 807 | A01 | **A06** | Insecure Design |
| ACCESS-010 | trading | 915 | A01 | **A08** | Software or Data Integrity Failures |
| LOGIC-001 | trading | 20 | A06 | **A05** | Injection |
| GRPC-004 | trading | 209 | A02 | **A10** | Mishandling of Exceptional Conditions |
| GRPC-006 | trading | 20 | A06 | **A05** | Injection |
| SHARED-003 | notifications | 362 | A10 | **A06** | Insecure Design |
| GRPC-001 | notifications | 200 | A02 | **A01** | Broken Access Control |

Other changes this map made:

- **`accounts` §4** gains `POST /api/v1/auth/introspect` → `Introspect` ([§3](#3-counts)).
- **The Counts lines** of the four specifications and the catalogue's totals are no longer provisional.
- **The ambiguities note**: B1, B2 and B4 settled; A15's numbers updated.
- **2026-12-04:** every twin's code re-filed into files of its own, by the owner's decision ([§2](#2-how-to-read-a-row)). 86 rows name other files than before; each row's functions, their packages and every span are as they were, and no row was added or dropped. One sink is named as it should have been: `CRYPTO-003`'s, a function where the row named a value.
- **2026-12-06:** a **Switch** column in each of the four maps, after Counterparts, for the two repositories the owner decided on that day ([§2](#2-how-to-read-a-row)): where each row's switch line stands and what the swapped line calls or applies. It moves nothing: no row was added, dropped or moved, and each row's counterparts, span and 2025 value are as they were, and each row's sink but one cell. `TLS-003`'s Sink cell names beside its sink the row's second site, the launcher's probe, as the six other rows with two sites name theirs: the owner's own weakness cell says the cleartext listener is there "for the launcher's health check", so the health check's dial is part of the weakness as the owner describes it, and the sink named on `main` is named still, word for word. By the lead's rulings of the same day, twelve Note cells differ from the page as Step 0 wrote it: eleven saying the row's swapped line calls a key-only copy of the operation, and `TLS-003`'s saying that the launcher's probe, which moves to the cleartext listener in Step 3, is the row's second site.

## 7. For the owner

Nothing was placed by moving a row to another service, and no row was added or dropped. Five things are the owner's to confirm or overrule:

1. **The 21 moves.** The rule is mechanical, as the proposal asked ("Step 0 checks each row against the CWE lists OWASP publishes"). The moves a reader may question: `LOGIC-001` and `GRPC-006` into Injection (CWE-20), `SHARED-003` out of A10 into Insecure Design (CWE-362), and the three CWE-915 mass-assignment rows into Software or Data Integrity Failures. Each map's §4 says why.
2. **`ERR-002`** keeps `A01`; its CWE-670 is unlisted, so the check does not settle A01 against A10 (A5). *Approved on 2026-12-04, as A5.*
3. **The ratio per service** (A15): the gateway 0.93 and `trading` 1.38, with the lab at 1.58. *Approved on 2026-12-04, as A15.*
4. **A twin's code goes in files of its own**, decided by the owner on 2026-12-04, so that the code used for training and the code used for remediation are in different files. The rows were re-filed accordingly, and the six files with two roles are listed in [§2](#2-how-to-read-a-row).
5. **The readings of the decision of 2026-12-06.** The owner answered both the same day, in chat. That the application stays whole in `VCX-go`, so that only the five things are removed and every file each map's §1 names is in both repositories, weak and safe alike, is the lead's default, awaiting the owner's yes; it is put to the owner in [000a-two-repositories](../../specifications/000a-two-repositories/05-completion-and-prompt.md#for-the-owner).

## 8. Checks run

On 2026-12-03, by scripts in the session's scratch directory (not committed: Step 0 adds no tool):

- **AC2:** each service specification's scenario table matches the proposal's lines character for character: 26, 31, 27, 17.
- **AC3:** every route of VCX-nestjs's gateway controllers (79) and every query, mutation and `User` field of its three built schemas (97) appears in exactly one specification, except the four marked G, which appear in their service and in the gateway by design.
- **AC4:** 101 rows in the four maps, each with a sink and at least one counterpart.
- **AC5:** the 2025 value of each catalogue row equals the rule's result.
- **AC6:** the counts above, from the specifications' tables.
- **AC8:** every relative link and anchor resolves; no document is 400 lines or more.

On 2026-12-04, on `phase-0-plan-and-port-map-corrections`, by checks rebuilt under `.zazz/ephemeral/000-plan-and-port-map-checks/` (not committed, as before), after the re-filing:

- **AC2, AC3 and AC6:** as above. The re-filing changed which files the rows name: the packages and every span are as they were, and so is every function but one sink, `CRYPTO-003`'s, now named as a function; and the counts are read from the specifications' tables.
- **AC4:** 101 rows, each with a sink and at least one counterpart, every span and CWE equal to its specification's; **no row names a file on both of its sides**; the files with two roles over the four maps are the six [§2](#2-how-to-read-a-row) lists, and no others; every file a row names in its own module is named in its map's §1.
- **AC5:** the 2025 value of each catalogue row equals the rule's result, and no entry of the catalogue's §7 contradicts a row of its own (the one that did, `GRPC-003`'s, is corrected).
- **AC8:** every relative link and anchor of the repository's documents resolves, vendored skills excluded as before; no document is 400 lines or more.

On 2026-12-06, on `phase-0a-two-repositories`, by scripts under `.zazz/ephemeral/` (not committed, as before), over this page and the four maps as they stood:

- **The Switch column:** in each of the four maps the Rows table has the column, the fourth of seven, after Counterparts; 101 rows read (26, 31, 27, 17), each with a filled cell.
- **Links and sizes:** every relative link and anchor of the five documents resolves; none is 400 lines or more.

Again on 2026-12-06, at the reconciliation to the lead's rulings of that day, by scripts under `.zazz/ephemeral/` (not committed), over this page and the four maps:

- **The Switch column:** 101 rows read, 100 with a pair and one without (`GRPC-006`); every function a cell names is in its row's Sink or Counterparts cell or is a key-only function the cell introduces; five cells of each row byte-equal to `main` at `2e95588`, and twelve Note cells differing, each named by a ruling.
- **Links and sizes:** every relative link and anchor of the six documents resolves; none is 400 lines or more.

Again on 2026-12-06, after the two reviews of the draft pull request, by the same scripts (not committed, as before) over this page and the four maps, once `TLS-003`'s Sink cell named its second site:

- **The Switch column:** 101 rows read, 100 with a pair and one without (`GRPC-006`); four cells of each row byte-equal to `main` at `2e95588` — ID, Counterparts, Span and 2025 — one Sink cell differing, `TLS-003`'s, which is `main`'s words with the second site after them, and twelve Note cells differing, each named by a ruling; and in the seven rows with two sites both sites named by the Sink cell and by the Switch cell. The script's selftest, 43 cases, refuses a Sink cell that loses its second site, one whose first site moves, and a second Sink cell changed.
- **Links and sizes:** every relative link and anchor of the five documents resolves, 121 links; none is 400 lines or more.

No Go command was run: no code exists yet for a cell to be checked against. What a cell says of a swap is the plan; its proof is Step 3's.
