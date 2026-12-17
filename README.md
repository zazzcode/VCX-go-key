# VCX-go-key

**This repository is the answer key of `VCX-go`.** `VCX-go` is the Go lab of **VCX**, the Vulnerable Crypto Exchange: a deliberately vulnerable application, built to test vulnerability scanners. It serves the same client API as [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs-key) — one GraphQL schema and the same REST routes, on the same ports — from a gateway in front of three Go services (`accounts`, `trading`, `notifications`) that speak gRPC over mutual TLS. In the key every weakness is written down: what it is, where it lives, how it is exploited and what defeats it. There the flaws are to be found; here they are to be read.

**What each endpoint looks like in the two repositories** (the owner's words of 2026-12-16; the default is their word of 2026-12-17). About 30% of all routes are safe in both repositories, so that not every way in leads to a weakness. Every other route or gRPC function is weak in `VCX-go`, and `VCX-go-key` holds its answer: the safe, correct path beside the vulnerable code, the CWE in a marker comment on the weak line, and a write-up of each weakness that names the files and shows the fix. In the key the safe path of each weakness stands beside the vulnerable one, and the lab runs one mode or the other as a whole, not route by route, by one environment variable in the place of commented lines: `VCX_LAB_MODE` unset or `vulnerable` runs the lab as `VCX-go` does, which is the default, and `safe` runs it with every safe path in place ([001a-the-switch](.zazz/specifications/001a-the-switch/README.md)). In `VCX-go`, the test application, there is none of that answer: the vulnerable code for the weak routes and the safe code for the others, and no safe path, no marker, no catalogue, no write-up and no exploit. No scenario is written yet (see State below): this is the form every one takes when it is.

**Do not deploy it.** It listens on `127.0.0.1` only, runs on fake data, and is meant to be started, exercised and stopped.

## Start

From the root of a clone, on four ports nothing else holds:

```sh
GOWORK=off go tool start
```

Ctrl-C stops the lab and leaves nothing behind. Every other command — the suites, the key's own checks and the publication — is in [AGENTS.md](AGENTS.md#repository-commands) and in [the setup and testing guide](docs/setup-and-testing.md), each as it was run.

## Where the answers are

No scenario is written in code in this version. Step 1 built the foundation, the application whole; the plan names 101 scenarios, each with a protected counterpart, and a set of vulnerable dependency pins, and Steps 2 to 4 write them. When one is built, its answer is in the key alone:

- **The catalogue**, `catalog/catalog.json`: every scenario with its weakness, its CWE and where it lives, counted in [the scenario catalogue](.zazz/project/scenario-catalog.md) of the plan.
- **The weak line itself**: a marker comment on it, and a **safe path** — the protected counterpart's call, or the hardened setting — in a file only the key has. The lab runs the weak operation by default; with `VCX_LAB_MODE=safe` in its environment it runs the safe path, everywhere at once.
- **The write-up of each scenario**, under `docs/vulnerabilities/`.
- **The test and the request that exploit it**, beside the operation's own tests and under `postman/`.
- **The dependency pins**, deliberate, with the advisories they carry in the audit's snapshot.

The plan that orders this work is in [`.zazz/`](.zazz/README.md): start with the [project](.zazz/project/project.md), the [service specifications](.zazz/project/services/README.md) and the [implementation plan](.zazz/project/implementation-plan.md). Agents read [AGENTS.md](AGENTS.md) first.

## Two repositories

On 2026-12-06 the owner decided, in chat, that VCX-go becomes two repositories: "a completed separate answer-key repo and the base repo VCX-go is a test for AI agent or SAST or human". The owner renamed this repository that day: on GitHub it is [`zazzcode/VCX-go-key`](https://github.com/zazzcode/VCX-go-key), public by the owner's choice. And the owner decided on 2026-12-06 what the README of `VCX-go` says: in its first lines, that it is a test with no answers in it and that the answers are in `VCX-go-key`; then every weakness demonstrated, by class, with the CWE and a count, and nothing more.

- **`VCX-go-key` is the answer key.** The lab with its answers in it: the catalogue of the 101 scenarios, the write-up of each, the tests and the requests that exploit each one, and a marker on every weak line. For each scenario its **safe path** stands in a file only the key has, joined at the start of each process: the key runs vulnerable by default and runs the whole lab safe when `VCX_LAB_MODE=safe` is in its environment; no line is commented and no line is changed by hand.
- **`VCX-go` is the weak application, with no answers in it.** The same application, produced from the key by a tool, `go tool publish`, that removes five things: the files that hold every safe path, the exploit tests and requests among them (the tests being those that send an attack payload, assert what an attack gains or assert that an attack is refused); the switch line in the start of each process; the catalogue and the expected findings; the write-up of every scenario; and the marker on each weak line. A check fails the build if any survives. By the owner's decision of 2026-12-06, in chat, its tests send only safe inputs, and none of them says which operation is weak. There the flaws are to be found, not read.

What goes beyond the owner's words is the lead's default, awaiting the owner's yes:

- **What `VCX-go` keeps.** The lead's default: the application stays whole. Every operation stays in `VCX-go`, weak and safe alike, because the safe ones are also the exchange's ordinary features and the one UI that is to serve both applications calls them. Only the five things are removed. The owner restated the architecture that day — one gateway and three services in a star — and did not contradict the reading when the lead stated it.
- **The README's list.** The publication renders it from the catalogue, so that no hand writes it: the lead's default.
- **The warning `VCX-go` carries.** Its own `SECURITY.md`, the sixth of the files written in `application/` and published over the key's: do not deploy, loopback only, fake data, that the answers are in `VCX-go-key`, and no weakness named by file, function or route. The key's own is never copied. The lead's default.
- **GitHub.** A publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges; nothing else writes that repository's `main`, and it has no other branch or pull request: the owner's decision of that day. The owner created [`zazzcode/VCX-go`](https://github.com/zazzcode/VCX-go) on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1. That the lead runs each publication after a merge to the key's `main` is the lead's default, awaiting the owner's yes.

The contract is [000a-two-repositories](.zazz/specifications/000a-two-repositories/README.md), revised by [001a-the-switch](.zazz/specifications/001a-the-switch/README.md); [ADR-015](.zazz/architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md) records why.

## State

**The foundation is built, and no scenario is.** The three services, the gateway, the shared libraries and the protos are whole, with the lab's start, its suites, the catalogue and the checks of the ground truth; no deliberate weakness is in the code yet, so there is nothing to find in `VCX-go` and nothing to read here. Steps 2 and 3 write the scenarios. Each command of the key was run before it was written, and the day of a run is beside it in [AGENTS.md](AGENTS.md#repository-commands); how to run the lab, its suites and the publication is in [the setup and testing guide](docs/setup-and-testing.md).

## License

[MIT](LICENSE).
