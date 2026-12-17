# 005-release, part 1 — reading and scope

*Sections 1 to 3 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## 1. Required Reading For The Implementor

Read these before opening an editor. Required reading is section-pinned context, not a license to load the whole repo.

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [`project-plan.md`](../../project/project-plan.md) §4 — SC1 to SC13.
- [`requirements.md`](../../project/requirements.md) — all.
- `AGENTS.md` "Repository commands".
- VCX-nestjs's `005-release.md` and its change log — what its verification found.

### 1.c Prior Specifications In This Delivery Effort

- Every earlier specification's §13.
- [`000a-two-repositories`](../000a-two-repositories/README.md) — [D-12](../000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step) (what the publication does, step by step), [D-13](../000a-two-repositories/02-decisions-and-rules.md#d-13--the-check) (the check), [D-14](../000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files) (the folder of the application's own files), [D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github) (who publishes, when, and what changes on GitHub), and [§6.2](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps)'s AC11, AC12, AC13 and AC17, which this specification carries. [ADR-015](../../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md) is its record.

### 1.d Standards

None adopted: this repository has no `.zazz/standards/` and no `index.yaml`. The conventions that stand in for standards apply to this specification's scope:

| Source | What it governs here |
| --- | --- |
| [`AGENTS.md`](../../../AGENTS.md) "Invariants" and "Go in this repository" | The fifteen invariants; modules, `GOWORK=off`, tools, lint, size |
| [`repository-layout.md`](../../architecture/repository-layout.md) §4 | Go conventions: formatting, packages, `context.Context`, neutral names, the sink marker, the switch line, the marker of a key-only file, commits |
| [`security-model.md`](../../architecture/security-model.md) §3–§6 | Safety rails, the functional baseline, how a flaw is added, the HTTP-sink rule |

**Verification step before writing code:** read the three against the file list in §3. If a convention there conflicts with this specification, stop and surface it to the Deliverable Owner.

### 1.e Existing Code References

- The suites and tools as merged, the publication and its check among them from Step 1; nothing new is written.
- `application/` — the six files of `VCX-go` that are not copied from the key's own root.

### 1.f Project Orientation

- [`AGENTS.md`](../../../AGENTS.md) — branch scope discipline, shared-file coordination, the invariants, Go in this repository, repository commands, local artifacts.
- [`.zazz/project/implementation-plan.md`](../../project/implementation-plan.md) — §7 (Step 5).

---

## 2. Invariants

These are load-bearing and must hold verbatim. Restate them in the PR body.

### INVARIANT 1 — The verification changes no scenario and no pin

A failing criterion is a finding: fixed on its own branch with the owner's word, or recorded as not met.

### INVARIANT 2 — The clone is a clone

A fresh `git clone` with cold caches; nothing from the working checkout.

### INVARIANT 3 — Never document a command that has not been run

A command enters `AGENTS.md`, `docs/` or a documentation module only after it has been run, with its output read.

### INVARIANT 4 — The publication writes `VCX-go`, and nothing else does

Until the owner's yes, the publication is proven into a directory and nothing is pushed. On a refusal it writes nothing to any repository. The tree of `VCX-go` is never made or mended by hand: what the publication or its check refuses is fixed in the key, and published again.

---

## 3. Scope

### Approved Review Shape

This specification is approved for one PR. Implementation must follow this review shape. If implementation surfaces a need to split, stack, combine, or treat the work as a large exception differently than described here, stop for Deliverable Owner sign-off, update the affected specification sections in place, and record the change in §13 before continuing.

**Rationale.** One tree, one record.

**Review units owned by this specification.**

- The Step 5 PR — evidence: SC1–SC13 as printed by the clone, and the record of `VCX-go` beside it (AC5 to AC9).

### Strict Scope Constraint

Every file modification lives under `docs/`, `README.md`, `AGENTS.md` "Repository commands", `application/`, `.zazz/project/implementation-plan.md`, `.zazz/specifications/README.md` and `.zazz/project/scenario-catalog.md` §1. If implementation surfaces a need to modify outside this scope, stop and surface it to the Deliverable Owner.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `docs/`, `README.md` | Modified | Rewritten from the clone |
| `AGENTS.md` "Repository commands" | Modified | Dates of the last run |
| `application/` | Modified | The application's own `README.md` and `docs/setup-and-testing.md`, rewritten from the published clone; its `SECURITY.md`, the sixth file, as Step 1 wrote it ([000a-two-repositories, D-14](../000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)) |
| `.zazz/project/implementation-plan.md`, `.zazz/specifications/README.md` | Modified | Statuses |
| `.zazz/project/scenario-catalog.md` §1 | Modified | Final totals |

### Out Of Scope

- New scenarios, new pins, refactors.
- A push to `VCX-go`, or `VCX-go` created on GitHub, before the owner's yes.
- A change made in the published tree: it is the publication's ([invariant 4](#invariant-4--the-publication-writes-vcx-go-and-nothing-else-does)).
