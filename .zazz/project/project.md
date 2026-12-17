# VCX — project orientation (Go)

## Purpose

`VCX-go-key` is a deliberately vulnerable application for testing tools that find security weaknesses in source code, in dependencies and in running applications (SAST, SCA and DAST). Every weakness in it has a stable ID, a documented expected finding, an automated test proving it is exploitable, and a protected counterpart that handles the identical payload safely; each one a client can reach has a switch line too.

The application is **VCX (Vulnerable Crypto Exchange)**, a small fake cryptocurrency exchange. VCX is its name whatever it is written in. Its **Go** implementation is VCX-go, in two repositories; [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs-key) is its NestJS implementation, and Go and NestJS serve **the same client-facing API** on the same address. Inside, this one is different: the gateway is the only HTTP server, and it reaches three services over **gRPC with mutual TLS**.

**Two repositories** (the owner's decision of 2026-12-06, in chat). `VCX-go-key` is the answer key, and these pages are in it. `VCX-go` is the weak application with no answers in it, produced from the key by a tool that removes five things: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each sink line. A check fails the build if any survives. So that the flaws are found and not read: a student learns in the key, swapping two lines by hand to see the difference, and is tested on `VCX-go`. What `VCX-go` keeps beyond that is the lead's default, awaiting the owner's yes: the application stays whole, weak and safe alike, because the protected counterparts are also the exchange's ordinary features; the owner restated the architecture on 2026-12-06 and did not contradict the reading when the lead stated it. Later the same is to be done to VCX-nestjs, so that both applications keep the same API and one UI repository serves both ([ADR-015](../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md)).

**A dated note, 2026-12-16: since [001a-the-switch](../specifications/001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this page describes a commented line, a pair or a swap, it has the form before that record. This page is revised whole as the first commit of its own branch.

Three reasons it is built (the owner's proposal of 2026-12-03, section 1):

- **Go is the other half of what a scanner meets.** A scanner measured on TypeScript alone has been measured on one language's way of being unsafe. Go has mistakes of its own — an error ignored and read as zero, an `http.Error` with no `return`, a map shared by goroutines, an integer conversion that wraps — and this lab shows them.
- **It is the answer key for Go in zazzles.** zazzles Code Scan and Dependency Audit do not read Go yet. Their Go support is built against this lab, and Semgrep CE is the baseline it is compared with ([ADR-006](../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)).
- **The same API twice is a controlled comparison.** The gateway collection of VCX-nestjs runs against VCX-go unchanged. A scanner run against both measures the implementation, not the application.

## Operating model: started, preloaded, exercised, stopped

A **sample application, not a running service**. It is not deployed, it has no users, and nothing in it is meant to survive.

| Step | What happens |
| --- | --- |
| Start | One command makes a certificate authority and a certificate for every process, in memory; starts the two database engines; starts the three services, each loading its fake data; then starts the gateway |
| Exercise | An automated test, a scanner, or a person with curl, Postman or `grpcurl` calls the gateway. At any time, `POST /api/v1/lab/reset` loads the fake data again |
| Stop | All four processes stop, the engines stop, and their data and the run's certificates are gone. The machine is as it was |

What that implies is unchanged from the first lab: the stores are in memory or temporary; the data is fake from the start; anything may be broken and a reset undoes it; every run is the same; services never call each other.

## Who it is for

The first three rows find all of it in `VCX-go-key`; `VCX-go` answers the last two.

| Audience | What they get |
| --- | --- |
| Scanner authors | A target with stable ground truth: a catalogue of expected findings with the span each needs, source hashes, and a `govulncheck` snapshot whose rows say whether each vulnerable symbol is reached |
| zazzles | The answer key for its Go support: Code Scan rows by span (`fn` to `rpc`), a streaming gRPC method, committed key material, and a dependency snapshot with reachability |
| Security learners | Per-scenario documentation with the flaw explained, reproduction steps, and the protected counterparts |
| Coding agents | [AGENTS.md](../../AGENTS.md): the invariants, the workflow, and what each may write |
| A student, or anyone testing a scanner without the answers | `VCX-go`: the same application with nothing that says which operation is weak — no switch line, no catalogue, no write-up, no exploit test or request, no marker. The flaws are found, not read |

## The product being imitated

The same as VCX-nestjs, by design.

| Actor | Seeded | Can do |
| --- | --- | --- |
| Administrator | 1 (`u-admin`) | Create user accounts, credit dollars to a user, read every user, wallet and order, set reference prices, broadcast announcements |
| User | 5 (`u-alice`, `u-bob`, `u-carol`, `u-dave`, `u-erin`) | Sign in and out, read balances, buy and sell the five coins, place and cancel limit orders, read the order book and trade history, withdraw dollars, create price alerts, receive webhook notifications |

Five markets against the dollar (BTC, ETH, SOL, XRP, DOGE); prices move by a seeded tick. Money is integer minor units, carried as strings by a `Decimal` scalar. The values are in [data-architecture.md §8](../architecture/data-architecture.md#8-the-fake-data).

## Capabilities

| Capability | Where it lives | Built in |
| --- | --- | --- |
| One GraphQL schema, REST under `/api/v1`, `/docs`, cookies, files, CSV and HTML pages | `gateway` (`net/http`, gqlgen) | Steps 1, 2 |
| Sign-in, sessions, profile, preferences, documents | `accounts` (gRPC, MongoDB) | Step 2 |
| Markets, prices, wallets, deposits, withdrawals, ledger, orders, trades, reports | `trading` (gRPC, MySQL; `database/sql` and GORM) | Step 2 |
| Price alerts, webhook delivery, announcements | `notifications` (gRPC, SQLite in process) | Step 2 |
| The run's certificate authority, mutual TLS between the gateway and every service | `internal/labtls`, the launcher | Step 1 |
| 101 deliberate weaknesses, each with protected counterparts | every service | Step 2 |
| Documentation and ground truth for every scenario; the dependency pins. The documentation and the ground truth are the key's own | `docs/`, `catalog/`, `tests/` | Steps 1 to 5 |

See [requirements.md](requirements.md) for the full list.

## Operating assumptions and constraints

- **One machine, for as long as a test or a scan takes.** Every listener binds `127.0.0.1`.
- **The network once.** `mongod` and `mysqld` binaries are downloaded on first use by the lab's own launcher, checked, and cached. Nothing else leaves the machine, except requests a deliberately vulnerable operation is told to make.
- **The only way in is the gateway.** The services are reachable on loopback ports because they have to be; each asks every caller for a certificate the run's authority signed, except where a scenario says otherwise.
- **The flaws are the product.** A flaw that stops being exploitable is a regression, not a fix.
- **Go 1.27, nothing else installed by hand.** Every tool is a `tool` directive in the root `go.mod`, run with `go tool`. Newman, through `npx`, is the one Node tool.
- **Versions are exact.** A dependency change moves the `govulncheck` snapshot.

## Boundaries — what this lab does not do

- No real money, prices, identities or credentials. The certificates are made per run and die with it; the one committed key pair (`TLS-002`) is fake and exists to be found.
- No user interface. The API is the product.
- No persistence, deployment, or expectation of staying up.
- No calls between services. A flow that needs two services is two calls made by the client.
- No HTTP on a service: the gateway is the one HTTP server ([ADR-003](../architecture/decisions/ADR-003-grpc-over-mutual-tls-inside.md)).
- No production exchange engine: no matching between orders, no partial fills, no streaming prices to a client. `WatchOrders`, a server stream, exists for `GRPC-002` and is not exposed by the gateway.
- No operational plumbing: retries, metrics, tracing.

## Principles for future work

1. **Safe operations first.** A service's safe operations are written and tested before any vulnerable one. Each vulnerable operation is a twin in a separate file.
2. **Every vulnerable operation has a protected counterpart**, and the lab keeps about one and a half safe operations for every vulnerable one ([ADR-012](../architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md)).
3. **Ground truth is generated, never hand-edited.**
4. **A protected counterpart is a scoped claim.**
5. **Safety rails stay.**
6. **Names in code stay neutral.**
7. **Sample-sized.**
8. **An ID means the same weakness in both labs.** A change to a carried scenario is a change in two repositories.
9. **`VCX-go` holds no answer.** In the key, only a switch line is commented out; the publication removes the five things, and a check fails the build if any survives.

## Glossary

| Term | Meaning |
| --- | --- |
| SAST, SCA, DAST | Tools that read source code, check dependency versions, and probe a running application |
| CWE | A weakness type (CWE-89 is SQL injection) |
| GO-YYYY-NNNN | An entry of the Go vulnerability database at `vuln.go.dev` |
| source, sink, flow | Where attacker-controlled data enters, the dangerous operation it must not reach, and the path between |
| span | What a scanner has to follow to find a scenario: `fn`, `svc`, `store`, `rpc`, `set`, `logic`, `direct` ([scenario-catalog.md](scenario-catalog.md#2-how-to-read-this-page)) |
| scenario | One deliberate weakness: an ID, a vulnerable operation, its counterparts, documentation and tests |
| operation | A client-facing GraphQL field or REST route, as the gateway serves it; or an RPC the gateway does not expose; or a setting |
| RPC | A gRPC method of a service, defined in `proto/<service>/v1/` |
| protected counterpart | An operation that receives the identical payload and keeps it inert; or the hardened value of a setting |
| the key | `VCX-go-key`, the answer key: this repository, which holds the catalogue, the write-ups, the markers on the sink lines and the switch lines |
| switch line | In the key, the one commented-out line at a weak operation's own entry that swaps the weak operation for its protected counterpart |
| key-only | A file whose whole reason to exist is an answer, or what writes, checks or removes one; it begins with the key-only marker and is never published |
| the publication | What makes the tree of `VCX-go` from the key's, removing the five things: for one commit of the key's, one commit on a branch pushed to `VCX-go`, and one pull request there, which the owner merges |
| Go only | An operation VCX-nestjs does not have, listed for schema parity ([ADR-009](../architecture/decisions/ADR-009-go-only-operations-outside-parity.md)) |
| schema parity | The check that the schema VCX-go serves equals the one VCX-nestjs serves, Go-only operations set aside by name |
| the run's authority | The certificate authority the launcher makes at every start, in memory |
| mTLS | Mutual TLS: the server and the client each present a certificate |
| marker | A harmless value that proves code ran (`42`, `zazzles-lab-marker`) |
| module | One Go module: a service, a shared library under `internal/`, `proto/`, or the root |
| step | One deliverable of the build order: one specification, one branch, one pull request |

## Related documents

- [project-plan.md](project-plan.md) · [implementation-plan.md](implementation-plan.md) · [services/README.md](services/README.md) · [scenario-catalog.md](scenario-catalog.md) · [../architecture/project.md](../architecture/project.md)
