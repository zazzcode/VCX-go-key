# The not-vulnerable foundation — Deliverable Specification

**Worktree / branch:** this specification's branch is `phase-6-specification`. The work is nine branches, each with one small pull request, named in [§3](01-reading-and-scope.md#3-scope-and-review-shape), each made from the one below it or from `main` once that has merged.
**Feature:** VCX-go, the deliberately vulnerable Go lab, and its answer key
**Milestone:** M2 — the services (Step 2a, the first of the two halves of Step 2)
**Deliverable:** the not-vulnerable foundation: every operation of the gateway's API answers, with fake data, through the three services; no operation answers `NOT_IMPLEMENTED`; tests and a Postman request for every call to the gateway
**Project Owner:** @zazzcode
**Deliverable Owner:** @zazzcode
**Delivery topology:** nine review units in a fixed order — for each service its store, then its operations; then the gateway in three slices — each built only when the one before it is in review; a stack built one deep, with `gh stack`
**Review artifact:** this pull request holds the specification; each unit's pull request holds its code, its tests and its requests
**Approved review shape:** nine pull requests of about fifteen to forty-eight files each, a unit split in two before it is built if its count would pass forty-eight — the lead's proposal, awaiting the owner's greenlight
**Decomposition rationale:** the work is 147 RPCs with their handlers (60, 53 and 34) and 174 operations of the gateway by the parity tool. In one pull request for a service it would be about sixty files, the owner's cap or over it, and past its purpose; in nine, each is read in one sitting and each depends on the one below it by a contract that is already fixed — a proto, an interface, a route list. Rejected: four pull requests, one per module, each at the cap; one per RPC group, which is twenty-five and costs more in openings than it saves in reading.
**Integration branch:** `main`. The specification's branch was made from `phase-2-foundation-first` at `90be499`, the plan's branch, whose pull request (#11) splits Step 2 in two halves and makes the specifications the first task; #11 was merged on 2026-12-16 and GitHub moved this one onto `main` at 21:48:37Z of that day.
**Merge policy:** PR review required — agents commit/push feature branches only; the owner merges, from the bottom up.
**Drafted:** 2026-12-16, by the lead, on the owner's words of that day, from the handoff the lead before wrote at 16:10Z.
**Shared run log:** `.zazz/ephemeral/001-foundation-run-log.md` and `.zazz/ephemeral/000-plan-and-port-map-run-log.md` (local only, ignored by Git).
**Execution tracking:** local run log only. `AGENTS.md` records that the repository has no work tracker.
**Implementation coordination:** the lead, with one `service-builder` at a time (the owner's word of 2026-12-16: "ideally work more serially"); the lead makes every shared change the units need before the unit that needs it
**Companion skills for implementation:** `spec-driven`, `pr-builder`, `pr-review`, `doc-check`

**Greenlight.** Drafted 2026-12-16, awaiting greenlight. It depends on `001a-the-switch` — its decision record is merged, and is named by text and not by link, for this branch was cut before that merge — in one thing only: the start of each process holds its switch line and its key-only file once that code is built; this specification's units are made after the switch's code is merged, or they take those two lines from its branch. What is the lead's choice is put to the owner in [part 7](07-completion-and-prompt.md#for-the-owner).

---

## 0. Capability

Step 2a of the plan: the exchange as a working application with **no weakness in it**. Today the surface is matched and the behaviour is not: the gateway serves the schema and the routes of VCX-nestjs, and 97 of its 103 resolvers answer `NOT_IMPLEMENTED`; the services hold two RPCs each. This deliverable makes every one answer with the lab's fake data:

- **The three services**, each with every RPC of its service specification, its store, its seed, health and reset — built safe.
- **The gateway**, every resolver and every route calling its RPC and mapping the reply to VCX-nestjs's shape; the fourteen safe endpoints of its own; the joins.
- **The tests**: each service's functional tests, started alone; the gateway's mapping tests against stub services; the end-to-end suite through the whole lab; parity.
- **The Postman collections**: a request for every route and every GraphQL operation of the gateway, run by one command under Newman.

**What it is not.** No weakness is written. No pin is installed. The catalogue gains no entry. An operation that will carry a scenario in Step 2b is built here as its safe path, so that Step 2b changes a line and adds a file, and never a layout.

---

## Contents

| File | Sections | What it holds |
| --- | --- | --- |
| [01-reading-and-scope.md](01-reading-and-scope.md) | 1 to 3 | The owner's words, required reading, invariants, the nine units |
| [02-decisions-and-rules.md](02-decisions-and-rules.md) | 4 and 5 | The nine decisions common to every unit; what is taken from 002a to 002d; the agent implementation rules |
| [03-accounts.md](03-accounts.md) | 6 and 7 | The `accounts` schedule: its two units, their criteria, tests and sequence |
| [04-trading.md](04-trading.md) | 8 and 9 | The `trading` schedule |
| [05-notifications.md](05-notifications.md) | 10 and 11 | The `notifications` schedule |
| [06-gateway.md](06-gateway.md) | 12 and 13 | The `gateway` schedule: three units, the collections, parity |
| [07-completion-and-prompt.md](07-completion-and-prompt.md) | For the owner; 14 to 17 | The lead's choices that await the owner's yes; definition of done; open questions; run log protocol; agent implementation prompt |
| [08-change-log.md](08-change-log.md) | 18 | The implementation and review change log, whole |
