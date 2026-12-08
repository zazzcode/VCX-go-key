# VCX-go

The Go lab of **VCX**, the Vulnerable Crypto Exchange: a deliberately vulnerable application, built to test vulnerability scanners. It serves the same client API as [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs-key) — one GraphQL schema and the same REST routes, on the same ports — from a gateway in front of three Go services (`accounts`, `trading`, `notifications`) that speak gRPC over mutual TLS. 101 scenarios, each with a protected counterpart, and a set of vulnerable dependency pins.

**Do not deploy it.** It listens on `127.0.0.1` only, runs on fake data, and is meant to be started, exercised and stopped.

## Two repositories

On 2026-12-06 the owner decided, in chat, that VCX-go becomes two repositories: "a completed separate answer-key repo and the base repo VCX-go is a test for AI agent or SAST or human". The owner renamed this repository that day: on GitHub it is [`zazzcode/VCX-go-key`](https://github.com/zazzcode/VCX-go-key), public by the owner's choice. And the owner decided on 2026-12-06 what the README of `VCX-go` says: in its first lines, that it is a test with no answers in it and that the answers are in `VCX-go-key`; then every weakness demonstrated, by class, with the CWE and a count, and nothing more.

- **`VCX-go-key` is the answer key.** The lab with its answers in it: the catalogue of the 101 scenarios, the write-up of each, the tests and the requests that exploit each one, and a marker on every weak line. For each scenario one commented-out line, the **switch line**, swaps the weak operation for its protected counterpart: a student swaps two lines by hand, rebuilds, and sees the difference.
- **`VCX-go` is the weak application, with no answers in it.** The same application, produced from the key by a tool, planned as `go tool publish`, that removes five things: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests — those that send an attack payload, assert what an attack gains or assert that an attack is refused — and the exploit requests; the marker on each weak line. A check fails the build if any survives. By the owner's decision of 2026-12-06, in chat, its tests send only safe inputs, and none of them says which operation is weak. There the flaws are to be found, not read.

What goes beyond the owner's words is the lead's default, awaiting the owner's yes:

- **What `VCX-go` keeps.** The lead's default: the application stays whole. Every operation stays in `VCX-go`, weak and safe alike, because the safe ones are also the exchange's ordinary features and the one UI that is to serve both applications calls them. Only the five things are removed. The owner restated the architecture that day — one gateway and three services in a star — and did not contradict the reading when the lead stated it.
- **The README's list.** The publication renders it from the catalogue, so that no hand writes it: the lead's default.
- **The warning `VCX-go` carries.** Its own `SECURITY.md`, the sixth of the files written in `application/` and published over the key's: do not deploy, loopback only, fake data, that the answers are in `VCX-go-key`, and no weakness named by file, function or route. The key's own is never copied. The lead's default.
- **GitHub.** A publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges; nothing else writes that repository's `main`, and it has no other branch or pull request: the owner's decision of that day. `VCX-go` does not exist on GitHub yet. That it is created at the first publication, and that the lead runs each publication after a merge to the key's `main`, is the lead's default.

The contract is [000a-two-repositories](.zazz/specifications/000a-two-repositories/README.md); [ADR-015](.zazz/architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md) records why.

## State

**The plan is written (Step 0), and Step 1, the foundation, is in progress on its own branch.** No scenario is built yet: `main` holds no code of a flaw, so there is nothing to find here. The plan is in [`.zazz/`](.zazz/README.md): start with the [project](.zazz/project/project.md), the [service specifications](.zazz/project/services/README.md) and the [scenario catalogue](.zazz/project/scenario-catalog.md). The build order is the [implementation plan](.zazz/project/implementation-plan.md). Agents read [AGENTS.md](AGENTS.md) first.

How to set up, start and test the lab is written in Step 1, after each command has been run. The publication has no command line yet, for the same reason: `go tool publish` is planned and has not been run.

## License

[MIT](LICENSE).
