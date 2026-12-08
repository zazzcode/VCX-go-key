# VCX-go

**This repository is a test with no answers in it.** The answers are in `VCX-go-key`: https://github.com/zazzcode/VCX-go-key.

VCX-go is the Go application of **VCX** (Vulnerable Crypto Exchange), a sample cryptocurrency exchange API built around one gateway (GraphQL and REST) and three Go services (`accounts`, `trading`, and `notifications`) that speak gRPC over mutual TLS.

**Do not deploy it.** Every listener binds `127.0.0.1` only. It runs on fake data and is meant to be started, exercised, and shut down: nothing persists.

## State

This version is the application's foundation: the shared libraries, protobuf definitions, API snapshots, and the three services (`accounts`, `trading`, and `notifications`) are built. The gateway and the launcher (`go tool start`) are not built yet, and no weakness is written in code yet. This starting point is not yet a test of anything; deliberate weaknesses follow in later updates.

## Weaknesses demonstrated

<!-- publish:weaknesses -->

## Build and test

Every Go command runs with `GOWORK=off` from its module directory (Go 1.27, one module per service and shared library). The following commands run from the repository root:

```sh
GOWORK=off go tool each -- gofmt -l .
GOWORK=off go tool each -- go build ./...
GOWORK=off go tool each -- go vet ./...
GOWORK=off go tool each -- go test -race -count=1 ./...
```

Each service also has an integration suite behind the `integration` build tag. Run from the `accounts`, `trading`, or `notifications` module directory (the first run downloads pinned MongoDB and MySQL archives into the user cache directory; on Linux the MySQL binary also needs two system libraries, which the setup and testing guide names):

```sh
GOWORK=off go test -race -count=1 -tags integration ./...
```

Starting the whole exchange (`go tool start`) and exercising the gateway are not available yet because the gateway and launcher are not built in this version. See the setup and testing guide in this repository for full commands and prerequisites.

## License

MIT License.
