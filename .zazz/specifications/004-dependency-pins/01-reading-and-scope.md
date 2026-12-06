# 004-dependency-pins, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [ADR-013](../../architecture/decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md); [ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md) (why each service is checked with `GOWORK=off`).
- [`scenario-catalog.md`](../../project/scenario-catalog.md) §6 — the candidates.
- [Ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) — A9, A10, B3, B6, B7.
- Each service specification §8 — the pins it names.
- [`repository-layout.md`](../../architecture/repository-layout.md) §3 — the generator pair Step 1 recorded.

### 1.c Prior Specifications In This Delivery Effort

- [`001-foundation`](../../specifications/001-foundation/README.md) D-4 (the generator pair), D-11 (the audit tool).
- The Step 2 specifications — each one's pin decision.
- [`000a-two-repositories`](../000a-two-repositories/README.md) — [D-12](../000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step) (what the publication does), [D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) (which files exist only for the key), and [§6.2](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps)'s AC17, which `005-release` carries and which verifies that the pins are the same in both repositories.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, the switch line, the marker of a key-only file, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- `tools/audit` from Step 1 — `update`, `check`, `--retire`. It exists only for the key: each of its files begins with the marker.
- `tests/modules_test.go` — where AC1 and AC5's checks live.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §6 (Step 4).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — A pin is never upgraded

Never upgrade or remove a vulnerable dependency pin. A shared module requires the oldest version any service pins, never a newer one.

### INVARIANT 2 — Dependabot security updates are off

The owner turns them off before Step 2; a bot that upgrades a pin breaks the lab.

### INVARIANT 3 — Pins by command only

A pin enters a `go.mod` only by `go get <module>@<version>`, its `go.sum` by the same command; no `replace` hides a version.

### INVARIANT 4 — Generated ground truth and generated code are written by command

Never hand-edit `tests/expected-*.json`, the protos' generated code or gqlgen's; regenerate in the same commit as the change that justifies it.

### INVARIANT 5 — The pins are the same in both repositories

A pin is a dependency of the application, not an answer. Every pin stays in `VCX-go` at its version: no `go.mod` or `go.sum` of a service, of `proto/` or of an `internal/` module differs between `VCX-go-key` and `VCX-go`, and the publication refuses a root module that gains or changes a `require` line. The snapshot and the tool that writes it are the key's.

---

## 3. Scope

### Approved Review Shape

This specification is approved for a large exception: no PR of its own, its work reviewed inside the Step 2 PRs and summarized in Step 3's. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** Reachability is only real when the pinned module is imported by the code that uses it; that code is each service's.

**Review units owned by this specification.**

- Each Step 2 PR — the pins of its service, with `go list -m` output and the updated snapshot.
- The Step 3 PR — the lead's summary: AC1–AC5 over the merged lab.

### Strict Scope Constraint

Every file modification lives in the `require` lines and `go.sum` of the receiving services, `internal/rpcauth/go.mod`, and `tests/expected-audit.json`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `accounts/go.mod`, `go.sum` | Modified (by command) | `jwt/v4`, `jwt/v5`, `mongo-driver/v2` |
| `notifications/go.mod`, `go.sum` | Modified (by command) | `expr-lang/expr`; `x/net` if placed here |
| `<service>/go.mod` chosen in the revision | Modified (by command) | `grpc`, `x/net`, `bluemonday` |
| `internal/rpcauth/go.mod` | Modified | The oldest pinned `jwt/v5` as its minimum (A10) |
| `tests/expected-audit.json` | Modified (by command) | `go tool audit update`. It exists only for the key and is removed by its path |

### Out Of Scope

- The toolchain's own advisories (Q10: no old toolchain).
- Any code change made only to reach a pin.
- The publication and its check: Step 1 builds them, Step 5 runs the publication. Nothing of this step is written twice, and nothing of it reaches `VCX-go` but the pins.
