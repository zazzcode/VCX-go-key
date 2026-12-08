# `.zazz` — planning and working documents

`.zazz/` is the docs root for everything about *building* this repository: what the lab is for, how it is architected, what each service must do, and in which order it is built. It follows the [Zazz methodology](https://github.com/zazzcode/zazz-skills) as the sibling lab [VCX-nestjs](https://github.com/zazzcode/VCX-nestjs-key) adapted it: the project orientation lives in a `project/` directory instead of a single `project.md`; each service has a specification of its own under `project/services/`; and no standards library is vendored.

Since the owner's decision of 2026-12-06 there are two repositories: `VCX-go-key`, the answer key, which holds this directory; and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things, which carries no `.zazz/`. That `VCX-go` keeps the application whole is the lead's default, awaiting the owner's yes ([ADR-015](architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md); the contract, [000a-two-repositories](specifications/000a-two-repositories/README.md)).

The source this plan was written from is the owner's proposal of 2026-12-03, *VCX-go — the same exchange, the same gateway API, gRPC inside*, which lives outside the repositories on purpose. Where this directory and the proposal disagree, this directory is the plan, and the disagreement is listed in [project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md](project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md).

Documentation for people who *use* the lab will live in `docs/`, written in Steps 1 to 5. A file in `.zazz/` links to it instead of repeating it. The write-ups of the scenarios, under `docs/vulnerabilities/`, exist only in the key; the files `VCX-go` says of itself — its `README.md`, `AGENTS.md`, `SECURITY.md`, `LICENSE`, workflow and `docs/setup-and-testing.md` — are written in `application/` and published over; `SECURITY.md` is the application's own warning by the lead's default, awaiting the owner's yes ([000a-two-repositories, D-14](specifications/000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)).

## Layout

| Directory | Holds | Start at |
| --- | --- | --- |
| `project/` | Product orientation, the project plan, requirements, the build order, a specification per service, the scenario catalogue, dated working notes | [project/README.md](project/README.md) |
| `architecture/` | System shape, service communication over gRPC and mutual TLS, data, API design and schema parity, security model, test strategy, repository layout, decision records | [architecture/README.md](architecture/README.md) |
| `specifications/` | One deliverable specification per step of the build | [specifications/README.md](specifications/README.md) |
| `ephemeral/` | Scratch, run logs, handoffs. Ignored by Git | — |

## Reading order

1. [project/project.md](project/project.md) — what the lab is.
2. [project/project-plan.md](project/project-plan.md) — why it exists, what success is, and what was decided.
3. [project/services/README.md](project/services/README.md) — the contract of each service, with every designed weakness, its span and its protected counterparts.
4. [project/implementation-plan.md](project/implementation-plan.md) — the build order: the port map, the foundation, the services in parallel, integration, the pins, release.
5. [architecture/project.md](architecture/project.md) — the system shape.
6. [specifications/README.md](specifications/README.md) — which deliverable specification covers which step.

## Documentation model

- Durable documents are committed Markdown, reviewed through the same pull requests as code.
- One deliverable is one feature branch (`phase-<n>-<slug>`) and one pull request. An agent commits and pushes to the feature branch; merge happens only after the owner's review. See [project/project-plan.md](project/project-plan.md#8-branch-and-pr-workflow). `VCX-go`'s only branches and pull requests are the publication's, and nothing else writes its `main`: after the owner merges to the key's `main`, a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges.
- A deliverable specification is written with the `spec-builder` skill, vendored in [`.agents/skills/`](../.agents/skills/README.md). In this lab every step's specification was drafted in Step 0; its implementor revises it as the first commit of its branch, and the owner approves it there.
- `.zazz/ephemeral/` is never committed.
