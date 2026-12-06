# 004-dependency-pins, part 3 — criteria and tests

*Sections 6 and 7 of the specification's [index](README.md).*

## 6. Acceptance Criteria

- **AC1** — **Pinned and selected.** Every pin of the revised table is in its service's `go.mod` at its version, and `GOWORK=off go list -m <module>` there prints it. Verified by: `tests/modules_test.go`; the command's output in the PR.
- **AC2** — **The snapshot.** `tests/expected-audit.json` has one row per module and advisory, its fixed version and a reachability value, with at least one `called`, one `imported` and one `required`. Verified by: `go tool audit check`.
- **AC3** — **Controls.** Four modules have a control. Verified by: `go tool coverage check` (SC7).
- **AC4** — **An upgrade fails loudly.** `go tool audit update --retire <id>` exits 1 when `govulncheck` no longer reports an advisory the snapshot holds and it was not named. Verified by: the tool's test.
- **AC5** — **No shared module raises a pin.** No shared module requires a newer version of a pinned module than a service pins. Verified by: `tests/modules_test.go`.

---

## 7. Test Strategy

Test value rule: every automated test below must prove an AC, invariant, public contract, realistic edge case, regression, or named risk. Prefer compact matrices that cover multiple realistic edge cases at the same behavior boundary. Do not add duplicate, mock-only, unrealistic permutation, or coverage-padding tests. If nearby coverage already proves an AC or edge case, cite it here instead of adding a new test.

Test contract rule: this section defines the required test intent, reference data, realistic edge cases, and verification layer before implementation starts. Implementers may adapt local mechanics, but they must not weaken or rewrite this coverage to make the implementation pass. Material changes require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

Reference data sources:

- The Go vulnerability database through `govulncheck` on the day each pin is installed.
- The catalogue §6 table.

Automated tests:

- `tests/modules_test.go` — AC1, AC5.
- `tools/audit` tests — AC2, AC4.
- `tools/coverage` — AC3.

Existing coverage intentionally reused:

- Step 1's tool tests — the snapshot's shape and the retire rule.
- [`005-release`](../005-release/README.md) — the published tree's module files, byte-identical to the key's for every pin (000a's AC17, which it carries): the proof of D-7. Nothing is written here.

Manual verification:

- `go list -m` output per pin, in the PR.
