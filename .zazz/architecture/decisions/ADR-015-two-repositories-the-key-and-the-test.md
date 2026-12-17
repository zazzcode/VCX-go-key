# ADR-015 — Two repositories: the key and the test

**Status:** Proposed 2026-12-06 by the lead, on the owner's decision of that day. That day the owner also renamed the repository — `zazzcode/VCX-go` is `zazzcode/VCX-go-key` — chose that the key be public for now, said what the README of `VCX-go` names, how a publication reaches it, and that the tests of `VCX-go` send only safe inputs: each is the owner's decision, with its date. That the application stays whole in `VCX-go`, and the rest of this design, are the lead's defaults, awaiting the owner's yes, and are written here as that, never as the owner's decision.
**Date:** 2026-12-06

## Context

On 2026-12-06 the owner decided, in chat, that `VCX-go` becomes two repositories. In their words:

> One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live.

Later that day the owner answered the two readings these words had been given:

> the main change in philosophy is to have a completed separate answer-key repo and the base repo VCX-go is a test for AI agent or SAST or human

> the VCX-go should not provide the answers ... esp is the test is being given to an LLM agent that can read the source and use the info in the repo to 'cheat' and solve the problem ... the user needs to look in the -key repo for how to solve or the answers ... the updated readme in VCX-go can call out all the vulns demonstrated but not show where they are in code or what route

> the VCX-go should be a go app with 1 gateway graphql microservice and 3 star pattern microservices

> the answer-key repo can be public for now .. I can change later

And of the tests of `VCX-go`, later that day:

> for VCX-go we will have tests in place that do not give clues to the vulnerabilities ... these tests should only be in the -key repo. we do not want the 'test' repo to give the student or agent how to find the flaws based on tests

> tests in VCX-go should not pass in exploits ... only safe examples

> there are tests in VCX-go but they do not demonstrate exploits ... only safe inputs payloads

The plan was written for one repository that was both: the lab a scanner is measured on, and the place a reader learns where each flaw is. Its catalogue, its write-ups and the marker on every weak line are in it by design. Later the same split is to be done to VCX-nestjs, so that both applications keep the same API and one UI repository serves both.

## Decision

