# Agent instructions

## What this is

VCX-go is a sample cryptocurrency exchange API in Go: one gateway (GraphQL and REST) in front of three Go services (`accounts`, `trading`, and `notifications`) speaking gRPC over mutual TLS. It is started, preloaded with fake data, exercised, and shut down; nothing persists.

This version holds the application with no deliberate weakness in it yet: the shared libraries (`internal/`), protobuf definitions (`proto/`), API snapshots (`gql/`), the three services (`accounts/`, `trading/`, `notifications/`), the gateway (`gateway/`) and the launcher (`go tool start`).

## Rules

- **One module per service, per shared library, `proto/`, and the root.** Every Go command runs with `GOWORK=off` from the module it names. Do not commit a `go.work` file.
- **Tools are `tool` directives of the root module**, run from the repository root with `GOWORK=off go tool <name>`.
- **Loopback only.** Every listener binds `127.0.0.1`. Outbound connections go through `internal/labnet`.
- **Clean stop.** Stopping a service or an integration test leaves no `mongod` or `mysqld` process, no temporary directory, and no certificate file behind.
- **Branch discipline.** Never commit to `main` directly.

## Commands

Each command below has been run and verified against this tree (from the repository root unless noted):

```sh
GOWORK=off go tool each -- gofmt -l .
GOWORK=off go tool each -- go build ./...
GOWORK=off go tool each -- go vet ./...
GOWORK=off go tool each -- staticcheck ./...
GOWORK=off go tool each -- go test -race -count=1 ./...
GOWORK=off go tool buf lint proto
GOWORK=off go tool buf generate --template proto/buf.gen.yaml proto
```

Integration suites (from `accounts/`, `trading/`, `notifications/`, or `gateway/`):

```sh
GOWORK=off go test -race -count=1 -tags integration ./...
```

The lab as a whole (from the repository root; the second needs Node, and runs Newman through `npx`):

```sh
GOWORK=off go test -race -count=1 -tags e2e ./tests/e2e/...
GOWORK=off go test -count=1 -tags collections ./tests/collections/...
```

Start the lab (from the repository root; Ctrl-C stops it and nothing is left behind):

```sh
GOWORK=off go tool start
```
