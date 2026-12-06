# 000-plan-and-port-map, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- The owner's proposal, `VCX-go-proposal.md` (2026-12-03), outside the repository — all of it; §5 is the scenario list, §11 the defaults.
- [`project-plan.md`](../../project/project-plan.md) §4 (success criteria), §6 (the §11 defaults).
- [Ambiguities note](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) — all; section A is the owner's list.
- [`services/README.md`](../../project/services/README.md) — "How operations are counted".
- [`scenario-catalog.md`](../../project/scenario-catalog.md) §1–§3.
- [`repository-layout.md`](../../architecture/repository-layout.md) §1–§2, for the paths the port map names.

### 1.c Prior Specifications In This Delivery Effort

N/A — this is the first deliverable specification of the build.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fourteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- No Go code exists. VCX-nestjs `main` at `fbf436a` is the reference: its built schemas (`apps/*/schema.gql`), its gateway's controllers (`apps/gateway/src/**/*.controller.ts`), its `catalog/catalog.json`, its `.zazz/`.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §2 (Step 0).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — No Go code

Step 0 writes no `.go`, `go.mod`, `.proto` or tool file, and no scaffolding. The implementation is later sessions', after this PR merges.

### INVARIANT 2 — Rows are the owner's

The port map does not add, drop or move a scenario row without the owner. A row that does not fit where the proposal puts it is reported under "For the owner", not changed.

### INVARIANT 3 — Names stay neutral

Identifiers, files, packages and RPCs describe the feature, never the flaw. The marker comment on the sink line (`// SQL-003 / CWE-89: …`) is the one place a flaw is named.

### INVARIANT 4 — Never document a command that has not been run

A command enters `AGENTS.md`, `docs/` or a documentation module only after it has been run, with its output read.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR, and for one follow-up. The first carries the plan and the port map; it is merged as [#1](https://github.com/zazzcode/VCX-go-key/pull/1). The second, `phase-0-plan-and-port-map-corrections`, carries the corrections an independent verification found after the merge: the owner approved it on 2026-12-04, as [§13](06-change-log.md#13-implementation-and-review-change-log) records, and merged it the same day. A third, `phase-0-a3-answered` ([#4](https://github.com/zazzcode/VCX-go-key/pull/4)), carries two sentences of the plan that still called an answered question open: it is outside the shape approved on 2026-12-04, and the owner approves it by merging it, or drops it. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** The PR is reviewed as one design: a service specification's counts depend on the port map's functions, the catalogue's 2025 values on its OWASP check, and the deliverable specifications on both.

**Review units owned by this specification.**

- The Step 0 PR — the plan and the port map (both written); evidence: the scripts of AC2, AC3 and AC8 and their output.
- Its follow-up — the corrections of 2026-12-04 and the owner's decisions; evidence: the checks rebuilt under `.zazz/ephemeral/000-plan-and-port-map-checks/` (not committed: Step 0 adds no tool) and three fresh-context reviews.
- A second follow-up, outside the approved shape — two sentences that still called A3 open; evidence: the same checks, and one fresh-context read of its five files.

### Strict Scope Constraint

Every file modification lives under `.zazz/`, `.agents/`, `.zcode/`, `AGENTS.md`, `README.md` and `.gitignore`. If implementation surfaces a need to modify outside this scope, stop and surface to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `.zazz/project/`, `.zazz/architecture/`, `.zazz/specifications/` | New | The plan (written) |
| `AGENTS.md`, `README.md`, `.gitignore` | New | Orientation (written) |
| `.agents/skills/`, `.zcode/agents/` | New | Skills copied verbatim from VCX-nestjs; agent definitions adapted to Go (written) |
| `.zazz/project/port-map/README.md` | New | How to read the map; counts table; change list |
| `.zazz/project/port-map/{gateway,accounts,trading,notifications}.md` | New; re-filed 2026-12-04 | One row per scenario: sink and counterparts by file and function, a twin's code in files of its own |
| `.zazz/project/services/*.md` §4 (one note in `notifications`, one route in `accounts`), §8, `.zazz/project/scenario-catalog.md` §1, §3, §7 | Modified | Counts and 2025 values the map changes; two notes that disagreed with their rows |
| `.zazz/project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md` and its row in `.zazz/project/notes/README.md` | Modified | B1, B2, B4 settled; the owner's answers to section A |
| `.zazz/project/implementation-plan.md`, `.zazz/architecture/decisions/`, `.zazz/architecture/security-model.md` §5, `.zazz/specifications/` (its index, the decisions part of `001` to `002d`, and this specification), `.zcode/agents/service-builder.md` | Modified in the follow-up | The owner's decisions (ADR-001; a twin's own file), the three shared changes a builder makes, and a table of contents where the size rule asks for one |
| `.zazz/project/project-plan.md`, `.zazz/project/requirements.md`, `.zazz/architecture/testing-strategy.md`, and in `.zazz/architecture/decisions/` ADR-008 and ADR-013 | Modified in the follow-up | 26 tool subcommands written as the deliverable specifications write them, `go tool audit update`, where they kept the first lab's script form of `name:subcommand` |
| `.zazz/project/requirements.md` FR-7.8, `.zazz/architecture/service-communication.md` §4 | Modified in a third pull request | Two sentences that still called A3 open after the owner had answered it |

### Out Of Scope

- Any Go code, `go.mod`, `.proto`, tool or CI file.
- Changing a scenario row's service, operation, sink or counterpart.
- Pushing or opening the PR without the owner's word.
