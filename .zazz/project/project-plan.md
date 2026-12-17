# Project plan

**Project Owner:** @zazzcode
**Deliverable Owner for every step:** @zazzcode
**Written:** 2026-12-03 (Step 0), from the owner's proposal of the same day
**Status:** draft for the owner's review in the Step 0 pull request

## Contents

- [1. Objective](#1-objective)
- [2. Background](#2-background)
- [3. Goals and non-goals](#3-goals-and-non-goals)
- [4. Success criteria](#4-success-criteria)
- [5. Constraints and assumptions](#5-constraints-and-assumptions)
- [6. The solution in one page](#6-the-solution-in-one-page)
- [7. Build order](#7-build-order)
- [8. Branch and PR workflow](#8-branch-and-pr-workflow)
- [9. Risks and mitigations](#9-risks-and-mitigations)
- [10. Decisions and open questions](#10-decisions-and-open-questions)

## 1. Objective

Build VCX a second time, in Go: the same fake exchange, the same fake data and the same client-facing API as VCX-nestjs, with gRPC over mutual TLS between the gateway and three services, and 101 labelled weaknesses — 74 carried from the first lab, 14 that are Go's own, 8 of gRPC and 5 of TLS — so that a scanner's report on Go can be scored. Since 2026-12-06 it is two repositories: `VCX-go-key`, the answer key, where each weakness has its switch line; and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things, so that the flaws are found and not read.

## 2. Background

VCX-nestjs (released as `v1.0.0` on 2026-12-01) answers for one stack: NestJS on Node. The owner measures scanners with Semgrep CE and with zazzles, whose Code Scan and Dependency Audit do not read Go yet. This lab is the answer key their Go support is built against. The proposal's sections 1 to 4 are the background in full; this plan does not repeat them.

**Two repositories (2026-12-06).** This plan was written for one repository that was both: the lab a scanner is measured on, and the place a reader learns where each flaw is. Its catalogue, its write-ups and the marker on every weak line are in it by design. On 2026-12-06 the owner decided, in chat, that `VCX-go` becomes two repositories. `VCX-go-key` is the answer key: everything this plan describes, and for every row a client can reach a **switch line**, one commented-out line at the weak operation's own entry that swaps the weak operation for its protected counterpart, so a student swaps two lines by hand, rebuilds and sees the difference. `VCX-go` is the weak application with no answers in it, produced from the key by a tool that removes five things — every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each sink line — and a check fails the build if any survives. Later the same is to be done to VCX-nestjs, so that both applications keep the same API and one UI repository serves both. The contract is [000a-two-repositories](../specifications/000a-two-repositories/README.md); the record, [ADR-015](../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md).

**A dated note, 2026-12-16: since [001a-the-switch](../specifications/001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this page describes a commented line, a pair or a swap, it has the form before that record. This page is revised whole as the first commit of its own branch.

## 3. Goals and non-goals

### Goals

| ID | Goal |
| --- | --- |
| G1 | The functional API of VCX-nestjs, unchanged at the edge: every path, method, JSON shape, error shape and GraphQL type |
| G2 | Idiomatic Go 1.27: `net/http` and gqlgen in the gateway; grpc-go services; the MongoDB driver v2, `database/sql` with GORM beside it, `modernc.org/sqlite` |
| G3 | gRPC with mutual TLS between the gateway and every service, a certificate authority made at every start |
| G4 | 101 deliberate weaknesses with stable IDs, each with protected counterparts at about one and a half safe operations for every vulnerable one, and in the key a switch line for every row a client can reach; the three `PROTO` IDs retired with their reason |
| G5 | Vulnerable module versions the dependency scanner must report, with a `govulncheck` snapshot saying, per advisory, whether the vulnerable symbol is called, imported and not called, or required and not imported |
| G6 | `go test` in three layers; Newman over the Postman collections; the VCX-nestjs gateway collection passing unchanged |
| G7 | Documentation of every scenario, for people and for agents, in the key |
| G8 | Schema parity with VCX-nestjs as a check that fails the build |
| G9 | `VCX-go` holds no answer: it is produced from the key by the publication, which removes the five things, and a check fails the build if any survives in it |

### Non-goals

- Staying up, a user interface, a production exchange.
- HTTP on a service, or GraphQL inside a service.
- Running the scanners in CI or committing their results: the lab is the key, not the scoreboard.

## 4. Success criteria

| ID | Criterion | Verified by |
| --- | --- | --- |
| SC1 | After Step 5, a fresh clone builds with the Go toolchain alone and starts with one command on `127.0.0.1`, needing nothing but the two one-time engine downloads; stopping it leaves no engine process, no temporary directory and no certificate file behind | The setup commands, run from a clean clone |
| SC2 | Every one of the 101 scenarios has, in the key, an ID, a catalogue entry with its span, a switch line where its row of the port map says, documentation with a verified reproduction, a test proving the exploit, and a counterpart asserted inert for the identical payload, or a hardened value | `go tool scenario check` and the suites in CI, in the key |
| SC3 | Ground truth is generated from one source: hashes, scanner expectations, the `govulncheck` snapshot. Drift fails CI | `go tool scenario check`, `go tool audit check` |
| SC4 | Every OWASP Top 10:2025 category, every Top 10:2021 category and every API Security Top 10:2023 category has at least one scenario or pin | `go tool coverage check` |
| SC5 | 101 scenarios in code (gateway 26, accounts 31, trading 27, notifications 17) and about 8 pins; about one and a half safe operations for every vulnerable one, counted again in Step 0 | The catalogue and the counts of each service specification |
| SC6 | A scanner run against the key can be scored without reading the repository, and read by span: a missed `expectedFinding: true` row is a false negative, a flagged counterpart row a false positive. `VCX-go` is not scored: what a scanner reports there is the student's finding | `tests/expected-scanner-findings.json`, with `span` on every row, in the key |
| SC7 | At least four modules at a vulnerable version in one service and a patched version in another | `go tool coverage check`, the snapshot |
| SC8 | No scenario can be removed by a well-meaning refactor without a test failing | The suites |
| SC9 | Every service is built and tested on its own, with no other service running | Each service's integration suite |
| SC10 | No service calls another service, and no service module requires another's | A test over every `go.mod` and every import |
| SC11 | The schema VCX-go serves, read by introspection, equals the one VCX-nestjs serves once the Go-only operations are set aside by name, in both wirings. Against the swapped copy the check's client carries the credential the hardened settings ask for, and the schema it reads is the same | The schema parity check, from Step 1; in both wirings from Step 3 |
| SC12 | The gateway collection of VCX-nestjs, the file as it is in that repository, passes against VCX-go as committed, where the weak operation is live. Against the swapped copy the collection is run too, and only a request whose expected answer relied on a weakness may change its answer: [D-11 of 003](../specifications/003-integration/02-decisions-and-rules.md#d-11--vcx-nestjss-collection-against-the-swapped-lab) names each | Step 3's Newman run, in both wirings |
| SC13 | Nothing leaves the machine: every service's dialer and resolver record what they were asked for, and the record holds only loopback at stop | The stop check of the end-to-end suite |
| SC14 | The publication's check fails the build on any of the five things in the tree that would be published — a dropped path, a key-only marker, a switch line, a sink marker or a silenced linter, a catalogue ID — and the tree of `VCX-go` passes it, builds and passes every suite its own workflow runs | The check, in the key's CI on every pull request and in the publication itself; Step 5's publication, from a clean clone of the key's `main` |

## 5. Constraints and assumptions

### Constraints given by the owner (2026-12-03)

- The same client-facing API and address as VCX-nestjs; gRPC inside.
- **The star is kept**: the gateway talks to every service, no service talks to another, so that the gateway's API is all a client needs ([ADR-002](../architecture/decisions/ADR-002-star-services-never-call-each-other.md)).
- **TLS inside**: a certificate made at every start, mutual TLS, with the `TLS` family ([ADR-003](../architecture/decisions/ADR-003-grpc-over-mutual-tls-inside.md)).
- **The scanners measured are Semgrep CE and zazzles** ([ADR-006](../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)).
- Section 5 of the proposal is the explicit list of scenarios. Step 0's port map adds file and function to each row; it does not add, drop or move a row without the owner.

### Defaults taken from the proposal's section 11

Each is the working decision until the owner says otherwise.

| Question | Default |
| --- | --- |
| Q1 Name and module path | `VCX-go`; `github.com/zazzcode/VCX-go`, capitals and all. The two repositories change nothing here: `VCX-go-key` is the name of a repository, never of a Go module, and no module path, import or generated file differs between the key and `VCX-go` ([000a, D-8](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-8--the-module-path-stays-githubcomzazzcodevcx-go-in-both)) |
| Q2 HTTP on a service | No. The per-service collections are re-pointed at the gateway |
| Q3 Who composes the graph | The gateway, from one schema ([ADR-004](../architecture/decisions/ADR-004-one-schema-in-the-gateway.md)) |
| Q4 Ports | The first lab's: 3000, 3101–3103, every one an environment variable |
| Q5 `PROTO` | Retired, `not-ported`; `SHARED-002` carries `formerly: "PROTO-002"` ([ADR-007](../architecture/decisions/ADR-007-proto-family-retired.md)) |
| Q6 Pins | The candidates of the proposal's section 6, confirmed by `govulncheck` ([ADR-013](../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md)) |
| Q7 Newman | Kept, through `npx` |
| Q8 Releases | One: all 101 together |
| Q9 HTTP idioms | One: `net/http` ([ADR-014](../architecture/decisions/ADR-014-one-http-idiom.md)) |
| Q10 Toolchain pin | None; the standard library's advisories in the snapshot as reached and fixed |
| Q11 OWASP edition | Both, 2025 and 2021, beside the API list ([ADR-008](../architecture/decisions/ADR-008-owasp-dual-mapping.md)) |
| Q12 Go-only operations | Listed in one schema file and one route list the parity check sets aside ([ADR-009](../architecture/decisions/ADR-009-go-only-operations-outside-parity.md)) |
| Q13 GORM | Yes, for `SQL-002` and `SQL-004` and their counterparts ([ADR-010](../architecture/decisions/ADR-010-gorm-for-sql-002-and-004.md)) |
| Q14 Go-native scenarios | All 14, in the first release |

### Assumptions made in this plan

| ID | Assumption | If wrong |
| --- | --- | --- |
| A1 | A service's binary, tests and `govulncheck` run against that service's own `go.mod`, not a workspace build list, so that a module can be at two versions in two services ([ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md)) | The pins collapse to the highest version in the workspace, and SC7 cannot hold |
| A2 | `proto/` is one module holding every service's `.proto` files and the generated code; a builder owns `proto/<service>/` and the lead `proto/common/` | The gateway requires every service module to reach its client, and with it their pins |
| A3 | The launcher can write the run's authority certificate, and a client certificate for a person's tool, to its temporary directory for the length of a run | A person cannot call a service with `grpcurl` or Postman, and `TLS-004` has only the harness's certificate to show |
| A4 | Go 1.27.3 is the toolchain for the life of the lab | Re-pinned per step; the snapshot moves with it |

## 6. The solution in one page

| Process | Built with | Owns | Store | Listener |
| --- | --- | --- | --- | --- |
| `gateway` | `net/http`, gqlgen, grpc-go clients | The one GraphQL schema, REST under `/api/v1`, `/docs`, every HTTP response | none | `127.0.0.1:3000`, HTTP/1.1 cleartext |
| `accounts` | grpc-go | Users, sign-in, sessions, profile, documents | MongoDB, ephemeral | `127.0.0.1:3101`, gRPC over mTLS |
| `trading` | grpc-go | Markets, prices, wallets, orders, trades, reports | MySQL, ephemeral | `127.0.0.1:3102`, gRPC over mTLS |
| `notifications` | grpc-go | Alerts, webhook deliveries, announcements | SQLite in process | `127.0.0.1:3103`, gRPC over mTLS |

The design is in [../architecture/project.md](../architecture/project.md).

## 7. Build order

The six steps of the proposal's section 9, and Step 0a, which the owner's decision of 2026-12-06 added between Step 0 and Step 1. What each delivers and what "done" means is in [implementation-plan.md](implementation-plan.md).

| Step | Who | Branch | Delivers |
| --- | --- | --- | --- |
| 0 Plan and port map | The lead | `phase-0-plan-and-port-map` | The plan, the architecture, the service specifications, the deliverable specifications, and the port map |
| 0a Two repositories | The lead | `phase-0a-two-repositories` | The contract of the key and of `VCX-go`: the switch line, the key-only marker, the publication and its check |
| 1 Foundation | The lead | `phase-1-foundation` | The modules, `proto/` and its generated code, the launcher with the engines and the authority, four processes that start and stop, one query answered from all three services, schema parity, the ground-truth tools, the outbound record, CI |
| 2 Services | Four builders in parallel | `phase-2a-accounts`, `phase-2b-trading`, `phase-2c-notifications`, `phase-2d-gateway` | Each service to its specification |
| 3 Integration | The lead | `phase-3-integration` | Every scenario through the gateway; the collections; the VCX-nestjs gateway collection run unchanged |
| 4 Pins | With Step 2 | none | The pins and the snapshot with its reachability column |
| 5 Release | The lead | `phase-5-release-verify` | A verification from a clean clone, the documentation as the clone printed it, the tag |

### Milestones

| Milestone | Steps | Outcome |
| --- | --- | --- |
| M0 — Mapped | 0, 0a | Every row has a file and a function, and says where its switch line stands |
| M1 — Running skeleton | 1 | Four processes over mTLS, one query across three services, parity green, a clean stop, CI |
| M2 — The services | 2, 4 | Every service complete, its pins installed and snapshotted |
| M3 — Measurable | 3 | Every scenario through the gateway; the first lab's gateway collection green |
| M4 — Released | 5 | Verified, documented, tagged |

## 8. Branch and PR workflow

1. **Branch.** `git checkout -b phase-<n>-<slug>` from the step's base.
2. **Specification first.** The step's specification was drafted in Step 0. The implementor revises it against what is now true, commits that as the first commit, and opens the pull request as a draft.
3. **Greenlight.** The owner approves the specification in the pull request. No implementation starts before that.
4. **Implementation.** Further commits on the same branch; the specification updated in place, with an entry in its change log, whenever the contract changes.
5. **Ready for review.** When the definition of done is met and its evidence is in the pull request, it is marked ready. The owner reviews and merges.
6. **Durable documents.** The same pull request updates whatever the change made untrue.

Rules: commit and push to the feature branch only; Conventional Commits with the service as scope; generated files never edited by hand; nothing red is pushed. `VCX-go`'s only branches and pull requests are the publication's, and nothing else writes its `main`: after the owner merges to the key's `main`, a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges.

## 9. Risks and mitigations

The proposal's section 10 is the full list; these are the ones that shape a step.

| ID | Risk | Mitigation |
| --- | --- | --- |
| R1 | Go is safe by default where TypeScript is not; a thin flaw is a claim the lab cannot keep | The proposal's section 5 names the Go sink per ID; every exploit test asserts what was gained |
| R2 | A Go workspace computes one build list for all its modules, so a pin in one service is raised by its siblings | [ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md): builds, tests and `govulncheck` per module with `GOWORK=off`; a check that each service's selected versions are its pins |
| R3 | A pin is raised by minimum version selection inside its own service (grpc-go needs a recent `golang.org/x/net`) | Step 4 confirms each pin with `go list -m` in its service before it is snapshotted; a pin that cannot hold moves service or is dropped, with the owner |
| R4 | Generated code and an old grpc-go pin disagree | Step 1 picks the generator pair and records it; the pin that needs the newest generator is not taken |
| R5 | A fatal error is not a panic: `SHARED-003` and `GRPC-008` end their process | The harness restarts a service; the scenario's test expects the stop |
| R6 | The outbound check has no preload hook in Go | The shared dialer and resolver record every request; a service may bring no other dialer (a check) |
| R7 | Four builders share a machine and fixed ports | Every port and the engines' cache are environment variables; a builder runs only its own service's integration tests |
| R8 | Semgrep CE scores little on `svc`, `store`, `rpc` and `logic` rows, and a reader may take the gap for the lab's error | The span is in every expected-finding row; every data-flow family keeps an `fn` row |
| R9 | Several scenarios run code or commands on the host (`OS-001`, `OS-002`, `DESER-002`, `DESER-003`) | Loopback only, fake data, the warning in `README.md` and `SECURITY.md` |
| R10 | GitHub flags the pins and the committed key of `TLS-002` | The owner turns off Dependabot security updates before Step 2; the key is fake, generated once, and named as a scenario |
| R11 | Two labs, one catalogue schema: a change to a carried scenario is a change in two repositories | `AGENTS.md` of each says so; the schema's new fields are added to VCX-nestjs in the same change |
| R12 | The two repositories drift apart: a change is made in `VCX-go` by hand, or a publication reads a working tree rather than what is committed | `VCX-go` has no branch but a publication's, and its `main` is written only by the owner's merge of a publication's pull request: from a clean clone of the key's `main`, one commit that names the key's commit, on a branch pushed to `VCX-go`; two publications of one commit give byte-identical trees, and the two trees' hashes are evidence in the key's run log ([000a, D-16](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)); the first publication was the exception, made from the key's branch by the owner's word of 2026-12-08, as [001](../specifications/001-foundation/06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github)'s §13 records |
| R13 | An answer survives in `VCX-go`: a switch line typed by hand, a marker retyped, a scenario named in a comment, a document or a request, or a catalogue copied under another name | The publication reads what is committed and drops the key's paths and files by rule; then the check reads every file of the published tree as bytes and fails the build, in the key's CI and in the publication itself, naming the file and the line; `VCX-go` is verified again from a clean clone at Step 5 ([000a, D-13](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-13--the-check)) |

## 10. Decisions and open questions

Decided by the owner on 2026-12-03: the star; TLS inside with the `TLS` family; the scanners. The section 11 defaults are in §5. What the proposal left open or ambiguous, with the default this plan follows, is in [notes/2026-12-03T00-00-00Z_proposal-ambiguities.md](notes/2026-12-03T00-00-00Z_proposal-ambiguities.md). The two the proposal itself names:

| ID | Question | Default until confirmed |
| --- | --- | --- |
| O1 | The advisory number of the `expr-lang/expr` memory-exhaustion candidate | Confirmed with `govulncheck` in Step 4 before it is listed; until then the pin is not counted |
| O2 | Whether CWE-209 sits under A02 or A10 of OWASP 2025 | **Settled** in Step 0: OWASP 2025 lists CWE-209 under A10; `GQL-004`, `INFO-002` and `GRPC-004` carry A10 ([port map §5](port-map/README.md#5-owasp-2025-checked)) |

Decided by the owner on 2026-12-06, in chat: that `VCX-go` becomes two repositories, `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it ([ADR-015](../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md)). That day the owner also renamed the repository — `zazzcode/VCX-go` is `zazzcode/VCX-go-key` — chose that the key be public for now, and said what the README of `VCX-go` names. What goes beyond the owner's words is the lead's default until the owner's yes, and is written in every document as that, never as the owner's decision:

| ID | Question | The lead's default, awaiting the owner's yes |
| --- | --- | --- |
| O3 | What `VCX-go` loses: every safe operation stays, or the safe operations that are counterparts go too | Answered 2026-12-06: `VCX-go` holds no answer, and the owner restated the architecture, one gateway and three services in a star, without contradicting the reading when the lead stated it. The application stays whole; only the five things are removed ([000a, D-1](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-1--two-repositories-one-application)). Read to the letter, the owner's words would take about 60 of the 117 safe operations out of `VCX-go`, by the lead's count. They are also the exchange's ordinary features — `signIn` is `quickSignIn`'s counterpart — so G1 and SC12 would end, and the one UI for both applications with them |
| O4 | GitHub: when the repository is renamed to `VCX-go-key`, whether the key is private, and when `VCX-go` is created | Answered 2026-12-06: the owner renamed the repository that day, the key is public by the owner's choice, who may change it, and a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1. Still the lead's default ([000a, D-16](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)): the lead runs the publication after each merge to the key's `main` |
