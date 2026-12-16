# 001-foundation, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [`requirements.md`](../../project/requirements.md) — FR-6, FR-7, FR-8.7, FR-8.9, FR-9; NFR-1 to NFR-15.
- [`service-communication.md`](../../architecture/service-communication.md) — all: mTLS, certificates, interceptors, call helpers, deadlines, errors, outbound, startup order.
- [`data-architecture.md`](../../architecture/data-architecture.md) — §1–§4, §8, §10.
- [`api-design.md`](../../architecture/api-design.md) — §4–§7: the one schema, errors, parity, Go-only operations.
- [`repository-layout.md`](../../architecture/repository-layout.md) — all.
- [`testing-strategy.md`](../../architecture/testing-strategy.md) — all.
- ADRs [001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md) (its rules and its verified facts), [003](../../architecture/decisions/ADR-003-grpc-over-mutual-tls-inside.md), [004](../../architecture/decisions/ADR-004-one-schema-in-the-gateway.md), [005](../../architecture/decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md), [006](../../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md) (the span values), [008](../../architecture/decisions/ADR-008-owasp-dual-mapping.md) (the catalogue's seven new fields), [009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md), [013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md) (the snapshot and its retire rule), [014](../../architecture/decisions/ADR-014-one-http-idiom.md).
- [`scenario-catalog.md`](../../project/scenario-catalog.md) — §4 (the retired IDs), §7 (the catalogue entry).
- The four [service specifications](../../project/services/README.md) — §1–§6, for the RPC names the skeletons and stubs carry.

### 1.c Prior Specifications In This Delivery Effort

- [`000-plan-and-port-map.md`](../../specifications/000-plan-and-port-map/README.md) — [§4](../../specifications/000-plan-and-port-map/02-decisions-and-rules.md#4-decisions) (D-3: where the map names its paths, and a twin's files of their own) and [§13](../../specifications/000-plan-and-port-map/06-change-log.md#13-implementation-and-review-change-log) (the owner's decisions of 2026-12-04).
- The port map it produced, as re-filed on 2026-12-04: its [README §2](../../project/port-map/README.md#2-how-to-read-a-row), how to read a row and the rule that a twin's code is in files of its own, and each map's §1, the packages. [D-14](02-decisions-and-rules.md#d-14--the-skeleton-sits-where-the-port-map-puts-it) makes binding on Step 1 what their rows name of what it writes.
- [`000a-two-repositories`](../000a-two-repositories/README.md) — [§4](../000a-two-repositories/02-decisions-and-rules.md#4-decisions) (its decisions: the switch line and its pair, the key-only file, the publication and its check), [§6.2](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps) (the criteria Step 1 carries) and [§8.4](../000a-two-repositories/04-execution-sequence.md#84-the-edits-the-step-1-branch-owns) (the edits this branch makes to this specification and to seven other documents).

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- No Go code exists before this step. VCX-nestjs, read and never written (`main` at `fbf436a` on 2026-12-04, the commit Step 0 checked against): its `libs/lab-data` (the fake data), its `scripts/` (what the ground-truth tools do), its gateway routes and built schemas (the snapshots), its `catalog/catalog.schema.json` (the schema `catalog/` starts from), its `001-foundation` specification and change log (what worked and what was corrected).

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §3 (Step 1).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — No scenario

No marker, no vulnerable line, no catalogue entry but the three retired ones. A setting a later scenario changes (reflection, recovery, timeouts, message limits) is written here in its hardened value. Step 1 writes no twin, and nothing it writes takes the place the port map gives a twin: what it writes sits where the map puts the safe side, under the names the map gives it ([D-14](02-decisions-and-rules.md#d-14--the-skeleton-sits-where-the-port-map-puts-it)).

### INVARIANT 2 — Safety rails stay

Every listener binds `127.0.0.1`; fake data only; harmless markers (`42`, `zazzles-lab-marker`); no real credentials or files; no telemetry; every outbound request goes through `internal/labnet`, and its record holds only loopback at stop.

### INVARIANT 3 — Services never call each other

The gateway talks to every service. No service module requires another service module, and only the gateway holds generated clients.

### INVARIANT 4 — No pin

Every module is at its current version. Step 4 lowers versions in services, never here.

### INVARIANT 5 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 6 — Never document a command that has not been run

A command enters `AGENTS.md`, `docs/` or a documentation module only after it has been run, with its output read.

### INVARIANT 7 — A key-only file begins with the marker; a switch line has its fixed form

A file that exists only for the key begins with the marker and nothing else on that line: `// key-only: <path>`, `# key-only: <path>` or `<!-- key-only: <path> -->`, with the file's own path from the repository root. A switch line is one physical line, directly under the live line it swaps with: the two are a pair, and the line's comment begins `//switch` with no space after the slashes. The texts are fixed in [000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#4-decisions), its [D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker) and [D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form).

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The modules, the launcher, the services and the gateway prove each other; a reviewer needs the whole to judge any part. Sibling PRs would each be unprovable alone; a stack would force an order the code does not have.

**Review units owned by this specification.**

- The Step 1 PR — the whole skeleton; evidence: AC1–AC26, each with its command and exit code, grouped by area in the PR body.

### Strict Scope Constraint

Every file modification lives under the paths of the table below. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `.zazz/specifications/001-foundation/`, and its row in `.zazz/specifications/README.md` | Modified | This specification's revision, the first commit of the branch; then, in place, each contract change the work makes, recorded in §13 |
| `go.mod`, `go.sum`, `tools/`, `tests/` | New | Root module: the `tool` directives, the lab's tools, `tools/publish/` among them from phase 7's second half, repository tests |
| `internal/{labdata,labconfig,labtls,rpcauth,labnet,labtest,launcher}/` | New | Shared modules, each with `go.mod` and unit tests; where the port map names them ([D-14](02-decisions-and-rules.md#d-14--the-skeleton-sits-where-the-port-map-puts-it)); in `internal/labtest`, from phase 7's second half, the key-only file that makes the swapped copy; and, from phase 7's step 7.7, the key-only files that hold the tests asserting a refusal or a containment of a counterpart, moved there out of these modules ([§7](03-criteria-and-tests.md#where-a-test-that-asserts-a-refusal-lives)) |
| `proto/` | New | `go.mod`, `buf.yaml`, `buf.gen.yaml`, `common/v1/`, a skeleton per service, generated code |
| `accounts/`, `trading/`, `notifications/` | New | `go.mod`, `cmd/<service>/main.go`, server, store, seed, pattern RPC, `test/`, in the packages each service's map names (D-14) |
| `gateway/` | New | `go.mod`, `cmd/gateway/main.go`, gqlgen config and output, clients, call helpers, every operation as a stub, `test/`, in the packages its map names (D-14) |
| `gql/` | New | Schema, Go-only lists, VCX-nestjs snapshots |
| `catalog/` | New | Schema with the seven new fields: the five as [ADR-008](../../architecture/decisions/ADR-008-owasp-dual-mapping.md) and the catalogue's §7 have agreed on them since OQ-5 was answered, `span` an array of one or two, `labs` the repositories' names; and `signpost`, which says whether the weak operation's own name gives a hint, the lead's default awaiting the owner's yes ([`000a-two-repositories`, D-19](../000a-two-repositories/02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)); and `sites`, the files that hold a row's pairs, so that a count of its switch lines reads the entry and not the port map, the lead's ruling of 2026-12-10 awaiting the owner's yes; three retired entries |
| `application/`, the root `.gitignore` and `.zazz/.gitignore` | New / Modified | From phase 7's second half: the six files of `VCX-go` that are not copied from the key's root, each at the path it takes there ([`000a-two-repositories`, D-14](../000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)); and the root `.gitignore`, which lost on 2026-12-10 its rule of the planning scratch, moved to `.zazz/.gitignore`, so that the file is true in both repositories; that second file is the row's too since 2026-12-16, when step 7.11 read `git diff main --stat` and found it the one path no row named — the lead's reading, awaiting the owner's yes ([§13](06-change-log.md#13-implementation-and-review-change-log)) |
| `postman/` | New | The environment; one functional collection a service and the gateway's, a request for an operation coming with the step that builds it and a scenario's with its scenario; and the suite that runs them, under `tests/`. The row is of scope and not of state: it does not count what is built |
| `.github/workflows/ci.yml` | New | CI; from phase 7's second half, two more jobs, the published tree made, checked, built and tested, and the swapped copy built and tested with the build tag `swapped` |
| `docs/setup-and-testing.md`, `README.md`, `AGENTS.md` "Repository commands", `SECURITY.md` | New / Modified | Commands, each run before it was written |
| `.zazz/architecture/repository-layout.md` | Modified | §3: versions, the generator pair, engine sizes and start times, with the date. §1 and §5: the tree as built and the commands, which the page's status line and its §5 assign to Step 1. §4: the conventions, as the tree is built by them — the pattern switch line and the swapped copy among them, from phase 7's step 7.6 |
| `.zazz/architecture/service-communication.md`, `.zazz/architecture/decisions/ADR-007-proto-family-retired.md` (one count of ADR-008's fields, a fact of the record corrected), `.zazz/architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md` and `.zazz/architecture/testing-strategy.md` (where [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)'s reading is restated), and any other page under `.zazz/architecture/` that running the lab proves wrong | Modified, each correction recorded in [§13](06-change-log.md#13-implementation-and-review-change-log) | What Step 1 proves untrue; the page's status line assigns it the correction. Known before any code is written: its §6 names the internal token `INTERNAL_TOKEN`, where the first lab's variable is `INTERNAL_SERVICE_TOKEN`; its §4 said A3 was open until pull request #4 corrected it, on 2026-12-05. A decision record's facts may be corrected, never its decision (halt condition 12) |
| `.zazz/architecture/decisions/ADR-008-owasp-dual-mapping.md` (its status line and the table of the catalogue's fields, seven since 2026-12-10), `.zazz/project/scenario-catalog.md` §7 | Modified, by the owner's answer to [OQ-5](05-completion-and-prompt.md#10-open-questions), before any code; and, by [`000a-two-repositories`, D-19](../000a-two-repositories/02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint), the sixth field; and, by the lead's ruling of 2026-12-10, the seventh | The two definitions made one: `span` an array of one or two, `direct` only beside another; `labs` `vcx-nestjs` and `vcx-go`. The owner's clarification of the ADR's table in answering OQ-5, with the status line that records it; not a change Step 1 makes to a decision (halt condition 12); [§13](06-change-log.md#13-implementation-and-review-change-log) records it. The sixth field is `signpost`, which says whether the weak operation's own name gives a hint, listed beside the five as the catalogue's §7 lists it: the lead's default, awaiting the owner's yes. The seventh field is `sites`, the files that hold a row's pairs. It changed the ADR in five places — its title, its status line, its section heading, its table and its Consequences — by the lead's ruling of 2026-12-10: a change to a decision, which awaits the owner's yes; [§13](06-change-log.md#13-implementation-and-review-change-log) records it |
| `.zazz/project/port-map/{accounts,trading,notifications,gateway}.md` | Modified, a row at a time | Only where a row names, for something Step 1 writes, a package, file or function that cannot be used: the row is updated in the same commit, as the map's README §2 provides (D-14) |
| `.zazz/specifications/000a-two-repositories/`, `002a-accounts/`, `002b-trading/`, `002c-notifications/`, `002d-gateway/`, `003-integration/`; `.zazz/project/implementation-plan.md`; `.zcode/agents/service-builder.md`, `service-reviewer.md` | Modified, each change recorded in [§13](06-change-log.md#13-implementation-and-review-change-log) | Where [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs) is restated outside this specification, the reading of 2026-12-07 is carried: a test that asserts a refusal or a containment of a counterpart is key-only. The four `002` folders in their change logs alone, where an entry of 2026-12-06 restated the exception; `003` in one sentence of its D-10 and in its change log. No scenario matrix and no operation table is touched |

### Out Of Scope

- Any scenario; any safe operation beyond each service's pattern RPC. The pattern switch line is no scenario: no marker, no ID, and both its lines safe ([`000a-two-repositories`, §8.2](../000a-two-repositories/04-execution-sequence.md#82-where-later-work-lands)).
- Any pin.
- Anything that only matters for an application that stays up.
- A port map row's service, operation, counterpart or span. D-14 lets a name that cannot be used be changed in its row; a change of span stops for the owner.
- Editing VCX-nestjs, except the companion PR of D-12.
