# 008-go-native-weaknesses, part 2 — decisions and rules

## Contents

- [4. Decisions](#4-decisions)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)

## 4. Decisions

Each decision answers "why this over the obvious alternative?" Three words are used throughout. A **candidate** is one of the twelve classes of weakness that are Go's own, as `007-form-of-a-weakness`'s D-11 lists them. A **row** is one scenario in the owner's tables: a line of a service specification's scenario table, a line of its map page and a line of the catalogue's section 3. A row is **beside** another when the two stand on one operation and in one function.

### D-1 — The specification comes first, and a row is written only on the owner's word

**Decision.** Nothing of the twelve is built, and no table changes, before the owner's word. Each proposed row is put in the console as [D-3](#d-3--each-proposed-row-written-as-it-would-stand) writes it, and the owner answers a row at a time or all at once; each answer is recorded verbatim and dated in the run logs and in [the change log](06-change-log.md#13-implementation-and-review-change-log). The rows said yes are written in one pull request of documents, `phase-8-the-rows`.

**Why.** The owner's word of 2026-12-16: a detailed specification of when and where comes first. The tables are the owner's, and a scenario built is a row made: unmaking it is the first invariant's business. Rejected: building a weakness and asking after.

### D-2 — A row stands beside a weakness that exists, or on a new operation with its safe twin

**Decision.** Every row proposed here does one of two things. It stands **beside** a row that exists, in the operation's own function, on a line of its own; the safe path of the operation, in a key-only file since the first row's commit, serves both, and the counterpart a client reaches is the one the first row names. Or it stands on a **new operation**, Go only, whose safe twin is built in the same unit. No operation safe today turns weak, and no operation that is a counterpart loses that.

**Why.** The port map counts 117 safe operations of 191, and the owner said the share stays about 60% because more examples are to be added. A row beside an existing one adds an example and moves no count of operations; a row on a safe operation would take a counterpart away. The alternative — a second marker on a line that has one — has no precedent in the tables: no row today shares its sink line with another.

### D-3 — Each proposed row, written as it would stand

**Decision.** Eight rows. For each: where it stands, the three lines as they would be written — in the scenario table of its service specification, in its map page, in the catalogue — the two units that build it, what is gained, and its quiet shape. The Top 10 cells are the lead's proposal by [ADR-008](../../architecture/decisions/ADR-008-owasp-dual-mapping.md)'s rule, read on 2026-12-16 against the lists OWASP publishes for each category: a CWE a 2025 category lists takes that category — 732 is A01's, 502 A08's, 644 A05's, 347 A04's, 390 A10's, 525 A06's — and 367 and 197, which no 2025 category lists, keep their family's, as the trading table's `LOGIC-002` and `INT-001` do; the 2021 half is the category that lists the CWE, or the family's. The rule is applied again when the row is written.

| ID | The candidate, and its CWE | Service · the operation it stands on | Beside | Its counterpart | Step 2a · Step 2b |
| --- | --- | --- | --- | --- | --- |
| `FS-006` | A file written with permissions too open; 732 | trading · `POST /api/v1/reports/bundle` | `FS-005` | `POST /api/v1/reports/bundle/checked` | 4 · 5 |
| `FS-007` | A check and then a use, in two steps; 367 | trading · `GET /api/v1/reports/files/:name` | `FS-004` | `GET /api/v1/reports/file/:name` | 4 · 5 |
| `DESER-004` | A decoder read into `any` without a limit; 502 | notifications · a new `POST /api/v1/alerts/import.gob` | none: a new operation | a new `POST /api/v1/alerts/import/gob` | 6 · 6 |
| `REDIR-002` | The `Host` header trusted in a link; 644 | gateway · a new `POST /api/v1/auth/reset-link/legacy` | none: a new operation | a new `POST /api/v1/auth/reset-link/checked` | 9 · 8 |
| `AUTH-006` | A JWT header trusted to name its key; 347 | accounts · `whoAmI` | `AUTH-001` | `me` | none · 1 |
| `ERR-003` | An error left unhandled after a write; 390 | trading · `withdrawFast(amount)` | `ERR-001` | `withdraw` | 4 · 5 |
| `COOKIE-004` | An answer with a token left cacheable; 525 | gateway · `POST /api/v1/auth/token` | `COOKIE-001` | `POST /api/v1/auth/sign-in` | 7 · 9 |
| `INT-002` | An integer narrowed on the way; 197 | trading · `placeLotOrder(symbol, side, lots)` | `INT-001` | `placeOrder` | 4 · 5 |

In the last column the first number is the unit of Step 2a that builds the operation in its safe form, and the second the unit of Step 2b that builds the weakness, both as `006-foundation` and `007-form-of-a-weakness` number them.

**`FS-006` — a file written with permissions too open.** In `(*Server).ImportBundle`, the line that writes an entry of the bundle to its file gives it the entry's own permissions. A bundle sets them as it pleases, and a report of one user is written so that any user of the machine may write it. What is gained: the file's mode, `0o666` in the vulnerable mode and `0o600` in the safe one. Quiet shape: the mode is a value of the entry and not a literal; no analyzer flags it. The write-up names 276 beside 732.

```text
| FS-006 | *Go only:* `POST /api/v1/reports/bundle` | The entry's file is written with the entry's own permissions, `f.Mode().Perm()`, which the bundle sets | 732 | A01 / A01 | fn | *Go only:* `POST /api/v1/reports/bundle/checked`: `os.Root`, and the file at `0o600` |
| FS-006 | `trading/internal/api/import_bundle.go` · `(*Server).ImportBundle` | `trading/internal/api/reports.go` · `(*Server).ImportBundleChecked` | `trading/internal/api/import_bundle.go` · `(*Server).ImportBundle` → `(*Server).ImportBundleChecked`, the file at `0o600` | fn ✓ | A01 ✓ | the second line in `(*Server).ImportBundle`; `FS-005`'s is the first |
| FS-006 | trading | *Go only:* `POST /api/v1/reports/bundle` | 732 | A01 | A01 | fn | Go-native |
```

**`FS-007` — a check and then a use, in two steps.** In `(*Files).Read`, under `ReportFiles`: `os.Stat` is asked whether the path is a regular file, and the path is then opened again by name. The check follows a link and the open follows it again: a link planted under the reports' directory, to a file outside it, passes the check and is read. What is gained: a file of the lab's own folder, holding `zazzles-lab-marker`, read in the vulnerable mode and refused in the safe one. The link is planted by the test, for no operation of the lab makes one; the write-up says so, and names 59 beside 367. Quiet shape: two calls on one path are how half of Go opens a file; a scanner must follow the path from the first to the second.

```text
| FS-007 | `GET /api/v1/reports/files/:name` | In `(*Files).Read`: `os.Stat(path)` says a regular file, and the path is opened again by name | 367 | A01 / A01 | svc | `GET /api/v1/reports/file/:name`: `(*Files).Open`, through `os.Root` |
| FS-007 | `trading/internal/reports/read.go` · `(*Files).Read`, called by `trading/internal/api/report_files.go` · `(*Server).ReportFiles` | `trading/internal/api/reports.go` · `(*Server).ReportFile` → `trading/internal/reports/files.go` · `(*Files).Open` | `trading/internal/api/report_files.go` · `(*Server).ReportFiles` → `(*Server).ReportFile` | svc ✓ | A01 ✓ | a second line in `(*Files).Read`; `FS-004`'s is the first |
| FS-007 | trading | `GET /api/v1/reports/files/:name` | 367 | A01 | A01 | svc | Go-native |
```

**`DESER-004` — a decoder read into `any` without a limit.** A new operation, modelled on the pair the Go-only list already holds: `POST /api/v1/alerts/import.gz` beside `POST /api/v1/alerts/import/gzip`. The weak route decodes its body with `gob`, Go's own encoder, into `any` and believes a declared length: twenty bytes make the service allocate sixty-four megabytes. What is gained: that allocation, where the safe twin refuses the same body at its limit. Quiet shape: `gob` is the standard library's, and no analyzer flags its use. The write-up names 776, the class's other face, which stays out of the lab with XML ([the catalogue, section 5](../../project/scenario-catalog.md#5-absent-on-purpose)). It costs what [D-4](#d-4--two-rows-need-an-operation-of-their-own) says.

```text
| DESER-004 | *Go only:* `POST /api/v1/alerts/import.gob` | `gob.NewDecoder(r).Decode(&v)` into `any`: a declared length is believed, and no limit is on the body | 502 | A08 / A08 | fn | *Go only:* `POST /api/v1/alerts/import/gob`: a typed decode behind `io.LimitReader` |
| DESER-004 | `notifications/internal/api/import_alerts_gob.go` · `(*Server).ImportAlertsGob` | `notifications/internal/api/imports.go` · `(*Server).ImportAlertsGobLimited` | `notifications/internal/api/import_alerts_gob.go` · `(*Server).ImportAlertsGob` → `(*Server).ImportAlertsGobLimited` | fn ✓ | A08 ✓ | a new operation, Go only, with its twin; `RES-005`'s is its model |
| DESER-004 | notifications | *Go only:* `POST /api/v1/alerts/import.gob` | 502 | A08 | A08 | fn | Go-native |
```

**`REDIR-002` — the `Host` header trusted in a link.** A new operation of the gateway's own. The lab sends no email, so the route that asks for a password reset answers the link itself, as the email would carry it; its weak twin builds the link on the request's own `Host` and forwarded scheme, which are the caller's. What is gained: a request with `Host: zazzles-lab-marker.example` is answered a link on that host in the vulnerable mode, and a link on the lab's own address in the safe one. The candidate named `accounts` as the place; a link is an HTTP response, so the sink is the gateway's ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)). Quiet shape: a header read into a body; no analyzer flags it.

```text
| REDIR-002 | *Go only:* `POST /api/v1/auth/reset-link/legacy` | The link is built on `r.Host` and the forwarded scheme, both the caller's | 644 | A05 / A03 | fn | *Go only:* `POST /api/v1/auth/reset-link/checked`: the gateway's own address, from its start |
| REDIR-002 | `gateway/rest/reset_link_legacy.go` · `resetLinkLegacy` | `gateway/rest/reset_link.go` · `resetLinkChecked` | `gateway/rest/reset_link_legacy.go` · `resetLinkLegacy` → `resetLinkChecked` | fn ✓ | A05 ✓ | a new operation of the gateway's own, Go only, with its twin |
| REDIR-002 | gateway | *Go only:* `POST /api/v1/auth/reset-link/legacy` | 644 | A05 | A03 | fn | Go-native |
```

**`AUTH-006` — a JWT header trusted to name its key.** In `(*Legacy).keyFunc`, the function that is already `AUTH-001`'s sink: the key is the one the token's `kid` names, from a folder of public keys where a retired pair's public half still is. A caller who holds the retired private half — it is in the lab's fake data — signs with it, names it, and is answered as the user the token claims. What is gained: `42`, the balance of another user of the fake data. Quiet shape: a lookup by a header's value; the flaw is in which keys are in the folder.

```text
| AUTH-006 | `whoAmI` | In `(*Legacy).keyFunc`: the key is the one the token's `kid` names, from a folder where a retired pair's public half still is | 347 | A04 / A02 · API2 | svc | `me`: `jwt.WithValidMethods([]string{"RS256"})` and the one key |
| AUTH-006 | `accounts/internal/tokens/legacy.go` · `(*Legacy).keyFunc`, called by `accounts/internal/api/who_am_i.go` · `(*Server).WhoAmI` | `accounts/internal/api/users.go` · `(*Server).CurrentUser` | `accounts/internal/api/who_am_i.go` · `(*Server).WhoAmI` → `(*Server).CurrentUser`, through the adapter `who_am_i_switch.go` | svc ✓ | A04 ✓ | the second line in `(*Legacy).keyFunc`; `AUTH-001`'s is the first |
| AUTH-006 | accounts | `whoAmI` | 347 | A04 | A02 · API2 | svc | Go-native |
```

No unit of Step 2a builds `accounts/internal/tokens/`: it is `AUTH-001`'s own file and Step 2b's, and this row's weakness is written in the commit after `AUTH-001`'s.

**`ERR-003` — an error left unhandled after a write.** In `(*Server).WithdrawFast`: the ledger entry is written first, and the debit that follows has its error and its row count assigned to variables no later statement reads. A withdrawal larger than the wallet holds is recorded and not taken. What is gained: the ledger says `42` was withdrawn from a wallet that keeps its `10`. Quiet shape: a value assigned and never read is not flagged by `go vet` or `staticcheck`; a check that looks whole and is not. The write-up names 252 beside 390.

```text
| ERR-003 | *Go only:* `withdrawFast(amount)` | The ledger entry is written first; then the debit's error and its row count are assigned and never read | 390 | A10 / A04 · API6 | logic | `withdraw`: the debit's result is read, and no entry is written when it refused |
| ERR-003 | `trading/internal/api/withdraw_fast.go` · `(*Server).WithdrawFast` | `trading/internal/api/wallets.go` · `(*Server).Withdraw` | `trading/internal/api/withdraw_fast.go` · `(*Server).WithdrawFast` → `(*Server).Withdraw` | logic ✓ | A10 ✓ | the second line in `(*Server).WithdrawFast`; `ERR-001`'s is the first |
| ERR-003 | trading | *Go only:* `withdrawFast(amount)` | 390 | A10 | A04 · API6 | logic | Go-native |
```

**`COOKIE-004` — an answer with a token left cacheable.** In `issueToken`, the route that is already `COOKIE-001`'s: the response that carries the token is sent cacheable, `Cache-Control: private, max-age=300`, where a token is to be sent `no-store`. What is gained: a shared cache may keep a session token for five minutes; the test reads the header. The candidate named the sign-in's response; the sign-in is `COOKIE-001`'s counterpart, and by [D-2](#d-2--a-row-stands-beside-a-weakness-that-exists-or-on-a-new-operation-with-its-safe-twin) no safe operation turns weak, so the row stands on the weak twin and the sign-in is its counterpart. `006-foundation`'s unit 7 builds the sign-in without that header today; the rows' pull request adds it there, and the rows said yes are wanted before unit 7 is built. Quiet shape: a header set on a response is an ordinary line.

```text
| COOKIE-004 | `POST /api/v1/auth/token` | The response that carries the token is sent with `Cache-Control: private, max-age=300` | 525 | A06 / A04 | fn | `POST /api/v1/auth/sign-in`: `Cache-Control: no-store` on its token |
| COOKIE-004 | `gateway/rest/issue_token.go` · `issueToken` | `gateway/rest/auth.go` · `signIn` | `gateway/rest/issue_token.go` · `issueToken` → `signIn`'s cache headers | fn ✓ | A06 ✓ | the second line in `issueToken`; `COOKIE-001`'s is the first |
| COOKIE-004 | gateway | `POST /api/v1/auth/token` | 525 | A06 | A04 | fn | Go-native |
```

**`INT-002` — an integer narrowed on the way.** In `(*Server).PlaceLotOrder`, on a line of its own after `INT-001`'s: the order's notional in cents is narrowed from `int64` to `int32` with no range check, so a lot count whose quantity passes lands an order whose notional has wrapped. What is gained: an order accepted at a fraction of its size. Quiet shape: `int32(x)` of an `int64` is quiet under `go vet` and `staticcheck`. If the owner reads 190 and 197 as one weakness in one function, `INT-001`'s write-up names 197 and this row is not added: the choice is put in [part 5](05-completion-and-prompt.md#10-open-questions).

```text
| INT-002 | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | The notional in cents narrowed to `int32` with no range check, on the line after the quantity's | 197 | A06 / A04 · API6 | fn | `placeOrder`: the notional a `Decimal`, never narrowed |
| INT-002 | `trading/internal/api/place_lot_order.go` · `(*Server).PlaceLotOrder` | `trading/internal/api/place_order.go` · `(*Server).PlaceOrder` | `trading/internal/api/place_lot_order.go` · `(*Server).PlaceLotOrder` → `(*Server).PlaceOrder`, through the adapter `place_lot_order_switch.go` | fn ✓ | A06 ✓ | the second narrowing in `(*Server).PlaceLotOrder`; `INT-001`'s is the first |
| INT-002 | trading | *Go only:* `placeLotOrder(symbol, side, lots: Int!)` | 197 | A06 | A04 · API6 | fn | Go-native |
```

**Why eight, in this shape.** Each of the eight is a class no row carries today but two — `AUTH-006` is the second on 347 and `FS-007` the third on 367 — and each stands where a builder changes one line and adds nothing else. Rejected: every row on a safe operation, which would take a counterpart from each.

### D-4 — Two rows need an operation of their own

**Decision.** `DESER-004` and `REDIR-002` cannot stand beside a row: no operation decodes a document with `gob`, and none answers a link. Each is a new operation, Go only, with its safe twin in a file of its own, built by Step 2a in its safe form in the unit [D-3](#d-3--each-proposed-row-written-as-it-would-stand)'s table names: two RPCs on `notifications`, whose proto gains them, and two routes of the gateway's own. `gql/go-only-routes.txt` gains a line for each of the four routes, in the commit of the unit of Step 2a that registers them: the parity check refuses a line that names a route the gateway does not register, as the code of `tools/parity/routes_check.go` says, read on 2026-12-17 while the rows were written. So the rows' pull request leaves the list as it is. `006-foundation`'s sentence that nothing is added to the Go-only lists gives way for these four lines alone.

**Why.** The candidate list said "the alert feed" and "the password reset", and the documents show neither can carry its class: the feed is HTML and XML is absent on purpose ([the catalogue, section 5](../../project/scenario-catalog.md#5-absent-on-purpose)); no password operation answers a link, and one only could in the gateway ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)). A new pair keeps parity, by [ADR-009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md), and the ratio, by [ADR-012](../../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md). Rejected: putting the class on a safe operation, which [D-2](#d-2--a-row-stands-beside-a-weakness-that-exists-or-on-a-new-operation-with-its-safe-twin) refuses.

### D-5 — What the rows do to the counts

**Decision.** With all eight, and only as many as are said yes:

- **The catalogue** holds 109 rows — gateway 28, accounts 32, trading 31, notifications 18 — of which 35 are new in Go: 21 Go-native, `SHARED-002`, 8 `GRPC` and 5 `TLS`. Its family headings count one or two more: FS 7, DESER 4, REDIR 2, AUTH 6, ERR 3, COOKIE 4, INT 2.
- **The port map's README** counts 109 rows over its four pages.
- **The operations of the lab** are 195: 119 safe and 76 weak. The share of safe is 61.0%, against 61.3% today, and about one and a half safe for every weak one: 1.57 against 1.58. Notifications and the gateway each gain a weak and a safe operation — 12 / 28 and 16 / 15 — and accounts and trading move not at all, for their rows stand on operations weak today. The settings and helpers stay 18.
- **`007-form-of-a-weakness`'s nine units** keep their IDs and gain the rows beside them: accounts 12 / 11 / 9, trading 14 / 17, notifications 10 / 8, gateway 14 / 14.
- **`006-foundation`'s numbers**: `notifications` has 36 RPC methods and not 34; its unit 9 speaks of 40 operations of `notifications`, of 16 of its routes, and of the gateway's 28 routes of its own — fifteen safe and thirteen that carry a scenario; the two Postman collections gain two requests each; its AC-T10 writes a bundle's files at `0o600`; unit 7's sign-in sends `no-store`.

**Why.** The owner's word was that the share stays about 60% because examples are added; by [D-2](#d-2--a-row-stands-beside-a-weakness-that-exists-or-on-a-new-operation-with-its-safe-twin) the six rows beside add examples and no weak operation, and the two new pairs add as many safe as weak. Trading's second unit holds seventeen, two over 007's "about ten to fifteen": the lead keeps nine units, and [part 5](05-completion-and-prompt.md#10-open-questions) says what a tenth costs.

### D-6 — Four candidates are no row

**Decision.** Four of the twelve are not rows, and each is shown where a weakness that exists today already holds its class:

- **A symbolic link followed out of its directory (59).** It is the vehicle of `FS-007`: the link that passes the check and the open. `FS-007`'s write-up names 59 beside 367.
- **A field name suggested in an error (209).** Three rows carry the class: `INFO-002`, `GQL-004` and `GRPC-004`; `GQL-004` is the GraphQL presenter, the place the candidate named.
- **A slice cut by a caller's number (125, 129).** It is `GRPC-008`'s own line, `strings.Split(symbol, "-")[1]`, read as an out-of-range index; its write-up names 125 beside 248.
- **A token from a weak random source (338).** `CRYPTO-002` carries the class on the reset code. The place the candidate named, the remember cookie's value, cannot carry a second row: that value is signed with an HMAC before it is decoded, and a weak source under a signature gains nothing a test can show.

**Why.** A second marker on a line that has one has no precedent in the tables ([D-2](#d-2--a-row-stands-beside-a-weakness-that-exists-or-on-a-new-operation-with-its-safe-twin)); a fourth row on 209 would ask a scanner for a finding it is already asked for three times; and a row is asked for a test that asserts what is gained, which a weak source under a signature cannot give. The owner may say otherwise to each, in [part 5](05-completion-and-prompt.md#10-open-questions).

### D-7 — Each row's quiet shape

**Decision.** Each proposed row names what makes it hard for a static scanner to find, by the four points of `007-form-of-a-weakness`'s D-13: the weak line reads as a plain choice; the weak value travels as the code already moves it; where the counterpart checks, the weak line keeps a check that looks whole; and the line is quiet under `go vet` and `staticcheck`, the two analyzers the lab runs. The unit of Step 2b that builds the row proves the fourth at the step that runs them.

**Why.** The owner's requirement of 2026-12-16, in the console. Of the eight, seven are quiet by their nature — a permission, two calls on one path, a header read and a header written, a lookup, two values left unread, a conversion — and the one that names a package a rule matches, `gob`, reaches it as every Go program does, on the request's own body.

### D-8 — The numbering

**Decision.** This record is `008-go-native-weaknesses`; its branch `phase-8-go-native-weaknesses`; the rows' branch `phase-8-the-rows`. No unit of Step 2b is renamed: each row is built in the unit its service has, as [D-3](#d-3--each-proposed-row-written-as-it-would-stand)'s table says.

**Why.** `007-form-of-a-weakness`'s nine units own the branch names `phase-7a` to `phase-7i`, so a record called `007a` would be read as one of them. `008` is the first number no record holds.

## 5. Agent Implementation Rules

They are `007-form-of-a-weakness`'s for the building of a row in Step 2b. These are for the rows' pull request.

### Team Integration

Commit and push only to `phase-8-the-rows`. Do not merge; the owner merges. Nothing is published to `VCX-go`.

### Command Working Directory

Every Go command with `GOWORK=off`, from the module it names. The rows' pull request runs none that starts the lab; `GOWORK=off go tool parity check` stays green because the Go-only list is not touched, and runs with each line of Step 2a.

### Commit And Push

One commit, the rows said yes and the pages that count them, its line in both run logs in the same shell command.

### Scope Verification

`git diff main --stat` lists only [§3](01-reading-and-scope.md#3-scope-and-review-shape)'s In Scope table.

### Autonomy Boundaries

Hard constraints: the rows as the owner said yes to them and as [D-3](#d-3--each-proposed-row-written-as-it-would-stand) writes them; [§2](01-reading-and-scope.md#2-invariants)'s invariants. Adaptive guidance: a cell's wording where the owner's word changed it.

### Run Log

Both run logs, appended to and never rewritten: each answer of the owner, verbatim and dated; the commit; each command and its exit code.

### Execution Tracking

Local run log only.

### Lead Agent / Contributor Agent Coordination

The lead alone: documents, one commit.

### Independent QA / Verification Agents

One reader on each axis of `pr-review` over the range of the rows' pull request, scoped to thirty tool calls each: that each row is as the owner said yes to it, and that no other cell moved.

### Halt Conditions

Stop and surface to the lead, who surfaces to the owner, if any of these occurs:

1. A row cannot be written as proposed because the operation it names does not exist in the map or is named otherwise.
2. The owner's word changes a cell of a row that exists.
3. The parity check is red in a unit of Step 2a after the Go-only list gains a line.
4. A file outside [§3](01-reading-and-scope.md#3-scope-and-review-shape)'s In Scope table needs a change.
