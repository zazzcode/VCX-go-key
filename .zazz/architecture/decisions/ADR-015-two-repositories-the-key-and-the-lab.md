# ADR-015 — Two repositories: the key and the lab

**Status:** Proposed 2026-12-06 by the lead, on the owner's decision of that day. Two readings of that decision await the owner's word: what `VCX-go` loses, and what changes on GitHub. Until then both follow the lead's default, and are written here as that, never as the owner's decision.
**Date:** 2026-12-06

## Context

On 2026-12-06 the owner decided, in chat, that `VCX-go` becomes two repositories. In their words:

> One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live.

The plan was written for one repository that was both: the lab a scanner is measured on, and the place a reader learns where each flaw is. Its catalogue, its write-ups and the marker on every weak line are in it by design. Later the same split is to be done to VCX-nestjs, so that both applications keep the same API and one UI repository serves both.

## Decision

- **Two repositories.** `VCX-go-key` is the answer key: everything the plan describes today, plus one **switch line** for each row — a commented-out line at the weak operation's own entry that calls its protected counterpart. `VCX-go` is the weak application with no answers in it, produced from the key by a tool, planned as `go tool publish`.
- **The publication removes five things, and nothing else**: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests and the exploit requests; the marker on each sink line. A check fails the build if any survives in what would be published.
- **The application stays whole in both.** Every operation the plan gives the exchange is in `VCX-go`, weak and safe alike. Only the line is a comment, no safe code is removed, and as committed the weak operation is live: in `VCX-go` the counterparts exist as the application's own operations, and nothing names them.
- The module path stays `github.com/zazzcode/VCX-go` in both, `VCX-go`'s `main` is written only by the publication, and invariant 12 keeps its meaning: the hardened value is code that runs, in the services that are not the row's sink and in the row's own service once its switch line is swapped.

The contract, with the exact texts of the switch line and of a key-only file's marker, is [000a-two-repositories](../../specifications/000a-two-repositories/README.md).

### The two readings, each the lead's default

| The question | The default, until the owner's word | The alternative |
| --- | --- | --- |
| What does `VCX-go` lose? | The application stays whole: the five things, and nothing else | The owner's words read to the letter also remove every safe operation that is a counterpart — about 60 of the 117 |
| What changes on GitHub? | Nothing, until the owner says so. Before the first publication the owner renames today's `zazzcode/VCX-go` to `VCX-go-key`; `VCX-go` is then created new, with a history of its own. The lead recommends the key be private | Any other order the owner chooses |

## Options considered

| Option | Why not |
| --- | --- |
| One repository, the answers in a branch or a folder a student is told not to open | The answers would be one clone away. "it would not be in the repo" is the owner's requirement |
| One repository and a build tag for each wiring | Both wirings' code, the catalogue and the write-ups would still be in the clone |
| A `VCX-go` without the safe operations that are counterparts | Removes features, not answers: it would end API parity with VCX-nestjs and break the one UI that is to serve both |
| The counterpart's code commented out in the key, as the owner's words read literally | It would be uncompiled and untested until a student swapped it, and the shared UI calls the safe operations as they are. One commented call gives the student the same two lines to swap |
| A module path of the key's own | It is in every import and in the generated code, which is never edited by hand: the published tree would differ from the key in every file |

## Consequences

- [`AGENTS.md`](../../../AGENTS.md) gains a fifteenth invariant, **`VCX-go` holds no answer**, and says in 4, 7 and 12 what the split changes.
- Every row of the [port map](../../project/port-map/README.md) says where its switch line is. A builder writes that line with its scenario, in the same commit, and begins every file that exists only for the key with a marker.
- Step 1's phase 7 builds the tool, the swapped copy in the harness and CI for both trees. That contract changes on Step 1's own branch, under the owner's eye in its pull request.
- The tools that read and write the catalogue — `tools/scenario`, `tools/audit`, `tools/coverage` — and the publication itself exist only in the key, as do `.zazz/`, `.agents/` and `.zcode/`.
- In `VCX-go` nothing silences the linter: the `//lint:ignore` over a sink line goes with its marker, and `staticcheck`'s findings are information there.
- The scanners are measured against the key alone, where `tests/expected-*.json` is. What a scanner reports on `VCX-go` is the student's finding.
- Today's `zazzcode/VCX-go` holds the whole catalogue in its history. `VCX-go` must therefore be created new, never from that history, whatever is renamed.
