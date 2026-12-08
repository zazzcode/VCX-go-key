# Agent instructions

## What this is

VCX-go is a sample cryptocurrency exchange API in Go: one gateway (GraphQL and REST) in front of three Go services (`accounts`, `trading`, and `notifications`) speaking gRPC over mutual TLS. It is started, preloaded with fake data, exercised, and shut down; nothing persists.

This version holds the foundation only: the shared libraries (`internal/`), protobuf definitions (`proto/`), API snapshots (`gql/`), and the three services (`accounts/`, `trading/`, `notifications/`). The gateway and `go tool start` are not built yet.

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

Service integration suites (from `accounts/`, `trading/`, or `notifications/`):

```sh
GOWORK=off go test -race -count=1 -tags integration ./...
```
