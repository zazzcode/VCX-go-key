# Repository layout

**Status:** written in Step 0, 2026-12-03, as the plan. Step 1 builds it and corrects this page to the tree as built. Versions are read again from the module proxy and pinned in Step 1.

## Contents

- [1. Shape](#1-shape)
- [2. Modules](#2-modules)
- [3. Tooling and versions](#3-tooling-and-versions)
- [4. Conventions](#4-conventions)
- [5. Commands](#5-commands)
- [6. Branches](#6-branches)

## 1. Shape

```text
VCX-go/
├── go.mod  go.sum              root module github.com/zazzcode/VCX-go: tools/, tests/, the `tool` directives. Requires no service
├── gateway/                    module: cmd/gateway/main.go, the schema's resolvers (gqlgen), REST handlers, the gRPC clients, the call helpers
├── accounts/                   module: cmd/accounts/main.go, handlers, store (MongoDB), seed, test/
├── trading/                    module: cmd/trading/main.go, handlers, store (database/sql, GORM), seed, test/
├── notifications/              module: cmd/notifications/main.go, handlers, store (SQLite), seed, test/, deploy/ (TLS-002's committed key)
├── internal/                   shared modules, the lead's, one go.mod each
│   ├── labdata/                the fixed identifiers of the fake users, the markets' starting prices
│   ├── labconfig/              typed environment, the service registry, the loopback assertion
│   ├── labtls/                 the run's authority, certificates, server and client credentials
│   ├── rpcauth/                the hardened interceptors: recovery, caller name, internal token, identity
│   ├── labnet/                 the recorded dialer and resolver, the guarded HTTP client
│   ├── labtest/                start a service or the gateway from a test; gRPC and GraphQL clients
│   └── launcher/               the engines, the certificates, the binaries built, the processes, the stop check; marks, which defines the three patterns once
├── proto/                      module github.com/zazzcode/VCX-go/proto
│   ├── buf.yaml  buf.gen.yaml  the lead's
│   ├── common/v1/              the lead's: Decimal, JSON, the error detail, Lab, Page
│   └── accounts/v1/  trading/v1/  notifications/v1/   each builder's: .proto and the generated code beside it
├── gql/                        the lead's: schema.graphql, go-only.graphql, go-only-routes.txt, the VCX-nestjs snapshots
├── catalog/                    catalog.json, catalog.schema.json; the key's own: never published
├── postman/                    local.postman_environment.json; one functional collection a service and the gateway's; the scenarios' and vcx-nestjs/ (Step 3)
├── tests/                      the tests of the modules; e2e/, collections/, labharness/, the expected-*.json snapshots, the first lab's committed list of fake data
├── tools/                      root module commands: start, each, scenario, audit, coverage, size, parity, publish; modules, which finds the repository's modules
├── docs/                       for readers of the key: setup-and-testing.md, the key's own, written over by the application's
├── application/                the six files of VCX-go that are not copied from the key's root, each at the path it takes there (000a, D-14)
├── .zazz/  .agents/  .zcode/   planning, skills, agent definitions; the key's own: never published
└── AGENTS.md  README.md  SECURITY.md  LICENSE
```

**Generated code is committed**, so a clone builds with the toolchain alone: `*.pb.go`, `*_grpc.pb.go` under `proto/`, and gqlgen's output under `gateway/graph/generated/`. It is excluded from the size rule and from the hash ground truth: it is written by `buf` and gqlgen, not by a builder.

**`tools/start/`** (Step 1, 2026-12-09) is `go tool start`: `main.go`, the command a person runs, and `labstart/`, the lab's table of four processes, its order and its stop, written once for the command and for the lab's harness under `tests/labharness/` (2026-12-16; the end-to-end suite before that day). It is a package of the root module, imports no service's module (a binary is built by `internal/launcher` from its module's directory) and is imported by no `internal/` module.

**`tests/e2e/`** (Step 1, 2026-12-09) is the end-to-end suite: the lab as four processes, started by `labstart.Start` on ports nothing holds and stopped at the end of each test, with a check that no engine of the run, no directory of it and no certificate file is left. Every file carries the build tag `e2e`, so `go test ./...` of the root module does not run them and `GOWORK=off go test -tags e2e ./tests/e2e/...` does ([001's D-13](../specifications/001-foundation/02-decisions-and-rules.md#d-13--the-planned-commands)). The suite imports no service's module and no generated client of a service: a direct call is made by a method's name. `transport_refused_test.go` is key-only: it asserts a refusal. Its harness is built on `tests/labharness/`: the lab's start, the token and the stop check are that package's, and what only this suite needs stays in `helpers_test.go` (the recorder, the dialer, the client, the check of the outbound record and the stop of one process).

**`postman/` and `tests/collections/`** (Step 1, 2026-12-11) are the API collections and the one command that runs them ([testing-strategy, §5](testing-strategy.md#5-postman-and-newman)). All of it is published: no file under either begins with a marker. `collections_test.go` and `newman_test.go` carry no tag and run in every clone: they read the tree of `postman/` and the environment, run a command in a folder, and read Newman's JSON report; none starts a lab or runs Newman, whose runner is a value the suite takes. `lab_test.go` and `run_test.go` carry the build tag `collections`: the suite's harness, built on `tests/labharness/`, and the one test, so that `go test ./...` of the root module does not start them and `GOWORK=off go test -count=1 -tags collections ./tests/collections/...` does.

**`tests/labharness/`** (Step 1, 2026-12-16) is the lab under one test, for the suites of the root module that need the whole lab. `labharness.Start` starts the lab on ports nothing holds, in a folder of the test's own, and registers the stop check at the test's end; `Token` signs a session token as a service of the lab signs one; `StopCheck` stops the lab and fails the test when the stop answers an error, when an engine the run started is still alive, or when the run's directory or the folder of the test holds anything. The end-to-end suite and the suite of the API collections import it, and a third suite that needs the lab finds it there. It is a package of the root module with no build tag, published with them; the file begins with no marker, its names are neutral, and it requires what the two suites required, `internal/labdata` and `tools/start/labstart`.

**`docs/` and `SECURITY.md`** (Step 1, 2026-12-16) are the key's own, for a reader of the key: `docs/setup-and-testing.md` says what the key holds, what a reader needs, how the lab is started and stopped, how each suite is run and what each leaves, and how the tree of `VCX-go` is made and checked, with no command that [AGENTS.md](../../AGENTS.md#repository-commands) does not name; `README.md` says what the key is, how to start, where the answers will be, the two repositories and its state; `SECURITY.md` says that every weakness is deliberate and where each is written down, and promises no channel for reporting, the owner having set none. The publication writes the application's own six files over them ([000a, D-14](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)), so none of the three reaches `VCX-go`.

**`internal/labtest`** (Step 1, 2026-12-10) holds the harness of the services' tests and, beside it, the two things the other wiring needs: `Swapped`, a constant in two kept files, one to a case, which says whether the tests were built with the build tag `swapped`, with a kept test that reads it against the tags of the build; and the function that makes a copy of the tree with every switch line swapped, `SwappedCopy`, in the key-only file `swapped_copy.go`, with its tests in `swapped_copy_test.go` and the one test that runs the lab's suites in the copy, under the tag, in `swapped_run_test.go`. It reads the patterns in `internal/launcher/marks`. `VCX-go` carries the constant and neither the function nor the package ([`000a-two-repositories`, D-15](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)).

**`catalog/`** (Step 1, 2026-12-10) holds the catalogue and its schema: `catalog.schema.json`, the first lab's with the seven fields [ADR-008](decisions/ADR-008-owasp-dual-mapping.md) names; and `catalog.json`, which today holds the three retired entries of the [scenario catalogue](../project/scenario-catalog.md#4-retired), each `not-ported` with its reason. It exists only for the key: the publication leaves it out, with the snapshots under `tests/` that are written from it and the tools that read and write them.

**The tools of the ground truth** (Step 1, 2026-12-10). `internal/launcher/marks` is a package of the launcher's module, which the root and the harness both require, and defines once what a switch line, a sink marker, a `//lint:ignore` line and a catalogue ID look like, and which files the publication keeps: the publication reads it, and so does `tools/scenario`. Three commands read and write the catalogue and the snapshots under `tests/`: `tools/scenario` (`check`, `update`), `tools/audit` (`update`, `check`) and `tools/coverage` (`check`). Each file of these four packages begins with the key-only marker, and none exists in `VCX-go`. `tools/size` (`check`) is published: it fails when a tracked document or a hand-written Go file is 400 lines or more, reads no generated Go file and nothing under the folders named in `tools/size/not-read.txt` — a file of the key's alone, key-only by its first line, one path a line; a tree that holds none reads every file — and writes nothing. `tools/groundtruth`, key-only whole, is the one home of the helpers the three commands above shared as copies. `tools/modules`, published, holds what the tools and two published tests read in one place: the finder of the root module's directory, the reader of the files `git ls-files -z --cached` names, and the answer to whether a tree is a Git working tree.

**As published**, first on 2026-12-08. `go tool publish make` writes the tree of `VCX-go` from this one, and nothing else writes it ([`000a-two-repositories`, D-12](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step)). Left out: `.zazz/`, `.agents/`, `.zcode/`, `catalog/`, `docs/vulnerabilities/`, `tests/expected-*.json`, each service's scenario collection, every file that begins with the key-only marker, and `application/`. Written in: the six files of `application/`, at the paths they take there. Removed from a kept Go file: a switch line, a sink marker and a `//lint:ignore` line. Removed from the root module: each `tool` whose package is gone, `publish` among them. The key held 357 files at `ff3ca80`: 165 are left out by rule (114 under `.zazz/`, 20 under `.agents/`, 2 under `.zcode/`, 23 key-only, and the 6 of `application/`), 3 root files are replaced by `application/`'s, and 189 are copied byte for byte; the tree as published holds 195. Since 2026-12-10 `make` stages the tree and, before it writes anything, builds, formats, vets and tests it in every module and runs the check with all its rules; `check` takes `-repo`, the key whose catalogue, port map and service specifications its last three rules read. The root `.gitignore` is true in both repositories: the key's own rule, planning scratch, lives in `.zazz/.gitignore`, which the publication drops with its folder.

## 2. Modules

[ADR-001](decisions/ADR-001-go-modules-one-per-service.md) is the reasoning. The rules:

| Rule | Why |
| --- | --- |
| Every service is a module, and holds its own `main` | Its binary is built from its own build list, so its pins are what runs |
| Builds, tests, vet, staticcheck and `govulncheck` of a module run in that module's directory with `GOWORK=off` | A workspace computes one build list across its modules and would raise every pin to its siblings' version |
| No `go.work` is committed; `.gitignore` names it | A local one would silently change what `go test` builds |
| A service reaches `internal/*` and `proto/` through `replace` directives to `../internal/<name>` and `../proto` | No published versions are needed for modules nobody else imports |
| A shared module requires the **oldest** version any service pins of a dependency | A requirement is a minimum; a shared module must never raise a pin |
| A service module requires no other service module, and imports no other service's generated package | The star (SC10), checked by a test over every `go.mod` and every import |
| The root module requires no service module | Its `tool` directives (buf, staticcheck, govulncheck…) would otherwise join a service's graph |
| Tools run from the root module: `go tool <name>`; against another module, the tool's binary (`go tool -n <name>`) is run with that module as its working directory | Tools never enter a service's `go.mod` |

| Module | Path | Owner |
| --- | --- | --- |
| root | `github.com/zazzcode/VCX-go` | lead |
| accounts, trading, notifications | `github.com/zazzcode/VCX-go/<service>` | each module made by the lead in Step 1's Phase 4; its builder, from Step 2 |
| gateway | `github.com/zazzcode/VCX-go/gateway` | module made by the lead in Step 1's Phase 5; its builder, from Step 2 |
| proto | `github.com/zazzcode/VCX-go/proto` | lead (`common/`, `buf*.yaml`); each builder its `<service>/` |
| internal | `github.com/zazzcode/VCX-go/internal/<name>` | lead |

## 3. Tooling and versions

The machine has Go 1.27.3 and nothing else of the toolchain on 2026-12-03. Every tool is a `tool` directive in the root `go.mod`.

| Concern | Choice | Version |
| --- | --- | --- |
| Language | Go | 1.27 (`go 1.27` in every `go.mod`; toolchain `go1.27.3`) |
| gRPC | `google.golang.org/grpc`, `google.golang.org/protobuf` | `proto/` requires `v1.85.0` and `v1.36.12`, the current releases on 2026-12-05; a service's pin is Step 4's ([ADR-013](decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)) |
| Protos | `buf` (`github.com/bufbuild/buf/cmd/buf`), `protoc-gen-go`, `protoc-gen-go-grpc` | `buf` v1.74.0; the generator pair `protoc-gen-go` v1.36.12 and `protoc-gen-go-grpc` v1.6.2, recorded below (Step 1) |
| Validation | `buf.build/go/protovalidate` | Step 1: the protos' rules are `buf.build/bufbuild/protovalidate`, locked in `proto/buf.lock`; the options package the generated code imports is `v1.36.12-20261204210525-474a40234d2e.2`. The validator itself is required by each service's module since Step 1's Phase 4, at `v1.4.1`, the current release on the module proxy on 2026-12-08: a handler validates its request first |
| GraphQL | `github.com/99designs/gqlgen` | `gateway/` requires `v0.17.98` as its own `tool` directive, paired with runtime `github.com/vektah/gqlparser/v2` `v2.5.64` (Step 1, Phase 5, 2026-12-08) |
| JWT | `github.com/golang-jwt/jwt/v5` (and `v4` in `accounts`, a pin) | `internal/rpcauth` requires v5.4.0 (Step 1), the current release on 2026-12-05; Step 4 lowers it to the oldest a service pins, in its own scope (A10); `v4` in Step 4 |
| MongoDB | `go.mongodb.org/mongo-driver/v2`; the engine, from MongoDB's download service | `accounts` requires `v2.10.1` (Step 1, Phase 4), the current release on the module proxy on 2026-12-08; Step 4 lowers it to the oldest a service pins, in its own scope; the engine 8.2.6, four archives pinned by SHA-256 in `internal/launcher` (Step 1), recorded below |
| MySQL | `github.com/go-sql-driver/mysql`, `gorm.io/gorm`, `gorm.io/driver/mysql`; the engine, from Oracle's download service | `trading` requires `go-sql-driver/mysql` at `v1.11.0` (Step 1, Phase 4), the current release on 2026-12-08; GORM is first required in Step 2b, for `SQL-002` and `SQL-004` and their counterparts ([ADR-010](decisions/ADR-010-gorm-for-sql-002-and-004.md)); Step 4 lowers what a service pins; the engine 8.4.9, four archives pinned likewise (Step 1), recorded below |
| SQLite | `modernc.org/sqlite` | `notifications` requires `v1.64.0` (Step 1, Phase 4), the current release on 2026-12-08 |
| xz | `github.com/ulikunitz/xz` | v0.5.18 (Step 1), the current release on the module proxy on 2026-12-05: `internal/launcher` requires it to read MySQL's archives for Linux, which are xz alone |
| Expressions | `github.com/expr-lang/expr` (`notifications`) | Step 2c / Step 4 |
| Backtracking regex | `github.com/dlclark/regexp2` (`accounts`, `RE-001`) | Step 2a |
| Lint | `go vet`; `staticcheck` (`honnef.co/go/tools/cmd/staticcheck`) | `honnef.co/go/tools` v0.8.2, which prints `staticcheck 2026.2.2` (Step 1) |
| Vulnerabilities | `govulncheck` (`golang.org/x/vuln/cmd/govulncheck`) | `golang.org/x/vuln` v1.10.0 (Step 1) |
| A person's gRPC client | `grpcurl` (`github.com/fullstorydev/grpcurl/cmd/grpcurl`) | v1.9.4 (Step 1) |
| API collections | Newman, through `npx` — the one Node tool | Step 1 |
| JSON Schema | `github.com/google/jsonschema-go` | `v0.4.4` (Step 1, 2026-12-10), the current release on the module proxy that day: the root module requires it for `tools/scenario`, which validates the catalogue against its schema, of the draft 2020-12; it brings no other module into the root's build list |
| Format | `gofmt` | the toolchain's |

**Recorded by Step 1 on 2026-12-05**, with `go1.27.3`, each version read from its module's `go.mod`:

- **The generator pair** is `protoc-gen-go` v1.36.12 and `protoc-gen-go-grpc` v1.6.2, the root module's tools; `buf` stays at v1.74.0, the newest whose requirement of `google.golang.org/protobuf` is a release. Beside it the root module holds three requirements below the newest release of each, `go.lsp.dev/jsonrpc2` v0.10.0, `go.lsp.dev/protocol` v0.12.0 and `go.lsp.dev/uri` v0.3.0, because they are what `buf` v1.74.0's own `go.mod` requires and `go tool buf` does not build with v1.0.x: a tool's requirement, which no service imports and on which `govulncheck` lists no advisory, and not a pin. The code the pair generates says it needs grpc-go v1.64.0 or later; it builds with grpc-go v1.79.3, the version [ADR-013](decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)'s table names for its pin, and with v1.64.0. `proto/` itself requires grpc-go at its current version: at v1.79.3, `govulncheck` lists on that module advisories besides the toolchain's own, whichever version of `x/net` it holds, two of them in grpc-go itself and reached by the code, and a shared module at that version would put them in a baseline that is to hold only what the lab chose; how many, and in which module graph, [001-foundation's change log](../specifications/001-foundation/06-change-log.md) records. A service cannot therefore pin grpc-go below `proto/`'s requirement; that is for the owner and Step 4 (004's D-2 and D-3).
- **The commands run from the root**: `go tool buf lint proto` and `go tool buf generate --template proto/buf.gen.yaml proto`. The second leaves a fresh clone unchanged; its plugins are the two scripts in `proto/bin`, each a call of a root tool. The first is STANDARD but for four rules whose shape the names of [service-communication section 5](service-communication.md#5-the-protos) do not take; `proto/buf.yaml` says which.
- **`govulncheck`** on `proto/` and `internal/rpcauth`, the two modules with a requirement from outside, read under `go1.27.3` by the command of the [commands table](../../AGENTS.md#repository-commands). **On 2026-12-05** it listed one advisory on each, the toolchain's own: GO-2026-6859 in `net/http`, fixed in `go1.27.4`. **On 2026-12-16** it lists four on each, all of the Go standard library as the tool reports them: GO-2026-6859, fixed in `go1.27.4`; GO-2026-7038 in `encoding/json`, GO-2026-7051 in `net/http` and GO-2026-7052, the last three fixed in `go1.27.5`. It lists the last two also for `golang.org/x/net` v0.63.0, fixed in v0.64.0, and three more in packages the two import whose functions their code does not call. The database gained the three between the two days; no requirement of either module changed, and none changes to quiet the tool: every advisory is a finding the dependency scanner must report, and a pin is never upgraded (INVARIANT 2).
- **The services' drivers, recorded on 2026-12-08.** Each service's module was made in Step 1's Phase 4 and required its driver there alone, by `go get` run inside the module with `GOWORK=off`, at the release the module proxy named as its newest that day; no other module's `go.mod` or `go.sum` changed. What a service requires indirectly is what `go mod tidy` computes in it: six of what `accounts` requires indirectly (`cel-go`, `expr`, `klauspost/compress`, `yaml/v3`, `x/exp` and `genproto`'s two) stand below the root module's, which are the tools'. None is a pin, and Step 4 reads each module's own list.
- **`tools/publish`**, recorded on 2026-12-08: a `tool` directive of the root module, `go tool publish`, key-only whole (twenty-one files, each beginning with the marker); `make` and `check`, as [001's D-13](../specifications/001-foundation/02-decisions-and-rules.md#d-13--the-planned-commands) gives them. It requires nothing outside the standard library and `tools/modules`, so it adds no requirement: the published root module is the key's without its `tool` line, and `go.sum` is the same file.
- **The ground truth's tools**, recorded on 2026-12-10: four `tool` directives of the root module, `tools/scenario`, `tools/audit`, `tools/coverage` and `tools/size`; one requirement, `github.com/google/jsonschema-go` `v0.4.4`, with its two lines in `go.sum`; and nothing else in the root module's two files. `GOWORK=off go list -m all` lists 190 modules after the run and 189 before it, the one more the library's: no module at another version, and none gone. The first three are key-only whole; `tools/size` is published, and its `tool` line stays in the root module of `VCX-go`.
- **`gateway/` and gqlgen**, recorded on 2026-12-08: `gateway/go.mod` (`module github.com/zazzcode/VCX-go/gateway`, `go 1.27`, no `toolchain` line) holds `tool github.com/99designs/gqlgen` at `v0.17.98` paired with `github.com/vektah/gqlparser/v2` `v2.5.64` (both the current releases on the module proxy that day; D-2, INVARIANT 4), and local `replace` directives to `../proto` and `../internal/*` only (no service module). `cd gateway && GOWORK=off go tool gqlgen generate` reads `../gql/schema.graphql` and `../gql/go-only.graphql`, writes `gateway/graph/generated/{generated,models_gen}.go` and `gateway/graph/{schema,go-only}.resolvers.go`, and leaves a clean clone unchanged on re-run. `govulncheck` on `gateway/` reports only the toolchain's `GO-2026-6859` (0 advisories outside the standard library).

**The two engines, recorded by Step 1 on 2026-12-05.** [AC13](../specifications/001-foundation/03-criteria-and-tests.md#6-acceptance-criteria) of the foundation's specification asks their size and warm-start time here. Each engine is fetched once per machine into the engines' cache, the directory `VCX_ENGINE_CACHE` names or `VCX-go/engines` under the user's cache directory (`~/Library/Caches` on macOS, `$XDG_CACHE_HOME` or `~/.cache` on Linux); checked against the SHA-256 pinned for its platform in `internal/launcher/engine.go`, the archive's and its executable's; and started by `internal/launcher` into a fresh directory of the run, MongoDB by `--dbpath` and MySQL by `mysqld --initialize-insecure` and `--datadir`, each on `127.0.0.1` at a port nothing holds. A platform with no pin is refused by name.

| Engine | Version | The four archives pinned | The archive's SHA-256 comes from | The executable's SHA-256 comes from |
| --- | --- | --- | --- | --- |
| MongoDB | 8.2.6 | `osx/mongodb-macos-{arm64,x86_64}-8.2.6.tgz`; `linux/mongodb-linux-{x86_64,aarch64}-ubuntu2204-8.2.6.tgz` | the publisher's own, in `downloads.mongodb.org/full.json`; equal to the one computed here, twice | computed here, from the archive so verified |
| MySQL | 8.4.9 | `mysql-8.4.9-macos15-{arm64,x86_64}.tar.gz`; `mysql-8.4.9-linux-glibc2.17-x86_64-minimal.tar.xz`; `mysql-8.4.9-linux-glibc2.28-aarch64.tar.xz` | computed here, and cross-checked against the publisher's MD5, the one digest Oracle publishes; equal, twice | computed here, from the archive so verified |

No publisher publishes the digest of an executable, so the eight of the second kind had nothing to be cross-checked against. MongoDB serves no archive for Linux in general after 4.1.6, so Linux is pinned to its builds for Ubuntu 22.04. The archives for Linux are 76,245,672 bytes (MySQL, amd64, the minimal build) and 821,007,868 bytes (MySQL, arm64), and 120,484,172 and 128,546,607 bytes (MongoDB, arm64 and amd64).

On Linux amd64 the MySQL binary loads two libraries of the system, `libaio.so.1` and `libnuma.so.1`, read from the archive's ELF on 2026-12-08. GitHub's Ubuntu runner image (26.04 that day) holds the second, and the first as `libaio.so.1t64` and no `libaio.so.1`; the application's workflow links the name to that file, and installs both packages for a runner that lacks them ([001's §13](../specifications/001-foundation/06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github)). A suite that starts the engine is slow on that runner: `trading`'s took 368 seconds there against 30 on a developer machine, and the unit tests of `internal/labtest` 382 against 21.

Sizes and times on darwin/arm64, measured on 2026-12-05 by the launcher's test of the real engines, `TestThePublishersEnginesAreFetchedStartedAndStopped` with `LAUNCHER_RECORD` naming a file:

| Measure, darwin/arm64 | MongoDB 8.2.6 | MySQL 8.4.9 |
| --- | --- | --- |
| The archive a machine downloads once | 80,294,832 bytes | 167,810,884 bytes |
| On disk after the fetch | 14 files, 256,642,972 bytes | 281 files and 34 symbolic links, 668,950,737 bytes |
| The first fetch on the machine | 2.019 seconds | 3.788 seconds |
| The run's data while the engines run | 24 files, 209,814,036 bytes | 164 files, 149,920,123 bytes |

With the cache warm, both engines listen 1.76 seconds after the start and are stopped in 1.06 seconds; in three other runs the start took 1.77 to 1.86 seconds, and at the machine's first start 3.38 seconds. NFR-7 gives the whole lab under 60 seconds once the binaries are cached.

## 4. Conventions

**A dated note, 2026-12-16: since [001a-the-switch](../specifications/001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this page describes a commented line, a pair or a swap, it has the form before that record. This page is revised whole as the first commit of its own branch.

- `gofmt` formatting; `go vet` and `staticcheck` with zero warnings. A line a scenario marks may carry a `//lint:ignore` with the scenario's ID as the reason, never more. The publication removes that line with the sink marker ([000a-two-repositories, D-12](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step)).
- Package names short and lower case; no `util` or `common` packages outside `proto/common`.
- `context.Context` first in every function that does I/O; every error checked, except where a scenario's marker says otherwise (`ERR-001`).
- **Names stay neutral**: identifiers and paths describe the feature, never the flaw. The catalogue and the specifications hold the answers.
- **The sink marker**: `// SQL-001 / CWE-89: <what is wrong>` on the vulnerable line.
- **The switch line**: one physical line, a line comment whose text begins `//switch` with no space after the slashes, directly under the live line it swaps with; the two are a pair, and the scenario ID follows the prefix. Its form is fixed in [000a-two-repositories, D-6](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form).
- **The swapped copy**: `SwappedCopy`, a function of `internal/labtest` in the key-only file `swapped_copy.go`, copies the tree and swaps each pair in a file the publication keeps, reading the switch line in `internal/launcher/marks`; the lab's suites are run in the copy, with the build tag `swapped`, by one test of the harness ([000a-two-repositories, D-7](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).
- **The key-only marker**: a file that exists only for the key begins with the marker and nothing else on that line — `// key-only: <path>`, `# key-only: <path>` or `<!-- key-only: <path> -->`, with the file's own path — and the publication removes the file whole. Its text is fixed in [000a-two-repositories, D-5](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker).
- A document or a hand-written code file stays under about 400 lines; a document of 150 lines or more has a table of contents.
- Commits: Conventional Commits, the service as scope, the body says why.

## 5. Commands

A command enters this section after it has been run, with its day. [001's D-13](../specifications/001-foundation/02-decisions-and-rules.md#d-13--the-planned-commands) is the table the commands were planned in, with the day of each that its row records; the `AGENTS.md` "Repository commands" section and `docs/setup-and-testing.md` are written from commands that have run, as this section is.

| Command, from the root | What it did | Ran on |
| --- | --- | --- |
| `go tool scenario check` | Exit 0 over the three retired entries | 2026-12-10 |
| `go tool scenario update` | Wrote `tests/expected-hashes.json` and `tests/expected-scanner-findings.json`, no row in either; a second run changed no byte | 2026-12-10 |
| `go tool audit update` | Wrote `tests/expected-audit.json`: thirteen modules, the standard library's advisory alone; run again at 23:16 UTC after the database's gain of the day: 107 rows, the standard library's seven advisories on go1.27.3 and `golang.org/x/net`'s two on v0.63.0 | 2026-12-10 |
| `go tool audit check` | Exit 0 | 2026-12-10 |
| `go tool coverage check` | Exit 1 over the three retired entries, as it must be until Steps 2 and 4 | 2026-12-10 |
| `go tool size check` | Exit 0 | 2026-12-10 |
| `GOWORK=off go test -count=1 -tags collections ./tests/collections/...` | Exit 0 in a clean clone, in 10 seconds: four collections, each once under Newman 6.2.3 through `npx`, 12 requests and 30 assertions, none not held; no engine, no folder of a lab and no file left behind. Exit 0 again in the tree the publication makes | 2026-12-11 |
| The routes of the gateway kept in a file, then `GOWORK=off go tool parity check -dir gql -schema gql/schema.graphql -schema gql/go-only.graphql -routes <the file>` | Exit 0 in the tree the publication makes over the 88 routes the gateway prints: 81 agree and 7 are set aside, and the schema's 44 types with 5 set aside. Exit 1 with one route taken out of the file, naming it | 2026-12-11 |
| `GOWORK=off go tool start`, in the tree the publication makes, on four ports nothing held | The lab up 6 seconds after the start; ended by SIGINT, as Ctrl-C ends it: exit 0 one second later, no process, no directory and no certificate file left | 2026-12-11 |
| `GOWORK=off go tool publish make -commit <sha> -out <directory>`, with the list of steps whole | Exit 0 in 326 and 327 seconds on the machine of the run: the unit tests of the thirteen modules in 3m8s, the integration of four modules in 1m42s, end to end in 20 seconds, the collections in 8 | 2026-12-11 |
| `GOWORK=off go tool each -- gofmt -l .`, then the same with `go build ./...`, `go vet ./...` and `staticcheck ./...` | Each exit 0 over the thirteen modules, in a clean clone; the first names no file | 2026-12-16 |
| `go tool buf lint proto`; `go tool buf generate --template proto/buf.gen.yaml proto` | Lint exit 0; generation exit 0 in a clean clone, which it leaves unchanged | 2026-12-16 |
| `cd gateway && GOWORK=off go tool gqlgen generate` | Exit 0 in a clean clone, which it leaves unchanged | 2026-12-16 |
| `cd accounts && GOWORK=off go test -race -count=1 -tags integration ./...`, and the same from `trading`, `notifications` and `gateway` | Each exit 0 in a clean clone | 2026-12-16 |
| `GOWORK=off go test -race -count=1 -tags e2e ./tests/e2e/...` | Exit 0 in a clean clone: its five tests, each starting the lab on ports nothing holds and stopping it under the stop check | 2026-12-16 |
| `GOWORK=off go test -count=1 -tags collections ./tests/collections/...` | Exit 0 in a clean clone of the key, in 8 seconds | 2026-12-16 |
| `GOWORK=off go tool start`, in a clean clone of the key, on four ports nothing held | The lab up 8 seconds after the start, `GET /api/v1/health` 200; ended by SIGINT, as Ctrl-C ends it: exit 0, no process, no directory and no certificate file left | 2026-12-16 |
| The routes of the gateway kept in a file, then `GOWORK=off go tool parity check -dir gql -schema gql/schema.graphql -schema gql/go-only.graphql -routes <the file>`, in a clean clone of the key | Exit 0: 44 types with 5 set aside and 81 routes with 7 set aside; exit 1 with one field taken out of the served schema and with one route taken out of the file, naming each | 2026-12-16 |
| govulncheck, the binary `go tool -n` names at the root, run from each of the thirteen modules over `./...` | The job's loop exits 3: eleven modules carry one to six advisories of the standard library and two carry none, the lab working | 2026-12-16 |
| `GOWORK=off go tool grpcurl -cacert <ca.pem> -cert <tool.pem> -key <tool-key.pem> -import-path proto -import-path <the folder holding buf/validate> -proto accounts/v1/accounts.proto 127.0.0.1:<port> list`, while the lab is up | Exit 0: it answered `vcx.accounts.v1.Accounts` | 2026-12-16 |
| `GOWORK=off go tool parity snapshot -url http://127.0.0.1:<port> -commit <its commit>` | Exit 0 three times against the first lab running at `fbf436a`, each writing the same bytes under `gql/` | 2026-12-08 |
| `GOWORK=off go tool publish check -repo . <the tree a publication wrote>` | Exit 0 over the tree `publish make` had just written on a clean clone, the key named | 2026-12-16 |
| `cd internal/labtest && GOWORK=off go test -tags swapped -count=1 -timeout 90m -run '^TestEverySuitePassesInACopyWithEverySwitchLineSwapped$' -v .` | Exit 0 in a clean clone in 496 seconds: 45 commands, each exit 0, nothing left behind | 2026-12-16 |

## 6. Branches

`main` is the integration branch. One branch per deliverable: `phase-<n>-<slug>`, from its base, one pull request, opened as a draft with its specification as the first commit. Only the owner merges. `VCX-go`'s only branches and pull requests are the publication's, and nothing else writes its `main`; and, the lead's default awaiting the owner's yes, at Step 5 one version number, by the owner's hand, tags both repositories ([000a-two-repositories, D-16](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).
