# Specifications

One deliverable specification per step of the build. A specification is the contract for one bounded piece of work: it is written before the work starts, approved before implementation begins, and kept current while the work is done.

## What a service's specification is built from

Each service has two documents, and they answer different questions.

| Document | Answers | Where |
| --- | --- | --- |
| The **service specification** | What does the service do? What is its API, and which RPC is behind each operation? Which weaknesses does it contain, and what are their protected counterparts? | [`.zazz/project/services/`](../project/services/README.md) |
| The **deliverable specification** | Who builds it, on which branch, in which order? What are the acceptance criteria, the tests and the evidence? When must the implementor stop and ask? | this directory |

A deliverable specification never restates the API. It cites its service specification and adds the execution contract around it.

## Workflow

1. **Branch.** `git checkout -b phase-<n>-<slug>` from the step's base branch.
2. **Draft.** With the `spec-builder` skill ([`.agents/skills/spec-builder/`](../../.agents/skills/spec-builder/SKILL.md)), copy `regular-specification-template.md` from that skill into this directory as `<nnn>-<slug>.md` and fill it in; a specification of 400 lines or more becomes a folder, `<nnn>-<slug>/`, with an index and its sections split as `001-foundation/` is. Commit it as the first commit on the branch and open the pull request as a draft.
3. **Greenlight.** The Project Owner approves the specification in the pull request, or asks for changes. No implementation starts before that.
4. **Implementation.** Work on the same branch. When implementation changes the contract, update the affected section in place and add an entry to the change log at the end of the specification.
5. **Review.** When the definition of done is met and the evidence is in the pull request, mark it ready. The Project Owner reviews and merges.
6. **Durable documents.** The same pull request updates the [implementation plan](../project/implementation-plan.md), the [architecture](../architecture/README.md), the [scenario catalogue](../project/scenario-catalog.md) and `docs/` for whatever the change made untrue.

**In this lab, every deliverable specification was drafted in Step 0**, on `phase-0-plan-and-port-map`, at the owner's request. Each is revised as the first commit of its own branch — against what the steps before it delivered — and approved in that branch's pull request, as step 2 of the workflow says. Its implementation runs in a separate session after the Step 0 pull request is merged.

Specifications are committed Markdown, reviewed with the same pull request as the code.

## Index

The steps are defined in the [implementation plan](../project/implementation-plan.md#1-who-does-what).

| Specification | Step | Branch | Status |
| --- | --- | --- | --- |
| [`000-plan-and-port-map`](000-plan-and-port-map/README.md) | 0 — Plan, architecture, service specifications, port map | `phase-0-plan-and-port-map`; its corrections on `phase-0-plan-and-port-map-corrections` | Merged 2026-12-03 ([#1](https://github.com/zazzcode/VCX-go-key/pull/1)); corrected by a follow-up pull request, [#2](https://github.com/zazzcode/VCX-go-key/pull/2) |
| [`000a-two-repositories`](000a-two-repositories/README.md) | 0a — Two repositories | `phase-0a-two-repositories` | Drafted 2026-12-06 on the owner's decision of that day, awaiting greenlight |
| [`007-form-of-a-weakness`](007-form-of-a-weakness/README.md) | 2b — The form of a weakness: one scenario in one commit, with its safe path, its test in both modes, its write-up and its catalogue entry | `phase-7-specification`; nine units, `phase-7a` to `phase-7i` | Drafted 2026-12-16 on the owner's words of that day, awaiting greenlight |
| [`001-foundation`](001-foundation/README.md) | 1 — Foundation | `phase-1-foundation` | Revised 2026-12-04 as the first commit of its branch and 2026-12-05 for OQ-5; its pull request, [#3](https://github.com/zazzcode/VCX-go-key/pull/3), marked ready for review by the owner on 2026-12-05 and approved there the same day (the greenlight); in implementation |
| [`002a-accounts`](002a-accounts/README.md) | 2a — The `accounts` service | `phase-2a-accounts` | Drafted on phase-0, awaiting greenlight |
| [`002b-trading`](002b-trading/README.md) | 2b — The `trading` service | `phase-2b-trading` | Drafted on phase-0, awaiting greenlight |
| [`002c-notifications`](002c-notifications/README.md) | 2c — The `notifications` service | `phase-2c-notifications` | Drafted on phase-0, awaiting greenlight |
| [`002d-gateway`](002d-gateway/README.md) | 2d — The `gateway` service | `phase-2d-gateway` | Drafted on phase-0, awaiting greenlight |
| [`003-integration`](003-integration/README.md) | 3 — Integration | `phase-3-integration` | Drafted on phase-0, awaiting greenlight |
| [`004-dependency-pins`](004-dependency-pins/README.md) | 4 — The dependency pins and the `govulncheck` snapshot | none: installed on the Step 2 branches | Drafted on phase-0, awaiting greenlight |
| [`006-foundation`](006-foundation/README.md) | 2a — The not-vulnerable foundation: every RPC, every operation of the gateway, tests and the Postman collections; no weakness | `phase-6-specification`; nine units, `phase-6a` to `phase-6i` | Drafted 2026-12-16 on the owner's words of that day, awaiting greenlight |
| [`005-release`](005-release/README.md) | 5 — Verification and release | `phase-5-release-verify` | Drafted on phase-0, awaiting greenlight |
| [`001a-the-switch`](001a-the-switch/README.md) | 1a — The switch: the key runs safe by default, and vulnerable as a whole by one environment variable, in the place of commented lines | `phase-1a-the-switch` | Drafted 2026-12-16 on the owner's words of that day, awaiting greenlight |

Every specification is in the folder form, because each one filled in from the template runs past 400 lines. Follow-ups that VCX-nestjs needed after its Step 3 (a documentation pass, file-size splits, cleanup) get a specification here when they are needed, numbered `003a`, `003b`, … as there.

## What every deliverable specification cites

| It decides | From |
| --- | --- |
| What the step delivers and how it is checked | [requirements.md](../project/requirements.md), by requirement ID |
| Which weaknesses it adds, and their counterparts | the [service specification](../project/services/README.md), by scenario ID, and the [catalogue](../project/scenario-catalog.md) |
| How the pieces talk, where the data lives | [architecture/](../architecture/README.md), by section |
| The invariants no step may break | [AGENTS.md](../../AGENTS.md) and [security-model.md](../architecture/security-model.md#3-safety-rails) |

## Rules for this repository

- One deliverable, one specification, one branch, one pull request — except Step 4, whose pins ride the Step 2 branches ([004](004-dependency-pins/README.md)).
- Acceptance criteria are testable from their own text. Each names the behaviour, the boundary, the expected result and how it is verified.
- A specification may not add code that only matters for an application that stays up ([ADR-005](../architecture/decisions/ADR-005-ephemeral-stores-and-the-go-launcher.md)).
- A specification may not let a service call another service ([ADR-002](../architecture/decisions/ADR-002-star-services-never-call-each-other.md)).
- A builder's specification limits its writes to what it owns. Everything shared belongs to the lead.
- A weakness is not done until its marker, its switch line, its both-directions test, its Postman request, its documentation and its catalogue entry are in the same commit.
- Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../architecture/decisions/ADR-001-go-modules-one-per-service.md)).
- Commands are written into documentation only after they have been run.
- When the `spec-builder` skill asks for a standards index under `.zazz/standards/`, this repository has none. The rules above and `AGENTS.md` stand in for it.
