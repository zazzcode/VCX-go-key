# 001a-the-switch, part 4 — execution sequence

## Contents

- [8. TDD Entry Point + Prescriptive Execution Sequence](#8-tdd-entry-point--prescriptive-execution-sequence)
- [8.2 The proof as it ran](#82-the-proof-as-it-ran)
- [8.3 The phases](#83-the-phases)
- [Skeleton: the variable's package](#skeleton-the-variables-package)
- [Skeleton: a service's key-only file](#skeleton-a-services-key-only-file)
- [Skeleton: the patterns and the publication](#skeleton-the-patterns-and-the-publication)

## 8. TDD Entry Point + Prescriptive Execution Sequence

The sequence follows from [§6](03-criteria-and-tests.md#6-acceptance-criteria) and [§7](03-criteria-and-tests.md#7-test-strategy). Nothing starts before the greenlight.

### TDD Entry Point

The first failing test is in `tools/publish`, on its fixture tree: a published Go file that holds a live line marked `//switch`. The tool of today drops a line only when the line *is* the comment (`//switch` at its start), so the line survives and the test is red. It is the entry point because every later phase depends on the tool knowing the new line: the pattern's files are written in phase 4 and the publication is proven in phase 8.

```go
// A switch line is live code whose line comment is exactly //switch: the make drops the line whole.
func TestTheMakeDropsASwitchLineWhole(t *testing.T) {
	c := newKey(t)
	c.write("svc/main.go", 0o644, "package main\n\nfunc run() error {\n\toptions := 1\n\toptions = withPaths(options) //switch\n\t_ = options\n\treturn nil\n}\n")
	tree := c.make(t)
	c.keeps(t, tree, "svc/main.go", "package main\n\nfunc run() error {\n\toptions := 1\n\t_ = options\n\treturn nil\n}\n")
}
```

The helper names are the fixture's as the implementor finds them; what the test asserts is the contract.

### 8.2 The proof as it ran

Before this record was written the mechanism was built as a toy, in a scratch module under `.zazz/ephemeral/lead-2026-12-16-1739/proof/`, outside the tree and never committed. One command runs it; it ran on 2026-12-16 at 17:53Z, under go1.27.3 and staticcheck 2026.2.2 (the key's own tool), and its console is `out-run.txt` in that folder.

```sh
bash .zazz/ephemeral/lead-2026-12-16-1739/proof/run.sh
```

The toy is one service whose start assembles one value and hands it to a server that dispatches by method name — standing for gRPC's registration, which hands each call to the handlers through an interface in the same way — and a toy launcher that starts the service's binary and sets nothing in its environment. A script makes the published tree from the key's by removal only: each file by its first-line marker, each line by its comment, then `gofmt`.

| Step | What it printed |
| --- | --- |
| The two trees made | Files removed by their marker: `api/safe_paths.go`, `internal/labconfig/labmode/mode.go`. Lines removed by their comment: `svc/main.go: 1`. Files `gofmt` changed after a removal: none |
| The key's tree | `gofmt -l`: nothing; `go build ./...` exit 0; `go vet ./...` exit 0; `staticcheck ./...` exit 0 |
| The published tree | The same four, the same |
| The key, the caller `bob` asking for the balance of `alice` | Variable unset: `not yours`; `safe`: `not yours`; `vulnerable`: `42` |
| The published tree, the same call | `42` under each of the three |
| An operation with no safe path (`Ping`) | `pong` in each tree, in each mode |
| `VCX_LAB_MODE=bogus` | The key: exit 1, `ERROR the lab cannot start error="labmode: VCX_LAB_MODE is \"bogus\"; safe or vulnerable"`. The published tree: exit 0, `42` — the variable is not read there |
| Through the toy launcher, the variable unset and then `vulnerable` | The key: `not yours`, then `42`. The published tree: `42`, then `42` |
| The key's words in the published tree | `grep -r -n -i -E 'labmode\|WithSafePaths\|safeServer\|safe_paths\|VCX_LAB_MODE\|vulnerable\|//switch\|key-only\|ErrNotYours' go`: nothing, exit 1 |

**Three earlier runs were red, and each red is a rule of [D-3](02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it):**

1. The switch line was first written `if options.Accounts, err = api.WithSafePaths(handlers, values); err != nil { return err } //switch`. `gofmt -l` named the file, and `gofmt -d` split it over three lines — so the closing brace, and the comment with it, would have been a third line the publication had to remove. The line became a plain assignment, and the function reads the variable and ends the process itself.
2. The line then named `labmode.Read(values)`, and the published tree did not build: `svc/main.go:11:2: no required module provides package …/internal/labconfig/labmode`. The import was in a published file. The reading moved into the key-only function.
3. With the line gone, the published tree did not build again: `svc/main.go:23:2: declared and not used: values` — the toy's start loaded its settings for the line alone. The toy gained a setting its published code reads anyway, as the real starts do (`labconfig.Load`, `labtls.FromLauncher`, the engine's address).

### 8.3 The phases

Each phase ends green, with its line in both run logs. Every Go command runs with `GOWORK=off`, from the module named.

**Phase 1: the variable's package.**

1.1. Write `internal/labconfig/labmode/mode_test.go` and `mode.go`, both key-only, from [the first skeleton](#skeleton-the-variables-package).
1.2. Run: `cd internal/labconfig && GOWORK=off go test -race -count=1 ./labmode/`. Expect: ok, two tests.

**Phase 2: the patterns, the publication and the check.** The entry point first.

2.1. `internal/launcher/marks`: `IsSwitch` reads the live line; `Roots` names the four files that hold one ([the third skeleton](#skeleton-the-patterns-and-the-publication)). `tools/publish`: step 4 drops the line whole; rule 3 refuses one.
2.2. Run: `cd internal/launcher && GOWORK=off go test -race -count=1 ./marks/`; from the root, `GOWORK=off go test -count=1 ./tools/publish/`. Expect: ok, and the entry point's test green.
2.3. Run: `GOWORK=off go tool publish check` over a dry run of the base. Expect: exit 0 — the base holds no live switch line.

**Phase 3: the harness without its copy.**

3.1. Delete `internal/labtest/swapped.go`, `swapped_tag.go`, `swapped_copy.go` and their tests; write `both_modes_test.go`, key-only, with the list of suites the deleted test kept. And `.github/workflows/ci.yml`: the job `swapped-copy` becomes `safe-mode`, "The lab safe: every suite again", with the same steps and the engines' cache, running 3.2's command. (2026-12-17: this record first placed the job in phase 5; the brief of the build placed it here, where its command is, and the builder followed the brief.)
3.2. Run: `cd internal/labtest && GOWORK=off go test -count=1 -timeout 90m -run '^TestEverySuitePassesWithTheLabSafe$' -v .`. Expect: every suite exit 0 — the variable is set, and no process reads it yet. This is the command of [AC8](03-criteria-and-tests.md#61-this-stack); it is written into `AGENTS.md` in phase 7, with the days it passed: on 2026-12-17, in 504.5 seconds, as the test is since the owner's word of that day; before, setting `vulnerable`, on 2026-12-16 on the heads of phases 3 and 4, and on 2026-12-17 on the head of phase 6, in 487, 463 and 481 seconds.

**Phase 4: the four starts and the pattern's key-only files.**

4.1. In each start, name the assembled value where it was an argument (`srv := server.New(server.Options{…})` becomes `options := server.Options{…}` and `srv := server.New(options)`); put the switch line between the two, from [the second skeleton](#skeleton-a-services-key-only-file). In the gateway's start, between `deps := server.Dependencies{…}` and `server.NewMux(deps)`.
4.2. Write the key-only file of each of the four packages and its test; delete the three pattern comments.
4.3. Run, each from the root with `GOWORK=off go tool each --`: `gofmt -l .`, `go build ./...`, `go vet ./...`, `staticcheck ./...` and `go test -race -count=1 ./...` — each runs in every module from its own directory. Expect: nothing printed by the first, then exit 0 four times.
4.4. Run: `GOWORK=off go tool scenario check`. Expect: exit 0 and `0 switch line(s) counted`, for the count of today reads the commented line alone and the catalogue holds no active entry; `4 switch line(s) counted, one to a file` after phase 6. (2026-12-17: this record first expected the four here.)

**Phase 5: the lab in both modes.**

5.1. `tests/e2e/mode_test.go`, key-only. A start the variable refuses ends inside the suite's `start`, so the second test begins the lab by `labstart.Start` with a writer of its own, in a folder of the test's own as the harness does, and reads the stop itself: no helper of `tests/labharness/` is needed.
5.2. Run: `GOWORK=off go test -race -count=1 -tags e2e ./tests/e2e/...`. Expect: ok, the two tests among them.
5.3. After the push: the workflow's run at the head, every job green.

**Phase 6: the catalogue's schema and the count.**

6.1. `catalog/catalog.schema.json`: the description of `sites`. `tools/scenario`: each site file is key-only and holds the ID; the count of switch lines by `Roots`; the fixture tests, red first.
6.2. Run: `GOWORK=off go test -count=1 ./tools/scenario/` and `GOWORK=off go tool scenario check`. Expect: ok; exit 0.

**Phase 6 as built (2026-12-16 to 17).** By the Contributor Agent of phases 1 to 5, by the lead's brief, and not by the lead as the coordination table of [part 2](02-decisions-and-rules.md#lead-agent--contributor-agent-coordination) first said; the table is corrected. The count reads a line as text, as the publication does, so that a switch line inside a string is counted as it is dropped. A switch line of the form Step 1 commented, with an ID, standing in a kept file is named as an ID written where it may not be. And the count had never reached the command's words on `main`: the report of the ground truth kept it in a field nothing copied, so the command always said zero; the count is now kept in the report, and a test reads `4 switch line(s) counted, one to a file` on the tree as it is. The tests of the count and of the sites stand in `switches_test.go`, key-only, for with them `scenario_test.go` would have passed four hundred lines.

**Phase 7: the documents of the contract.** [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s first table, row by row. Each command a document names runs first: the demos — `GOWORK=off go tool start`, with nothing in the variable, and `VCX_LAB_MODE=safe GOWORK=off go tool start` — are each started, read for their four lines, and stopped cleanly before they are written into the key's README. Then `doc-check` on each document, and the check of links.

**Phase 8: the checks and the review.**

8.1. The lead's three checks on a clean clone of the head: `s5-invariants.sh`, `verify_step1.sh` and the dry run of the publication, which reads the written tree for the five names of [AC5](03-criteria-and-tests.md#61-this-stack). Expect: 0, 0 and 0.
8.2. Two readers, one on each axis, over the range of the pull request, fifty tool calls each; the round as a comment and the remediation as another.
8.3. Mark ready. The owner merges.

**The upper branch, `phase-1a-the-switch-documents`.** The dated notes of [D-11](02-decisions-and-rules.md#d-11--what-this-record-revises-and-where)'s second table; the port map's README only after [OQ-1](05-completion-and-prompt.md#10-open-questions). The doc-check, the three checks, the readers, the comments, ready.

**On the marker in the skeletons.** It is indented by two spaces in this document. At the start of a line of a file that is not key-only, it is what a check of the lead reads the file by: on 2026-12-16 the first of the three checks read this part as a key-only file whose first line was not its marker, and was red until the lines were indented. In the file itself the marker stands at the start of its first line.

### Skeleton: the variable's package

`internal/labconfig/labmode/mode.go`, key-only. Load-bearing: the name of the variable, the two values, the refusal, the one reading. Adaptive: the log's wording.

```go
  // key-only: internal/labconfig/labmode/mode.go

// Package labmode reads how the key is to run, which the key alone can be told: vulnerable, or safe. A process reads it
// once, at its start, from its own environment: the launcher sets nothing, so a child inherits the launcher's environment
// and the lab is one mode as a whole (001a D-1). The publication drops the package, and no file it keeps names the variable.
package labmode

// Var is the variable the key is told by. Unset, or vulnerable, the key runs as VCX-go does; safe, it runs safe
// (the owner's word of 2026-12-17).
const Var = "VCX_LAB_MODE"

// The two values the variable takes. Each is read as it is written, in lower case and with nothing beside it: any other
// value, in any other case or spelling, ends the process before it listens.
const (
	Safe       = "safe"
	Vulnerable = "vulnerable"
)

// Parse says whether the process is to run vulnerable. Any other value is an error naming it: a misspelt value is never
// read as safe, for a student would then conclude that a weakness does not work.
func Parse(v labconfig.Values) (vulnerable bool, err error) {
	switch v[Var] {
	case "", Vulnerable:
		return true, nil
	case Safe:
		return false, nil
	}
	return false, fmt.Errorf("labmode: %s is %q; %s or %s", Var, v[Var], Safe, Vulnerable)
}

// Read is Parse as the start of a process uses it, once: a value that is neither ends the process, naming it, before
// anything listens.
func Read(v labconfig.Values) bool
```

### Skeleton: a service's key-only file

`accounts/internal/api/safe_paths.go`, key-only, and the two lines of `accounts/cmd/accounts/main.go`. Load-bearing: the embedding, one method for each operation that has a row, the function's name and what it answers. The pattern's one method is the same call as the published line above Step 1's comment.

```go
  // key-only: accounts/internal/api/safe_paths.go

package api

// safeServer is the service's handlers with the safe path of each operation that has one. Every other method is the
// Server's own, reached through the embedding.
type safeServer struct {
	*Server
}

// CurrentUser is the caller, as the published method answers it: the safe path, which the pattern makes the same call.
func (s *safeServer) CurrentUser(ctx context.Context, req *accountsv1.CurrentUserRequest) (*accountsv1.User, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	return s.user(ctx, claims.Subject)
}

// WithSafePaths answers the options as the process is to run them, by its environment: as they came when it runs
// vulnerable, and with the safe paths in place otherwise. It asks for nothing the start does not already hold.
func WithSafePaths(o server.Options, v labconfig.Values) server.Options {
	if labmode.Read(v) {
		slog.Info("accounts runs", "mode", "vulnerable")
		return o
	}
	slog.Info("accounts runs", "mode", "safe")
	return server.Options{Material: o.Material, InternalToken: o.InternalToken, Verifier: o.Verifier, Accounts: &safeServer{Server: o.Accounts.(*Server)}, Lab: o.Lab}
}
```

```go
	options := server.Options{Material: material, InternalToken: cfg.InternalToken, Verifier: rpcauth.NewVerifier(cfg.JWTSecret, nil), Accounts: handlers, Lab: handlers}
	options = api.WithSafePaths(options, labconfig.Environ()) //switch
	srv := server.New(options)
```

As the publication leaves the start, the first and the third lines stand side by side: plain code, with no gap. A setting that has a row is a field of the assembled value, set in the first line as `VCX-go` has it and changed in the function; the pattern has none, so the skeleton copies the fields.

**As built (c97320c, 2026-12-16).** The function copies the options it is given, so that a field added later is carried as it came; its assertion on the handlers is checked, and handlers that are not the service's own end the process with the status 1 after one line naming the type found, before the line that names the mode; `vulnerable` and `safe` are the package's constants, of the same text. The test knows the key-only type by an exact assertion on it, for the type has no unexported method; [part 3, §7](03-criteria-and-tests.md#7-test-strategy) says the rest. The gateway's key-only file holds `WithSafePaths` alone: [D-4](02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names), as built.

### Skeleton: the patterns and the publication

`internal/launcher/marks/marks.go`: `IsSwitch` and the files that hold one. `tools/publish/make.go`: step 4.

```go
// Roots are the files that hold a switch line: the start of each process of the lab, one line in each. The count of the
// ground truth reads them; the publication drops the line and never reads the list.
var Roots = []string{
	"accounts/cmd/accounts/main.go",
	"gateway/cmd/gateway/main.go",
	"notifications/cmd/notifications/main.go",
	"trading/cmd/trading/main.go",
}

// IsSwitch says whether line is a switch line: live code whose line comment is exactly `//switch`, with no space after
// the slashes (001a D-3). A comment a person writes begins with a space, and so is never one.
func IsSwitch(line string) bool
```

```go
	// 4. Drop every switch line: each line whose line comment is exactly //switch, whole.
```

The step's code and the rule's are the tool's today with the pattern reversed: the comment was the line, now it ends the line.
