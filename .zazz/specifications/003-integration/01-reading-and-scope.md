# 003-integration, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [`implementation-plan.md`](../../project/implementation-plan.md) §5.
- [`requirements.md`](../../project/requirements.md) — FR-8, FR-9.3, FR-9.4, FR-9.7.
- [`testing-strategy.md`](../../architecture/testing-strategy.md) — all.
- [`api-design.md`](../../architecture/api-design.md) §6.
- [`scenario-catalog.md`](../../project/scenario-catalog.md) — all.
- The four [service specifications](../../project/services/README.md) §7.

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) §13; [`002a`](../../specifications/002a-accounts/README.md), [`002b`](../../specifications/002b-trading/README.md), [`002c`](../../specifications/002c-notifications/README.md), [`002d`](../../specifications/002d-gateway/README.md) — §6.1 (the payloads) and §13 (what each built differently).
- [`000a-two-repositories`](../000a-two-repositories/README.md) — §4: [D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker) (the marker of a key-only file), [D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) (the switch line), [D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy) (both wirings and the swapped copy), [D-13](../000a-two-repositories/02-decisions-and-rules.md#d-13--the-check) (the check), [D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) (which files exist only for the key); and [§6.2](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps): AC14, AC15, AC16 and AC18, which this specification carries.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, the switch line, the marker of a key-only file, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- `tests/e2e/` from Step 1 — the stop check and the launcher's use from a test.
- The harness's copy of the tree, from Step 1 — the function of `internal/labtest` that makes the swapped copy, and its constant `Swapped`, false without the build tag `swapped` and true with it.
- Each service's `test/scenarios/` — the payloads and assertions to repeat through the gateway. The files exist only for the key: each begins with the marker.
- VCX-nestjs: its `003-integration` specification and change log, its `postman/`, its `tests/expected-scanner-findings.json`.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §5 (Step 3).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — No scenario is changed

A row that cannot be attacked through the gateway as its service built it is reported to the owner, not reworked.

### INVARIANT 2 — The VCX-nestjs collection is copied byte for byte

It is never edited to pass; its SHA-256 and source commit are recorded beside it.

### INVARIANT 3 — A flaw is never fixed

Never "fix" a vulnerable operation. A test that proves a flaw stopped being exploitable is a regression: restore the flaw, do not weaken the test.

### INVARIANT 4 — Safety rails stay

Every listener binds `127.0.0.1`; fake data only; harmless markers (`42`, `zazzles-lab-marker`); no real credentials or files; no telemetry; every outbound request goes through `internal/labnet`, and its record holds only loopback at stop.

### INVARIANT 5 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 6 — Never document a command that has not been run

A command enters `AGENTS.md`, `docs/` or a documentation module only after it has been run, with its output read.

### INVARIANT 7 — Both wirings, and nothing swapped by hand

A scenario's test passes in both wirings and asserts by the harness's constant, `internal/labtest.Swapped`: as committed, what was gained; swapped, the refusal at the weak operation's own entry, and the honest use still answering the same API. The swapped copy is the harness's, made in a copy of the tree for the life of a suite. Nobody swaps a line in the key, no harness reads sub-test names, and no test is expected to fail.

### INVARIANT 8 — What this step writes that is an answer exists only for the key

The exploit requests, the end-to-end files of the scenarios, the write-ups, the catalogue and the expected findings exist only for the key: each file begins with the marker, or sits under a path the publication drops. In a file the publication keeps, a scenario ID is written in a switch line, in a sink marker or in the `//lint:ignore` line over a sink line, and nowhere else.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The evidence is one started lab; splitting it would review the same lab several times.

**Review units owned by this specification.**

- The Step 3 PR — evidence: the end-to-end summary in both wirings, both Newman summaries, the ground-truth commands and the count of the switch lines.

### Strict Scope Constraint

Every file modification lives under `tests/`, `postman/`, `catalog/`, `docs/vulnerabilities/`, `tools/start` and `internal/launcher/` (the probe of D-6: its dial line and the pair under it, wherever Step 1 built the probe), `gql/vcx-nestjs.*.json`, and the durable documents named below. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `tests/e2e/` | New / Modified | One file per family; the cross-service files; graph, transport, lab, determinism. The files of the scenarios exist only for the key and begin with the marker |
| `postman/<service>/VCX-go.<service>.scenarios.postman_collection.json` | New | One scenario request per row, with a test script. The collection exists only for the key and is removed by its path; the service's functional collection is not touched and is published as it is |
| `postman/vcx-nestjs/gateway.postman_collection.json` | New | Copied byte for byte |
| `catalog/catalog.json`, `tests/expected-*.json` | Modified | Merged fragments; regenerated by command. Both exist only for the key |
| `docs/vulnerabilities/index.md` | New | Every scenario indexed; the folder exists only for the key |
| `tools/start`, `internal/launcher/` | Modified, only as the strict scope allows | D-6: the dial line of the probe of `accounts`, pointed at `TLS-003`'s cleartext listener as B5 says, and the row's second pair under it, wherever Step 1 built the probe |
| `gql/vcx-nestjs.*.json` | Modified | Refreshed if VCX-nestjs moved |
| `.zazz/project/implementation-plan.md`, `scenario-catalog.md`, `services/*.md` §8 | Modified | What the build made untrue |

### Out Of Scope

- A service's code, except a fix to a counterpart that is not inert, with the owner's word.
- A switch line, an adapter and their tests: a Step 2 builder's, in the service where the row is sunk — but `TLS-003`'s second pair, at the launcher's dial line, which is this step's (D-6). A fault in one is reported with the file and the line.
- The publication, `tools/publish`, and its check: Step 1 builds them, Step 5 runs the publication.
- `VCX-go` itself: it is produced from the key by the publication — a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges — and it has no other branch or pull request.
- A pin (Step 4).
- The release verification (Step 5).
