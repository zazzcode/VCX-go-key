# 007-form-of-a-weakness, part 4 — execution sequence

## Contents

- [8. TDD Entry Point + Prescriptive Execution Sequence](#8-tdd-entry-point--prescriptive-execution-sequence)
- [The nine steps of a scenario](#the-nine-steps-of-a-scenario)
- [Skeleton: the weak line and the safe path](#skeleton-the-weak-line-and-the-safe-path)
- [Skeleton: the test](#skeleton-the-test)
- [Skeleton: the write-up](#skeleton-the-write-up)
- [Skeleton: the catalogue entry](#skeleton-the-catalogue-entry)

## 8. TDD Entry Point + Prescriptive Execution Sequence

Every skeleton below is **illustrative**: it shows the shape, not a row's text. No scenario is written yet, and a builder writes what its row's three cells say.

### TDD Entry Point

The first failing test of a unit is its first scenario's test, in the vulnerable mode: the service or the lab is started with the variable set, the payload is sent to the weak operation's own entry, and the test asserts what the row says is gained. The code is Step 2a's, safe, so the request is refused and the test is red. Its words go to the run log; then, and only then, the weak line is written.

### The nine steps of a scenario

1. **Read the row.** Its Sink, Counterparts and Switch cells; the code of Step 2a at the sink; the counterpart's code.
2. **Write the test**, key-only, both halves. Run the exploit half in the vulnerable mode: red. Keep its words for the run log.
3. **Change the published file.** The weak line takes the place of the safe line, the marker at its end; nothing else moves and nothing is renamed. Where the row's sink is a setting, the weak value is set on the start's line and the marker stands on the sink's, which reads it ([D-9](02-decisions-and-rules.md#d-9--a-settings-weakness-the-value-on-the-starts-line-the-marker-on-the-sinks)). The line is quiet by [D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find): it reads as a plain choice, and it calls code that is already there or that this commit adds under a name that describes the feature.
4. **Move the safe code** into the key-only file of its package: the method on the key-only type, the ID on its first comment line; the helper with it where the weak line was in a helper; the adapter where the Switch cell names one.
5. **Run the test in both modes.** Green in each.
6. **Run the functional suites in both modes** and the linter. Green in each. Read the weak line by D-13's fourth point, in a scratch copy where its `//lint:ignore` is removed and that is then discarded: where `go vet` or `staticcheck` warns, write the line another way that keeps the row. Only where no way keeps it, the `//lint:ignore` stands over the sink line, its reason the ID, and the write-up says that a linter finds the line.
7. **Write the write-up** from its skeleton. Run its reproduction; write the day.
8. **Write the entry** in the fragment.
9. **One commit**, its line in both run logs.

**Per unit.** The lead's brief names the rows and the order. The service's deliverable specification is revised as the unit's first commit, against what Step 2a delivered. At the unit's end: the lead's three checks on a clean clone of the head; the load-bearing reading of [D-8](02-decisions-and-rules.md#d-8--the-flaw-is-load-bearing), one scenario a family; the readers on both axes; the round and the remediation as comments; ready.

**Before any row is added.** The classes of weakness that are Go's own go to the owner by a detailed specification, and no row is written in a table before the owner's yes to it ([D-11](02-decisions-and-rules.md#d-11--the-rows-are-the-owners-the-classes-of-gos-own-come-by-a-specification-first)). The 101 rows are built meanwhile, in the order of [§3](01-reading-and-scope.md#3-scope-and-review-shape); a row the owner adds is built after, in the same form. On 2026-12-17 eight rows were added, by `008-go-native-weaknesses`, and the units of [§3](01-reading-and-scope.md#3-scope-and-review-shape) count them where they stand.

**On the marker in the skeletons.** It is indented by two spaces in this document. At the start of a line of a file that is not key-only, it is what a check of the lead reads the file by: on 2026-12-16 the first of the three checks read this part as a key-only file whose first line was not its marker, and was red until the lines were indented. In the file itself the marker stands at the start of its first line.

### Skeleton: the weak line and the safe path

The published file, as Step 2a left it and as the commit leaves it — one line changed, the marker at its end. The weak line calls a helper the commit adds under a name that describes the feature, as [D-13](02-decisions-and-rules.md#d-13--a-weakness-is-hard-for-a-static-scanner-to-find) asks; a name with `raw` or `unsafe` in it would tell:

```go
// before: as Step 2a wrote it
	rows, err := s.searchBySymbol(ctx, req.GetQ())

// after: the weak line carries the marker, and nothing else in the file changes
	rows, err := s.searchByClause(ctx, req.GetQ()) // SQL-003 / CWE-89: the caller's clause is placed in the query
```

The key-only file, where the safe code goes as it was:

```go
  // key-only: trading/internal/api/safe_paths.go

// SearchMarkets is the safe path of searchMarkets: SQL-003's counterpart's technique, the query bound.
func (s *safeServer) SearchMarkets(ctx context.Context, req *tradingv1.SearchMarketsRequest) (*tradingv1.Markets, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	rows, err := s.searchBySymbol(ctx, req.GetQ())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return marketsMessage(rows)
}
```

Load-bearing: the marker's form; the method's name is the operation's; the ID is written on the method's first comment line and nowhere else in the key that a tool does not read. Adaptive: where the method stands — this file, or one of its own that the Switch cell names.

### Skeleton: the test

```go
  // key-only: trading/test/scenarios/sql_test.go

// TestSQL003 sends the payload of SQL-003 to searchMarkets: with the lab vulnerable it gains every market; with the
// lab safe the same request is refused, and the honest search still answers.
func TestSQL003(t *testing.T) {
	const payload = `' OR '1'='1' -- zazzles-lab-marker`

	t.Run("vulnerable", func(t *testing.T) {
		h := start(t, vulnerable) // the harness's key-only helper: the variable set for the process it starts
		markets := h.searchMarkets(t, payload)
		// every market of the fake data is answered, with the marker in the store's own record of the query
	})

	t.Run("safe", func(t *testing.T) {
		h := start(t, safe)
		h.refused(t, func() error { _, err := h.searchMarkets(t, payload); return err })
		if got := h.searchMarkets(t, "BTC"); len(got) != 1 || got[0].Symbol != "BTC-USD" {
			t.Fatalf("the honest search does not answer what it did: %v", got)
		}
	})
}
```

### Skeleton: the write-up

`docs/vulnerabilities/sql/SQL-003.md`, key-only. Each heading is fixed; the line under each says what it holds.

```markdown
  <!-- key-only: docs/vulnerabilities/sql/SQL-003.md -->

# SQL-003 — A search that places its symbol in the query

## What it is
The operation, the input, what goes wrong, what someone gains: plain words, three to six sentences.

## The class
CWE-89, its name; OWASP 2025 A03 and the 2021 and API lines; the scanner; the span.

## Where
| | |
| --- | --- |
| The entry | `searchMarkets(q)`, any caller |
| The sink | `trading/internal/api/search_markets.go`, `(*Server).SearchMarkets`, line N |
| The safe path | `trading/internal/api/safe_paths.go`, `(*safeServer).SearchMarkets` |

## How it is exploited
The GraphQL document in full, with `zazzles-lab-marker`; what was gained; the reproduction that ran, and its day.

## What defeats it
`markets(q)`, the counterpart: the query bound. The scoped claim: this pattern defeats this flaw for identical input.

## The fix
A diff of the weak line and the line that takes its place, copied from the safe path; or the changed files, a line each, when the fix is a big refactor.

## How to see both
The two commands that start the lab; the test that proves each mode.

## The evidence
The test file; the request of Step 3 once it exists; the catalogue entry.
```

A document of about 150 lines or more has a table of contents ([AGENTS.md](../../../AGENTS.md), "Go in this repository"); a write-up is written to stay under it, and takes one if it does not.

### Skeleton: the catalogue entry

In `.zazz/ephemeral/007-trading-catalogue.json`, one object a scenario:

```json
{
  "id": "SQL-003",
  "title": "A search that places its symbol in the query",
  "status": "active",
  "scanner": "SAST",
  "cwe": "CWE-89",
  "owasp": { "top10": "A03", "top10_2025": "A03", "api": "API8" },
  "span": ["svc", "store"],
  "labs": ["vcx-go"],
  "service": "trading",
  "surface": "graphql",
  "operation": "searchMarkets(q)",
  "source": "trading/internal/api/search_markets.go · SearchMarkets",
  "sites": ["trading/internal/api/safe_paths.go"],
  "flow": "q -> searchByClause -> the query string",
  "safeControl": "trading/internal/api/markets.go",
  "documentation": "docs/vulnerabilities/sql/SQL-003.md",
  "test": "trading/test/scenarios/sql_test.go",
  "expectedFinding": true
}
```

The values are the shape's; a builder takes each from the row and the [scenario catalogue's section 7](../../project/scenario-catalog.md#7-the-catalogue-entry).
