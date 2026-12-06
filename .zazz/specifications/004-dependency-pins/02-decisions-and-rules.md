# 004-dependency-pins, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Placements

**Decision.** The catalogue's §6 table; the revision assigns `grpc`, `x/net` and `bluemonday` to a service where the port map placed code that uses them.

**Why.** A pin with no importer can only ever be `required`; the lab needs all three kinds.

### D-2 — `grpc` bounded by the generator

**Decision.** The pinned grpc-go must compile the code `protoc-gen-go-grpc` generated in Step 1; if the advisory's range lies wholly below that, the pin is not taken and the owner is told.

**Why.** Downgrading the generator would change every service's generated code (B6).

### D-3 — Each pin confirmed selected

**Decision.** `GOWORK=off go list -m <module>` in the service prints the pinned version; one that minimum version selection raises moves service or is dropped, with the owner.

**Why.** A pin is the version selected, not the one written (B7).

### D-4 — Each advisory confirmed by number

**Decision.** `govulncheck -json` on the chosen version before the pin is recorded; `expr-lang/expr` counts only when it names one.

**Why.** The proposal's numbers are from a database that changes (A9, O1).

### D-5 — Four controls

**Decision.** `grpc`, `jwt/v5`, `x/net`, and `bluemonday` if two services sanitize, at a vulnerable version in one service and patched in a sibling.

**Why.** SC7; a module one service uses has no control, as in VCX-nestjs.

### D-6 — Reachability measured

**Decision.** `go tool audit update` runs `govulncheck -json` per module with `GOWORK=off` and reduces it; values never edited.

**Why.** Declared reachability is what dependency scanners get wrong most; the snapshot is their answer key.

### D-7 — The same pins in both repositories; the snapshot and the tool are the key's

**Decision.** A builder's pins change nothing between the two repositories. Every pin is installed in `VCX-go-key`, the answer key, by the commands of §5, and the `go.mod` and `go.sum` that hold it are copied to `VCX-go` byte for byte: the publication may change the root module's, and no other. So the dependency scanner meets every pin's advisory in both repositories, and what it is to report is known only in the key, where the snapshot is. `tests/expected-audit.json` is one of the expected findings, the second of the five things the tool removes, and it goes by its path; `tools/audit`, which writes and checks it, exists only for the key and goes by the marker on its files. Of Step 4, only the pins reach `VCX-go`. This holds under the lead's default on the first open reading of the owner's decision of 2026-12-06 — the application stays whole in `VCX-go` — which awaits the owner's word.

**Why.** A vulnerable version is the application's own dependency: a student who finds the advisory has found the flaw, and the pin is not what tells which line is weak. The snapshot is the answer: it names every advisory of every chosen version and whether the vulnerable symbol is called. The tool would check nothing without the catalogue and the expected findings, and its code and tests name the markers and the IDs ([`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key), D-15). That the pins are the same in both repositories is verified at Step 5 with the rest of the published tree ([`005-release`](../005-release/README.md), which carries 000a's AC17).

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2a-accounts, phase-2b-trading, phase-2c-notifications (no branch of its own)`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). In the receiving service's module, then from the root:

```bash
cd accounts
GOWORK=off go get github.com/golang-jwt/jwt/v4@<version>
GOWORK=off go list -m github.com/golang-jwt/jwt/v4
cd .. && go tool audit update && go tool audit check
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, each pin, in the same commit as the first operation that imports it and the regenerated snapshot. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: `tests/expected-audit.json`.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/004-dependency-pins-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/004-dependency-pins-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses The Step 2 builders install pins in their services; the lead owns the snapshot tool, `internal/rpcauth`'s minimums and the summary.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| Install a pin | The service's builder | its `go.mod`, `go.sum` | `go list -m` output; `audit check` exit 0 |
| `rpcauth` minimums, summary | Lead Agent | `internal/rpcauth/go.mod`; Step 3 PR body | AC1–AC5 |

### Independent QA / Verification Agents

The Step 2 and Step 3 verifiers check AC1–AC5 as part of their PRs.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A pin does not hold (D-3).
10. `govulncheck` reports no advisory for a chosen version.
11. A pin would need a code change outside the builder's service.
