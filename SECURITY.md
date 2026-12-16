# Security policy

**Do not deploy `VCX-go-key` or `VCX-go`.**

`VCX-go-key` is the answer key of `VCX-go`: the Go application of a sample cryptocurrency exchange that is built to carry deliberate security weaknesses, so that vulnerability scanners can be tested against it. Every listener binds `127.0.0.1` only, every account and every market datum is fake, and nothing persists after a shutdown: the lab is meant to be started, exercised and stopped.

## Every weakness is deliberate

A weakness in this lab is there on purpose, and this repository is where each one is written down:

- **The catalogue**, `catalog/catalog.json`: every scenario with its weakness, its CWE and where it lives; [the scenario catalogue](.zazz/project/scenario-catalog.md) of the plan counts them.
- **The weak line itself**: a marker comment on it, and under the live line a commented switch line that swaps the weak operation for its protected counterpart.
- **The write-up of each scenario**, under `docs/vulnerabilities/`.
- **The test and the request that exploit each one**, with the expected findings of the scanners under `tests/`.
- **The dependency pins.** A vulnerable dependency stays pinned on purpose, and every advisory it carries is a finding the dependency scanner must report: the advisories are recorded in the audit's snapshot, `tests/expected-audit.json`, and a pin is never upgraded or removed to quiet a scanner.

**This version holds none of these yet.** Step 1 built the foundation, the application whole, and no weakness is written in code; the scenarios, their write-ups and their pins come with Steps 2 to 4.

`VCX-go` is produced from the key by a tool that removes five things: every switch line, the catalogue and the expected findings, the write-up of every scenario, the exploit tests and requests, and the marker on each weak line. A check fails its build if any survives. That the publication is run by the lead after a merge to the key's `main` is the lead's default, awaiting the owner's yes; what the owner decided of the answer key on 2026-12-06 is in [the README](README.md#two-repositories).

## Reporting a vulnerability

The owner has set no channel for reporting a vulnerability, and none is promised here. A weakness the catalogue holds is deliberate and needs no report.
