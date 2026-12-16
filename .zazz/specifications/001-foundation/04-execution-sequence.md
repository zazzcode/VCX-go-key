# 001-foundation, part 4 — execution sequence

*Section 8 of the specification's [index](README.md).*

## 8. TDD Entry Point + Prescriptive Execution Sequence

The execution sequence is derived from §6 Acceptance Criteria and §7 Test Strategy. Do not change the implementation contract by changing only this section; revise ACs/decisions first when the contract changes.

### TDD Entry Point

The first test that must fail, then pass — the smallest piece every process depends on, proving AC15's refusal before any process exists (a key-only test by [§7](03-criteria-and-tests.md#where-a-test-that-asserts-a-refusal-lives)'s rule: Phase 1 wrote it where it was, and step 7.7 moved it on 2026-12-08):

```go
// internal/labconfig/config_test.go
func TestLoadRefusesMissingSecret(t *testing.T) {
	// Loading without JWT_SECRET returns an error naming JWT_SECRET;
	// a JWT_SECRET shorter than 32 bytes returns an error naming its length.
}
```

### Prescriptive Execution Sequence

Follow this order unless verified local evidence shows a safer order. Log meaningful deviations.

A test that is key-only by [§7](03-criteria-and-tests.md#where-a-test-that-asserts-a-refusal-lives)'s rule — it asserts a refusal of an operation, or a refusal or a containment of a counterpart — is written, from Phase 4 on, in a key-only file that begins with the marker. Phases 1 to 3 wrote some into files the publication keeps; step 7.7 moved them on 2026-12-08.

**The publication brought forward (2026-12-08).** On the owner's word of that day, asking for `VCX-go` on GitHub with a draft pull request, the publication is made once from the foundation as it stands, before Phases 5.2 to 7.6, as [§13](06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github) records. On Step 1's branch, that day: step 7.7 ran whole, its tests moved and its comments made neutral; step 7.8 built `tools/publish`, key-only, with its tests; step 7.9 built `application/`; and the application's own workflow of step 7.10 ran on the clean repository, three times, each after a fix of its own. `zazzcode/VCX-go` holds the tree of [pull request 1](https://github.com/zazzcode/VCX-go/pull/1), which the owner merged on 2026-12-08: one branch, three commits, each made by the tool from one commit of the key and naming it — the second and the third after the workflow came back red twice on GitHub, for a library the runner lacks and for the time it allowed a job — and no weakness written in code. No second publication has been made: `zazzcode/VCX-go` holds this one only. What is proved today, and what waits for the rest of phase 7:

- **AC22, in part.** The tool is a `tool` directive of the root module and its files are key-only; `application/` holds the six files; the README's list is rendered from a catalogue, proven on one of two classes; and every test of this step that asserts a refusal or a containment of a counterpart is in a key-only file (25 key-only files after Phase 5.2 added `gateway/test/auth_test.go` and `gateway/server/settings_refused_test.go` key-only from day one; 28 after the review fixes before Phase 6; 29 after Phase 6.1 wrote `tests/e2e/transport_refused_test.go` key-only from the day it was written). Wait: the key's two CI jobs (7.10), and republishing `VCX-go` with `gateway/`. The pattern switch lines, the swapped copy and `Swapped` came on 2026-12-10 (7.6); and on the same day the rest of 7.8, in the third run of Phase 7 ([§13](06-change-log.md#2026-12-10--step-78-recorded-the-checks-rules-6-7-and-8-the-publications-run-before-it-writes-and-seven-small-things)): the check's rules 6, 7 and 8, proved on fixture files and on the tree the publication makes, which they pass; and `make` since then stages the tree and builds, formats, vets and tests it in every module and runs the check with all its rules before it writes anything, as [000a's D-12](../000a-two-repositories/02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step) orders.
- **AC23, in part.** Each of the five things is gone from the tree as published — none is written yet — and the tool's test finds each gone from a fixture tree that holds one. Wait: a switch line and a sink marker in the key's own files, which 7.6 writes, for the real publication to remove.
- **AC24, in part.** The check's rules 1 to 5: 28 kinds of leak, each with a finding that names the file and the line, and the same tree without it passing. Wait: rules 6, 7 and 8.
- **AC25, in part.** Two publications of one commit are byte-identical; the publication refuses, naming the file, a marker that names another path, a change to a tracked file and a `require` line the root would gain, and writes nothing then. Wait: the tool itself running the build, the suites and the check before it writes, as the criterion asks; in the runs of 2026-12-08 they were run beside it, by hand.

**Phase 1: Repository and shared basics**

1.1. The root module with the `tool` directives; `tools/each`; `tests/modules_test.go` (AC1, AC2).
1.2. `internal/labconfig` (the TDD entry point first) and `internal/labdata` with its comparison to VCX-nestjs.
1.3. `internal/labtls`.
1.4. Run: `go tool each -- go test ./...`. Expect exit 0.

**Phase 2: Protos and interceptors**

2.1. `proto/`: `buf.yaml`, `buf.gen.yaml`, `common/v1/`, three skeletons; generate; record the generator pair (AC4).
2.2. `internal/rpcauth`, `internal/labnet` (AC5).
2.3. Run: `go tool buf lint`, the unit tests. Expect exit 0.

**Phase 3: Launcher and harness**

3.1. `internal/launcher`: fetch, check, prepare, start, stop for both engines; the pipe (AC13).
3.2. `internal/labtest`: one service with its engine; the `gateway` and `tool` clients; the raw dialer; the restart hook.
3.3. Run: their tests. Expect exit 0, nothing left running.

**Phase 4: Services**

4.1. `accounts` on MongoDB, then `trading` on MySQL (both pools), then `notifications` on SQLite: health, reset, pattern RPC, integration test — one commit each (AC6, AC7).
4.2. Run: each service's integration tests with `-race`. Expect exit 0.

**Phase 5: Schema and gateway**

5.1. `gql/`: `tools/parity snapshot` from VCX-nestjs on other ports; schema, snapshots, Go-only lists. `tools/parity check` is built in the same step, with its tests on fixtures; against the gateway it first runs in 5.3. The step ran on 2026-12-08, in a run of its own before 5.2 and 5.3: Phase 5 is in two runs, and the second is the next one's.
5.2. `gateway`: gqlgen (`v0.17.98` / `gqlparser` `v2.5.64`), mutual-TLS clients via `internal/labnet`, `GraphCall` and `RestCall`, `strictSettings` and `strictServer`, `secureHeaders` and 5 MiB `http.MaxBytesReader`, every GraphQL operation and REST route registered (pattern operations and `User.orders`/`User.alerts` joins answering; the rest `NOT_IMPLEMENTED` / `501`), health and reset in VCX-nestjs's shapes, and stub-service tests over `internal/labtest`'s `StartGateway`. Ran on 2026-12-08.
5.3. Run: gateway tests under `-race`; `go tool parity check` green both in `go test` without starting a process (SDL + `gateway -print-routes`, exit 0) and against a started gateway via admin introspection + mux routes (exit 0), plus AC9's two negative runs (field removed and route removed, exit 1 each). Ran on 2026-12-08.

**Phase 6: The lab**

6.1. `tools/start` and the ordering; the stop check; `tests/e2e/` (AC8, AC10, AC12, AC14, AC18). Ran on 2026-12-09, in this order: what the start needed of `internal/launcher` first — a binary built by the launcher, and the outbound record handed back on a pipe ([D-9](02-decisions-and-rules.md#d-9--authority-and-secrets-handed-on-a-pipe)) — then `tools/start/labstart`, the lab's start written once ([D-16](02-decisions-and-rules.md#d-16--the-labs-start-is-written-once)), with the command and one fix after its first recorded run, then `tests/e2e/`, its `transport_refused_test.go` key-only from the day it was written. The step's two recorded runs — `go tool start` interrupted (AC14, AC18) and the `find` of the run's directory (AC15) — ran on 2026-12-09, as [§13](06-change-log.md#2026-12-09--phase-6-complete-toolsstart-and-the-end-to-end-suite-ac8-ac10-ac12-ac14-ac18) records.
6.2. Run: `GOWORK=off go test -tags e2e ./tests/e2e/...`. Expect exit 0. Ran on 2026-12-09 with `-race`: exit 0, five tests.

**Phase 7: Ground truth, collections, CI, docs**

7.1. `catalog/` (its schema's two fields as [OQ-5](05-completion-and-prompt.md#10-open-questions) was answered) and `tools/{scenario,audit,coverage,size}` (AC16). `tools/{scenario,audit,coverage}` and their tests are key-only from the day they are written: each file begins with the marker ([INVARIANT 7](01-reading-and-scope.md#invariant-7--a-key-only-file-begins-with-the-marker-a-switch-line-has-its-fixed-form); [`000a-two-repositories`, D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)). Ran on 2026-12-10, in a run of its own: the review of Phase 6 and one stale line first; then `catalog/`, with the seventh field, `sites`; then `tools/marks`, the three patterns defined once, which `tools/publish` reads from the same commit; then the four tools, each in a commit of its own with the files its command writes, as [§13](06-change-log.md#2026-12-10--step-71-recorded-the-ground-truth--catalog-toolsmarks-toolsscenario-toolsaudit-toolscoverage-and-toolssize-ac16) records. Phase 7 is in three runs, and this is the first.
7.2. The companion PR on VCX-nestjs (D-12). Not made at the head of 2026-12-16, and waiting for the owner's word: [D-12](02-decisions-and-rules.md#d-12--the-companion-change-to-vcx-nestjs) and [OQ-4](05-completion-and-prompt.md#10-open-questions), which the owner approved on 2026-12-04, have Step 1's lead open a companion pull request on VCX-nestjs that adds the five catalogue fields to its schema and `top10_2025` to its 77 entries, VCX-go's schema being the superset until it merges. The change is the owner's; the lead of the Go lab makes none of it and enters none of its folders for it.
7.3. `postman/` and the Newman script (AC17). Ran on 2026-12-11, in the fourth run of Phase 7: four functional collections under `postman/`, and the one command that proves them, `GOWORK=off go test -count=1 -tags collections ./tests/collections/...`, in a clean clone — exit 0 in 10 seconds, 12 requests and 30 assertions, none not held, nothing left behind; and the application's workflow given the job that runs them (`1254739`, `6aa27a2`), as [§13](06-change-log.md#2026-12-11--step-73-74-and-710-recorded-the-api-collections-and-their-one-command-the-workflows-of-both-repositories-and-ci-green-on-this-pull-request-ac17-ac19-ac22-ac26) records.
7.4. CI (AC19). Ran on 2026-12-11, in the same run: the key's workflow, `.github/workflows/ci.yml`, with five jobs on every pull request and on `main` (`9e43189`); its first run on GitHub, 48717283267, red by one job, and the test that made it red cured (`d4959d2`); its second run green on this pull request, 48723416785, 830 second(s) in all; and the audit's check let to block, with the times measured on the runner in the comments of both workflows (`8ec41d1`), as [§13](06-change-log.md#2026-12-11--step-73-74-and-710-recorded-the-api-collections-and-their-one-command-the-workflows-of-both-repositories-and-ci-green-on-this-pull-request-ac17-ac19-ac22-ac26) records.
7.5. Documentation from the run log (AC20). Ran on 2026-12-16, in the fifth run of Phase 7: `AGENTS.md` "Repository commands", a table of eighteen rows, each command run first in a clean clone and read against an Evidence line of the run log; and the key's three documents for a reader, `docs/setup-and-testing.md`, `README.md` and `SECURITY.md`, the guide naming no command the run did not run, as [§13](06-change-log.md#13-implementation-and-review-change-log) records.
7.6. `internal/labtest`: the function that makes the swapped copy, in a key-only file, built and tested with the build tag `swapped`, and the constant `Swapped` (D-15, AC26). Then the pattern switch line in each service's pattern RPC (D-15, AC22). Ran on 2026-12-10, in a run of its own, the second of Phase 7: what the review of the first run raised first; then the package of the patterns moved to `internal/launcher/marks`, which the harness can import; `Swapped`, `SwappedCopy` and their tests; the three lines; two kept tests that read Git's index made to skip where the tree is not a Git working tree, and the suites run in the copy by one test of the harness; the record, as [§13](06-change-log.md#13-implementation-and-review-change-log) records.
7.7. The tests that Phases 1 to 3 wrote into files the publication keeps and that assert a refusal or a containment of a counterpart — [§7](03-criteria-and-tests.md#where-a-test-that-asserts-a-refusal-lives)'s table names them — move to key-only files, each beginning with the marker, with the helpers only they use; what one holds of honest answers may stay (AC22). It is before the tree is first published, and the check's rule 8 proves it there. Ran whole on 2026-12-08, the tests and [the comments](02-decisions-and-rules.md#the-comments-of-this-step), before the first publication; rule 8 waits for 7.8's rest.
7.8. `tools/publish/`: the publication and the check, key-only (AC22 to AC25). Its first version ran on 2026-12-08, with its tests; the check's rules 6 to 8 waited for 7.6's fixtures. Its rest ran on 2026-12-10, in the third run of Phase 7: the rules 6, 7 and 8 with what they read in the key, and `check -repo`; the staged tree built, tested and checked before anything is written, with one list of steps held to the application's workflow; the path of `-out` judged by `os.SameFile`; and seven small things the runs before left, as [§13](06-change-log.md#2026-12-10--step-78-recorded-the-checks-rules-6-7-and-8-the-publications-run-before-it-writes-and-seven-small-things) records.
7.9. `application/` and its six files; the README's list rendered from the catalogue (AC22). Ran on 2026-12-08.
7.10. CI's two jobs: the published tree and the swapped copy; the application's own workflow, written in `application/` (AC22). The application's own workflow ran on the clean repository on 2026-12-08, three times, as [§13](06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github) records; the key's two jobs wait for 7.4.
7.11. Run: the whole of §6 from a clean clone in a temporary directory; `git diff main --stat` (AC21). Ran on 2026-12-16, from a clean clone of `2146c85`: each criterion with the proof its row names, the negative runs each in a clone of its own, the publication and the swapped copy; and `git diff main --stat` read path by path against §3, one path outside its table, taken by its row, as [§13](06-change-log.md#13-implementation-and-review-change-log) records.

### Skeleton: `module layout`

```text
go.mod                      # root: tool directives, tools/, tests/
internal/<lib>/go.mod       # seven shared modules, their files as the port map names them (D-14)
proto/go.mod                # common/v1 + <service>/v1, generated code beside
<service>/go.mod            # replace ../internal/<lib>, replace ../proto
<service>/cmd/<service>/main.go
<service>/internal/server/  # the gRPC server; server.go holds New
<service>/internal/api/     # the handlers, methods of *api.Server, one per RPC
<service>/internal/store/   # the store, seeded at start
<service>/test/             # integration tag
gateway/server/             # the HTTP listener and the GraphQL server; each hardened value in a file of its own
gateway/graph/              # a resolver's code in its domain file; generated/ is gqlgen's, committed
gateway/rest/               # the REST handlers
gateway/clients/            # the three gRPC clients; graph_call.go and rest_call.go
application/                # the six files of VCX-go that are not copied from the key's root, each at the path it takes there (000a, D-14)
├── README.md               #   where the answers are, in its first lines; its list of weaknesses, rendered from the catalogue
├── AGENTS.md
├── SECURITY.md
├── LICENSE
├── .github/workflows/ci.yml #   the application's own workflow
└── docs/setup-and-testing.md
```

The packages and files are the port map's for everything it names, as [D-14](02-decisions-and-rules.md#d-14--the-skeleton-sits-where-the-port-map-puts-it) says: Step 1 lays the safe side where Step 2 will find it.
