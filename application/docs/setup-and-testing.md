# Setup and testing

## Prerequisites

- **Go 1.27** (`go1.27.3` or later). Every module specifies `go 1.27` with no `toolchain` line and runs with `GOWORK=off` from its own module directory.
- **Node 16 or later**, for the suite of the API collections: it runs Newman through `npx`, which fetches the package from the npm registry the first time. The repository holds no `package.json`.
- **Network access on the first run that starts an engine.** Every suite that starts the lab, and `go tool start`, fetches pinned MongoDB (8.2.6) and MySQL (8.4.9) archives verified by SHA-256 into the engine cache (`VCX_ENGINE_CACHE`, or `VCX-go/engines` under the user cache directory). Later runs reuse the cached binaries.
- **On Linux, two system libraries for the MySQL engine.** The MySQL binary the lab starts loads `libaio.so.1` and `libnuma.so.1` from the system. GitHub's Ubuntu runner image (26.04 on 2026-12-08) holds the second, and the first as `libaio.so.1t64` and no `libaio.so.1`. `.github/workflows/ci.yml` holds the commands that give a runner what it lacks: they install `libnuma1` and `libaio1t64`, and link `libaio.so.1` to the file the second holds.
- **Four ports on the loopback that nothing else holds.** The lab reads them from `GATEWAY_PORT`, `ACCOUNTS_PORT`, `TRADING_PORT` and `NOTIFICATIONS_PORT`, and takes 3000, 3101, 3102 and 3103 when they are not set.

## Current state

This version holds the application with no deliberate weakness in it: the shared libraries under `internal/`, protobuf definitions and generated code under `proto/`, API snapshots under `gql/`, the three services (`accounts/`, `trading/`, and `notifications/`), the gateway (`gateway/`) in front of them, and the launcher that starts the three, the two engines and the gateway as one lab. No deliberate weakness is written in code yet.

## Start the lab

From the repository root, with the four ports set where the defaults are held:

```sh
GOWORK=off go tool start
```

It builds the four binaries, starts the engines and then the services and the gateway, and prints where each listens and the folder that holds the files it made for a person: the authority's certificate, and a tool's certificate with its key. Ctrl-C stops the lab: the command exits 0 when no process, no directory and no certificate file is left, and 1 otherwise, saying what the stop left.

## Verification commands

Run from the repository root:

```sh
# Format check (fails if any file needs gofmt)
GOWORK=off go tool each -- gofmt -l .

# Build every module alone
GOWORK=off go tool each -- go build ./...

# Vet every module
GOWORK=off go tool each -- go vet ./...

# Staticcheck across every module (informational in CI)
GOWORK=off go tool each -- staticcheck ./...

# Unit tests across every module with the race detector
GOWORK=off go tool each -- go test -race -count=1 ./...

# Protobuf lint and code generation
GOWORK=off go tool buf lint proto
GOWORK=off go tool buf generate --template proto/buf.gen.yaml proto
```

`buf generate` asks Git where the root of the repository is, through the two generators under `proto/bin/`: run it from a clone of the repository. In a folder that is not a repository it exits 1.

## Service integration suites

Each service integration suite starts that service alone on `127.0.0.1` with its own ephemeral engine (MongoDB for `accounts`, MySQL for `trading`, in-memory SQLite for `notifications`), runs over mutual TLS, and stops cleanly leaving no engine process, temporary directory, or certificate file behind. The gateway's starts the gateway in front of a stand-in of each service, with the engines behind them, and stops as cleanly:

```sh
cd accounts && GOWORK=off go test -race -count=1 -tags integration ./...
cd trading && GOWORK=off go test -race -count=1 -tags integration ./...
cd notifications && GOWORK=off go test -race -count=1 -tags integration ./...
cd gateway && GOWORK=off go test -race -count=1 -tags integration ./...
```

## The lab as a whole

From the repository root:

```sh
# The lab from its start to its stop, asked over the gateway; the first run fetches the archives of the engines
GOWORK=off go test -race -count=1 -tags e2e ./tests/e2e/...

# Every collection under postman/, each once under Newman
GOWORK=off go test -count=1 -tags collections ./tests/collections/...

# What the gateway serves against what the first lab, VCX-nestjs, served: its schema and its routes
routes="$(mktemp)"
(cd gateway && GOWORK=off go run ./cmd/gateway -print-routes) > "$routes"
GOWORK=off go tool parity check -dir gql -schema gql/schema.graphql -schema gql/go-only.graphql -routes "$routes"
rm "$routes"
```

The parity check reads files only and asks nothing that runs. Each difference it names is one line, and its exit is 1 when there is one.

## Times on a hosted runner

The suites that start MySQL are slow on a hosted runner: on GitHub's, on 2026-12-08, `trading`'s took about 6 minutes, against about half a minute on a developer machine. The unit tests of `internal/labtest` and `internal/launcher` start the engines too and take long there as well; the workflow allows the time.
