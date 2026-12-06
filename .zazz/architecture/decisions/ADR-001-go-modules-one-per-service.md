# ADR-001 — One Go module per service, each built from its own build list

**Status:** Decided by the owner 2026-12-04 (ambiguities A1, A2). The module-per-service shape is the owner's (proposal §4); building each with `GOWORK=off` and keeping `main` inside each service module were proposed in Step 0 and approved with every default of the [ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md)'s section A
**Date:** 2026-12-03

## Context

The proposal asks for "a Go workspace, one module per service and one per shared library", where "a library can be at two versions in two services, as today", and draws a root `cmd/` holding the four `main` packages. The pins of ADR-013 depend on the second sentence: a dependency scanner must say *which* service has the vulnerable version, and `govulncheck`'s reachability column must describe the binary that runs.

Two facts of the Go toolchain stand in the way:

- **A workspace has one build list.** With a `go.work`, `go build` and `go test` resolve every module of the workspace against a single minimal-version-selection result. A pin of grpc-go in one service is raised to the version its siblings require.
- **A module has one build list.** A root module whose `cmd/` imports the four services requires all four, and selects one version of each dependency for all four binaries.

A third: a requirement is a minimum. A shared module that requires the current `jwt/v5` raises an old `jwt/v5` pinned in the service that imports it.

## Decision

| Rule | |
| --- | --- |
| One module per service | `gateway`, `accounts`, `trading`, `notifications`, each holding its own `cmd/<service>/main.go` |
| One module per shared library | under `internal/`; one module `proto/` for every `.proto` and its generated code |
| A root module | `tools/`, `tests/e2e`, the `tool` directives. It requires no service module |
| Each module is built, tested, vetted and scanned **in its own directory with `GOWORK=off`** | Its pins are what runs |
| Local modules are reached by `replace` | `replace github.com/zazzcode/VCX-go/internal/labtls => ../internal/labtls` |
| No `go.work` is committed | `.gitignore` names it |
| A shared module requires the oldest version any service pins | It never raises a pin |
| A check | `tools/each pins` prints, per service, `go list -m` of every pinned module with `GOWORK=off`, and fails if one is not the version ADR-013's table names |

## Options considered

| Option | Why not |
| --- | --- |
| A committed `go.work`, as the proposal says | One build list for every module: the pins collapse, SC7 fails, and the snapshot describes binaries that are not built |
| A root `cmd/` | The root module's single build list does the same |
| One module for the whole repository | The same, and every dependency of every service in one `go.mod` |
| A `go.work` for editors only, `GOWORK=off` in every command | A developer's `go test` would differ from CI's. `gopls` finds the modules without one |

## Consequences

- `tools/each <command>` runs a command in every module with `GOWORK=off`; it is how lint and tests run from the root.
- Tools are never a requirement of a service module: the root module's tool binaries are run with a service as their working directory.
- `proto/` sets a floor under grpc-go for every service: the generated code's minimum. The pinned grpc-go must be at or above it (R4 of the project plan).
- A builder adding a dependency changes only its own `go.mod` and `go.sum`.
- The tools that exist only for the key, and the publication itself, are `tool` directives of the root module in the key alone; the published root module is made true by a command, and no other module's `go.mod` differs between the two trees ([000a-two-repositories, D-12](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step)).

## Verified facts

Proven by Step 1 on 2026-12-05, with `go1.27.3`, in a scratch checkout that was never committed ([001-foundation, AC1](../../specifications/001-foundation/03-criteria-and-tests.md#6-acceptance-criteria); the run log holds the outputs). Two services, `accounts` and `trading`, each its own module with its own `main`, reached the committed shared modules by `replace`. `accounts` required `github.com/golang-jwt/jwt/v5` at 5.2.2, which [ADR-013](ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)'s table gives in its column "Fixed in" for the advisory of `jwt/v5`, GO-2025-3553, in `accounts`'s row; `trading` took `@latest`, 5.4.0 that day. Each was built from its own directory, and `go version -m` of each binary read:

| How it was built | `accounts` says of jwt/v5 | `trading` says of jwt/v5 |
| --- | --- | --- |
| `GOWORK=off`, no `go.work` anywhere above | 5.2.2 | 5.4.0 |
| `GOWORK=off`, a `go.work` using all five modules beside them | 5.2.2 | 5.4.0 |
| The workspace on: `GOWORK` naming that `go.work` | 5.4.0 | 5.4.0 |

- With `GOWORK=off` a binary carries the version its own `go.mod` names, a `go.work` beside it or not: the table above holds.
- With the workspace on, both binaries carry the newer version: the requirement of `accounts` that stands for its pin is raised to its sibling's. That is the one build list the Context states, and why no `go.work` is committed and every command sets `GOWORK=off`.
- Over the committed tree, `tests/modules_test.go` and `tests/imports_test.go` hold these rules; on a scratch branch, each deliberate violation fails them.
