# Implementation plan

**Written:** 2026-12-03, in Step 0, from section 9 of the owner's proposal
**Status:** current
**Revised:** 2026-12-16, by the owner's word of that day: Step 2 in two halves, the not-vulnerable foundation first (section 4)

The build order, from an empty repository to a released lab. The design is in the [service specifications](services/README.md); the reasoning is in the [architecture](../architecture/README.md); each step's execution contract is its [deliverable specification](../specifications/README.md). Since the owner's decision of 2026-12-06 there are two repositories, `VCX-go-key`, the answer key, and `VCX-go`, the weak application produced from it: everything from Step 1 on is built in the key, Step 5 publishes `VCX-go` from it, and [Step 0a](#2a-step-0a--two-repositories) is the contract of both.

## Contents

- [1. Who does what](#1-who-does-what)
- [2. Step 0 — plan and port map](#2-step-0--plan-and-port-map)
- [2a. Step 0a — two repositories](#2a-step-0a--two-repositories)
- [3. Step 1 — foundation](#3-step-1--foundation)
- [4. Step 2 — the services, in parallel](#4-step-2--the-services-in-parallel)
- [5. Step 3 — integration](#5-step-3--integration)
- [6. Step 4 — the dependency pins](#6-step-4--the-dependency-pins)
- [7. Step 5 — release](#7-step-5--release)
- [8. Conventions for every step](#8-conventions-for-every-step)

## 1. Who does what

| Step | Who | Branch | Deliverable | Needs | Specification |
| --- | --- | --- | --- | --- | --- |
| 0 | The lead | `phase-0-plan-and-port-map` | The plan, the architecture, the service specifications, the deliverable specifications, the port map | The proposal | [000](../specifications/000-plan-and-port-map/README.md) |
| 0a Two repositories | The lead | `phase-0a-two-repositories` | The contract of the two repositories: `VCX-go-key`, the answer key, with a switch line for every row a client can reach, and `VCX-go`, produced from the key by a tool that removes five things. Documents only: no switch line is written and no tool is built | Step 0, merged | [000a](../specifications/000a-two-repositories/README.md) |
| 1 Foundation | The lead | `phase-1-foundation` | Modules, `proto/` and generated code, the launcher with the engines and the authority, four processes that start and stop, one query across three services, schema and route parity, the ground-truth tools, the outbound record, CI | Step 0, merged | [001](../specifications/001-foundation/README.md) |
| 2 Services | Four builders, in parallel | `phase-2a-accounts`, `phase-2b-trading`, `phase-2c-notifications`, `phase-2d-gateway` | Each service to its specification. A builder owns `proto/<service>/`; `proto/common/` is the lead's | Step 1, merged | [002a](../specifications/002a-accounts/README.md), [002b](../specifications/002b-trading/README.md), [002c](../specifications/002c-notifications/README.md), [002d](../specifications/002d-gateway/README.md) |
| 3 Integration | The lead | `phase-3-integration` | Every scenario through the gateway; the collections; the VCX-nestjs gateway collection run unchanged | Step 2, merged | [003](../specifications/003-integration/README.md) |
| 4 Pins | With Step 2 | none | The pins and the `govulncheck` snapshot with its reachability column | Steps 1, 2 | [004](../specifications/004-dependency-pins/README.md) |
| 5 Release | The lead | `phase-5-release-verify` | A verification from a clean clone of the key, the documentation as the clone printed it, the publication of `VCX-go` and its verification, the tag | Steps 3, 4 | [005](../specifications/005-release/README.md) |

Step 2 is parallel because no service calls another and each builder writes only inside what it owns. **Before Step 2 starts**, the owner turns off Dependabot security updates for the repository.

## 2. Step 0 — plan and port map

This change, and one more on the same branch.

| Piece | State |
| --- | --- |
| `.zazz/project/`, `.zazz/architecture/` with fourteen decision records | Written |
| The four service specifications, each with its rows of the proposal's section 5, its safe operations and its RPCs | Written |
| `scenario-catalog.md`: 101 scenarios and 3 retired | Written |
| A draft deliverable specification for Steps 0 to 5 | Written |
| `AGENTS.md`, `.agents/skills/`, `.zcode/agents/` adapted to Go | Written |
| **The port map** (`.zazz/project/port-map/`): each of the 101 rows with its file and its function; each retired ID with its reason; the safe operations counted again; each row's OWASP 2025 value checked against OWASP's published CWE lists, CWE-209 first | Written: [port-map/](port-map/README.md) |

The port map does not add, drop or move a row without the owner.

## 2a. Step 0a — two repositories

On 2026-12-06 the owner decided, in chat, that `VCX-go` becomes two repositories. `VCX-go-key` is the answer key: everything this plan describes, and for every row a client can reach a **switch line**, one commented-out line at the weak operation's own entry that swaps the weak operation for its protected counterpart, so a student swaps two lines by hand, rebuilds and sees the difference. `VCX-go` is the weak application with no answers in it, produced from the key by a tool that removes five things: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each sink line. A check fails the build if any survives.

The contract is [000a-two-repositories](../specifications/000a-two-repositories/README.md) and the record [ADR-015](../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md). This step writes documents only. What the contract adds to each later step is in that step's section: the publication tool, the swapped copy and CI for both trees in Step 1 ([§3](#3-step-1--foundation)); each row's switch line in Step 2 ([§4](#4-step-2--the-services-in-parallel)); both wirings in Step 3 ([§5](#5-step-3--integration)); the publication in Step 5 ([§7](#7-step-5--release)).

Two readings of the owner's words were open when the contract was drafted; the owner answered them the same day, in chat. That the application stays whole in `VCX-go` — only the five things are removed — is the lead's default, awaiting the owner's yes: about 60 of the 117 safe operations, by the lead's count, are the protected counterpart of a weakness and at the same time an ordinary feature the shared UI needs (`signIn` is `quickSignIn`'s counterpart), and the owner, having restated the architecture, did not contradict the reading when the lead stated it. On GitHub the owner renamed the repository that day, so the key is `zazzcode/VCX-go-key`, public by the owner's choice; a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges. By the lead's default, awaiting the owner's yes, the lead runs the publication after each merge. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1.

## 3. Step 1 — foundation

"Complete" means all of this is true, and has been run.

| Area | What exists |
| --- | --- |
| Modules | The root module (`tools/`, `tests/`, the `tool` directives), one module per service, one per shared library under `internal/`, and `proto/`. Each service builds, tests and vets with `GOWORK=off` from its own directory ([ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md)) |
| `proto/` | `buf.yaml`, `buf.gen.yaml`, `common/v1/` (Decimal, the JSON value, the error detail, the lab service), one skeleton `.proto` per service with its health, reset and one feature RPC. Generated code committed. `go tool buf lint` and `buf generate` clean |
| Shared modules | `internal/labdata` (the fixed identifiers, the markets), `internal/labconfig` (typed environment, the service registry, the loopback assertion), `internal/labtls` (the run's authority, certificates, credentials for servers and clients), `internal/rpcauth` (the token, the session, the internal token in constant time, the caller's name from its certificate, the recovery interceptor, the deadline), `internal/labnet` (the recorded dialer and resolver, the outbound guard), `internal/labtest` (start one service or the lab from a test, a gRPC client with a harness certificate, a GraphQL client), `internal/launcher` |
| Four processes | Each service: `main`, configuration, the gRPC server over mTLS, its store started and seeded with one record, health and reset, one feature RPC as the pattern to copy, a unit and an integration test. The gateway: `net/http`, gqlgen with the full client-facing schema generated and every resolver answering "not implemented" except the pattern ones, the gRPC clients, health and reset |
| The graph | One query whose fields come from all three services, answered |
| Parity | The schema parity check and the route parity check, against a committed snapshot of VCX-nestjs's introspection and routes, with `gql/go-only.graphql` and the Go-only route list. Green, because every operation exists as a stub |
| Engines | MongoDB and MySQL fetched, checked against a pinned digest and started by `internal/launcher`; SQLite in process. Downloads finish before any listener opens |
| Ground truth | `catalog/catalog.json` with the three retired entries and its schema with the new fields, `signpost` among them ([000a, D-19](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)); `tools/scenario` (`check`, `update`), `tools/audit` (`check`, `update`, `lab`), `tools/coverage`, `tools/size`. Phase 7's second half adds the publication tool, `tools/publish` (planned as `go tool publish`): the publication, which makes the tree of `VCX-go`, and the check, which fails the build if any of the five things survives in what would be published. The ground-truth check counts a row's switch lines, proven on a fixture entry |
| Tests | Unit, integration and end-to-end, one command each. The end-to-end suite proves mTLS on every service, a refused call without a certificate, a clean stop, and an outbound record of loopback only. The swapped copy: a function of `internal/labtest` copies the tree with every switch line swapped, and Step 1's suites pass against the copy, built and tested with the build tag `swapped`; it is never linted and never committed. By the owner's decision of 2026-12-06, every test Step 1 writes and the publication keeps sends only safe inputs, and nothing in it says which operation is weak; by the lead's default readings of that decision, awaiting the owner's yes, every test that asserts a refusal of an operation is key-only, whoever's operation it is, and every test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names — is key-only too, whoever wrote it; the tests of the lab's machinery that no row names — the engines and their digests, a clean stop, the outbound record, mutual TLS as a transport — stay ([000a, D-20](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)); the check refuses a test file of the published tree that exercises weak operations and no safe one of the same package, and one that names a counterpart and asserts a refusal — the lead's default, awaiting the owner's yes — each proven on a fixture test file |
| Running | One start command; Ctrl-C stops everything |
| API collection | A Postman environment and an empty collection per service folder, run under Newman by one command |
| CI | `.github/workflows/ci.yml`: format, vet, staticcheck, unit, integration, end-to-end, Newman, parity; ground truth; `govulncheck` information. For both trees, two jobs more: the published tree, made, checked, built and tested, and the swapped copy, built and tested with Step 1's suites |
| Documentation | `docs/setup-and-testing.md`, `README.md`, `AGENTS.md` "Repository commands", each command run before it was written. In `application/`, at the path each takes in `VCX-go`: the application's own `README.md`, `AGENTS.md`, `SECURITY.md`, `LICENSE`, workflow and `docs/setup-and-testing.md`. `SECURITY.md` is the application's own warning — do not deploy, loopback only, fake data, that the answers are in `VCX-go-key`, and no weakness named by file, function or route — and the key's own is never copied into `VCX-go`: the lead's default, awaiting the owner's yes ([000a, D-14](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)). The application's own `README.md` says in its first lines that it is a test with no answers in it and that the answers are in `VCX-go-key`, and names every weakness demonstrated, by class, with the CWE and a count, and no scenario ID, no file, no function and no route — the owner's decision of 2026-12-06; and no hand writes the list: the tool renders it from the catalogue and the check reads it ([000a, D-18](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)); the rendering is the lead's default, awaiting the owner's yes |

**No scenario is added in Step 1.** The catalogue holds only the three retired entries, and the baseline audits clean of advisories the lab did not choose.

**Phase 7's second half is the two repositories'** ([000a, §8.2](../specifications/000a-two-repositories/04-execution-sequence.md#82-where-later-work-lands)). First the harness's function that makes the swapped copy and the pattern switch line in each service's pattern RPC: one switch line that names no scenario, whose two lines are the same safe call, so that the tool, the check and the copy are proven on real code before any row exists. Then the publication tool with its check, `application/` with the application's own files, the key-only marker on every file that exists only for the key from the day it is written, and CI's two jobs with the application's own workflow. 001 is approved and in implementation, so its contract is revised for this half on Step 1's own branch, and put before the owner in its pull request before any of it is built.

## 4. Step 2 — the services, in parallel

### Two halves, by the owner's word of 2026-12-16

The owner's words of that day, as they ended the session that had merged Step 1: "finish this (not vulnerable foundation), which should include tests and postman collection to call the gateway services"; "VCX-nestjs is our example … we want the gateway API to be the same GraphQL, but the other services just need to satisfy that outward-facing API"; and "this is an intentionally vulnerable app and we do not want to fix vulnerabilities". So Step 2 is delivered in two halves, each its own deliverable, on its own branches and in small pull requests; the first is finished, checked and merged before the second begins.

**Step 2a, the not-vulnerable foundation.** For each service, the order of work below up to its third item: the proto with every RPC; the store, the fake data, health and reset; and every safe operation. And the gateway: every resolver and every route calling its service and answering, none answering `NOT_IMPLEMENTED`. The services need only satisfy the gateway's API, which stays the one of `VCX-nestjs`; how they divide the work behind it is this lab's own, within the star. It is done when:

- every operation of the schema and every route of the route lists answers with fake data through the gateway, and `go tool parity check` is green;
- each service's unit and integration tests pass, the service started alone; the end-to-end suite passes through the gateway, with safe inputs and honest answers only;
- the Postman collections hold a request for every route and every GraphQL operation of the gateway, and one command runs them all under Newman, green;
- `gofmt`, `go vet`, `staticcheck` and the size check are clean, and after a stop nothing is left running;
- no weakness is in the code: the catalogue gains no active entry, and a test that sends an attack payload, asserts what an attack gains or asserts that an attack is refused belongs to the next half.

**Step 2b, the weaknesses.** The order of work below from its fourth item: one scenario, one commit, in the form the owner words it. The owner's words of 2026-12-16, answered that day:

- **About 30% of all routes are safe in both repositories**, so that not every entrance leads to a weakness. The ratio of [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) stands as it is, by the owner's word of the same day: about 60% safe against their target of about 50%, which they find fine.
- **`VCX-go` holds the vulnerable code for the weak routes and the safe code for the others, and no clue and no answer**: a reader of its code, an agent or a person, is to tell by reading what is safe and what is vulnerable.
- **In the key the safe path is the default** when the lab runs, and the vulnerable one is switched on as a whole, not route by route.
- **Each weakness has its write-up in the key**, the answer key: what it is, its CWE, the files and the lines, and the fix as a code snippet; where the fix is a big refactor, the changed files are named instead.
- **A weakness is never fixed.**

**What is settled before the first scenario is built**, in a decision record of its own: the mechanism of the switch. The owner's preference is a switch of the whole application, an environment variable read once at start, in the place of commented lines; where the two paths of an operation differ by one line, that line is switched, and where they differ more, the whole path. The lead's opinion, recorded in the handoff of that day: yes, and so that the published code is plain and the publication still only removes, the vulnerable path is the code the application is built on and the safe path is chosen at start from files that exist only in the key. The decision record revises what the commented line touches today: 000a's D-6, D-13 and D-20; the publication tool and its check; the harness's swapped copy, which a second run in the other mode replaces; ADR-012's ratio; the testing strategy; and the key's README.

### Ownership

| Builder | May write | Reads, never writes |
| --- | --- | --- |
| accounts | `accounts/`, `proto/accounts/`, `postman/accounts/`, its specification, its documentation modules | everything else |
| trading | `trading/`, `proto/trading/`, `postman/trading/`, its specification, its documentation modules | everything else |
| notifications | `notifications/`, `proto/notifications/`, `postman/notifications/`, its specification, its documentation modules | everything else |
| gateway | `gateway/`, `postman/gateway/`, its specification, its documentation modules | everything else; `gql/schema.graphql` is the parity contract and changes only with the lead |

The lead owns everything shared: `internal/`, `proto/common/`, `proto/buf*.yaml`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, the Postman environment, CI, `AGENTS.md`; and, of the two repositories, the publication tool, the marker texts, the folder of the application's own files and both CI workflows. A builder writes besides, inside its own module, the switch line of each of its rows and the first-line marker of each of its key-only files. A builder makes three shared changes without asking, each by running a command and never by editing a file: `go tool buf generate` after changing its own `.proto` (which rewrites only its generated directory), `go get <module>@<version>` of a pin its specification names, and `go tool audit update` after it. For anything else it stops and asks.

**The gateway builder and the protos.** The gateway's resolvers call RPCs that three other builders write at the same time. The RPC names, requests and replies are fixed by the service specifications, so each service builder writes its `.proto` first, as the first commit after the specification, and pushes it; the gateway builder builds against those pushed protos, and against fakes of the clients in its unit tests. A change to an RPC after that is announced to the lead, who tells the gateway builder.

### Order of work inside a service

1. **The proto.** Every RPC of the specification, with its request and reply, generated and pushed.
2. **Store, fake data, health, reset.** The full entities and seed.
3. **Safe operations.** The protected counterparts first, then the other safe operations, until the ratio of [ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) holds. A counterpart outranks the ratio.
4. **Vulnerable operations.** Each with a both-directions test per scenario that passes in both wirings, the marker on its sink line and its switch line; one scenario, one commit.
5. **Documentation and catalogue.** One module per scenario with a reproduction that ran; catalogue entries; snapshots regenerated by command. The marker, the switch line, the test, the documentation and the catalogue entry of a scenario are in one commit.

**Where a switch line stands and what it calls.** Under one physical line of live code, directly under it: in the function that is the row's entry — the weak operation's own handler, or the handler the row says calls the sink — or, for a setting, an interceptor or an option, on the wiring line or the sink's own weak line, whichever the row's Sink or Counterparts cell names. Which of them is the row's is in the **Switch** cell of the [port map](port-map/README.md#2-how-to-read-a-row), and the swap must keep the function valid Go, so each of the two lines is complete on its own. A row whose Sink cell names two sites has one pair per site; `TLS-003`'s second site is the launcher's dial line, and Step 3 writes its pair. A pair may stand on an import line, alone, for the case where the weakness is the import itself; the switch statement is then empty. The swapped line calls the row's protected counterpart, the function or RPC the Counterparts cell names, or applies the hardened value: through a short adapter where the request or the reply differs or where the counterpart's package is not already imported, and, where the counterpart cannot serve the route through a short adapter, through a key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique. An adapter and such a function exist only for the key: each is a key-only file, named for its operation and never for its flaw. Nothing safe is commented out but the line, and as committed the weak operation is live. A scenario's ID is written, in a file the publication keeps, on its switch line and its sink marker only, with a `//lint:ignore` over a sink line only; every file that exists only for the key — the scenario's test file, its adapter, its write-up — begins with the key-only marker. The line's form and the marker's text are fixed in [000a-two-repositories](../specifications/000a-two-repositories/02-decisions-and-rules.md#4-decisions).

### What a service must show to be done

- Every operation and RPC of its specification exists, with the caller and behaviour its row gives.
- For every scenario: one payload, sent to the vulnerable operation and to each counterpart; the exploit assertion names what was gained, the counterpart assertion why it was refused. A setting's test asserts the exploit and names the hardened value. One test per scenario passes in both wirings: as committed it asserts the exploit; against the swapped copy, built and tested with the build tag `swapped`, it asserts the refusal at the weak operation's own entry and that the honest use still answers the same API.
- Every scenario has a marker on its sink line, its switch line where its row's Switch cell says, a documentation module and a catalogue entry with its span, and with its `signpost` where the weak operation's name gives a hint; every file that exists only for the key begins with the key-only marker. By the owner's decision of 2026-12-06, every test it writes that is not key-only — `functional_test.go` first — sends only safe inputs, and nothing in it, in a fixture or in the functional collection says which operations are weak: the honest use of every operation is tested there in one style, beside every safe RPC ([000a, D-20](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). By the lead's default reading of that decision, awaiting the owner's yes, every test that asserts a refusal is key-only, whoever's operation it is: `authz_test.go` is key-only, and `functional_test.go` keeps the tests that send a safe input from a caller entitled to it and assert the honest answer.
- The service's tests start the service alone.
- `gofmt`, `go vet`, `staticcheck`, the unit and integration tests and `go tool scenario check` pass, and the count of its rows' switch lines is green; the unit and integration tests pass again against the swapped copy, which is never linted.
- After the service stops, no engine process and no temporary directory remain.
- The counts in the specification match the code.

## 5. Step 3 — integration

- `tests/e2e/`: the whole lab, every one of the 101 scenarios attacked through the gateway and refused by its counterpart through the gateway; a `direct` row by a gRPC client the harness holds a certificate for; a query across all three services; mTLS on every hop; reset; a clean stop with the outbound record. The end-to-end files of the scenarios exist only for the key.
- The Postman collections: the exploit requests, one per scenario and all to the gateway, in a collection of their own per service, which exists only for the key; the functional collections are published as they are. The `GRPC` rows say they are proven by the end-to-end suite, as the catalogue rule allows.
- **The gateway collection of VCX-nestjs**, copied as it is in that repository, run by VCX-go's Newman runner. It passes as committed, where the weak operation is live. Against the swapped copy it is run too, and only a request whose expected answer relied on a weakness may change its answer: [D-11 of 003](../specifications/003-integration/02-decisions-and-rules.md#d-11--vcx-nestjss-collection-against-the-swapped-lab) names each.
- The scanners' expected findings complete, with spans; `docs/vulnerabilities/index.md` the table of every scenario.
- **Both wirings.** The suites run once as committed and once against the swapped copy, built and tested with the build tag `swapped`. As committed, each scenario's attack succeeds through the entry its row names. Swapped, the same request at the same entry is refused by the counterpart the row names, and the honest use of every operation answers the same API. One test per scenario passes in both: it asserts by the constant `Swapped` of `internal/labtest`, false without the tag and true with it, so no harness reads sub-test names and no test is expected to fail, with one exception, named: a request of the first lab's collection that [003's D-11](../specifications/003-integration/02-decisions-and-rules.md#d-11--vcx-nestjss-collection-against-the-swapped-lab) names.
- **Every row's switch line.** Each stands where its Switch cell says, in the form [000a fixes](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form); over the 101, the count is green.
- **The launcher's probe.** As [B5](notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) has it, this step points the probe of `accounts` at `TLS-003`'s cleartext listener, and its dial line, in `tools/start`, carries the row's second pair: swapped, it dials the TLS listener with the `launcher` certificate, so the swapped lab is found ready. A readiness signal may rest on a weakness only when its pair is swapped with it — the lead's default, awaiting the owner's yes ([000a, D-7](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).

## 6. Step 4 — the dependency pins

No branch of its own. Each pin is installed by the Step 2 builder of the service where it sits, by command, and `go tool audit update` is run with it. The lead's Step 1 tool writes the snapshot: one row per module and advisory, its fixed version, and whether the vulnerable symbol is **called**, **imported and not called**, or **required and not imported**. At least one row of each. The candidates and where each sits are in [004](../specifications/004-dependency-pins/README.md).

## 7. Step 5 — release

A fresh clone of the key, built, started, exercised and stopped, against every success criterion of the [project plan](project-plan.md#4-success-criteria), each with its command and what the clone printed, in the pull request. The documentation rewritten from it. Then the tag, by the owner's hand.

**The publication.** After the owner merges to the key's `main`, the lead publishes from a clean clone of it: one publication: one commit that names the key's commit, on a branch pushed to `VCX-go`, and one pull request there, whose body carries the check's result, which the owner merges. `VCX-go` is verified from a clean clone of it, the owner having created it on 2026-12-08, and until that day from the directory the publication wrote: it passes the check, builds, and passes every suite its own workflow runs. The evidence — the check's result, each suite's exit code, the two trees' hashes — goes in the key's run log and in the pull request. Nothing on GitHub is the lead's to change: the owner renamed the repository on 2026-12-06, so the key is `zazzcode/VCX-go-key`, public by the owner's choice. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1.

## 8. Conventions for every step

- Branch from the step's base; one branch and one pull request per deliverable, opened as a draft with its specification as the first commit. The owner merges.
- `VCX-go`'s only branches and pull requests are the publication's, by the owner's decision of 2026-12-06. After the owner merges to the key's `main`: one commit, naming the key's commit, on a branch pushed to `VCX-go`, and one pull request there, which the owner merges; nothing is written to its `main` directly, and nothing by hand.
- The invariants in [AGENTS.md](../../AGENTS.md) hold.
- A command is written into the documentation only after it has been run.
