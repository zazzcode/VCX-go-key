# 007-form-of-a-weakness, part 2 — decisions and rules

## Contents

- [4. Decisions](#4-decisions)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)

## 4. Decisions

Each decision answers "why this over the obvious alternative?" Three words are used throughout. The **weak line** is the line that carries the flaw, in a file the publication keeps. The **safe path** is what the operation does in the key when the lab runs safe: the code of Step 2a, in a file only the key has (001a-the-switch, D-4 and D-5). A **scenario** is one row of a service specification's scenario table, with its ID.

### D-1 — One scenario, one commit, holding six things

**Decision.** A commit of this step holds, for one scenario and for no other:

1. **The weak line**, in the place the row's Sink cell names, with its marker at the end of the line. Where the row's sink is a setting, the weak value is set on the line of the start that assembles what the process runs with, and the marker stands on the sink's line, which reads it ([D-9](#d-9--a-settings-weakness-the-value-on-the-starts-line-the-marker-on-the-sinks)).
2. **The safe path**: the code that stood there, moved whole into a file only the key has.
3. **The test**, key-only, which proves the exploit with the lab vulnerable and the refusal with the lab safe.
4. **The write-up**, under `docs/vulnerabilities/<family>/<ID>.md`.
5. **The catalogue entry**, in the service's fragment `.zazz/ephemeral/007-<service>-catalogue.json`.
6. **The silenced linter**, `//lint:ignore <check> <ID>`, over the sink line — only where the linter would warn, and never for any other line.

**Why.** A reader of the key's history meets a weakness whole: the code, its answer, its proof and its page in one diff. Split, the write-up would describe a line that had moved and the test would prove a flaw that was being changed. Rejected: one commit a family, which cannot be reverted a scenario at a time and reads as a wall.

### D-2 — The weak line takes the place of the safe line, where the port map says

**Decision.** The weak line stands in the file and the function the row's Sink cell names — at each site it names — and takes the place of the safe line Step 2a wrote there. The marker is a comment at the end of that line: `// <ID> / CWE-<n>: <what happens, in a few words>`. Nothing else in the file changes, and nothing in it is renamed: the operation keeps the name the API gives it. In a file the publication keeps, the ID stands on that marker and on the silenced linter alone.

**Why.** 001a-the-switch, D-2: `VCX-go` is the code the application is built on, so the weakness is that code. The port map has fixed the place of every sink since Step 0, and a reviewer checks a scenario against its row by the file and the function. A weakness written somewhere else would be a row made untrue.

### D-3 — The safe path is moved, not rewritten

**Decision.** The code Step 2a wrote for the operation goes, as it is, into the key-only file of its package as a method of the key-only type (001a-the-switch, D-4), with the ID on its first comment line. Where the weak line is in a helper, the helper goes too, and the method is the handler as it was, calling the helper as it was. What the method does is what the row's Switch cell says, in the three cases of [000a, D-3](../000a-two-repositories/02-decisions-and-rules.md#d-3--what-the-swapped-line-does): the protected counterpart, called directly; the counterpart through a key-only adapter; or the operation's own code with the counterpart's technique. A safe path may stand in a key-only file of its own, named for its operation — the file the Switch cell names where it names one.

**Why.** The code exists, is tested and is the fix. Moving it keeps the safe path and the write-up's snippet the same text; rewriting it would make two safe versions of one operation, and one of them untested. It is also what makes this step cheap: one line changes in a published file, and a file is added or grows by a method.

### D-4 — The test proves both modes, and the functional tests are not touched

**Decision.** One test a scenario, in a key-only file under `<service>/test/scenarios/`, named for its family. It starts the service — or, for a row whose technique crosses the gateway, the lab — in each mode and asserts by the mode it asked for: **vulnerable**, the exploit and what was gained; **safe**, the same request at the same entry refused by the counterpart the row names, and the honest use of the operation answering the same API. The counterpart's own entry is asked with the identical payload in both modes. A setting's test asserts the exploit in the vulnerable mode and the hardened value in the safe one. The payload is harmless: it gains a marker, `42` or `zazzles-lab-marker`, and nothing real.

No functional test of `VCX-go` is changed by a scenario's commit. Those tests pass in both modes, and that is the proof that the weakness changed no honest answer.

**Why.** The owner's decision of 2026-12-06: the tests of `VCX-go` send only safe inputs and mark no operation. In the key, one test in both modes is the whole proof: the flaw works, the counterpart defeats it, the feature is intact. A functional test that failed in the vulnerable mode would say the weakness is not the row's: an honest request would get a different answer.

### D-5 — The write-up: eight sections, always in the same order

**Decision.** A write-up is `docs/vulnerabilities/<family>/<ID>.md`, a key-only file, of about one to two hundred lines, with these sections, in this order and under these headings, so that a reader finds the same thing in the same place in every one:

1. **What it is.** Three to six sentences in plain words: the operation, the input it takes, what goes wrong, and what someone gains who sends it. No scanner's word without its meaning beside it.
2. **The class.** The CWE with its name; the OWASP 2025 line and the 2021 and API lines; the scanner that must report it; the span.
3. **Where.** A table with four rows: the entry — the route or the field, and the caller it asks for; the sink — the file, the function and the line; every other site the row names; and the safe path — the key-only file and its method. The line is read at the commit that adds the scenario and again by the lead before each publication, for a line moves and a function's name does not: both are named.
4. **How it is exploited.** The request in full — the method, the path, the headers and the body, or the GraphQL document — with its harmless marker; what was gained; and the reproduction that ran, with the day it ran.
5. **What defeats it.** The protected counterpart — its route or its setting — and the scoped claim in one sentence: "this pattern defeats this flaw for identical input", never "secure in general". Why the refusal came, in the counterpart's own terms.
6. **The fix.** A code snippet: the weak line and the line that takes its place, as a diff of at most about forty lines, copied from the safe path's code and never invented. Where the fix is a big refactor, the changed files instead ([D-6](#d-6--what-a-big-refactor-is)).
7. **How to see both.** The two commands that start the lab — safe, and vulnerable by the variable — and the test that proves each mode.
8. **The evidence.** The test file; the request of Step 3 once it exists; the catalogue entry.

**Why.** The owner's words: "an answer key for each vulnerability, pointing at the files, with code snippets of the fix". A fixed order is what makes a hundred and one pages one document rather than a hundred and one: a reader who has read one knows where to look in the next, and a reviewer can check a page section by section. Rejected: the form of the first lab's write-ups, which grew by family; and a generated page, which cannot say in plain words what someone gains.

### D-6 — What a big refactor is

**Decision.** The fix is a big refactor when any of these holds: it changes more than one function; it changes a request or a reply, so that the proto changes; or its diff is more than about forty lines. Then the sixth section names the changed files instead of a snippet — a list, with a line on what changes in each — and still shows the weak line, and, where one line makes the difference, the line that replaces it.

**Why.** The owner's words: "unless it's a big refactor, in which case just reference the changed files". A snippet of two hundred lines is not read; a list of files is. In the key the changed files of the fix are the safe path's own files, so the list is never a guess.

### D-7 — The catalogue entry: the fields the schema asks, with `sites` naming the safe path

**Decision.** The entry is written whole in the service's fragment, with every field `catalog/catalog.schema.json` requires of an active entry: the ID, the title, the scanner, the CWE, the OWASP lines, the span, the labs, the service, the surface, the operation, `source` (the sink's file, with its function after a middle dot), `sites` (the key-only file of each site the Sink cell names), `flow`, `safeControl` and `safeControls` (the counterpart's files), `hardenedValue` where the row is a setting's, `documentation` (the write-up), `test` (the key-only test file), `expectedFinding`, and `signpost` where the operation's name gives a hint. One field waits for Step 3: `e2e`, which names a file that does not exist until then ([D-12](#d-12--the-exploit-request-and-the-end-to-end-test-are-step-3s)). The lead reads each fragment against the schema, in a scratch copy of the catalogue, before the pull request is marked ready; the merged catalogue and the expected findings are written by command in Step 3.

**Why.** The entry is what the tools read and what a score is made from: a field left out is a finding no scanner is expected to report. The fragment, not the merged file, because four builders never write one file, and because the expected findings are generated, never hand-edited (the seventh invariant).

### D-8 — The flaw is load-bearing

**Decision.** For one scenario a family, in a scratch change the lead never commits, the weak line is put back as the safe line in the published file; the exploit test, run in the vulnerable mode, fails; the scratch change is discarded. The reading is in the run log with the test's words.

**Why.** The plan's success criterion SC8: no scenario can be removed by a well-meaning refactor without a test failing. A weakness whose test passes with the flaw removed proves nothing. One a family is the least that shows each technique is held by its test; every scenario is held by the test's being red before its weak line is written ([part 4, step 2](04-execution-sequence.md#the-nine-steps-of-a-scenario)).

### D-9 — A setting's weakness: the value on the start's line, the marker on the sink's

**Decision.** For a row whose sink is a setting, two lines make the weakness, and both are plain code in `VCX-go`. The start of the process sets the weak value on the line that assembles what the process runs with — the limit, the interceptor, the listener, the registered reflection — and the function the Sink cell names reads it from the assembled value, on the option's own line: there the marker stands. So `GRPC-005` is, in the start, the field that holds `1 << 30`, and in `New`, `grpc.MaxRecvMsgSize(o.MaxRecvMsgSize)` with the marker at its end; and both cells of the owner's row stay true as written. The safe path is the hardened value, which the key-only function puts on the assembled value before anything is built from it (001a-the-switch, D-4). Nothing is imported for the weak line alone.

**Why.** In `VCX-go` the weak setting must read as a plain choice of configuration, which is what a value on a start's line is. A hardened value kept beside it in the published file would be the clue. And the sink stays where the owner's table put it: the fifteen rows whose weakness is a setting name a function inside a package — `New`, `tlsConfig`, `defaultSettings`, `ListenPlain`, `loadKeys`, `(batchTransport).Do` — and a record that moved the marker to another file would make the owner's cell untrue, which is a question and never an edit. What this needs of the foundation is said there: a setting that has a row is a field of the assembled value, set in the start's line and read where its Sink cell says (`006-foundation`, its decision on what a start assembles).

### D-10 — Nine units, by the order of the scenario tables

**Decision.** [§3](01-reading-and-scope.md#3-scope-and-review-shape)'s table: a service at a time, `accounts` first; a group of about ten to fifteen scenarios a pull request; the rows in the order of the service specification's scenario table, a family taken whole where the count allows.

**Why.** The tables are the owner's and ordered by family; a group by family has one theme for its readers. A service a pull request would be thirty commits over about eighty files, past the cap of about fifty; a scenario a pull request, a hundred and one openings.

### D-11 — The rows are the owner's: the classes of Go's own come by a specification first

**Decision.** No row is built that the owner's tables do not hold, and no row is written in them by the lead. Two matters were put to the owner with this record's first draft, and each has its answer of 2026-12-16, in the console:

1. **The classes of weakness that are Go's own.** The catalogue holds 27 rows that are new in Go — 14 Go-native, 8 `GRPC` and 5 `TLS` — and names four absences on purpose (XXE, the loop variable captured by a closure, `unsafe` and cgo, request smuggling). They are to be added: by the owner's answer between 21:48Z and 21:50Z, a detailed specification comes first, saying for each class when it is added — in which unit of Step 2b — and where it is implemented, with its protected counterpart. It is its own deliverable specification, a draft for the owner's yes; and no row is written in a table before the owner's yes to that row. The lead's twelve candidates, each with the place it could live, are that specification's material and not rows:

| Candidate | CWE | Where it could live |
| --- | --- | --- |
| A file written with permissions too open | 732, 276 | `accounts`, an uploaded document; `trading`, a report |
| A symbolic link followed out of its directory | 59 | `accounts`, a document by name |
| A check and then a use, in two steps | 367 | `accounts` or `trading`, a file checked then opened |
| A decoder of XML or gob read into `any` without a limit | 776, 502 | `notifications`, the alert feed |
| The `Host` header trusted in a link | 644 | `accounts`, the password reset |
| A JWT header trusted to name its key | 347 | `accounts`, a token decoded |
| An error left unhandled after a write | 390, 252 | `trading`, a ledger entry |
| An answer with a token left cacheable | 525 | `gateway`, a sign-in's response |
| A field name suggested in an error | 209 | `gateway`, GraphQL |
| An integer narrowed on the way | 197 | `trading`, beside INT-001's 190 |
| A slice cut by a caller's number | 125, 129 | `notifications` |
| A token from a weak random source | 338 | `accounts`, a remember cookie's value |

**On 2026-12-17.** The specification is `008-go-native-weaknesses`, and by the owner's word of that day in the console — to do the lead's recommendation and not to wait — eight of the twelve are rows, written in the owner's three tables: `FS-006`, `FS-007`, `DESER-004`, `REDIR-002`, `AUTH-006`, `ERR-003`, `COOKIE-004` and `INT-002`, each built in the unit of the row it stands beside. Four are no row: 59 is the vehicle of `FS-007`, 209 is carried by three rows, 125 is `GRPC-008`'s own line, and 338 is `CRYPTO-002`'s, the remember cookie being signed.

2. **The share of safe routes.** It stays about 60%: the port map as it stands, 117 of 191 operations safe and 74 weak; 119 of 195 and 76 with the eight rows of `008-go-native-weaknesses`, 61.0%. The owner said so between 21:44Z and 21:48Z, because more examples are to be added. No list of operations that would become weak is made, and the fourth of [part 5](05-completion-and-prompt.md#10-open-questions)'s open questions is closed.

**Why.** The tables are the owner's; a cell made untrue is a question and never an edit. A specification before the rows lets the owner read each class with its place, its counterpart and its cost before a line is written — a scenario built is a row made, and unmaking it is the first invariant's business. Rejected: a list of twelve names for a yes; it says nothing of when or where, which is what a builder needs and what the owner asked to see.

### D-12 — The exploit request and the end-to-end test are Step 3's

**Decision.** A scenario's commit holds no Postman request and no end-to-end test: both are written in Step 3, in the collection of the exploit requests, which is key-only, and in `tests/e2e/`. The entry's `e2e` is filled in the commit that writes that test.

**Why.** The plan puts both in Step 3, with the first lab's collection and the spans; a request is written once, against a gateway that serves every weakness. Moving them here would put them before the gateway's own weaknesses exist.

### D-13 — A weakness is hard for a static scanner to find

**Decision.** The owner's requirement of 2026-12-16, in the console: a weakness is written so that a static scanner finds its vulnerable code or pattern hard to find. The requirement shapes the weak line and nothing above it: the weakness keeps its operation, its CWE, the sink and the span its row names ([D-2](#d-2--the-weak-line-takes-the-place-of-the-safe-line-where-the-port-map-says)), and it is as exploitable as its row says, which its test proves in both modes ([D-4](#d-4--the-test-proves-both-modes-and-the-functional-tests-are-not-touched)). A builder keeps four points, inside the six things of [D-1](#d-1--one-scenario-one-commit-holding-six-things):

1. **The weak line reads as a plain choice of the code it stands in**, the way a careful programmer writes it by mistake, and not as the textbook form of the flaw: no name that tells, which the tenth invariant already asks; no comment but the marker; no literal a rule matches.
2. **The weak value travels as the code already moves values** — in a field of the request, through the store's own method, through the interface the package has — so that a scanner must follow it from the entry to the sink and cannot match the sink's line alone. Where a helper is needed, it is published code under a name that describes the feature, and it belongs to the first of D-1's six things.
3. **Where the row's counterpart checks, the weak line keeps a check that looks whole and is not**: on another field, for another form, of the length alone.
4. **The line is quiet under the two analyzers the lab runs**, `go vet` and `staticcheck`, once the marker and the `//lint:ignore` are removed as the publication removes them. Where the sink the row names cannot be written so, the silenced linter of D-1's sixth thing stands, and the write-up's first section says that a linter finds the line.

A weakness that cannot keep the four without moving its sink, changing its CWE or adding a line outside what D-1 allows is raised in the console: its row is the owner's.

**Why.** The lab is the answer key for a scanner that follows a flow across functions and files, and Semgrep CE, which reads a file at a time, is its baseline ([ADR-006](../../architecture/decisions/ADR-006-scanners-semgrep-ce-and-zazzles.md)); a weakness in its textbook form is found by the weakest of them, and the owner asked for ones that the weak miss. The fourth point is the measure, because it is the least a static analyzer does: `go vet` and `staticcheck` run on every suite, and a line they flag is a line a scanner of their kind flags too. What it does not prove is that a good scanner is fooled: neither tool runs in CI and nothing of theirs is committed, and a weakness the baseline reports at once is, by ADR-006, no defect of the row — it is the owner's to keep or to have rewritten. **The trade:** what is hard for a scanner is hard for a person too. The write-up answers that, with the file, the function and the line, the request that exploits it and the fix; and the test holds the weakness whatever shape it takes, so a shape chosen for quietness can never make the flaw stop working unseen.

## 5. Agent Implementation Rules

### Team Integration

Commit and push only to the unit's branch. Do not merge; the owner merges. Nothing is published to `VCX-go`.

### Command Working Directory

Every Go command with `GOWORK=off`, from the module it names; the repository's commands are those of [AGENTS.md](../../../AGENTS.md#repository-commands), and the lab is started in each mode as `001a-the-switch` writes there.

### Commit And Push

One commit a scenario, in the nine steps of [part 4](04-execution-sequence.md#the-nine-steps-of-a-scenario), its line in both run logs in the same shell command. A push carries whole scenarios only.

### Scope Verification

`git show --stat <commit>` lists the files [D-1](#d-1--one-scenario-one-commit-holding-six-things) names and no other; `git diff <the unit's base> --stat` lists only the module's files, its documentation folder and its fragment.

### Autonomy Boundaries

Hard constraints: the row's cells, [§2](01-reading-and-scope.md#2-invariants)'s invariants, the decisions of this part, the write-up's sections, and the halt conditions. Adaptive guidance: the skeleton's wording, a helper's name, the order of the steps inside a commit so long as the test is red first.

### Run Log

Both run logs, appended to and never rewritten: each commit, the test's words when it was red, each command's exit code in each mode, the reproduction's day, each answer of the owner.

### Execution Tracking

Local run log only.

### Lead Agent / Contributor Agent Coordination

One `service-builder` at a time, on one unit. The lead names the rows of the unit in the brief, reads each commit against its row, runs the three checks on the unit's head and the load-bearing reading of [D-8](#d-8--the-flaw-is-load-bearing), and is asked before anything shared is touched.

### Independent QA / Verification Agents

One `service-reviewer` on each axis per unit, scoped to fifty tool calls each, each reading a scenario against its row, its test, its write-up and the code.

### Halt Conditions

Stop and surface to the lead, who surfaces to the owner, if any of these occurs:

1. A row cannot be built as written, or its cells disagree with the code of Step 2a.
2. A functional test fails in the vulnerable mode: the weakness changed an honest answer.
3. The exploit test is green before the weak line is written, or stays red after it.
4. A file outside [D-1](#d-1--one-scenario-one-commit-holding-six-things)'s six needs a change, or a shared file does.
5. A weakness would leave the loopback, use a real credential or file, or send telemetry.
6. The fix would be a big refactor and the write-up's sixth section cannot name the changed files.
7. The same automated test fails three iterations in a row.
8. A weakness cannot keep [D-13](#d-13--a-weakness-is-hard-for-a-static-scanner-to-find)'s four points without moving its sink, changing its CWE or adding a line outside what [D-1](#d-1--one-scenario-one-commit-holding-six-things) allows.
