# Agent instructions

## Repository facts

- **What this is:** two repositories. `VCX-go-key` is the answer key: the Go lab of VCX (Vulnerable Crypto Exchange), a deliberately vulnerable application built to test vulnerability scanners — a gateway that serves the same client API as VCX-nestjs, three services behind it speaking gRPC over mutual TLS — with its catalogue, its protected counterparts and the switch line of every row; on GitHub it is `zazzcode/VCX-go-key`, renamed by the owner on 2026-12-06 and public by the owner's choice. `VCX-go` is the weak application with no answers in it: the same application, produced from the key by a tool that removes five things (that it keeps the application whole is the lead's default, awaiting the owner's yes), so that the flaws are found and not read; its README says in its first lines that the answers are in `VCX-go-key`, by the owner's decision of 2026-12-06, and names every weakness by class, with the CWE and a count, and no file, no function and no route. The flaws are the product.
- **Docs root:** `.zazz` (repo-relative). Documentation for readers of the lab is in `docs/`.
- **Documentation model:** committed Markdown, reviewed through pull requests. Specifications are committed under `.zazz/specifications/`. `VCX-go` carries no `.zazz/`.
- **Work tracker:** none. The build order and its state are in [`.zazz/project/implementation-plan.md`](.zazz/project/implementation-plan.md). The pull request is the review record.
- **Branch policy:** one branch per deliverable, `phase-<n>-<slug>`, from its base; one pull request, or a stack of them where one would be too large (the next bullet); opened as a draft with the deliverable's specification as its first commit. Commit and push to the feature branch only. Never commit to the base branch directly. A pull request is reviewed against its base. The owner merges. `VCX-go`'s only branches and pull requests are the publication's, and nothing else writes its `main`.
- **Pull requests stay small, and a stack goes one deep** (the owner's rules of 2026-12-16): a pull request changes about fifty files at most, a soft cap and not a hard one, for a huge pull request costs more to review and leaves more chances of misses. A deliverable that needs more is a stack of branches and pull requests, each on the one below it, made with `gh stack`, and the owner merges from the bottom up. The review of a pull request of the stack begins while the next branch is being built, and no second branch is built beyond a pull request that is not yet reviewed and fixed: a finding then rebases one branch, not the stack. A pull request that must go over the cap says why in its body.
- **Shared-file coordination:** each builder writes only inside what is its own: its service module (`<service>/`), its protos (`proto/<service>/`, not for the gateway), its folder of the API collections (`postman/<service>/`), its documentation modules under `docs/vulnerabilities/`, its deliverable specification under `.zazz/specifications/`, and its catalogue entries in `.zazz/ephemeral/<spec>-catalogue.json`; it writes the switch lines of its own rows and the first-line marker of its own key-only files. Everything else shared belongs to the lead: `internal/`, `proto/common/`, `proto/buf*.yaml`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod`, the Postman environment, CI, this file, the publication tool, the marker texts, the folder of the application's own files and both CI workflows. A builder makes three shared changes without asking, each by running a command and never by editing a file: `go tool buf generate` after changing its own `.proto` (it rewrites only that service's generated code), `go get <module>@<version>` of a pin its specification names, and `go tool audit update` after it. For anything else, it stops and asks.
- **Operating model:** the application is a sample. It is started, preloaded with fake data, exercised, and shut down. Nothing persists.

## Read only what applies

1. Read this file before changing anything.
2. To build a service: its [service specification](.zazz/project/services/README.md) is the contract, then its rows of the port map (`.zazz/project/port-map/`), then its deliverable specification and the sections of the [architecture](.zazz/architecture/README.md) it depends on, and [000a-two-repositories](.zazz/specifications/000a-two-repositories/README.md) for its switch lines and its key-only files.
3. To add a scenario: the [scenario catalogue](.zazz/project/scenario-catalog.md), then [how a deliberate flaw is added](.zazz/architecture/security-model.md#5-how-a-deliberate-flaw-is-added) and the [testing strategy](.zazz/architecture/testing-strategy.md).
4. To write a deliverable specification: the `spec-builder` skill in [`.agents/skills/`](.agents/skills/README.md). Once it is approved, `spec-driven` says how the work is run and recorded. To open or update a pull request: `pr-builder`. To review one: `pr-review`.
5. Where the owner's proposal was ambiguous, the default this plan follows is in the [ambiguities note](.zazz/project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md).
6. Do not preload the whole of `.zazz/` for a small change.

## Invariants

Violating any of these is a bad change, however green the tests. The first ten are VCX-nestjs's, in Go's terms; the last five are new in Go.

1. **Never "fix" a vulnerable operation.** A test that proves a flaw stopped being exploitable is a regression: restore the flaw, do not weaken the test.
2. **Never upgrade or remove a vulnerable dependency pin.** Every advisory in `tests/expected-audit.json` is a finding the dependency scanner must report. A shared module requires the **oldest** version any service pins, never a newer one, so it never raises a pin ([ADR-001](.zazz/architecture/decisions/ADR-001-go-modules-one-per-service.md)).
3. **A protected counterpart is a scoped claim.** "This pattern defeats this flaw for identical input" — never "secure in general".
4. **Every vulnerable operation has a protected counterpart**, and the lab keeps about one and a half safe operations for every vulnerable one. Where the two disagree, the counterpart is built and the ratio gives way ([ADR-012](.zazz/architecture/decisions/ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md)). In `VCX-go` the counterparts exist as the application's own operations, and nothing names them.
5. **Safety rails stay.** Loopback only, fake data, harmless markers (`42`, `zazzles-lab-marker`), no real credentials or files, no telemetry. Every outbound request goes through `internal/labnet`'s recorded dialer and resolver, and the record holds only loopback at stop.
6. **Services never call each other.** The gateway talks to every service; a flow that needs two services is two calls made by the gateway or the client. No service module requires another's, and only the gateway holds clients ([ADR-002](.zazz/architecture/decisions/ADR-002-star-services-never-call-each-other.md)).
7. **Generated ground truth is never hand-edited.** `tests/expected-*.json`, the protos' generated code and gqlgen's are written by their command, in the same commit as the change that justifies them, and the tree of `VCX-go` is written by the publication, never by hand.
8. **Sample-sized.** If a concern only matters for an application that stays up, it does not belong here ([ADR-005](.zazz/architecture/decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md)).
9. **Never document a command that has not been run.**
10. **Names in code stay neutral.** Identifiers, files, packages and RPCs describe the feature, not the flaw. The marker comment on the sink line (`// SQL-003 / CWE-89: …`) and the switch line under the live one are the two places a flaw is named in the key.
11. **A handler treats its metadata as the request.** Incoming gRPC metadata is the caller's, whatever the gateway meant to send: a value in it is trusted only as `internal/rpcauth` verified it.
12. **A `GRPC` scenario's counterpart is an interceptor or a server option, never a comment.** The hardened value is code that runs: in the services that are not the row's sink, and in the row's own service once its switch line is swapped (`rpcauth.Recover`, a message limit, reflection not registered), and its test proves it. A comment is never the counterpart itself.
13. **A sink that writes the HTTP response is in the gateway**, and a scenario kept in a service across that boundary is named as such in its specification ([ADR-011](.zazz/architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)).
14. **An operation VCX-nestjs does not have is listed as Go only** in `gql/go-only.graphql` or `gql/go-only-routes.txt`, or schema and route parity fail ([ADR-009](.zazz/architecture/decisions/ADR-009-go-only-operations-outside-parity.md)).
15. **`VCX-go` holds no answer.** The five things are removed by the publication, and a check fails the build if any survives. By the owner's decision of 2026-12-06, every test of `VCX-go` sends only safe inputs: no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order.

## Go in this repository

- **One module per service, per shared library, `proto/`, and the root.** Every Go command runs with **`GOWORK=off`** from the module it names: a workspace computes one build list for every module and would raise a service's pins to its siblings' versions. No `go.work` is committed.
- **Tools are `tool` directives of the root module**, run with `go tool <name>`; gqlgen is the gateway module's own tool.
- `gofmt`, `go vet` and `staticcheck` with zero warnings. A line a scenario marks may carry a `//lint:ignore` with the scenario's ID as its reason, never more.
- A switch line is one physical line, directly under the live line it swaps with; a key-only file begins with the marker. The texts are in [000a-two-repositories](.zazz/specifications/000a-two-repositories/02-decisions-and-rules.md#4-decisions).
- `context.Context` first in every function that does I/O; a handler validates its request with `protovalidate` first; a service's error is a gRPC status with a `vcx.common.v1.ErrorDetail`, never a stack — except where a scenario says otherwise.
- A service's integration tests start that service alone, with its own engine, through `internal/labtest`. No other service runs.
- Every listener binds `127.0.0.1`. Every step that adds a listener or an engine proves that the lab stops cleanly: no `mongod` or `mysqld`, no temporary directory, no certificate file.
- A document or a hand-written code file stays under about 400 lines; a document of about 150 lines or more has a table of contents. Generated code is exempt, and so is a specification under `.zazz/specifications/` with its change log, which may go over 400 lines (the owner's decision of 2026-12-08, their local time).

## Repository commands

**None yet.** Step 1 writes this section, each command after it has been run, with the date ([001-foundation, part 2](.zazz/specifications/001-foundation/02-decisions-and-rules.md#d-13--the-planned-commands) holds the names it plans). Until then, nothing here is a command anyone has run.

## Local artifacts and skills

- **Active artifacts:** `.zazz/ephemeral/` — run logs, handoffs, QA findings, catalogue fragments, scratch. Ignored by Git and never committed.
- **Completed specifications:** stay in `.zazz/specifications/`, with their change log and the link to the pull request.
- **Skills:** vendored in [`.agents/skills/`](.agents/skills/README.md): `spec-builder`, `spec-driven`, `pr-builder`, `pr-review`, `doc-check` and `handoff`. This repository has no `standards/` directory: when a skill asks for a standards index, answer "none adopted". Its conventions are in this file and in the architecture pages under `.zazz/architecture/`.
- **Agent definitions:** [`.zcode/agents/`](.zcode/agents/): `service-builder` (one per service in Step 2) and `service-reviewer` (one per axis of `pr-review`).
- **Pull requests:** the body stays short: what the change is, its state, and what the owner must decide. Reviewers' feedback goes in a comment on the pull request and the remediation in a separate comment, each finding closed by a named commit (the owner's rule of 2026-12-08). Where a skill's template asks for evidence in the body, the evidence goes into those comments.
