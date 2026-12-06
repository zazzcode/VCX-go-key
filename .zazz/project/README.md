# Project

What the lab is for and what will be built. These documents are for the people building and maintaining the lab.

| Document | Holds |
| --- | --- |
| [project.md](project.md) | Product orientation: purpose, users, capabilities, operating assumptions, boundaries, glossary |
| [project-plan.md](project-plan.md) | Objective, goals, success criteria, constraints, the build order, risks, open questions |
| [requirements.md](requirements.md) | Numbered functional and non-functional requirements, traced to steps |
| [scenario-catalog.md](scenario-catalog.md) | The index of every designed scenario: its ID, its service, its operation, its CWE, both OWASP editions, its span; the three retired IDs; the pins |
| [services/](services/README.md) | One specification per service: its data, its API and the RPC behind each operation, every designed weakness with its protected counterparts, its tests |
| [implementation-plan.md](implementation-plan.md) | The build order: the port map, the two repositories, the foundation, the services in parallel, integration, the pins, release |
| [notes/](notes/README.md) | Dated working notes: decisions and their reasons, what the proposal left open |

## State

Updated 2026-12-06.

- **Step 0 (branch `phase-0-plan-and-port-map`, with its corrections):** the plan, the architecture, the decision records, a specification for each service with its scenarios from the owner's proposal, a draft deliverable specification for every step, `AGENTS.md`, the skills, and the port map — each of the 101 rows of the [catalogue](scenario-catalog.md) with its file and its function, the safe operations counted again, and the OWASP 2025 values checked against the lists OWASP publishes ([port-map/](port-map/README.md); its contract, [000-plan-and-port-map](../specifications/000-plan-and-port-map/README.md)). No Go code exists on `main`, so nothing in this repository can be run.
- **Step 0a (branch `phase-0a-two-repositories`):** the two repositories the owner decided on 2026-12-06 — `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things — said by the plan and the architecture pages and by every row of the port map (its Switch column), with the fifteenth decision record, [ADR-015](../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md). Its contract is [000a-two-repositories](../specifications/000a-two-repositories/README.md), which records what the owner decided and answered on 2026-12-06, and writes what goes beyond the owner's words as the lead's default, awaiting the owner's yes. It writes documents only.
- **Next:** Step 1, the foundation, on `phase-1-foundation`. Its contract is [001-foundation](../specifications/001-foundation/README.md), which [000a revises on that branch](../specifications/000a-two-repositories/04-execution-sequence.md#84-the-edits-the-step-1-branch-owns) for phase 7's second half.
