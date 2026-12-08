# Setup and testing

## Prerequisites

- **Go 1.27** (`go1.27.3` or later). Every module specifies `go 1.27` with no `toolchain` line and runs with `GOWORK=off` from its own module directory.
- **Network access on the first test run that starts an engine.** The `accounts` and `trading` integration suites and the unit tests of `internal/labtest` fetch pinned MongoDB (8.2.6) and MySQL (8.4.9) archives verified by SHA-256 into the engine cache (`VCX_ENGINE_CACHE`, or `VCX-go/engines` under the user cache directory). Later runs reuse the cached binaries.
- **On Linux, two system libraries for the MySQL engine.** The MySQL binary the tests fetch loads `libaio.so.1` and `libnuma.so.1` from the system. A fresh Ubuntu 24.04 has neither. `.github/workflows/ci.yml` holds the commands that give them to a runner: it installs `libnuma1` and `libaio1t64`, the package that holds `libaio.so.1t64`, and links `libaio.so.1` to that file.

## Current state

This version holds the foundation: the shared libraries under `internal/`, protobuf definitions and generated code under `proto/`, API snapshots under `gql/`, root tools under `tools/`, and the three services (`accounts/`, `trading/`, and `notifications/`).

The gateway and the full-lab launcher (`go tool start`) are not built yet, and no deliberate weaknesses are written in code yet.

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

## Service integration suites

Each service integration suite starts that service alone on `127.0.0.1` with its own ephemeral engine (MongoDB for `accounts`, MySQL for `trading`, in-memory SQLite for `notifications`), runs over mutual TLS, and stops cleanly leaving no engine process, temporary directory, or certificate file behind:

```sh
cd accounts && GOWORK=off go test -race -count=1 -tags integration ./...
cd trading && GOWORK=off go test -race -count=1 -tags integration ./...
cd notifications && GOWORK=off go test -race -count=1 -tags integration ./...
```
