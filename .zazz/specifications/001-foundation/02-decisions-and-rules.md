# 001-foundation, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Modules per ADR-001](#d-1--modules-per-adr-001)
  - [D-2 — Tools in the root module, gqlgen in the gateway](#d-2--tools-in-the-root-module-gqlgen-in-the-gateway)
  - [D-3 — Skeleton protos with one pattern RPC](#d-3--skeleton-protos-with-one-pattern-rpc)
  - [D-4 — Local generation; the generator pair recorded](#d-4--local-generation-the-generator-pair-recorded)
  - [D-5 — The schema from a snapshot](#d-5--the-schema-from-a-snapshot)
  - [D-6 — The whole API as stubs](#d-6--the-whole-api-as-stubs)
  - [D-7 — Hardened call helpers](#d-7--hardened-call-helpers)
  - [D-8 — Engines fetched, checked, started first](#d-8--engines-fetched-checked-started-first)
  - [D-9 — Authority and secrets handed on a pipe](#d-9--authority-and-secrets-handed-on-a-pipe)
  - [D-10 — Hardened settings everywhere](#d-10--hardened-settings-everywhere)
  - [D-11 — Ground truth tools in Go](#d-11--ground-truth-tools-in-go)
  - [D-12 — The companion change to VCX-nestjs](#d-12--the-companion-change-to-vcx-nestjs)
  - [D-13 — The planned commands](#d-13--the-planned-commands)
  - [D-14 — The skeleton sits where the port map puts it](#d-14--the-skeleton-sits-where-the-port-map-puts-it)
  - [D-15 — The pattern switch line and the swapped copy](#d-15--the-pattern-switch-line-and-the-swapped-copy)
  - [D-16 — The lab's start is written once](#d-16--the-labs-start-is-written-once)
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
  - [The Tests Of This Step](#the-tests-of-this-step)
  - [The Comments Of This Step](#the-comments-of-this-step)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Modules per ADR-001

**Decision.** One module per service, per shared library, `proto/` and the root; every check per module with `GOWORK=off`; local modules by `replace`; each service's `main` in `<service>/cmd/<service>/`; no `go.work` committed; every `go.mod` says `go 1.27` with no `toolchain` line. [OQ-1](05-completion-and-prompt.md#10-open-questions) is resolved: the owner approved A1's default on 2026-12-04, and nothing of the decision changes for it.

**Why.** A workspace computes one build list and would raise the pins of section 6 to their siblings' versions; a root `cmd/` does the same through the root `go.mod` (ambiguities note, A1; [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md), decided 2026-12-04).

### D-2 — Tools in the root module, gqlgen in the gateway

**Decision.** `buf`, `protoc-gen-go`, `protoc-gen-go-grpc`, `staticcheck`, `govulncheck`, `grpcurl` and `tools/…` are `tool` directives of the root module; gqlgen is a `tool` directive of the gateway module.

**Why.** Tools must never enter a service's `go.mod` (NFR-6); gqlgen's generator must match the runtime its output imports, and the gateway pins nothing.

### D-3 — Skeleton protos with one pattern RPC

**Decision.** `common/v1/` complete; per service a skeleton with its `Lab` and health registration and one feature RPC: `accounts.CurrentUser` (with `GetUser` to show the role check), `trading.ListMarkets`, `notifications.ListAnnouncements`; plus the two gateway-only join RPCs AC8 needs (`trading.UserOrders` and `notifications.UserAlerts`), which validate first and answer an empty list in Step 1, nothing of orders or alerts being seeded.

**Why.** Step 2's builders copy a working pattern; writing every RPC here would take the protos from their owners. The two joins let `me { id email orders { id } alerts { id } }` reach all three services in Step 1 without taking the rest of Step 2's protos.

### D-4 — Local generation; the generator pair recorded

**Decision.** `buf.gen.yaml` uses local plugins run through `go tool`; `buf.validate` from `buf.build/bufbuild/protovalidate` with `buf.lock` committed; the `protoc-gen-go-grpc` version and the grpc-go it needs recorded in repository-layout §3.

**Why.** No network at run time; Step 4 must know how old a grpc-go pin can be (B6).

### D-5 — The schema from a snapshot

**Decision.** `tools/parity snapshot` writes `gql/schema.graphql` (VCX-nestjs's composed client schema without federation), `gql/vcx-nestjs.introspection.json` and `gql/vcx-nestjs.routes.json`, each with VCX-nestjs's commit, from a VCX-nestjs started on other ports.

**Why.** A running VCX-nestjs in this CI would bring Node and its engines, on the same ports (A6, A12).

### D-6 — The whole API as stubs

**Decision.** Every resolver and REST route exists; the pattern ones answer; the rest answer `NOT_IMPLEMENTED` / `501` in VCX-nestjs's error shape. `gql/go-only.graphql` and `gql/go-only-routes.txt` list every specification's Go-only operations, `/debug/pprof/` included.

**Why.** Parity is green from Step 1 on, so a builder's drift fails at once.

### D-7 — Hardened call helpers

**Decision.** `graphCall` and `restCall` both use the allowlist and the request's context in Step 1. They are `GraphCall` in `gateway/clients/graph_call.go` and `RestCall` in `gateway/clients/rest_call.go`, exported because `graph` and `rest` call them, as the port map names them ([D-14](#d-14--the-skeleton-sits-where-the-port-map-puts-it)).

**Why.** Step 2d turns them into the gateway specification's helpers; the baseline must be safe.

### D-8 — Engines fetched, checked, started first

**Decision.** The versions VCX-nestjs runs, a SHA-256 per platform (macOS arm64/amd64, Linux amd64/arm64); a platform without a digest refused by name; downloads finish before any listener opens.

**Why.** Go has no memory-server packages; the outbound record must start clean (FR-7.7).

### D-9 — Authority and secrets handed on a pipe

**Decision.** Certificates per service-communication §4; each child receives its certificate, key, the authority, `JWT_SECRET` and `INTERNAL_SERVICE_TOKEN` on a pipe. The only files a run writes are the three [OQ-2](05-completion-and-prompt.md#10-open-questions) lets it, as the owner approved them on 2026-12-04: the authority's certificate and the `tool` certificate with its key, fake and made for the run, in `<tmp>/vcx-run-<pid>/tls/`, printed to the person and removed at stop. Every service's key and both secrets stay in memory. Since 2026-12-09 a process of the lab is given, beside that pipe, the write end of a second one as file descriptor 3: it hands its outbound record back on it, once, as one line, when it stops, and the stop reads every record once every process has stopped ([service-communication §10](../../architecture/service-communication.md#10-outbound-requests); the lead's design of 2026-12-08, made in Step 1's Phase 6).

**Why.** Files would outlive a crash; environment variables leak into child processes and logs. The record comes back the same way, since it is for whoever stops the lab to read, and a process that is killed cannot report it itself.

### D-10 — Hardened settings everywhere

**Decision.** Reflection not registered, `rpcauth.Recover`, grpc-go's message limits, TLS 1.3, the caller table, the gateway's `http.Server` with its four timeouts.

**Why.** Step 2 departs from them where a scenario says; a baseline that started weak would hide which departures are deliberate.

### D-11 — Ground truth tools in Go

**Decision.** `tools/` holds `scenario` (`check`, `update`), `audit` (`check`, `update`), `coverage`, `size`, `parity` (`check`, `snapshot`), `each`, `start`, `publish` (the publication, which makes the tree of `VCX-go` from the key's and checks it: [000a-two-repositories, D-12](../000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step)). Two rules of these tools are written here so that no later step has to add them. `audit update` adds advisories freely and lets one go only by name, `--retire <id>`: when an advisory the snapshot holds is gone and was not named, it exits 1 ([ADR-013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md); 004's AC4 is proven with it). `coverage check` asks the two questions of the project plan's SC4 and SC7, whether every category of OWASP 2025, 2021 and the API list has a scenario or a pin and whether four modules are vulnerable in one service and patched in another ([ADR-008](../../architecture/decisions/ADR-008-owasp-dual-mapping.md), [ADR-013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)); over the three retired entries it exits 1, and must.

**Why.** VCX-nestjs's `scripts/` did this in TypeScript; this repository has one toolchain. Step 4 cannot add to `tools/`, since its scope is `go.mod` lines and the snapshot, and its AC3 and AC4 are proven by these two rules.

### D-12 — The companion change to VCX-nestjs

**Decision.** The lead opens a PR on VCX-nestjs adding the five catalogue fields; VCX-go's schema is the superset until it merges.

**Why.** The proposal asks for both schemas to change together and names no owner (A7).

### D-13 — The planned commands

**Decision.** These are the names this specification plans, from the repository root. Each enters `AGENTS.md` "Repository commands" and `docs/setup-and-testing.md` only after it has been run; a command that turned out different is recorded in §13.

| Purpose | Planned command |
| --- | --- |
| Start the lab; Ctrl-C stops it | `go tool start` (run on 2026-12-09; it reads `GATEWAY_PORT`, `ACCOUNTS_PORT`, `TRADING_PORT` and `NOTIFICATIONS_PORT` from the environment, the first lab's ports as the defaults, and prints where each listens and the files it made for a person; since 2026-12-11 it prints no line of a person's gRPC call, the row below saying why) |
| Format check | `go tool each -- gofmt -l .` (fails on any output) |
| Vet, staticcheck | `go tool each -- go vet ./...`; `go tool each -- staticcheck ./...` |
| Unit tests | `go tool each -- go test ./...` |
| One service's integration tests | `cd accounts && GOWORK=off go test -tags integration ./test/...` |
| End to end | `GOWORK=off go test -tags e2e ./tests/e2e/...` (run on 2026-12-09, with `-race` too; five tests, each starting the lab on ports nothing holds and stopping it at its end) |
| Races | the same commands with `-race` |
| Generate protos | `go tool buf generate` from `proto/`, in the form Step 1 finds works |
| Generate the gateway's code | `cd gateway && GOWORK=off go tool gqlgen generate` (run on 2026-12-08; leaves a fresh clone unchanged) |
| Ground truth | `go tool scenario check`, `go tool scenario update` (run on 2026-12-10: `check` exits 0 over the three retired entries; `update` writes both files, and a second run changes no byte. `check` validates the catalogue against its schema with `github.com/google/jsonschema-go` `v0.4.4`, and counts a row's switch lines against its `sites`) |
| The audit | `go tool audit check`, `go tool audit update` (`--retire <id>` lets an advisory go: D-11) (run on 2026-12-10: `update` writes the snapshot, thirteen modules and the standard library's advisory alone on go1.27.3, until 22:17 UTC; after the database's gain of that day, `update` run again at 23:16 UTC writes 107 rows, the standard library's seven advisories on go1.27.3 and `golang.org/x/net`'s two on v0.63.0, and `check` exits 0). There is no `go tool audit lab`: no step gives it a job, and [§13](06-change-log.md#2026-12-10--step-71-recorded-the-ground-truth--catalog-toolsmarks-toolsscenario-toolsaudit-toolscoverage-and-toolssize-ac16) says so |
| Coverage, size, parity | `go tool coverage check` (exits 1 until Steps 2 and 4 have filled the catalogue: D-11; run on 2026-12-10, exit 1 over the three retired entries), `go tool size check` (run on 2026-12-10: exit 0), `GOWORK=off go tool parity check -dir gql -schema <file> [-schema <file>...] -routes <file>` (run on 2026-12-08 against both SDL + `gateway -print-routes` and a started gateway's admin introspection JSON + mux routes; as the workflows run it since 2026-12-11: the routes kept in a file by `cd gateway && GOWORK=off go run ./cmd/gateway -print-routes > <file>`, then `GOWORK=off go tool parity check -dir gql -schema gql/schema.graphql -schema gql/go-only.graphql -routes <file>`, run on 2026-12-11 in the tree the publication makes: exit 0 over the 88 routes, and exit 1 with one taken out of the file, naming it) |
| Refresh the VCX-nestjs snapshots | `go tool parity snapshot` |
| API collections | `GOWORK=off go test -count=1 -tags collections ./tests/collections/...` (run on 2026-12-11: exit 0 in a clean clone, in 10 seconds, and again in the tree the publication makes; every collection under `postman/` is run once by `npx --yes newman@6.2.3`, four today, 12 requests and 30 assertions, none not held, the lab started on ports nothing holds and stopped under the stop check, and nothing left behind. No script under `tools/` was needed: the suite is of the root module, behind a build tag of its own) |
| A person's gRPC call | Not a command of the repository, as it turned out on 2026-12-11: `go tool grpcurl -cacert … -cert … -key … 127.0.0.1:3101 list`, run as the lab's start printed it while the lab was up, exits 1 with "Failed to list services: server does not support the reflection API", for the services register no reflection; with the protos named (`-import-path proto -proto accounts/v1/accounts.proto`) it exits 1 too, for they import `buf/validate/validate.proto`, which is not in the tree and buf has from its own dependency. So the lab's start prints no line for it, and the `tool` certificate and its key are still written for a person's client that brings its own protos ([OQ-2](05-completion-and-prompt.md#10-open-questions), approved 2026-12-04); `go tool grpcurl` stays a tool of the root module for that client |
| The publication: the tree of `VCX-go`, made from the key's, built, tested and checked | `GOWORK=off go tool publish make -commit <sha> -out <directory>`, from the key's root (`-repo <directory>` names another); a `tool` directive of the root module in `tools/publish/`. The tree is staged first, and there every module is built, formatted, vetted and tested and the check runs with all its rules before anything is written: 297 seconds on the machine of the run, on 2026-12-10; with the list of steps whole on 2026-12-11 — the integration of the gateway, end to end, the API collections, the gateway's routes and the parity check added — 326 and 327 seconds on the machine of that run. Run on 2026-12-08 ([§13](06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github)) and on 2026-12-10 ([§13](06-change-log.md#2026-12-10--step-78-recorded-the-checks-rules-6-7-and-8-the-publications-run-before-it-writes-and-seven-small-things)) |
| The check on what would be published | `GOWORK=off go tool publish check [-repo <directory>] <directory>`; exit 0, or 1 with a finding for each: the file, the line and the rule, of the eight rules. `-repo` names the key whose catalogue, port map and service specifications the rules 6 to 8 read: the directory it runs in by default. Run on 2026-12-08, with the eight rules on 2026-12-10, and on 2026-12-16 with `-repo .` over the tree a publication had just written from a clean clone: exit 0 |
| The swapped copy | Not a command: a function of `internal/labtest` makes it, in the harness's temporary directory, and a test asks the harness for it ([`000a-two-repositories`, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)) |
| CI of the key | `.github/workflows/ci.yml`, on every pull request and on `main`: five jobs — `test` (format, vet, staticcheck, proto lint, the unit tests under `-race`, the integration of the three services and of the gateway, end to end, the API collections under Newman, the gateway's routes and parity), `ground-truth` (`go tool scenario check`, then `go tool audit check` under Go 1.27.3 exactly), `audit` (govulncheck over every module, never blocking), `published-tree` (`go tool publish make -commit HEAD -out <a folder outside the repository>`) and `swapped-copy` (the one command of the swapped copy) — with the engines' binaries kept from run to run. Written on 2026-12-11: green on this pull request the same day, [the run 48723416785](https://github.com/zazzcode/VCX-go-key/actions/runs/48723416785), 830 second(s) in all; the first run was red by one job, and the commit after cured it. Since 2026-12-16 the job of the published tree ends with `go tool publish check -repo . <the tree it wrote>`, so that what was written is read and not only what was staged; a run on `main` is not cancelled; and `test` and `published-tree` are given thirty minutes each. Green again the same day: [the run 49703459923](https://github.com/zazzcode/VCX-go-key/actions/runs/49703459923), the first with that step, and [the run 49706600057](https://github.com/zazzcode/VCX-go-key/actions/runs/49706600057), 720 second(s) in all, their five jobs each |
| CI of the application | `application/.github/workflows/ci.yml`, published over the key's: three jobs — `check` (format, build, vet, staticcheck as information, proto lint and the unit tests under `-race`), `integration` (a matrix of the three services and the gateway) and `lab` (Node, end to end, the API collections, the routes and parity). Brought to this form on 2026-12-11; since 2026-12-16 each of its three jobs keeps the engines' binaries from run to run and ends with a step that reads the engines by their data directory, and a run on `main` is not cancelled, each written as the key's has it; the workflow has not run on GitHub in this form, for no publication reaches GitHub before the owner's word, and each of its commands ran in the tree the publication makes ([§13](06-change-log.md#2026-12-11--step-73-74-and-710-recorded-the-api-collections-and-their-one-command-the-workflows-of-both-repositories-and-ci-green-on-this-pull-request-ac17-ac19-ac22-ac26)) |

**Why.** Naming them before they exist lets every later draft refer to one set; writing them into `AGENTS.md` before they run would break invariant 6.

### D-14 — The skeleton sits where the port map puts it

**Decision.** For everything Step 1 writes that a row of the port map names, the package, the file and the function are the map's. That covers the pattern handlers (`accounts/internal/api/users.go` holds `(*Server).CurrentUser` and `(*Server).GetUser`; `trading/internal/api/markets.go` holds `(*Server).ListMarkets`), each service's `internal/server/server.go` and its `New`, the two call helpers (`GraphCall` in `gateway/clients/graph_call.go`, `RestCall` in `rest_call.go`), the hardened settings (`strictSettings` in `gateway/server/graphql_strict.go`, `strictServer` in `server_strict.go`), a resolver's code in its domain file and never in gqlgen's (`(*Resolver).me` in `gateway/graph/accounts.go`), and nine files of the shared modules: `internal/labconfig/config.go` with `Load`; `internal/labtls/load.go` with `FromLauncher` and `server.go` with `ServerConfig`; `internal/labnet/client.go` with `Guarded` and `dialer.go` with `control`; `internal/rpcauth/recover.go` with `Recover`, `caller.go` with `CallerName`, `internal.go` with `InternalToken` and `token.go` with `(*Verifier).Verify`. Where the map is silent, the implementor names, inside the nearest package the map lists and neutral. A name that cannot be used is changed by updating its row in the same commit, as the map's [README §2](../../project/port-map/README.md#2-how-to-read-a-row) provides, and is recorded in §13; a change of span stops for the owner.

**Why.** The map is where each Step 2 builder starts, and since 2026-12-04 a twin's code goes in files of its own (the owner, so that training and remediation are in different files). A Step 1 file that held a counterpart where the map puts a twin would make a builder move it before writing one line of its service, and in `internal/` no builder may write at all, so the nine shared files could be set right only by the lead. The alternative, a skeleton laid out by the implementor's judgment and re-filed in Step 2, would have four builders start by moving what Step 1 had placed.

### D-15 — The pattern switch line and the swapped copy

**Decision.** Each service's pattern RPC carries one switch line, a line comment on the physical line under the handler's own call, whose statement makes the same call, so that swapping the two changes nothing a test can see. It has no row, so it has no ID: `//switch: <statement>`. It stays in the key and is never published. The swapped copy is made by `SwappedCopy`, a function of `internal/labtest` in the key-only file `swapped_copy.go`, which parses no Go: it copies what git names under the root into a directory of the test's own and swaps each pair in a file the publication keeps, reading the switch line's form in `internal/launcher/marks`, a package of the launcher's module, which the root and the harness both require, so that neither requires the other for it (the lead's ruling of 2026-12-10). The copy is built and tested with the build tag `swapped` and never linted, and the suites are run in it: one test of the harness, key-only and under the tag so that no ordinary run starts it, `TestEverySuitePassesInACopyWithEverySwitchLineSwapped`, runs from each module of the copy with `GOWORK=off` and the tag what the lab's verification runs — every module builds, the unit tests of every module, with the race detector too, the integration suite of each module that holds one, and, from the root, the end-to-end suite and the suite of the API collections, which joined them on 2026-12-11, the lead's ruling of that day: 45 commands (the lead's ruling of 2026-12-10). The copy is not a Git repository, so a test that reads Git's index of the tree it runs in is skipped there, saying so. `internal/labtest` holds the constant `Swapped`, false without the tag and true with it ([`000a-two-repositories`, §8.2](../000a-two-repositories/04-execution-sequence.md#82-where-later-work-lands) and [D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy); [INVARIANT 7](01-reading-and-scope.md#invariant-7--a-key-only-file-begins-with-the-marker-a-switch-line-has-its-fixed-form) gives the line's form).

**Why.** Three things are proven on real code before any row exists: the publication removes the line, the check passes on what is left, and the harness's copy builds and passes Step 1's suites. It is also the line a Step 2 builder copies.

### D-16 — The lab's start is written once

**Decision.** The lab's start, its table of four processes, its order and its stop, is one package of the root module, `tools/start/labstart`, used by the command a person runs (`go tool start`, in `tools/start/main.go`) and by the lab's harness (`tests/labharness/`, since 2026-12-16: the end-to-end suite, `tests/e2e/`, alone before that day), which the end-to-end suite and the suite of the API collections import. It imports no service's module (a binary is built by `internal/launcher` from its module's directory) and no `internal/` module imports it. The ports are not the table's: the command reads the four from the environment as `internal/labconfig` reads them, and the harness chooses ports nothing holds. The probe's connection is one physical statement, reached for the three services alike, which takes the service's address from the registry and the `launcher` certificate from the run; it stands in `tools/start/labstart/probe.go`, where the port map's row `TLS-003` puts its second site, whose pair Step 3 writes under it ([the ambiguities note, B5](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)). The lead's ruling of 2026-12-09.

**Why.** Written twice, the command and the suite would drift, and the suite would prove another order than the one a person runs; and the dial line has to stand under `tools/start`, as the row says, so that one line serves both.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-1-foundation`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). The commands below are the names this specification plans (D-13); each is written into `AGENTS.md` only after it has been run.

```bash
go tool each -- go vet ./...           # every module, GOWORK=off
go tool each -- go test ./...          # unit
cd accounts && GOWORK=off go test -tags integration -race ./test/...
GOWORK=off go test -tags e2e ./tests/e2e/...
go tool scenario check && go tool audit check && go tool parity check
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, each numbered phase of §8 that is green. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: VCX-nestjs's client schema and routes (parity); the catalogue schema; the ports.
- The port map's placement of what Step 1 writes: its package, file and function ([D-14](#d-14--the-skeleton-sits-where-the-port-map-puts-it)).
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names and file names inside a package, where the port map names neither (D-14)
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/001-foundation-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/001-foundation-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent working alone; the four services are Step 2, one builder each, after this PR lands.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent | §3 | AC1–AC26 |
| Verification | Verifier Agent | read only | PASS/FAIL per AC |

### Independent QA / Verification Agents

One fresh-context verifier after the DoD, as §12 prescribes; two `service-reviewer` agents (one per axis of `pr-review`) read the PR before the lead reports the work done to the owner.

### The Tests Of This Step

Every test Step 1 writes, in a file the publication keeps, sends only safe inputs, asserts no refusal and no containment of a counterpart and marks no weak operation. By the owner's decision of 2026-12-06, no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order. That every test which asserts a refusal of an operation is key-only, whoever's operation it is; that every test which asserts a refusal or a containment of a counterpart is key-only too, whoever wrote it — a counterpart being a function or a setting a row's Counterparts cell names, since such a test is the counterpart's proof; and that only the tests of the lab's machinery that no row names may assert a refusal and stay, are the lead's default readings of that decision, of 2026-12-06 and of 2026-12-07, awaiting the owner's yes ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). [§7](03-criteria-and-tests.md#where-a-test-that-asserts-a-refusal-lives) names each test, where it lives, and when the ones already written move.

### The Comments Of This Step

A comment in a Go file the publication keeps does not call a function a counterpart. In `VCX-go` each such comment would say which technique guards which weakness, as a test that asserts a refusal of one does. The comment says what the function does and what it refuses, and never that a function is "the counterpart" or "the hardened counterpart" of a row; the check refuses the word `counterpart`, in any case, in a Go file of the published tree. This is the lead's default of 2026-12-08, awaiting the owner's yes, read from the owner's decision of 2026-12-06 on the tests of `VCX-go` ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)): what no test of `VCX-go` may say, no comment of it says either. The proof: `git grep -n -i counterpart -- '*.go'` prints no line but those of key-only files.

Since 2026-12-08 the same holds for what only the key holds, by the lead's default of that day, awaiting the owner's yes and read from the rule above: a comment in a file the publication keeps names no step or phase of this plan, no builder, and neither of the planning documents the publication drops whole, the port map or a service specification; and since 2026-12-09, by the lead's default of that day on the Spec review of the run of fixes and awaiting the owner's yes as that rule does, it cites no criterion, requirement or constraint of this plan by number (`AC14`, `FR-7.7`, `NFR-7`, `SC10`), numbers no part of another paper of the key's (`AGENTS.md's invariant 5`, `the security model's section 3`), and says `scenario` only where it means a weakness of the lab. For in `VCX-go` each points at a paper that is not there and says that the file was written from a plan the reader cannot read. A number of a decision record stays (`ADR-005`): the publication's allow-list passes it by design. The proof, run before the commit that carries this sentence: `git grep -n -i -E 'step [0-9]|phase [0-9]|port map|service specifications' -- . ':!.zazz' ':!.agents' ':!.zcode' ':!docs/vulnerabilities' ':!README.md' ':!AGENTS.md'` prints no line outside `tools/publish`, which is the key's own, and `git grep -n builder` over the same paths prints none (the pattern is the lower-case word with no word boundary, which `git grep -E` does not read on every machine; the capitalised `Builder` was read apart: `strings.Builder` and protobuf-go's `TypeBuilder` and `DescBuilder` alone); the two root files are left out because the application's own replace them, and they were read apart. The proof of the class of 2026-12-09 is plain `grep`, run after the rewording and before that commit, over the tracked files with the same four directories and the two root files left out: `git ls-files -z -- . ':!.zazz' ':!.agents' ':!.zcode' ':!docs/vulnerabilities' ':!README.md' ':!AGENTS.md' | xargs -0 grep -nE --exclude=go.sum '(AC|FR|NFR|SC)[0-9]'` prints three lines, each in a key-only file (`gateway/test/auth_test.go`, `tools/publish/catalog_test.go` and `tools/publish/make.go`), the checksum files being left out because a digest holds any four letters and a digit by chance; the same files with `grep -nE "foundation's specification|AGENTS\.md's invariant|security.model"` print none; and `git ls-files -z -- '*.go' ':!.zazz' ':!.agents' ':!.zcode' ':!docs/vulnerabilities' ':!README.md' ':!AGENTS.md' | xargs -0 grep -nE 'scenario'` prints twenty-six lines, all in the eight key-only files of `tools/publish`.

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
9. An engine has no digest for the CI platform.
10. The generator pair needs a grpc-go newer than any the lab could pin.
11. Parity cannot be green without editing `gql/schema.graphql` by hand.
12. An ADR would have to change.
13. A name [D-14](#d-14--the-skeleton-sits-where-the-port-map-puts-it) binds cannot be used, and no update of its row that keeps its span, its service and the rule that no file holds both sides of a scenario can free it.
14. The check fails on the published tree.
15. The swapped copy does not build.
16. A module's `go.mod` other than the root's would change.