- **Two repositories.** `VCX-go-key` is the answer key: everything the plan describes today, plus, for every row a client can reach, a **switch line** — a commented-out line directly under the weak operation's live line; the two are a **pair**, one at each site the row names — that swaps the weak operation for its protected counterpart. `VCX-go` is the weak application with no answers in it, produced from the key by a tool, planned as `go tool publish`.
- **What the swapped line calls.** The counterpart directly where the request and the reply are the same, or are made the same by the builder's proto; a short key-only adapter where they must be converted; and, where no short adapter can serve the route, a key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique, which the row's Note names. So no row a client can reach is left without its pair: "none" stands for the one row that nothing wires to an entry and a direct gRPC caller picks.
- **A pair at each site.** A row whose sink has two sites has one pair at each, and a function that carries two rows carries two pairs; the publication removes them all. For a setting, the line is the wiring line or the sink's own weak line, whichever the row's cells name.
- **The publication removes five things, and nothing else**: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each sink line. A check fails the build if any survives in what would be published.
- **The tests of `VCX-go` send only safe inputs.** By the owner's decision of 2026-12-06, in chat: no test there sends an attack payload, asserts what an attack gains or asserts that an attack is refused, and none marks a weak operation by its name, a comment, a file of its own, a grouping or an order. The honest use of every operation, weak and safe, is tested in the service's ordinary test files, in one style; the functional Postman collections, the fixtures and the fake data are alike. How that is read is the lead's default too, awaiting the owner's yes: every test that asserts a refusal of an operation is key-only, whoever's operation it is, so that no operation stands out in `VCX-go`, and every test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names — is key-only too, whoever wrote it, since it is the counterpart's proof and would say which technique guards which weakness (the lead's default of 2026-12-07); `VCX-go` keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer, and the tests of the lab's machinery that no row names — the engines and their digests, the clean stop, the outbound record, a listener bound to the loopback, mutual TLS as a transport, the launcher's pipe, the harness's stand-in and its handler — which may assert a refusal. The publication fails a test file that exercises weak operations and no safe one of the same package, and one that names a counterpart and asserts a refusal — the lead's default, awaiting the owner's yes.
- **The application stays whole in both.** Every operation the plan gives the exchange is in `VCX-go`, weak and safe alike. Only the line is a comment, no safe code is removed, and as committed the weak operation is live: in `VCX-go` the counterparts exist as the application's own operations, and nothing names them. That the application stays whole is the lead's default, awaiting the owner's yes: the owner restated the architecture on 2026-12-06 and did not contradict the reading when the lead stated it.
- **The README of `VCX-go` says where the answers are, and names every weakness once.** By the owner's decision of 2026-12-06: in its first lines, that it is a test with no answers in it and that the answers are in `VCX-go-key`; then by class, with the CWE and a count, and no scenario ID, no file, no function and no route. The publication renders the list from the catalogue, which is the lead's default, awaiting the owner's yes.
- **The catalogue marks a name that gives a hint.** Per row, `signpost` says whether the weak operation's own name gives a hint — `Legacy`, `Quick`, `Raw`, `Fast`, `All`, `Plain` — so that a score can be read knowing which rows are signposted. The lead's default, awaiting the owner's yes.
- **A publication is a branch and a pull request.** By the owner's decision of 2026-12-06, in chat: a branch pushed to `VCX-go` and one pull request there, which the owner merges; nothing is ever written to that repository's `main` directly, and `VCX-go` has no other branch and no other pull request. The pull request's body carries the check's result.
- The module path stays `github.com/zazzcode/VCX-go` in both, `VCX-go`'s `main` is written only by the owner's merge of a publication's pull request, and invariant 12 keeps its meaning: the hardened value is code that runs, in the services that are not the row's sink and in the row's own service once its switch line is swapped.

The contract, with the exact texts of the switch line and of a key-only file's marker, is [000a-two-repositories](../../specifications/000a-two-repositories/README.md).

### The two readings, as the owner answered them on 2026-12-06

| The question | What the owner decided, 2026-12-06 | What is still the lead's default, awaiting the owner's yes |
| --- | --- | --- |
| What does `VCX-go` lose? | It holds no answer, and is the test — for an AI agent, a SAST tool or a person; the application is "1 gateway graphql microservice and 3 star pattern microservices" | The application stays whole: the five things go, and nothing else. The owner's words read to the letter would also remove every safe operation that is a counterpart — about 60 of the 117 — and remain the owner's to choose |
| What changes on GitHub? | The owner renamed the repository that day: `zazzcode/VCX-go` is `zazzcode/VCX-go-key`. The key is public, by the owner's choice, and the owner may change it. And a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges | `VCX-go` is created new, empty and public, at the first publication, when the lead asks — answered by the owner's act of 2026-12-08, the line under this table; the lead runs the publication after a merge to the key's `main` |

**2026-12-08, answered by what the owner did.** The second row's default of the creation — new, empty and public, at the first publication, when the lead asks — is answered: the owner created `zazzcode/VCX-go` on GitHub that day, by their word in chat, a `LICENSE` of theirs under the publication's three commits and no change to it; and the owner merged that publication, its pull request 1, the same day. The default's other clause, that the lead runs the publication after a merge to the key's `main`, stands as what was proposed: the first publication was its exception, made from the key's branch by the owner's word, as [000a-two-repositories, D-16](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github) says. The record is [001-foundation](../../specifications/001-foundation/06-change-log.md#2026-12-08--a-comment-of-a-kept-go-file-calls-no-function-a-counterpart-the-first-publication-is-brought-forward)'s §13, its entries of 2026-12-08.

### 2026-12-16 — Amended: the switch takes the place of the commented line

By [001a-the-switch](../../specifications/001a-the-switch/02-decisions-and-rules.md), on the owner's words of 2026-12-16: "… not per route, but either the key is vulnerable or the key app is safe when running", "with no clues or answers in the code" — a switch in the place of commented lines, by one environment variable. Which of the two is the default is the owner's word of 2026-12-17, in the console: "I thin the switch should be vuln by default", taking the place of their word of 2026-12-16, "for the -key repo I'm good with the not vulnerable (safe) route being the default". What this amends of the decision above, and nothing else:

- **No line is commented, and no pair stands.** The key runs vulnerable by default (`VCX_LAB_MODE` unset or `vulnerable`) and runs safe as a whole with `VCX_LAB_MODE=safe`. The vulnerable path is the code the application is built on, in the files the publication keeps; every safe path is code that runs in a file only the key has — a method of a type that embeds the handlers' type, or a hardened setting on the value the start assembles. The first three bullets above, on the commented line, the swapped line and a pair at each site, are replaced by that; in the sixth, "only the line is a comment" gives way to "nothing safe is a comment", and that as committed the weak operation is live stands, the key running vulnerable by default; and the application stays whole as that bullet says. What the second bullet says the safe path calls — the counterpart directly, through a short key-only adapter, or through a key-only copy of the weak operation with its weak line replaced — stands ([001a, D-5](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)).
- **One switch line in the start of each process**, a plain assignment whose line comment is exactly `//switch`, joins the safe paths; the publication removes it whole ([001a, D-3](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it)). The marker on the sink line is the one place a flaw is named in a file the publication keeps; invariant 12 keeps its meaning once the lab runs safe.
- **Both modes are proven by two runs of every suite**; the harness's copy of the tree, the build tag and the constant go ([001a, D-6](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-6--both-modes-are-proven-by-two-runs)).
- **The five things stay five**, in the form the record gives them: the files that hold every safe path, the exploit tests and requests among them; the switch line of each process's start; the marker on each weak line; the catalogue and the expected findings; and the write-ups. The publication still only removes.

The owner's words quoted above stay as they were said. The options considered stay as they were considered on 2026-12-06; the two that turn on a line to swap — the counterpart's code commented out, and a row without a switch line where its counterpart is another operation — are answered by the record's [D-2](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-2--the-vulnerable-path-is-the-code-the-application-is-built-on-every-safe-path-is-in-files-only-the-key-has) and [D-3](../../specifications/001a-the-switch/02-decisions-and-rules.md#d-3--one-switch-line-in-the-start-of-each-process-and-the-publication-removes-it). In the Consequences below, the second and the fourth bullets are read so: a builder writes its weak line in a published file and its safe path in a key-only file, and Step 1's phase 7 built the copy that the two modes replace.

## Options considered

| Option | Why not |
| --- | --- |
| One repository, the answers in a branch or a folder a student is told not to open | The answers would be one clone away. "it would not be in the repo" is the owner's requirement |
| One repository and a build tag for each wiring | Both wirings' code, the catalogue and the write-ups would still be in the clone |
| A `VCX-go` without the safe operations that are counterparts | Removes features, not answers: it would end API parity with VCX-nestjs and break the one UI that is to serve both |
| The counterpart's code commented out in the key, as the owner's words read literally | It would be uncompiled and untested until a student swapped it, and the shared UI calls the safe operations as they are. One commented call gives the student the same two lines to swap |
| A module path of the key's own | It is in every import and in the generated code, which is never edited by hand: the published tree would differ from the key in every file |
| A row without a switch line where its counterpart is another operation | The student would have no two lines to swap at that route, and the weakness would stay live when every other line is swapped. The swapped line calls a key-only copy of the operation with its weak line replaced, so the route keeps its own API |
| One switch line for a row, whatever the number of its sites | A second site would stay weak after the swap. A pair at each site is the least that leaves the row clean |

## Consequences

- [`AGENTS.md`](../../../AGENTS.md) gains a fifteenth invariant, **`VCX-go` holds no answer**, and says in 4, 7 and 12 what the split changes.
- Every row of the [port map](../../project/port-map/README.md) says where its pairs stand. A builder writes those lines with their scenario, in the same commit, and begins every file that exists only for the key with a marker.
- One version number tags both repositories at Step 5, each by the owner's hand: `VCX-go`, the tree a scanner runs on, and `VCX-go-key`, the tree that scores it. The key's tag message names the commit the publication took, so the two trees one tag points at can be shown to be one publication.
- Step 1's phase 7 builds the tool, the swapped copy in the harness and CI for both trees. That contract changes on Step 1's own branch, under the owner's eye in its pull request.
- The tools that read and write the catalogue — `tools/scenario`, `tools/audit`, `tools/coverage` — and the publication itself exist only in the key, as do `.zazz/`, `.agents/` and `.zcode/`.
- In `VCX-go` nothing silences the linter: the `//lint:ignore` over a sink line goes with its marker, and `staticcheck`'s findings are information there.
- No test, fixture or functional request that reaches `VCX-go` says which operation is weak. The publication fails a test file that exercises weak operations alone, and one that names a counterpart and asserts a refusal; a refusal asserted without the name, a containment, a name, a comment and a grouping are the reviewer's to find.
- The scanners are measured against the key alone, where `tests/expected-*.json` is. What a scanner reports on `VCX-go` is the student's finding.
- `zazzcode/VCX-go-key` holds the whole catalogue in its history, as `zazzcode/VCX-go` did before the owner renamed it on 2026-12-06. `VCX-go` must therefore be created new, never from that history.
