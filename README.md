# VCX-go

The Go lab of **VCX**, the Vulnerable Crypto Exchange: a deliberately vulnerable application, built to test vulnerability scanners. It serves the same client API as [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs) — one GraphQL schema and the same REST routes, on the same ports — from a gateway in front of three Go services (`accounts`, `trading`, `notifications`) that speak gRPC over mutual TLS. 101 scenarios, each with a protected counterpart, and a set of vulnerable dependency pins.

**Do not deploy it.** It listens on `127.0.0.1` only, runs on fake data, and is meant to be started, exercised and stopped.

## Two repositories

On 2026-12-06 the owner decided, in chat, that VCX-go becomes two repositories. This repository is the answer key.

- **`VCX-go-key` is the answer key.** The lab with its answers in it: the catalogue of the 101 scenarios, the write-up of each, the tests and the requests that exploit each one, and a marker on every weak line. For each scenario one commented-out line, the **switch line**, swaps the weak operation for its protected counterpart: a student swaps two lines by hand, rebuilds, and sees the difference.
- **`VCX-go` is the weak application, with no answers in it.** The same application, produced from the key by a tool, planned as `go tool publish`, that removes five things: every switch line; the catalogue and the expected findings; the write-up of every scenario; the exploit tests and the exploit requests; the marker on each weak line. A check fails the build if any survives. There the flaws are to be found, not read.

Two readings of the decision were open when the plan was revised. Each follows the lead's default until the owner says otherwise:

- **What `VCX-go` loses.** The lead's default: the application stays whole. Every operation stays in `VCX-go`, weak and safe alike, because the safe ones are also the exchange's ordinary features and the one UI that is to serve both applications calls them. Only the five things are removed.
- **GitHub.** The lead's default: nothing changes until the owner says so. This repository is `zazzcode/VCX-go` there today; it becomes `VCX-go-key` when the owner renames it, before the first publication, and `VCX-go` is then created new, with a history of its own.

The contract is [000a-two-repositories](.zazz/specifications/000a-two-repositories/README.md); [ADR-015](.zazz/architecture/decisions/ADR-015-two-repositories-the-key-and-the-lab.md) records why.

## State

**The plan is written (Step 0), and Step 1, the foundation, is in progress on its own branch.** No scenario is built yet: `main` holds no code of a flaw, so there is nothing to find here. The plan is in [`.zazz/`](.zazz/README.md): start with the [project](.zazz/project/project.md), the [service specifications](.zazz/project/services/README.md) and the [scenario catalogue](.zazz/project/scenario-catalog.md). The build order is the [implementation plan](.zazz/project/implementation-plan.md). Agents read [AGENTS.md](AGENTS.md) first.

How to set up, start and test the lab is written in Step 1, after each command has been run. The publication has no command line yet, for the same reason: `go tool publish` is planned and has not been run.

## License

[MIT](LICENSE).
