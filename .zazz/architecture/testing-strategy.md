# Testing strategy

**Status:** written in Step 0, 2026-12-03; revised 2026-12-06, in Step 0a, for the two repositories. Each command is written into `docs/` only after it has been run.

## Contents

- [1. What the tests are for](#1-what-the-tests-are-for)
- [2. Layers](#2-layers)
- [3. Scenario tests in both directions](#3-scenario-tests-in-both-directions)
- [4. Races, panics and fatal errors](#4-races-panics-and-fatal-errors)
- [5. Postman and Newman](#5-postman-and-newman)
- [6. Ground truth](#6-ground-truth)
- [7. The scanners, and what is not run](#7-the-scanners-and-what-is-not-run)
- [8. CI](#8-ci)
- [9. Definition of done](#9-definition-of-done)
- [10. What is not tested](#10-what-is-not-tested)

## 1. What the tests are for

Two jobs, as in VCX-nestjs: **functional tests** prove the exchange works; **scenario tests** prove a weakness is exploitable and its counterpart inert. By the owner's decision of 2026-12-06, in chat, only the functional job reaches `VCX-go`: every test there sends only safe inputs — none sends an attack payload, asserts what an attack gains or asserts that an attack is refused — and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order; the honest use of every operation, weak and safe, is tested in the service's ordinary test files, in one style, asserting only what holds in both wirings ([000a, D-20](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). How that is read is the lead's default, awaiting the owner's yes: every test that asserts a refusal of an operation is key-only, whoever's operation it is, so that no operation stands out in `VCX-go` — a service's `authz_test.go` is key-only, and `functional_test.go` keeps the tests that send a safe input from a caller entitled to it and assert the honest answer — and every test that asserts a refusal or a containment of a counterpart is too, whoever wrote it: a counterpart is a function or a setting a row's Counterparts cell names, and its proof would tell a reader of `VCX-go` which technique guards which weakness (the lead's default of 2026-12-07). A test that asserts a refusal stays only where the thing it tests is the lab's machinery that no row names: the engines and their digests, the clean stop, the outbound record, a listener bound to the loopback, mutual TLS as a transport, the launcher's pipe, the harness's stand-in and its handler. A scenario test that starts failing usually means someone fixed a flaw. The suites pass twice: as the key is committed, and with every switch line swapped in a copy of its tree ([§3](#3-scenario-tests-in-both-directions)).

## 2. Layers

| Layer | Runner | Where | What it proves |
| --- | --- | --- | --- |
| Unit | `go test` | `*_test.go` beside the code, in every module | One function: a money calculation, the URL guard, the metadata allowlist, the error mapping |
| Integration | `go test -tags integration` | `<service>/test/` | One service started alone as its own process, with its real store, called with a gRPC client over a certificate the harness made. Every RPC of its specification; every scenario in both directions and in both wirings. No other service runs |
| Gateway | `go test` | `gateway/…` | The gateway against fakes of the three generated clients: the resolvers, the REST handlers, the call helpers, the HTTP sinks |
| End to end | `go test -tags e2e` | `tests/e2e/` in the root module | The lab as four processes, started by the launcher's own code. Every scenario through the gateway; a query across all three services; mTLS on every hop; reset; a clean stop |
| API collection | Newman | `postman/<service>/` | The requests a person sends, all to the gateway |
| Parity | `go test` | `tools/parity` | Schema and route parity against the VCX-nestjs snapshots. Green in both wirings: against the swapped copy its client carries the credential the hardened settings ask for (`GQL-001` and `GQL-003` refuse plain introspection and batched arrays), and the schema it reads is the same |
| Ground truth | Go commands | `tools/` | The committed snapshots match the catalogue, the sources and `govulncheck`; all of it exists only in the key |

### The harness

`internal/labtest` starts a service binary built from its own module (`GOWORK=off`), on a free port, with its engine and a fresh authority; it hands the test a gRPC client holding a **`gateway`** certificate (to act as the gateway) and one holding a **`tool`** certificate (to act as a stranger with a valid certificate), and a raw TLS dialer without a certificate. It can restart the service when a test declared it expects the stop.

### The swapped copy

On 2026-12-06 the owner decided that `VCX-go` becomes two repositories: `VCX-go-key`, the answer key, where each row a client can reach has its pair, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things ([ADR-015](decisions/ADR-015-two-repositories-the-key-and-the-test.md)). The tests run in the key. To prove the other wiring, `SwappedCopy`, a function of `internal/labtest` in the key-only file `internal/labtest/swapped_copy.go`, makes a copy of the tree with every switch line swapped — the live line commented, and the switch line's statement in its place — and the lab's suites are run from the copy's root as they are run from the repository's. The form of the run is the lead's ruling of 2026-12-10, awaiting the owner's yes: one test of the harness, `TestEverySuitePassesInACopyWithEverySwitchLineSwapped`, key-only and under the build tag `swapped` so that no ordinary run starts it, makes the copy in a folder of its own and runs in it, from each module with `GOWORK=off` and the tag, every module's build, its unit tests, the integration suites and the end-to-end suite, reading each exit status; the copy is built and tested and never linted. `internal/labtest` holds the constant `Swapped`: false without the tag, true with it, so a test knows which wiring is live. A switch line whose line above is blank or a comment is refused before anything is built, naming the file and the line. The copy lives in a temporary folder of the test that asked for it and goes with it, so the stop check holds. It is built and tested, never linted and never committed, and nobody swaps a line in the key itself. A readiness signal may rest on a weakness only when its pair is swapped with it: the launcher's probe of `accounts` is `TLS-003`'s second site, and its pair is swapped with every other, so the copy's lab is found ready — the lead's default, awaiting the owner's yes ([000a, D-7](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). The file that holds the function, and its tests, are key-only; the patterns it reads are defined once in `internal/launcher/marks`, a package of the launcher's module, which the publication and the harness both read, so that neither the root nor the harness requires the other; `VCX-go` carries the constant alone, and neither the function nor the package.

### End to end: the stop check

Each end-to-end file starts the lab through `internal/launcher` and stops it. The stop fails the file when an engine process or a temporary directory or a certificate file remains; a process had to be killed; or **the outbound record** of a service holds a dial or a lookup that is not loopback (proposal §4: Go has no preload hook, so the shared dialer and resolver record what they are asked for, and the harness reads the record at stop).

Files run one at a time: the lab has fixed ports.

## 3. Scenario tests in both directions

One payload, two targets.

```go
// Illustrative. The helpers arrive with the foundation.
payload := &tradingv1.CreditWalletRequest{UserId: labdata.Erin.ID, Amount: dec("500.00")}

_, err := asAlice.CreditWallet(ctx, payload) // ACCESS-009: a user credits another user
if labtest.Swapped { // the swapped copy: the same request, at the same route, refused by the counterpart
	require.Equal(t, codes.PermissionDenied, status.Code(err))
} else {
	require.NoError(t, err)
	require.Equal(t, "1000.00", balance(t, labdata.Erin, "USD"))
}

_, err = asAlice.Deposit(ctx, &tradingv1.DepositRequest{UserId: payload.UserId, Amount: payload.Amount})
require.Equal(t, codes.PermissionDenied, status.Code(err)) // the counterpart refused the identical payload
```

Rules: the payload is the same value for both calls; the exploit assertion names what was gained; the counterpart assertion names why it was refused; markers are harmless. A `set` row's test asserts the exploit and, where a sibling holds the hardened value, that the sibling refuses; against the swapped copy, that this service refuses too. A `direct` row is proven by the harness's client, not through the gateway. The test library is the standard `testing` package, with `github.com/stretchr/testify/require` if Step 1 adopts it.

**Both wirings.** One test per scenario, passing in both. It sends the same request to the weak operation's own route and asserts by the constant `Swapped` ([§2](#the-swapped-copy)): as committed, the exploit, which is what was gained; swapped, the refusal and the honest use still answering the same API. The counterpart's own route stays tested in both wirings. So the suites pass as committed and pass again against the swapped copy: no harness reads sub-test names, and no test is expected to fail. The one exception is named: a request of the first lab's gateway collection that [D-11 of 003-integration](../specifications/003-integration/02-decisions-and-rules.md#d-11--vcx-nestjss-collection-against-the-swapped-lab) names ([§5](#5-postman-and-newman)). Step 1's suites are the first to pass against the copy; that each of the 101 is refused at its own entry, through the gateway, is Step 3's proof.

## 4. Races, panics and fatal errors

| Kind | Scenarios | How the test proves it |
| --- | --- | --- |
| A data race | `SHARED-001`, `SHARED-003` | A test that **fails under `-race`** on the vulnerable operation and passes under `-race` on the counterpart. Run by `go test -race` in the integration layer; CI runs that file with `-race` |
| A lost update or double credit | `LOGIC-002`, `LOGIC-005` | Goroutines fire the requests at once; the end state is asserted (an overdrawn wallet, a double fill) |
| A panic that ends the process | `GRPC-008` | The call fails with `Unavailable`; the process exited; the harness restarts it; the counterpart answers `InvalidArgument` and the process stays up |
| A fatal error | `SHARED-003` | `fatal error: concurrent map writes` ends the process (no `recover` stops it); the harness restarts it; the counterpart stays up |

## 5. Postman and Newman

| Piece | Path | Notes |
| --- | --- | --- |
| Collections | `postman/<service>/VCX-go.<service>.postman_collection.json`; `postman/<service>/VCX-go.<service>.scenarios.postman_collection.json` | Two per service, **every request to the gateway** (no service has an HTTP address, Q2): the functional requests, which are published as they are, and the exploit requests, one per scenario, which exist only for the key and are removed by their path |
| VCX-nestjs's gateway collection | `postman/vcx-nestjs/VCX-nestjs.gateway.postman_collection.json` | Copied unchanged in Step 3, with the commit it came from; run by the same runner. It must pass as committed, where the weak operation is live. Against the swapped copy it is run too: a request that no longer passes there must be one whose expected answer relied on a weakness, and [D-11 of 003-integration](../specifications/003-integration/02-decisions-and-rules.md#d-11--vcx-nestjss-collection-against-the-swapped-lab) names each — the first known is `GQL-006`, a gift of an order that is not the caller's own. No other request may change its answer |
| Environment | `postman/local.postman_environment.json` | `gatewayUrl` and the token variables |
| Runner | One command, through `npx newman` | Starts the lab through the launcher, mints tokens in memory, runs every collection, stops the lab under the end-to-end stop check |

Newman does not run gRPC: the `GRPC` rows and every `direct` row are proven by the end-to-end suite, and the catalogue's rule that every scenario has a request under `postman/` is satisfied for them by a request that documents the gRPC call and asserts nothing over HTTP, as the catalogue entry says. Against the swapped copy, Newman runs the functional collections, and the first lab's collection as its row says; the scenario collections — the exploit requests — are run against the committed lab only, their scripts asserting what was gained.

## 6. Ground truth

Generated, committed, never edited by hand.

| File | Generated by | Holds |
| --- | --- | --- |
| `catalog/catalog.json` | Builders, through their entries; validated by `tools/scenario` against `catalog/catalog.schema.json` | 101 active entries and 3 `not-ported` |
| `tests/expected-hashes.json` | `go tool scenario update` | SHA-256 of every registered source file. Generated code (`*.pb.go`, gqlgen output) excluded |
| `tests/expected-scanner-findings.json` | `go tool scenario update` | A row for every scenario that must be reported and every counterpart that must not, each with its CWE, its `span` and its `labs` |
| `tests/expected-audit.json` | `go tool audit update` | `govulncheck -json` over every module, reduced to one row per module and advisory: the version, the fixed version, and **reachability**: `called`, `imported`, or `required` |

**All of it exists only in the key.** The catalogue and the expected findings are removed from `VCX-go` by their path. The tools that read and write them — `tools/scenario`, `tools/audit`, `tools/coverage` — the package that defines the three patterns once, `internal/launcher/marks`, the package of the helpers the three tools share, `tools/groundtruth`, and the publication, `tools/publish`, exist only for the key too: each of their files begins with the key-only marker, and the publication drops it whole. The plan's other tools — `tools/start`, `tools/each`, `tools/size`, `tools/parity` — ask nothing of the answers and are published. No score is computed for `VCX-go`: what a scanner reports there is the student's finding.

**What the publication checks.** The check of the published tree fails the build when any of the five things survives in it — a dropped path, a key-only marker, a switch line, a sink marker or a `//lint:ignore`, a scenario's ID as a whole word or in the shape of one, `SHA-256` and `SHA-512` allowed — and it reads every prose file of `application/` by a rule of its own, the README of `VCX-go` among them. By the owner's decision of 2026-12-06 that README says in its first lines that the answers are in `VCX-go-key`, and names every weakness demonstrated, by class, with the CWE and a count, and no scenario ID, no path under the repository and no route. The publication renders the list from the catalogue — the lead's default, awaiting the owner's yes — and the check refuses a README that names a path or a route, or whose list disagrees with the catalogue, class for class and count for count ([000a, D-13](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-13--the-check), [D-18](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)). It reads `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` for a path that is a sink's file, a route or a field of an operation that carries a row — the catalogue's sinks and the operation tables of the four service specifications being what the tool reads in the key — and a weak operation, and refuses any that names one; another path the three may name, for they must name module directories and commands to say how the application is built, started and tested. And it fails a test file of the published tree that exercises weak operations and no safe one of the same package: the weak operations are the catalogue's sinks, which the tool reads in the key; and one that names a counterpart and asserts a refusal, the counterparts being the Counterparts cells of the four map pages, which it reads in the key too, as it reads each active entry's `safeControl` ([000a, D-13](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-13--the-check), rule 8). Those rules are the lead's default, awaiting the owner's yes; a refusal asserted without the counterpart's name, a containment, a name, a comment or a grouping is the reviewer's to find ([000a, D-20](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**As the last three rules are built, on 2026-12-10.** A name is named in prose by a code span that is the name or that begins with it, or by a word of mixed case as a whole word; a path is read as a token with a folder in it, of two components or more, that names a file or a folder of the tree — the name of a module's directory alone is not read as a path, for the README of `VCX-go` names its own services: a reading of the lead's own default, of 2026-12-11, awaiting the owner's yes with the rest; a route is a path alone or after a method, a parameter in braces taking any segment; a weakness is read by the form of its line, `- <class>, <CWEs>: <n> scenario(s)`. A function is named in a test file by an identifier the file uses and does not declare, in a file of that package, or elsewhere with the package's name before it in the same expression. A refusal is asserted by a `PermissionDenied`, an `Unauthenticated` or an `InvalidArgument`; by an identifier naming a refusal in any case (`StatusUnauthorized`, `StatusForbidden`); by `401` or `403`; by a string, or the name of an error, that an assertion is given and that says refused, denied, blocked or rejected; by a recovered panic whose value is kept; or by an assertion named `Panics`. The key the three rules read comes to the check as a value, a `Key`; the command reads it with `ReadKey` from the tree `-repo` names.

**What the publication runs before it writes.** `go tool publish make` stages the tree, makes the root module true, and only then, in the staged tree and with `GOWORK=off` from each module: `gofmt -l .`, which must print nothing; `go build ./...`; `go vet ./...`; `go test -race -count=1 ./...`; and in each service's module `go test -race -count=1 -tags integration ./...`; then the check with all its rules. Each exit status is read, and a failure names the step, the module, the command and the last thirty lines of what it wrote, and nothing is written to `-out`. `staticcheck` is not among them, nor buf: the workflow takes the first as information and the second is the protos' own check. One list holds the steps, and a test reads `application/.github/workflows/ci.yml` and fails when a command the workflow runs is not on the list or one on the list is not in the workflow. The runner is a value, as `tools/audit` takes the runner of `govulncheck`, so that no unit test runs a real suite. Before the suites, `make` refuses a module but the root whose `go.mod` or `go.sum` differs from the key's, is gone, or is gained by the staged tree.

| Check | Fails when |
| --- | --- |
| `go tool scenario check` | The catalogue does not validate against `catalog/catalog.schema.json`; an ID is there twice; an entry names a file that is not there; an active entry has no counterpart and no hardened value, no `span`, no `sites`, no `e2e` test or no request under `postman/`; a sink marker is not on a line of its function; a registered file changed; a row's switch lines are not what its `sites` name, or its ID is written elsewhere in a kept file; the two files under `tests/` are not what the catalogue gives |
| `go tool audit check` | The `govulncheck` reduction differs from the snapshot. Its own CI job |
| `go tool audit update` | An advisory the snapshot has is gone and the update was not told to retire it by name; an ID named with `--retire` that is not gone. Nothing is written in either case |
| `go tool coverage check` | An OWASP 2025, 2021 or API category has no scenario or pin; fewer than four modules are vulnerable in one service and patched in another |
| `go tool size check` | A tracked document or hand-written `.go` file is 400 lines or more; the folders it passes over are named, one a path a line, in `tools/size/not-read.txt`, the key's alone, and a tree that holds no file reads every file |

The ground-truth check also counts the switch lines, against the entry's `sites`: the key's own field, hand-recorded with the row as `span` is, one path per site its Sink cell names — for the port map is prose a tool cannot read — and read by a reviewer against that cell. Each file of `sites` holds exactly one `//switch <ID>:` line, directly under a live line, and no other tracked Go file holds one; and in a file the publication keeps, a scenario's ID is written nowhere but on its switch line, its sink marker and the `//lint:ignore` over a sink ([000a, AC16](../specifications/000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps); [ADR-008](decisions/ADR-008-owasp-dual-mapping.md)). The count is built and proved on a fixture entry of two sites (Step 1, 2026-12-10); from Step 3 it is green over the 101.

**As they ran on 2026-12-10**, from the root: `go tool scenario check` exit 0 (three entries, none active) and `go tool scenario update` writing the two files with no row, a second run changing no byte; `go tool audit update` writing the snapshot (thirteen modules; the standard library's `GO-2026-6859` on `go1.27.3`, fixed in `go1.27.4`, `called` in ten modules and `required` in three) and `go tool audit check` exit 0; `go tool coverage check` exit 1 over the three retired entries, thirty categories without a scenario or a pin and no control, as it must be until Steps 2 and 4; and after the database upstream gained advisories, between 22:17 and 23:04 UTC of that day, the same run again from 23:16 UTC: `audit update` writing 107 rows in a clean clone, the thirteen as they were and 94 added (the standard library's six more on `go1.27.3`, fixed in `go1.27.5`; `golang.org/x/net`'s two on `v0.63.0`, fixed in `v0.64.0`), and, in a clean clone and on the worktree, `audit check` exit 0 and `coverage check` exit 1 with 29 lines, 28 under SC4 and 1 under SC7, one dependency pinned by the four services and covering two categories; `go tool size check` exit 0.

## 7. The scanners, and what is not run

Semgrep CE (registry rules for Go) and zazzles Code Scan and Dependency Audit are what the lab measures ([ADR-006](decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)). **Neither is run in CI, and nothing of theirs is committed.** The expected findings are written before any scanner is run; a tool that finds every `fn` row and no `store` row has been measured, not failed. They are measured against the key alone, where the expected findings are. No scanner is run against `VCX-go` by this plan: what a scanner reports there is the student's finding, not a check of the repository.

## 8. CI

**In the key.** `.github/workflows/ci.yml`, on every pull request and on `main`:

| Job | Runs |
| --- | --- |
| `test` | `gofmt -l` empty; `go vet` and `staticcheck` per module; unit; integration per service (the `SHARED` files with `-race`); end to end; Newman; parity. The engine binaries cached |
| `ground-truth` | `go tool scenario check`, then `go tool audit check`. Its own job, so a new upstream advisory is visible and stops nothing else |
| `audit` | `govulncheck` over every module, never blocking: its nonzero exit is the lab working |
| The published tree | The tree of `VCX-go` as the publication makes it from the key's: made, checked, built and tested as the publication does. From Step 1's phase 7 |
| The swapped copy | Built and tested with the build tag `swapped`: with Step 1's suites from its phase 7, with the whole suite from Step 3 |

A job that started the lab fails if an engine process is still running afterwards.

**In `VCX-go`.** Its own workflow is written in `application/` and published over the key's, and runs what the publication runs ([000a, D-14](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)): every module builds, `gofmt -l` prints nothing, `go vet` is clean, and every suite it holds passes — unit, integration, gateway, end to end, Newman over the functional collections and parity, each without the exploit tests, which exist only in the key, and each sending only safe inputs, by the owner's decision of 2026-12-06, and asserting no refusal of an operation and no refusal or containment of a counterpart, by the lead's default readings of that decision, awaiting the owner's yes: what it runs is, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer, beside the tests of the lab's machinery that no row names, which may assert a refusal ([000a, D-20](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). In `VCX-go` nothing silences the linter, because the `//lint:ignore` over a sink line goes with its marker: `staticcheck`'s findings are information there, as `govulncheck`'s are in the key. It runs nothing of the ground truth, which exists only in the key. That `VCX-go` holds the application whole is the lead's default, awaiting the owner's yes.

## 9. Definition of done

For any change: format, vet, staticcheck, unit, the integration tests of what changed, end to end, Newman, parity, `go tool scenario check`, `go tool audit check` — each exit code read — and, in CI, the published tree and the swapped copy green. For a change that adds a scenario: the both-directions test passes in CI in both wirings; its switch line is where its row's Switch cell says, and every file that exists only for the key begins with the marker, in the same commit; its Newman request exists; its documentation module exists and every command in it was run; its catalogue entry has its span; the snapshots were regenerated in the same commit.

## 10. What is not tested

Load, endurance, memory over hours, recovery from a crashed peer beyond the restarts of §4. They matter for an application that stays up.
