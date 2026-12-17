# Setup and testing

The guide of **`VCX-go-key`**, the answer key of VCX: how to start the lab, run every suite, and make and check the tree of `VCX-go` from this one. The commands are those of [AGENTS.md, "Repository commands"](../AGENTS.md#repository-commands), the same and no others, and each has been run as it is written here. The lab is the Go application of **VCX**, the Vulnerable Crypto Exchange: a sample built to test vulnerability scanners, with one gateway that serves the client API of [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs-key) and three Go services behind it, `accounts`, `trading` and `notifications`, speaking gRPC over mutual TLS.

**Do not deploy it.** Every listener binds `127.0.0.1` only, the data is fake, and nothing persists: the lab is started, exercised and stopped.

## What this repository holds

- **The application**: `gateway/`, `accounts/`, `trading/` and `notifications/`, the shared libraries under `internal/` and the protos under `proto/`. Generated code is committed, so a clone builds with the toolchain alone.
- **The plan**, under [`.zazz/`](../.zazz/README.md): the architecture, the service specifications, the port map and the scenario catalogue. The key's own.
- **The catalogue**, `catalog/catalog.json`, with its schema: every scenario of the lab, its weakness and where it lives. The key's own.
- **The tools**, under `tools/`: commands of the root module, run with `go tool`. Four are the key's alone and never reach `VCX-go`: `scenario`, `audit`, `coverage` and `publish`. The others are published with the application.
- **The tests of the key**, under `tests/`: the end-to-end suite in `tests/e2e/`, the suite of the API collections in `tests/collections/`, the lab under one test that both are built on, `tests/labharness/`, and the expected findings of the ground truth.
- **`application/`**: the files of `VCX-go` that are not copied from this repository, each at the path it takes there. The publication writes them over what it copies.
- **`postman/` and `gql/`**: the API collections with their environment, and the schema and the routes of the first lab as it served them.

This version holds the whole application and no weakness written in code. Step 1 built the foundation; Steps 2 and 3 write the scenarios.

## Prerequisites

- **Go 1.27**, as every `go.mod` names it.
- **The engines.** The first command that starts the lab downloads the pinned MongoDB and MySQL archives, checked by digest, into the engine cache under the user cache directory (`VCX_ENGINE_CACHE` names another folder). Later runs reuse them. On Linux the MySQL binary also needs `libaio.so.1` and `libnuma.so.1`: `.github/workflows/ci.yml` holds the commands that give a runner what it lacks.
- **Node 24**, for the suite of the API collections: it runs Newman through `npx`, which fetches the package from the npm registry the first time. The repository holds no `package.json`.
- **Four ports on the loopback that nothing else holds.** The lab reads them from `GATEWAY_PORT`, `ACCOUNTS_PORT`, `TRADING_PORT` and `NOTIFICATIONS_PORT`, and takes 3000, 3101, 3102 and 3103 when they are not set. A suite takes free ones.

Every Go command below runs from the root of the repository with `GOWORK=off`, unless it names another folder. One module a service, a shared library and a tool: a workspace would raise a service's pins to its siblings' versions.

## Start and stop the lab

```sh
GOWORK=off go tool start
```

It builds the four binaries, starts the engines, then the three services and the gateway, and prints where each listens and the three files it made for a person who would call a service directly: the authority's certificate, and a tool's certificate with its key. **Ctrl-C stops the lab.** The command exits 0 when no process, no directory and no certificate file is left, and 1 otherwise, saying what the stop left. The lab starts vulnerable, as `VCX-go` runs: the paragraph "The two modes", under the publication below, says how it is told to run safe.

## The suites

A suite that starts the lab, a service or an engine stops what it started and leaves nothing behind: no engine process, no temporary directory, no certificate file.

```sh
# Every module, from its own directory: format (fails on any output), build, vet and lint
GOWORK=off go tool each -- gofmt -l .
GOWORK=off go tool each -- go build ./...
GOWORK=off go tool each -- go vet ./...
GOWORK=off go tool each -- staticcheck ./...

# Every module's unit tests, under the race detector
GOWORK=off go tool each -- go test -race -count=1 ./...

# One service alone with its own engine, and the gateway with a stand-in of each service
cd accounts && GOWORK=off go test -race -count=1 -tags integration ./...
cd trading && GOWORK=off go test -race -count=1 -tags integration ./...
cd notifications && GOWORK=off go test -race -count=1 -tags integration ./...
cd gateway && GOWORK=off go test -race -count=1 -tags integration ./...

# The lab as four processes, asked over the gateway from its start to its stop
GOWORK=off go test -race -count=1 -tags e2e ./tests/e2e/...

# Every collection under postman/, once each under Newman
GOWORK=off go test -count=1 -tags collections ./tests/collections/...

# What the gateway serves against the first lab's snapshots under gql/: exit 1 names each difference
(cd gateway && GOWORK=off go run ./cmd/gateway -print-routes) > gateway-routes.json
GOWORK=off go tool parity check -dir gql -schema gql/schema.graphql -schema gql/go-only.graphql -routes gateway-routes.json
```

`gateway-routes.json` is the reader's own file, at the root and untracked: it is theirs to delete after the check. An ordinary run of the root module's tests runs neither of the two suites that start the whole lab: each is behind its build tag, `e2e` and `collections`. Those two start the lab on ports nothing holds, through `tests/labharness`.

## The protos and the gateway's code

```sh
# Lint the protos, then write the code beside each of them
GOWORK=off go tool buf lint proto
GOWORK=off go tool buf generate --template proto/buf.gen.yaml proto

# The gateway's resolvers, from the schema
cd gateway && GOWORK=off go tool gqlgen generate
```

The generators ask Git where the root of the repository is: run them in a clone, where each leaves a fresh one unchanged. In a folder that is not a repository `buf generate` exits 1.

## The key's own checks

```sh
# The catalogue against its schema and the expected files; update writes the two files from the catalogue
GOWORK=off go tool scenario check
GOWORK=off go tool scenario update

# The audit's snapshot: update writes tests/expected-audit.json from govulncheck over every module
GOWORK=off go tool audit update
GOWORK=off go tool audit check

# Every document and hand-written Go file under 400 lines
GOWORK=off go tool size check

# Exits 1 until Steps 2 and 4 have filled the catalogue: by design today
GOWORK=off go tool coverage check
```

`audit update` adds an advisory freely and lets one go only by name, `-retire <id>`. The snapshot was written under go1.27.3 and its rows on the standard library are read at that Go: run the two commands under it. A pin is never upgraded or removed to quiet a scanner, for every advisory the dependency scanner reports is a finding it must report. To see them by hand:

```sh
bin="$(GOWORK=off go tool -n govulncheck)"
cd accounts && GOWORK=off "$bin" ./...   # and the same from every other module
```

## Make and check the tree of `VCX-go`

```sh
GOWORK=off go tool publish make -commit <sha> -out <a folder outside the repository>
GOWORK=off go tool publish check -repo . <the tree that was written>
```

`publish make` builds the tree of `VCX-go` from one commit of the key: it stages the tree, builds, tests and checks the staged tree, and writes nothing unless all pass. `publish check` reads a tree with the publication's rules; `-repo` names the key whose catalogue the rules read. Neither pushes anything. Two publications of one commit give byte-identical trees.

`VCX-go` is produced from the key by a tool that removes five things, and by nothing else: the files that hold every safe path, the exploit tests and requests among them; the switch line in the start of each process; the catalogue and the expected findings; the write-up of every scenario; and the marker on each weak line. That the lead runs each publication after a merge to the key's `main` is the lead's default, awaiting the owner's yes; what the owner decided of the answer key on 2026-12-06 is in [the README](../README.md#two-repositories).

**The two modes.** The key runs vulnerable by default, with `VCX_LAB_MODE` unset or `vulnerable`, as `VCX-go` does: every suite above starts the lab so. With `VCX_LAB_MODE=safe` in its environment the lab runs safe, as a whole, with every safe path in place; any other value ends each process before it listens, naming the value. `VCX-go` does not read the variable and has the one mode. The other mode is proven by one command, which runs every suite again with the variable set to it in the environment of the lab. It is one test of `internal/labtest`, `TestEverySuitePassesWithTheLabSafe`, and it takes minutes (504.5 seconds in its run of 2026-12-17):

```sh
cd internal/labtest && GOWORK=off go test -count=1 -timeout 90m -run '^TestEverySuitePassesWithTheLabSafe$' -v .
```

## A person's gRPC call

The services register no reflection, so a client has to bring the protos it calls. The three files the lab's start made stand behind such a call:

```sh
GOWORK=off go tool grpcurl -cacert <ca.pem> -cert <tool.pem> -key <tool-key.pem> -import-path proto -import-path <the folder holding buf/validate> -proto accounts/v1/accounts.proto 127.0.0.1:<port> list
```

`buf/validate/validate.proto` is not in the tree, so the second `-import-path` names a folder that holds it. No form of the call runs from a clone alone, and the lab's start prints no line for it.
