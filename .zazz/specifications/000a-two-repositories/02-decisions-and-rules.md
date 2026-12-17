# 000a-two-repositories, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Two repositories, one application](#d-1--two-repositories-one-application)
  - [D-2 — Where a switch line is](#d-2--where-a-switch-line-is)
  - [D-3 — What the swapped line does](#d-3--what-the-swapped-line-does)
  - [D-4 — Nothing safe is a comment, and the weak operation is the code](#d-4--nothing-safe-is-a-comment-and-the-weak-operation-is-the-code)
  - [D-5 — A file that exists only for the key begins with the marker](#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker)
  - [D-6 — The switch line's exact form](#d-6--the-switch-lines-exact-form)
  - [D-7 — Both wirings are proven, and the harness makes the swapped copy](#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)
  - [D-8 — The module path stays `github.com/zazzcode/VCX-go` in both](#d-8--the-module-path-stays-githubcomzazzcodevcx-go-in-both)
  - [D-9 — Invariant 12 keeps its meaning](#d-9--invariant-12-keeps-its-meaning)
  - [D-10 — The plan's words](#d-10--the-plans-words)
  - [D-11 — No command that has not been run is documented](#d-11--no-command-that-has-not-been-run-is-documented)
  - [D-12 — What the publication does, step by step](#d-12--what-the-publication-does-step-by-step)
  - [D-13 — The check](#d-13--the-check)
  - [D-14 — The folder of the application's own files](#d-14--the-folder-of-the-applications-own-files)
  - [D-15 — Which files exist only for the key](#d-15--which-files-exist-only-for-the-key)
  - [D-16 — Who publishes, when, and what changes on GitHub](#d-16--who-publishes-when-and-what-changes-on-github)
  - [D-17 — This change writes no code](#d-17--this-change-writes-no-code)
  - [D-18 — What the README of `VCX-go` names](#d-18--what-the-readme-of-vcx-go-names)
  - [D-19 — The catalogue marks a name that gives a hint](#d-19--the-catalogue-marks-a-name-that-gives-a-hint)
  - [D-20 — The tests of `VCX-go` send only safe inputs](#d-20--the-tests-of-vcx-go-send-only-safe-inputs)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Two repositories, one application

**Decision.** `VCX-go-key` is the answer key: everything the plan describes today, plus, for every row that has an entry, its safe path in a file only the key has, joined by the switch line of its process's start ([D-2](#d-2--where-a-switch-line-is); since [001a-the-switch](../001a-the-switch/README.md), 2026-12-16). `VCX-go` is the weak application with no answers in it, produced from the key by the publication, which removes the five things of [D-12](#d-12--what-the-publication-does-step-by-step) and nothing else. **The application stays whole in both**: every operation the plan gives the exchange is in `VCX-go`, weak and safe alike, and no safe code is ever removed from it.

That `VCX-go` holds no answer is the owner's decision of 2026-12-06, in chat. That the application stays whole is the lead's default, awaiting the owner's yes: the owner restated the architecture that day — "1 gateway graphql microservice and 3 star pattern microservices" — and did not contradict the reading when the lead stated it; asked for a suggestion on the app's normal features staying beside the weak ones they were copied from, the lead suggested that they stay ([part 5, for the owner](05-completion-and-prompt.md#for-the-owner)).

**Why this over the alternative.** The owner's words for `VCX-go` — "we would not even have the safe twin routes and code" — read to the letter, remove from it every safe operation that is a counterpart: about 60 of the 117, by the lead's count from the port map's Counterparts cells. Those are also the exchange's ordinary features: `signIn`, an operation of its own, is `quickSignIn`'s counterpart. Removing them removes features, not answers. It would end API parity with `VCX-nestjs` (G1), put SC12 — `VCX-nestjs`'s own collection passing against `VCX-go` — out of reach, and break the one UI that is to serve both applications. What tells a student which operation is weak is not that the safe operation is there next to it; it is the five things. The literal reading stays the owner's to choose: one line in the pull request, [part 5, for the owner](05-completion-and-prompt.md#for-the-owner).

### D-2 — Where a switch line is

**Decision.** Since [001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it) (2026-12-16) a **switch line** is one physical line of live code in the start of a process, and there is one in each: in the three services and the gateway today, and from Step 3 in the lab's start. It stands after the value the start assembles is made and before anything is built from it, and it names the key-only function that joins every safe path of the process ([D-6](#d-6--the-switch-lines-exact-form) gives the form). What a row has is its **safe path**, code that runs in a key-only file, where the row's Switch cell of the port map says:

- The weak operation's own handler: for a row sunk in a service, a method of the key-only type that embeds the service's own handlers (`safeServer` over `(*Server).X`); for a row sunk in the gateway, its resolver, handler or server package, as the foundation gives each its place ([001a, D-4](../001a-the-switch/02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names)).
- Where the sink is a helper the port map says is "called by" a handler: the helper is what exists twice, published with the weak line and key-only with the safe one, and the handler is thin. A helper that every handler of a surface calls is named by the row's Switch cell by file and by route or field.
- For a setting, an interceptor or an option: the hardened value put on the value the start assembles, which the start sets as `VCX-go` has it.
- A row whose Sink cell names two sites has a safe path at each. Seven rows have two sites, and each names both in its Sink cell: `TLS-003`'s second site is the lab's start's dial line, whose safe path the lead writes in Step 3 ([D-7](#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).
- **None** in one case alone: where nothing wires the weak operation to an entry and a direct gRPC caller picks the RPC. The row says so in its Switch cell and names the counterpart RPC a caller uses instead. One row of the 101 is of that case, `GRPC-006`.

The port map's Switch column, after Counterparts, says row by row which operation's safe path the row holds and what that path calls; its cells keep their text and are read so ([001a, D-10](../001a-the-switch/02-decisions-and-rules.md#d-10--the-port-maps-switch-column-keeps-its-cells-its-reading-changes)).

**Why.** The owner's student is to see the difference at the same route: with the lab safe the counterpart answers there, with the lab vulnerable the weak operation. The owner's words of 2026-12-16 settle that the code carries no clue and that one variable switches the whole lab, and 001a's D-3 settles why the one line stands in a process's start and nowhere else. The safe path stands where the weak operation is, for the reason it always had: in the counterpart's file it would hide code that both repositories need live ([D-4](#d-4--nothing-safe-is-a-comment-and-the-weak-operation-is-the-code)); in the route registration it would make the weak operation answer at the counterpart's route, and the API would change under the student; in a file read at start it would be a setting outside the code, which is what invariant 12 forbids as a counterpart. A site left without its safe path would stay weak when the lab runs safe, so each site the Sink cell names has one. A safe path, at the entry, is also the least a map can state.

### D-3 — What the swapped line does

**Decision.** Since 001a-the-switch (2026-12-16) this is what a row's **safe path** does, where before it was what the line that took the weak line's place did; the heading keeps its words of 2026-12-06, for documents outside this folder link to its anchor ([001a, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)). A safe path is one call, or one assignment, and it is one of three things:

1. **The protected counterpart, called directly** — the function or RPC the row's Counterparts cell names — when the request and the reply are the same, or are made the same by the builder's proto: a twin RPC may reuse its counterpart's request and reply messages, which is preferred. For a setting, the safe path applies the hardened value that counterpart holds.
2. **The counterpart through a short adapter** where the API gives the twin and the counterpart different requests or replies, and where the counterpart is reached through a package the handler's file does not already import for its live code. An adapter is a function of the handler's own package, in a file of its own, key-only, named for its operation and never for its flaw. It composes existing safe operations and holds no logic of its own: it converts values and nothing else.
3. **A key-only copy of the weak operation** where the counterpart cannot serve the weak operation through a short adapter. The copy is the weak operation's own code with its weak line replaced by the counterpart's technique, so the route keeps its own API. The row's Note cell says so in one sentence and names the line that differs.

The first two are one rule: the call is direct when nothing needs converting, and goes through an adapter when something does.

**Why.** The counterpart is already written, tested and claimed in its own right (ADR-012; invariant 3). A second implementation inside the safe path would be safe code that no scenario tests as a counterpart, and a safe copy that drifts from the tested one. An adapter converts values and nothing else, so the safe path does what the counterpart does when it is called directly. It also carries the import the safe path needs, where the published file may import no package only the key has. The copy is admitted for one reason: a route whose counterpart cannot serve it would otherwise have no safe path, and its weakness would stay live when the lab runs safe. The counterpart may be the administrator's where the route is public, or another operation altogether; an adapter that reshaped its answer would hold logic of its own. So the copy keeps every line of the weak operation but the weak one, which takes the counterpart's technique; its unit test is its one caller, as an adapter's is. Rejected: keeping the weak handler running and only hiding the route, which leaves the flaw exploitable with the lab safe; a row without a safe path because its counterpart is another operation, which leaves that route weak when every other is safe.

### D-4 — Nothing safe is a comment, and the weak operation is the code

**Decision.** Nothing safe is commented out, for a row or for anything else. The weak operation is the code the application is built on, written once in the files the publication keeps, with the marker on its weak line; each row's safe path stands at each site its Sink cell names, in a key-only file. The counterpart's code is live code in both repositories: compiled, linted and tested on every change, and so is every safe path in the key, for nothing is built only under a tag. The key runs vulnerable by default (`VCX_LAB_MODE` unset or `vulnerable`) and safe as a whole with `VCX_LAB_MODE=safe`; any other value ends the process before it listens, and `VCX-go` has the one mode, for it does not read the variable ([001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-2--the-vulnerable-path-is-the-code-the-application-is-built-on-every-safe-path-is-in-files-only-the-key-has), 2026-12-16).

**Why.** The owner's words for the key were "all the twin safe routes commented out". Read as code, that would leave every counterpart uncompiled and untested until a student swapped it, and the shared UI calls the safe operations as they are; on 2026-12-16 the owner asked for no commented lines and no clue in the code, and on 2026-12-17 that the key run vulnerable by default. So nothing is a comment, and both paths are code: the weak one where `VCX-go` has it, the safe one in a file `VCX-go` does not. As the key starts, the weak operation answers, because the key is the lab scanners are measured on: every expected finding, every end-to-end attack and SC8's "No scenario can be removed by a well-meaning refactor without a test failing" depend on it (invariant 1); with the lab safe each is refused, and the same tests prove that ([D-7](#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). Rejected: both paths in the published code behind an `if`, the loudest clue a tree can hold; the key committing the weak lines commented and the counterparts live at the twins' routes.

### D-5 — A file that exists only for the key begins with the marker

**Decision.** A **key-only file** is a file whose whole reason to exist is an answer, or what writes, checks or removes one; [D-15](#d-15--which-files-exist-only-for-the-key) lists them. The publication removes it whole. When it can carry a comment, its first line is the marker, and nothing else is on that line:

| The file | The marker, as its first line |
| --- | --- |
| Go, and any text file whose line comment is `//` or `#` | `// key-only: <path>` or `# key-only: <path>` |
| Markdown | `<!-- key-only: <path> -->` |

`<path>` is the file's own path from the repository root, as `accounts/test/scenarios/auth_test.go`. In a Go file a blank line follows the marker unless a build constraint comes next, so that it is never the package's doc comment. The publication refuses a file whose marker names another path, naming the file. A marker anywhere but the first line marks nothing: the check refuses it in what would be published.

A file that can carry no comment — JSON, a binary, a file that must begin with something else (front matter, a shebang) — is not marked. **It is removed by its path**: it sits under one of the paths of [D-15](#d-15--which-files-exist-only-for-the-key)'s second table, which the publication drops whole before it reads a file. A builder never creates such a file outside those paths; one it needs is the lead's to add there, and until then the builder stops ([Halt Conditions](#halt-conditions)).

**Why.** A marker in the file travels with the file: a copy, a move or a rename keeps it key-only, and a reader of the key sees what it is without a list. A list alone would drift the first time a file was added. The files that cannot carry one are few and of one kind — the catalogue, the expected findings, the exploit requests, the plan — and each already sits in a folder of its own, so the path is the marker. Rejected: a sidecar file per key-only file (twice the files, and a sidecar that can go missing); a member of the JSON (the catalogue's schema and Postman's format are not this plan's to extend for this).

### D-6 — The switch line's exact form

**Decision.** A switch line is one physical line of live code, a plain assignment whose line comment is exactly `//switch`, with no space after the slashes — its form since [001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it) (2026-12-16), where before it was a line comment beginning with that prefix under the weak line. Illustrative, the start of `accounts`:

```go
	options := server.Options{Material: material, InternalToken: cfg.InternalToken, Accounts: handlers, Lab: handlers}
	options = api.WithSafePaths(options, labconfig.Environ()) //switch
	srv := server.New(options)
```

- It stands in the start of a process, after the value the start assembles is made and before anything is built from it or any listener opens: in the four `cmd/` files the ground-truth check names, one line in each, and from Step 3 in the lab's start.
- Three rules, each one the proof 001a records showed to be necessary: **it names no package its file does not already import for its own code**, for a published file cannot import a package only the key has; **it uses no value that the start does not already hold and use**; and **it carries no error check of its own**, for `gofmt` splits an `if` with a body over three lines — the function it names ends the process itself when the value of the variable is wrong.
- **No scenario ID stands on it**, and no row has a line of its own: one line serves every row of its process. In a file the publication keeps the ID is on the sink line's marker alone, with the `//lint:ignore` over it.
- What it calls is the key-only function of a package the start already names — for a service `api.WithSafePaths`, in the handlers' package — which reads the variable and answers the value with every safe path of the process in place, or as it came when the lab runs vulnerable. What a safe path does is [D-3](#d-3--what-the-swapped-line-does).
- Step 1's pattern had one switch line of the old form in each service, with no row and so no ID; its safe paths are now the key-only files `safe_paths.go` of the four packages, the three services' each the same call as its published method ([§8.2](04-execution-sequence.md#82-where-later-work-lands); [001a, D-4](../001a-the-switch/02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names), as built).

The publication drops each line whole; nobody writes one in `VCX-go`, and nobody guards one in the key.

**In a file the publication keeps, a scenario ID is written in two places only, and the publication removes both**: the sink line's marker; and the `//lint:ignore` line directly over a sink line, whose reason the lint rule of `AGENTS.md` makes the scenario's ID. Nowhere else: not in another comment, a test name, a document under `docs/`, or a request. In a key-only file it may be written anywhere.

**Why this form.** No space after the slashes is how a line addresses a tool in Go (`//go:build`, and the `//lint:ignore` the conventions of this repository already use), and no comment a person writes begins that way: the tool cannot mistake a sentence for a switch line, and nobody's comment is removed by accident. One physical line of live code is what the publication drops whole, and a plain assignment is what stays one line under `gofmt`. That the line is code and not a comment is 001a's D-2 and D-3: a commented line says, in a file `VCX-go` keeps, that there is another way to run, and nothing in `VCX-go` may. The ID left the line with the line's old form, for the line is one to a process; the ground-truth check counts the lines by the files that hold them, and reads a row's safe path by its `sites` instead ([001a, D-9](../001a-the-switch/02-decisions-and-rules.md#d-9--the-catalogues-sites-name-the-files-that-hold-the-safe-paths); [AC16](03-criteria-and-tests.md#62-carried-into-later-steps)).

### D-7 — Both wirings are proven, and the harness makes the swapped copy

**Decision.** Since [001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-6--both-modes-are-proven-by-two-runs) (2026-12-16) both modes are proven by two runs; the heading keeps its words of that day's record, for documents outside this folder link to its anchor. In the key, every suite that starts the lab or a service runs twice: once as the key starts by default, vulnerable, when each attack succeeds; and once with `VCX_LAB_MODE=safe` in the environment of the lab, when the whole suite passes again: each scenario's test asserts the refusal at the weak operation's own route, and the honest use of every operation answers the same API. The second run is one command of the harness and one job of the workflow; no test reads a build tag, and the copy of the tree, the tag `swapped`, the constant `Swapped`, the function that made the copy and their tests are gone. `VCX-go` has one mode and runs each suite once. The proof is Step 3's; [001](../001-foundation/README.md)'s phase 7 laid the harness's part, as Step 1 built it.

**One test per scenario, passing in both modes.** A scenario's test is key-only, starts the lab in each mode and asserts by the mode it asked for — vulnerable, the exploit, what was gained; safe, the refusal, and the honest use still answering at that route. The counterpart's own route is tested in both modes, with the identical payload. So no harness reads a test's name or its parts, and no test is expected to fail.

**The scenario collections run with the lab vulnerable only.** The exploit requests are run by Newman against the vulnerable lab: their scripts assert what was gained. The functional collections are run in both modes, and VCX-nestjs's own gateway collection against each ([AC15](03-criteria-and-tests.md#62-carried-into-later-steps)).

**The launcher's probe is `TLS-003`'s second site.** As [B5](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) has it, Step 1's launcher probes every service over mTLS, Step 2a opens `TLS-003`'s cleartext listener, and Step 3 points the launcher's probe of `accounts` at it: with the lab vulnerable, the probe dials that listener, and that is the weakness, as the owner's row says — the listener is there "for the launcher's health check". The probe's dial line, in the lab's start, carries the row's second safe path, and the lab's start gains its switch line with it: with the lab safe it dials the TLS listener with the `launcher` certificate, under the authority the launcher made, as Step 1's probe already does ([001](../001-foundation/README.md)'s AC10, which [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns)'s edit keeps for every service but `accounts` as committed). The lead writes that safe path in Step 3, with B5; the [accounts map page](../../project/port-map/accounts.md#2a-switch-lines) names the dial line in the row's Sink cell as its second site, and says what it calls in its Switch cell and its Note.

**A readiness signal may rest on a weakness only when its safe path stands with it.** With the lab safe the probe speaks TLS and the lab is found ready, though the cleartext listener is closed. A readiness signal that rested on a weakness whose safe path was not there would report a safe lab as not ready. This is the lead's default, awaiting the owner's yes ([part 5](05-completion-and-prompt.md#for-the-owner)); the owner's table is true as it stands, for the health check speaks TLS with the lab safe.

**Why two runs, and no copy.** Both paths are compiled always, so the copy had nothing left to do: it was made to swap comments, and no comment is swapped. It cost a build of every suite from a second root and a constant by which a test told the trees apart, and two files of the harness that the publication kept described the copy and the switch line in their comments, and so reached `VCX-go`. The second run needs no copy: the test of the harness sets the variable in its own environment, and each process the suites start inherits it, for the launcher sets nothing in a child's environment — so a lab a suite starts is one mode, as a whole.

### D-8 — The module path stays `github.com/zazzcode/VCX-go` in both

**Decision.** No module path, import or generated file differs between the key and `VCX-go`. `VCX-go-key` is the name of a repository, never of a Go module.

**Why.** The published tree is to differ from the key in the five things and in nothing else. A module path is in every import of every file and in the code `buf` and gqlgen write, which invariant 7 says is never edited by hand. Nobody imports these modules — each is reached through `replace` — so a path of the key's own would rewrite every file and write the generated code twice, to buy nothing. Rejected: `github.com/zazzcode/VCX-go-key/…` in the key.

### D-9 — Invariant 12 keeps its meaning

**Decision.** A `GRPC` scenario's counterpart is still an interceptor or a server option, never a comment. The hardened value is code that runs: in the services that are not the row's sink, as today, and in the row's own service once the lab runs safe. The row's safe path is that hardened value put on the value the start assembles, in a key-only file; it is never a comment, and a comment is never the counterpart itself.

**Why.** A commented line can be read as the counterpart "being there" while nothing runs, which is the fault invariant 12 was written against. Saying where the hardened value runs, in both modes, keeps the invariant true in a repository whose published code holds the weak line. Rejected: relaxing invariant 12 to admit a switch line as the counterpart, under which a row could be done with no protecting code running anywhere.

### D-10 — The plan's words

**Decision.** This design adds three terms and one adjective, and coins nothing else. The words, and what each means here: **protected counterpart**, the safe operation a row's Counterparts cell names — the owner says "safe twin"; **twin**, what it has meant in the plan, the weak near-copy, in files of its own; **switch line**, the line of [D-6](#d-6--the-switch-lines-exact-form); **safe path**, a row's own code that runs with the lab safe, where [D-2](#d-2--where-a-switch-line-is) says (since [001a-the-switch](../001a-the-switch/02-decisions-and-rules.md), 2026-12-16, where before the term was **pair**, a live line and the switch line under it); and **key-only**, the one new adjective, a file of [D-5](#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker).

Everything else is a word the plan already uses, in its own meaning: the publication and the check are what the tool does; the two modes are the key's, vulnerable and safe, one variable deciding between them; the five things are what invariant 15 lists; the application's own files are the files of `VCX-go` that are not copied from the key's root.

**Why.** A builder, a reviewer and a student each read a dozen documents, and a second word for the same thing is read as a second thing. The owner's "safe twin" and the plan's "twin" already point two ways, which is the one place a reader can stumble, so the table says it once. "Safe path" is named because a row's safe side is no longer a line to swap: it is a method or a setting in a key-only file, and the switch line is one line to a process. Rejected: words of its own for the publication, the check, the modes and the folder.

### D-11 — No command that has not been run is documented

**Decision.** `go tool publish` does not exist; Step 1's phase 7 builds it. Until it has been run it is written as planned, and no document gives a command line for it, for the check or for the swapped copy. This specification says what each does and what proves it. The command lines enter `AGENTS.md` "Repository commands" and `docs/setup-and-testing.md` only after they have been run, with their output read.

**Why.** Invariant 9. A command line written before the tool exists would be a guess, in the one section every agent trusts.

### D-12 — What the publication does, step by step

**Decision.** The publication is one run of the tool by which the tree of `VCX-go` is made from the key's, and two publications of one commit give byte-identical trees. In order:

1. **Read what is committed.** The tracked files of one commit of the key's `main`, given as a clean clone at that commit: nothing untracked, nothing from a working tree with a change to a tracked file. It writes into a new, empty directory, and nothing inside the key's tree.
2. **Drop the paths** of [D-15](#d-15--which-files-exist-only-for-the-key)'s second table, whole, before any file is read.
3. **Copy the rest, and drop every key-only file:** each file whose first line is the marker. A marker that names another path refuses the publication, naming the file.
4. **Drop every switch line:** each line whose line comment is exactly `//switch`, whole; the `gofmt` of step 5 follows as it does ([001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-7--what-the-publication-removes-and-what-its-check-proves), D-7).
5. **Strip each sink marker and every `//lint:ignore` line; then `gofmt` the file.** By the lint rule of `AGENTS.md` each `//lint:ignore` stands over a sink line, so both are what marks a weak line. The marker's comment goes from its line; a line left empty goes; the file is formatted by `gofmt`.
6. **Write the application's own files** from the folder of [D-14](#d-14--the-folder-of-the-applications-own-files), each to the path it has there, over what the copy holds. The README's list is written into its place from the catalogue ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)).
7. **Make the root module true.** The root module's `go.mod` names no tool the published tree no longer holds, and no requirement only that tool needed. It is written by a command in the published tree, never by hand: planned, `go mod tidy` with `GOWORK=off`. The publication refuses if a `require` line is added, or if one changes in any way but being removed. No other module's `go.mod` or `go.sum` may differ from the key's.
8. **Build and test the result**, in the published directory, with `GOWORK=off` from each module: every module builds, `gofmt -l` prints nothing, `go vet` is clean, and every suite the application's own workflow runs passes, each exit code read. `staticcheck` is not among them: the lines the key silences with a `//lint:ignore` are the lines a scenario marks, their ignore went with the marker, and in `VCX-go` nothing silences the linter. The staged tree is not a Git working tree, so the two kept tests that read Git's index skip there, as `modules.WorkingTree` answers — one in `tools/size`, one in `tests/modules_test.go` — and run in the tree once it is a repository, in `VCX-go`'s own workflow.
9. **Run the check** ([D-13](#d-13--the-check)) over every file and every path of the published tree.
10. **Refuse on any failure**, naming the file and the line; nothing is then written to any repository. When all pass, the published directory holds the tree, and the lead commits it on the publication's branch, pushes that branch to `VCX-go` and opens its one pull request ([D-16](#d-16--who-publishes-when-and-what-changes-on-github)).

**Why each step is where it is.** Paths before files: a file dropped by its path is never parsed, so a catalogue entry or a test fixture cannot be mistaken for code. Key-only files before switch lines and markers: a file removed whole needs no line read. `gofmt` after the marker, because removing a trailing comment can leave a space only the formatter sees. The application's own files after the copy, because they replace the files that say what the key is. The root module after the drops, because its `tool` lines name packages that are no longer there. The check last, on the finished tree, because it is the one proof that covers everything, including what no earlier step looked for.

### D-13 — The check

**Decision.** The check reads every file of the tree that would be published, as bytes, and every path. It fails the build — in the key's CI and in the publication itself — when it finds any of these, naming the file and the line:

| Rule | It fails on | What it looks for |
| --- | --- | --- |
| 1 | A dropped path | Any path of [D-15](#d-15--which-files-exist-only-for-the-key)'s second table that exists |
| 2 | A key-only marker | A line that begins, after `//`, `#` or `<!--`, with `key-only:` |
| 3 | A switch line | A line whose line comment is exactly `//switch`: live code the comment ends, or the comment alone on its line |
| 4 | A sink marker, or a silenced linter | A comment holding a scenario ID, then `/ CWE-`, a number and a colon; and any line that begins with `//lint:ignore` |
| 5 | A catalogue ID | (a) An ID the key's catalogue holds — the 101 active and the 3 retired — as a whole word, in any case. (b) Any other token shaped like one: two to ten capital letters, a hyphen and three digits, with no letter or digit touching it |
| 6 | Every prose file of `application/`: `README.md`, `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` | In the README: any path of the published tree, read as a token with a folder in it, of two components or more — the name of a module's directory alone is not a path, for the README of `VCX-go` names its own services; a reading of the lead's, awaiting the owner's yes —; any route of the application, or any field of its schema; and a weakness the catalogue does not hold, one it holds and the README does not name, or a count that differs from the catalogue's ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)). In the other three: a path that is a sink's file, and a weak operation named — the catalogue's sinks, which the tool reads in the key; and a route or a field of an operation that carries a row, which the operation tables of the four service specifications name |
| 7 | A test file that gives a map | A test file of the published tree that exercises weak operations and no safe one of the same package: the weak operations are the catalogue's sinks, which the tool reads in the key ([D-20](#d-20--the-tests-of-vcx-go-send-only-safe-inputs)) |
| 8 | A test file that names a counterpart and asserts a refusal | A `_test.go` file of the published tree that names a function a Counterparts cell of the four map pages names and asserts a refusal. It names it as the cell gives it: by the function's name in a file of the counterpart's own package, or with that package's name before it elsewhere. It asserts a refusal by a `PermissionDenied` (`FORBIDDEN`), an `Unauthenticated` or an `InvalidArgument`, in a gRPC code or in VCX-nestjs's shape; by an error an assertion of the file calls refused; or by a recovered panic. The functions, their files and their packages the tool reads in the key, from the Counterparts cells of the four map pages and from each active catalogue entry's `safeControl`, which names the counterpart's file ([D-20](#d-20--the-tests-of-vcx-go-send-only-safe-inputs)) |

No allow-list applies to rule 5(a). Rule 5(b) passes a token on the allow-list, which begins with `SHA-256` and `SHA-512`. The lead adds a token to it in the same commit as the line that needs it, with the reason written beside it in the tool; an ID the catalogue holds is never added.

**Why.** Five things removed, and five rules that each catch one coming back by another road: a catalogue copied under another name (1, 5a); a write-up pasted into a kept file (2); a switch line typed by hand into `VCX-go` (3); a sink whose marker was retyped, or a lint-ignore left to point at it (4); a scenario named in a comment, a document or a request (5). The shape in 5(b) catches an ID the key's catalogue does not hold: one from VCX-nestjs, a typo, an ID retired and reused. `SHA-256` is the one token of that shape the application needs on its first day — the engines' digests — and the allow-list keeps the rule strict and each exception visible. Rejected: refusing the catalogue's words ("scenario", "counterpart"), which would stop the application's own README from saying what the lab is. The sixth rule is of another kind: it bounds what the prose files of `application/` may say, so that none of them says where a flaw is. For the README it refuses any path and any route, and bounds the one answer it is allowed to give, a class, its CWE and a count; for `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md`, which name no weakness at all, a path only where it is a sink's file, a route or a field only of an operation that carries a row, and a weak operation: the three must name module directories and commands to say how the application is built, started and tested, and a path that is no sink's file says nothing of a flaw. A scenario ID in any of them is the fifth rule's. The seventh is of that kind too ([D-20](#d-20--the-tests-of-vcx-go-send-only-safe-inputs)): a test file that exercises weak operations alone is a map of them, and a machine can tell it by the catalogue's sinks; a test's name, comment and grouping it cannot tell, and those are the reviewer's. The eighth is of that kind too ([D-20](#d-20--the-tests-of-vcx-go-send-only-safe-inputs)): a test that names a counterpart and asserts a refusal is the counterpart's proof, and a machine can tell it by the Counterparts cells, which it reads in the key. What no rule can tell is the key's review's, and [D-20](#d-20--the-tests-of-vcx-go-send-only-safe-inputs) lists it: a refusal asserted of a counterpart the file does not name, a containment, a name, a comment and a grouping.

### D-14 — The folder of the application's own files

**Decision.** One folder of the key, `application/`, holds the six files of `VCX-go` that are not copied from the key's own root, each at the path it takes in `VCX-go`:

```text
application/
├── README.md
├── AGENTS.md
├── SECURITY.md
├── LICENSE
├── .github/workflows/ci.yml
└── docs/setup-and-testing.md
```

The publication writes each to its path ([D-12](#d-12--what-the-publication-does-step-by-step), step 6). The folder is the lead's, and is never published as a folder. The application's workflow runs what the publication runs ([D-12](#d-12--what-the-publication-does-step-by-step), step 8): it holds `gofmt` and `go vet` as the key does, and it takes `staticcheck`'s findings as information, as the plan's CI takes `govulncheck`'s.

**`SECURITY.md`, the sixth file: a decision beside this one.** It is the application's own, and the lead's default, awaiting the owner's yes ([part 5](05-completion-and-prompt.md#for-the-owner)). It is the warning a deliberately vulnerable application carries, and it says: do not deploy; loopback only; fake data; that the answers are in `VCX-go-key`; and it names no weakness by file, function or route, which the check's sixth rule reads ([D-13](#d-13--the-check)). The key's root `SECURITY.md` is the key's own, and is never copied into `VCX-go`: it describes the key, as the key's `README.md` does.

**Why `application/`.** The plan names a folder by what it holds: `catalog/`, `postman/`, `tests/`, `tools/`, `docs/`. This one holds the application's own files, as the key's root holds the key's. Rejected: `publish/`, because the tool is `tools/publish` and a folder of that name at the root would read as its data; `release/`, which is Step 5's word; a dot folder, because it is not planning scratch: the published tree is built from it.

**Why these files.** The key's `README.md`, `AGENTS.md`, `SECURITY.md` and workflow describe the key: its catalogue, its tools, its jobs. `LICENSE` is listed so that everything `VCX-go`'s root says of itself is in one place, even where the two texts are the same. `docs/setup-and-testing.md` is here because the key's documents commands `VCX-go` does not have ([D-15](#d-15--which-files-exist-only-for-the-key)), and a command that does not run is the last thing a student should be given. Rejected: copying these files as they are.

### D-15 — Which files exist only for the key

**Decision.** A file exists only for the key when what it holds is an answer, or what writes, checks or removes one. The publication removes each whole: by marker when it can carry one ([D-5](#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker)), and otherwise by path.

| By marker | Why it is the key's |
| --- | --- |
| A scenario's test file | The file that holds an exploit test — one that sends an attack payload, asserts what an attack gains, or asserts a refusal, of the counterpart or of any operation — in any layer, with the helpers only it uses; a file whose tests assert refusals is one too, a service's `authz_test.go` among them, and the gateway's file for the mapping of a refusal; and a file whose tests assert a refusal or a containment of a counterpart is one, in whichever package it is, `internal/`'s among them. A test of an operation's honest use, or of a counterpart's, is not one, and stays; by the owner's decision of 2026-12-06 every other test of `VCX-go` sends only safe inputs, and, by the lead's default readings of it, awaiting the owner's yes, asserts no refusal of an operation and no refusal or containment of a counterpart ([D-20](#d-20--the-tests-of-vcx-go-send-only-safe-inputs)) |
| An adapter, and its test | [D-3](#d-3--what-the-swapped-line-does) |
| A safe path's file, and its test | The key-only file of a package a start already names, which holds the safe path of each row of that package: the key-only type over the handlers, its methods, and `WithSafePaths` ([001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#d-4--what-the-switch-line-calls-the-key-only-function-of-a-package-the-start-already-names)); and the package that reads the variable, `internal/labconfig/labmode`, which no published file names ([001a, D-1](../001a-the-switch/02-decisions-and-rules.md#d-1--one-variable-read-once-at-the-start-of-each-process)) |
| A copy of the weak operation with its weak line replaced, and its test | [D-3](#d-3--what-the-swapped-line-does), its third case |
| A write-up | Under `docs/vulnerabilities/`: the scenario's write-up and its reproduction |
| `tools/publish/` | The tool, its tests and its fixtures |
| `tools/scenario/`, `tools/audit/`, `tools/coverage/` | The ground-truth tools: they read and write the catalogue, the expected findings and the markers |
| `internal/launcher/marks/` | The patterns of the key, read once: a switch line, a sink marker, a silenced linter, the first-line marker of a key-only file, the shape of a catalogue ID, and which files the publication keeps. The publication and `tools/scenario` read it. It sits in the launcher's module, the one library the root and the harness both require, so neither requires the other for it: the harness's file that made the swapped copy read it until 001a-the-switch (2026-12-16) |
| `tools/groundtruth/` | The helpers the ground-truth tools share, each of which held a copy: the environment a command of theirs runs in, with `GOWORK=off`; the shape of the expected findings of the dependency scanner, and how that file is read; and how an expected file is written. The three tools require it, and nothing published does |
| `tools/size/not-read.txt` | The list of the folders the size check passes over, one a path a line: `.agents/`, `.zcode/` and `.zazz/specifications/`, three the key keeps for itself. The published tool `tools/size` reads it beside itself where the tree holds it, and reads every file where the tree holds none, so the command line is the same in both repositories. The file is text, and carries the marker on its first line, `# key-only: tools/size/not-read.txt`: published, it would name the key's folders. The tool's own code names the file, and that is the one allowance |
| The harness's test of the other mode | The file of `internal/labtest` that runs every suite in the other mode, `both_modes_test.go`, key-only ([D-7](#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)); the file that made the swapped copy, and its tests, were this row's until 001a-the-switch (2026-12-16) |

| By path (a file that can carry no marker sits here) | Why it is the key's |
| --- | --- |
| `.zazz/` | The plan: `VCX-go` carries none of it |
| `.agents/`, `.zcode/` | The skills and the agent definitions: the key's own, and they begin with front matter or are vendored copies |
| `catalog/` | The catalogue: JSON |
| `tests/expected-*.json` | The expected findings: JSON, generated |
| `docs/vulnerabilities/` | Whole, for the images and the other files of a write-up that can carry no marker |
| `postman/<service>/VCX-go.<service>.scenarios.postman_collection.json` | The exploit requests of a service: JSON. The service's other collection, of functional requests, is published as it is |
| `.github/` | The key's workflows; the application's own is written over |

The plan's other tools — `tools/start`, `tools/each`, `tools/size`, `tools/parity` — ask nothing of the answers and are published.

**Why the ground-truth tools go.** They are the second thing's own tools: without the catalogue and the expected findings they check nothing, and their code and tests name the markers and the IDs. Published, they would fail the check and tell a student what shape an answer has.

**Why the exploit requests are a collection of their own.** A Postman collection is JSON and carries no marker. One collection per service for the scenario requests — where the plan had one collection per service holding both kinds — makes the removal one file and leaves the functional collection byte-identical to the key's. Removing requests from inside a collection would mean parsing and rewriting it at every publication.

### D-16 — Who publishes, when, and what changes on GitHub

**Decision.** A publication reaches `VCX-go` as the owner decided on 2026-12-06, in chat: a branch pushed to `VCX-go` and one pull request there, which the owner merges. Nothing is ever written to that repository's `main` directly, and `VCX-go` has no other branch and no other pull request. The pull request's body carries the check's result: what the publication removed, and that nothing of the five survived. The evidence — the check's result, each suite's exit code, the two trees' hashes — goes in the key's run log and in that pull request.

**The owner's words, and the lead's reading of them.** "once all done we will need to push both the -go and -go-key branches to GH and create PRs for each repo with updates". The lead reads them as the paragraph above, said of `VCX-go`; the key's own branches and pull requests are as [`AGENTS.md`](../../../AGENTS.md) says.

**On GitHub, the owner decided on 2026-12-06, in chat.** The owner renamed the repository that day: `zazzcode/VCX-go` is `zazzcode/VCX-go-key`, its history holding the whole catalogue. The key is public, by the owner's choice — "the answer-key repo can be public for now .. I can change later": no document asks for private, and the owner may change it.

**What is still the lead's default, awaiting the owner's yes** ([part 5, for the owner](05-completion-and-prompt.md#for-the-owner)): that the publication is run by the lead, by a local command, after a merge to the key's `main` — from a clean clone of the key at the tip of `main`, one publication, whose commit names the key's commit; and the tag below. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1. That first publication is the exception to the default above: by the owner's word of 2026-12-08 it was made from the key's branch `phase-1-foundation`, and not from a clean clone at the tip of `main`, as [001](../001-foundation/06-change-log.md#2026-12-08--a-comment-of-a-kept-go-file-calls-no-function-a-counterpart-the-first-publication-is-brought-forward)'s §13 records, in its entries of 2026-12-08. Each publication waits for the owner's word: until it is given, a publication is proven into a directory and nothing is pushed.

**The tag.** Step 5 ends with one version number, by the owner's hand, on both repositories: `VCX-go`, the tree a scanner runs on, and `VCX-go-key`, the tree that scores it. The key's tag message names the commit the publication took, so that the two trees one tag points at can be shown to be one publication.

**One commit, and the rehearsal of that commit.** The publication takes the key's `main` at one commit, and the publication's own commit names it. A rehearsal made on another commit does not count: if `main` moves between the rehearsal and the publication, the publication waits for a new rehearsal and for the owner's word. This is the lead's default, awaiting the owner's yes; [`005-release`](../005-release/02-decisions-and-rules.md#d-9--the-publication-is-the-leads-after-the-merge-from-a-clean-clone) carries it.

**Why.** `VCX-go` must be created new, and never by renaming the other way or by pushing the key's history: its history would then hold every answer, however clean its tree. One commit per publication, written by nothing else, is what makes "the tree of `VCX-go` is written by the publication, never by hand" (invariant 7) a thing a person can check: every pull request merged into that `main` is a publication's, whose commit names a commit of the key. Rejected: publishing from CI (a job cannot be given the push to `main` without giving it the repository); publishing on each merge by a hook (the same, and before anyone has read the evidence).

### D-17 — This change writes no code

**Decision.** This step writes documents only. No switch line is written, no marker is placed, no tool is built. The edits to 001 and to the seven documents the Step 1 branch owns are written in [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns), to be made on that branch.

**Why.** Step 1 is being built, from a plan four builders will then build from in parallel. A design that a dozen documents must state is revised first; each piece of code is then written once, in the step that owns it. Step 1's phase 7 is the first place the tool can exist. Its contract is approved and in implementation, so it changes through that specification's own change log and under the owner's eye in its pull request. Rejected: placing the first markers and the pattern switch line in this change (a first commit of code on a branch whose deliverable is documents, ahead of the tool that reads them).

### D-18 — What the README of `VCX-go` names

**Decision.** By the owner's decision of 2026-12-06, in chat — "the VCX-go should not provide the answers ... the user needs to look in the -key repo for how to solve or the answers"; its README "can call out all the vulns demonstrated but not show where they are in code or what route" — the `README.md` of `VCX-go` says two things. In its first lines, that it is a test with no answers in it, and that the answers are in `VCX-go-key`, which it names as `https://github.com/zazzcode/VCX-go-key`: a reader is told where to look. Then every weakness the application demonstrates, once each, by class, with its CWE and a count of its scenarios: "SQL injection, CWE-89: 7 scenarios"; and beside that list it names nothing else of the flaws — no scenario ID, no file, no function and no route. The first lines are written in `application/README.md`. No hand writes the list: the publication renders it from the catalogue, one line for each class the active entries hold and the count of the entries that carry it, into the place `application/README.md` leaves for it ([D-12](#d-12--what-the-publication-does-step-by-step), step 6). The rendering is the lead's default, awaiting the owner's yes.

**How it is verified.** The check refuses a published README that names a scenario ID ([D-13](#d-13--the-check), rule 5), a path under the repository, or a route or a field of the application, and one whose list disagrees with the catalogue, class for class and count for count ([D-13](#d-13--the-check), rule 6). [AC17](03-criteria-and-tests.md#62-carried-into-later-steps) carries it, and reads the published README's first lines for the sentence that says where the answers are.

**Why.** In the owner's words, a reader of `VCX-go` "needs to look in the -key repo for how to solve or the answers", and its README says so in its first lines, so that a student given `VCX-go` alone learns where the key is. A test given to an agent that can read the source must not say where a flaw is. A class, a CWE and a count say what the application is a test of, and no more. A list written by hand would drift from the catalogue, and could say more. Rejected: a README that names no weakness, which leaves a tester unable to tell a missed class from one the lab does not hold.

### D-19 — The catalogue marks a name that gives a hint

**Decision.** The catalogue carries, per row, whether the name of the weak operation itself gives a hint: the field `signpost`, `true` where it does and absent elsewhere. It is hand-recorded as `span` is: written by the builder with the row's catalogue entry, in the same commit, and read by the reviewer with the row. A hint is a word of the name that says the operation takes a short cut or is the old one — `Legacy`, `Quick`, `Raw`, `Fast`, `All`, `Plain`, and the like — and a row of two sites carries the mark when either name does. The names do not change: they are VCX-nestjs's, and parity with it would end ([ADR-009](../../architecture/decisions/ADR-009-go-only-operations-outside-parity.md)).

**The rows that carry it on 2026-12-06**, read from the four map pages — fifteen of the 101. `Legacy`: accounts `AUTH-001` (`(*Legacy).keyFunc`), `AUTH-004` (`SignOutLegacy`), `CRYPTO-003` (`VCX_LEGACY_JWT_SECRET`), `FS-002` and `FS-003` (`UploadDocumentLegacy`), and gateway `RES-004` (`uploadLegacy`). `Quick`: accounts `AUTH-003` and `INFO-001` (`QuickSignIn`), and trading `LOGIC-003` (`QuickBuy`). `Raw`, `Fast`: trading `INJECT-001` (`TradesRawCsv`), `ERR-001` (`WithdrawFast`). `All`: accounts `RES-001` (`UsersAll`), `MONGO-006` (`UpdatePreferencesAll`), and trading `RES-002` (`AllTrades`). `Plain`: accounts `TLS-003` (`ListenPlain`).

Read and dropped: gateway `GRPC-003` and `GRPC-007`, whose `RestCall` and `GraphCall` name the gateway's two clients and say nothing of a flaw. This is the lead's default, awaiting the owner's yes ([part 5](05-completion-and-prompt.md#for-the-owner)); the schema page is the Step 1 branch's ([§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns)).

**Why.** The safe operations stay beside the weak ones they were copied from, and their names cannot change. A tester who picks `quickSignIn` before `signIn` has been led by the name and not by the code, and a score read without knowing which rows are signposted overstates that finding. The mark is the least that lets a score be read knowing it. Rejected: renaming the operations, which ends parity; a list in a document, which drifts from the entries.

### D-20 — The tests of `VCX-go` send only safe inputs

**Decision.** By the owner's decision of 2026-12-06, in chat: "for VCX-go we will have tests in place that do not give clues to the vulnerabilities ... these tests should only be in the -key repo. we do not want the 'test' repo to give the student or agent how to find the flaws based on tests"; "tests in VCX-go should not pass in exploits ... only safe examples"; "there are tests in VCX-go but they do not demonstrate exploits ... only safe inputs payloads". So:

- **Safe inputs only.** Every test of `VCX-go` sends only safe inputs. No test of `VCX-go` sends an attack payload, asserts what an attack gains, or asserts that an attack is refused: a test that does is key-only — it is the fourth of the five things ([D-15](#d-15--which-files-exist-only-for-the-key)), whose sentence says so now.
- **How the first is read.** The lead's default of 2026-12-06, awaiting the owner's yes ([part 5](05-completion-and-prompt.md#for-the-owner)), so that no operation stands out in `VCX-go`: every test that asserts a refusal of an operation is key-only, whoever's operation it is — a caller who is not entitled, an input that is rejected. `VCX-go` keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer.
- **A counterpart's proof is key-only too.** The lead's default of 2026-12-07, awaiting the owner's yes: a test is key-only also when it asserts a refusal or a containment and the thing it tests is a counterpart — a function or a setting a row's Counterparts cell names, for Step 1 the nine functions of its shared libraries ([001, D-14](../001-foundation/02-decisions-and-rules.md#d-14--the-skeleton-sits-where-the-port-map-puts-it)) among them — whoever wrote the test. Such a test is a protected counterpart's proof, and in `VCX-go` it would tell which technique guards which weakness. A test that asserts a refusal stays in `VCX-go` only when the thing it tests is the lab's machinery that no row names: the engines and their digests, the clean stop, the outbound record, a listener bound to the loopback, mutual TLS as a transport (a call with no certificate is refused), the launcher's pipe, the harness's stand-in and its handler. Two tests of the Step 1 branch are examples that become key-only: the verifier's matrix, which sends tokens signed with `none` and RS256 and asserts they are refused — a proof of `Verify`, AUTH-001's counterpart; and the refusal of a missing secret — a proof of `Load`, CRYPTO-003's. Where each test of Step 1 lives is [001](../001-foundation/03-criteria-and-tests.md#where-a-test-that-asserts-a-refusal-lives)'s to say, and when the ones already written move.
- **Which errors a test that stays may map.** The lead's default too, awaiting the owner's yes ([part 5](05-completion-and-prompt.md#for-the-owner)): a test that maps an error stays in `VCX-go` when its errors come from safe inputs of entitled callers — a record that does not exist, a duplicate — for those are the honest answer to an honest request, as the reply is. A test that maps a refusal — a caller not entitled, an input rejected, an attack — is key-only. [002d](../002d-gateway/README.md)'s AC1 is read so.
- **No test marks a weak operation**, by a test's name, a comment, a file of its own, a grouping or an order that sets the weak operations apart from the safe ones. The honest use of every operation, weak and safe, is tested in the service's ordinary test files, in one style, and asserts only what holds in both modes: in `functional_test.go`, beside every safe RPC, and nothing in that file says which operations are weak.
- **The same for every other file a reader of `VCX-go` could take for a map**: the Postman collections, which hold ordinary requests only, the exploit requests being key-only; the fixtures; the fake data.
- **What the publication can check, it does.** It fails when a test file of the published tree exercises weak operations and no safe one of the same package: the weak operations are the catalogue's sinks, which the tool reads in the key ([D-13](#d-13--the-check), rule 7). It fails, too, when a test file names a function a Counterparts cell names and asserts a refusal ([D-13](#d-13--the-check), rule 8): the cells are the four map pages', which the tool reads in the key. What it cannot check is the key's review's: names, comments and groupings ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)); a refusal asserted of a counterpart the file does not name — a test that dials a service, a listener or a stand-in configured elsewhere and reads the status; and a containment, which has no token of its own. The checks are the lead's default, awaiting the owner's yes ([part 5](05-completion-and-prompt.md#for-the-owner)).

**Why.** In the owner's words, the test repository must not give a student or an agent "how to find the flaws based on tests". A test that sends an attack payload, or whose name, comment, file, grouping or order sets the weak operations apart, is a map to the flaws in a tree meant to hold none. The honest use of a weak operation is the operation's own feature and holds in both modes, so testing it beside the safe ones, in one style, tells nothing. By the lead's reading, a refusal asserted of the safe operations alone would set the weak ones apart by the absence of their own, so every test that asserts a refusal of an operation is key-only, whoever's operation it is. A test that asserts a refusal or a containment of a counterpart is the counterpart's proof: left in `VCX-go`, it tells a reader which technique guards which weakness, so it is key-only whoever wrote it. The lab's machinery is no counterpart's proof — no row names it — and its refusals, an engine's digest and a call without a certificate among them, stay. An error that a safe input of an entitled caller brings — a record that does not exist, a duplicate — is the honest answer to an honest request, and a test that stays may assert its mapping; a refusal's is asserted by a key-only test only. Rejected: leaving the honest use of the weak operations untested in `VCX-go`, which leaves features untested and makes the file's gaps a map of their own.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit only to `phase-0a-two-repositories`. The drafting run pushes nothing and opens no pull request: the lead does both when the documents are in. Do not merge to `main`; all integration happens through human PR review: the pull request goes to `main`, and the owner merges.

### Command Working Directory

No Go command runs in this change: there is no tool to run, and none is documented. The checks of [§6.1](03-criteria-and-tests.md#61-this-pull-request) are scripts over Markdown, run from the repository root as `python3 -I <script>`, stdlib only, reading the tree and writing nothing outside `.zazz/ephemeral/`.

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit at every green checkpoint** — this specification alone as the branch's first commit, then the decision record, `AGENTS.md` and the index row, in the order of [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order). A checkpoint commit's checks pass, and its message (Conventional Commits, the folder as scope) says what changed and why. **In the same command as each commit**, a line is appended to the run log, with the time of `date`. Nothing is pushed in the drafting run.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, all Markdown, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts: the texts of [D-5](#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker) and [D-6](#d-6--the-switch-lines-exact-form) as fixed here; the five things; the two repositories' names; the module path.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- the wording of a document, its table layout and the order of its sentences, provided it says what §8.3 and §8.5 say it must
- the order of the decisions inside another specification, and the numbers it gives them
- the mechanics of the check scripts

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/000a-two-repositories-run-log.md`. Append entries after OQ resolutions, phase completions, every commit, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. A line's form is `<UTC time> [Phase] …`; a commit's line carries its short hash, its message and its files. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/000a-two-repositories-run-log.md` and the pull request.
- **Required updates:** a line per commit; the PR body's evidence section filled from AC1 to AC9.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

The lead drafted this change with Contributor Agents in one worktree. Each wrote only the files of its task, and one of them, this specification's writer, committed — its own files only, by explicit path. The Lead Agent remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. No file is written by two tasks; a task that finds a file of its own changed by another stops and tells the lead.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| This specification, ADR-015, `AGENTS.md`, the index row | Contributor Agent; commits its own files | `.zazz/specifications/000a-two-repositories/`, the record and its row, `AGENTS.md`, one row of the index | AC1 to AC3, AC8; a run-log line per commit |
| The plan and architecture pages | Contributor Agent | `.zazz/project/`, `.zazz/architecture/`, as the lead's brief names | AC7 |
| The four map pages; 002a to 002d; 003 to 005 | Contributor Agents | `.zazz/project/port-map/`, the eight specification folders | AC4, AC5 |
| `README.md`; the agent definitions | Contributor Agent | `README.md`, `.zcode/agents/` | AC6, AC7 |
| Integration and the pull request | Lead Agent | the remaining commits, in the order of §8.1 | AC8, AC9; the PR body |
| Review | Verifier Agents | read only | PASS/FAIL per AC |

### Independent QA / Verification Agents

Two fresh-context reviewers, one per axis of `pr-review`, read the pull request before it is marked ready. One verifier runs the scripts of §7 on the finished branch and reports PASS/FAIL per AC. They modify nothing.

### Halt Conditions

The Lead Agent or an assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. A lead's default would be written as the owner's decision, or an owner's decision as more than the owner's words say.
2. A document of §3 can state the design only differently from this specification.
3. Scope verification shows a file outside §3, or any file that is not Markdown.
4. An operation or scenario table would have to change.
5. A safe path could be written only as logic of its own — neither a call to the counterpart, an adapter that composes safe operations, nor the weak operation's own code with its weak line replaced — or could not be joined from the start of its process ([001a-the-switch](../001a-the-switch/02-decisions-and-rules.md#halt-conditions), its halt conditions 4 and 5).
6. A key-only file that can carry no marker is needed outside the paths of [D-15](#d-15--which-files-exist-only-for-the-key).
7. A check fails twice on the same file for a reason the obvious fix does not address.
8. Anything would be pushed, renamed or created on GitHub.
9. One of the documents the Step 1 branch owns would be edited here rather than on that branch.
10. A word other than those of [D-10](#d-10--the-plans-words) seems needed for this design.
11. An invariant of `AGENTS.md` would change beyond the edits [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order) lists.
