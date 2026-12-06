# Architecture

The intended technical shape of the system. A specification links to the section it depends on instead of restating the design. If implementation shows a decision here is wrong, the document changes through review — one step does not silently fork the shape.

The shape is one application in two repositories, by the owner's decision of 2026-12-06: everything here is written in `VCX-go-key`, the answer key; `VCX-go` is produced from the key by a tool that removes five things and keeps the application whole, which is the lead's default, awaiting the owner's word ([ADR-015](decisions/ADR-015-two-repositories-the-key-and-the-lab.md); the contract, [000a-two-repositories](../specifications/000a-two-repositories/README.md)).

| Document | Holds |
| --- | --- |
| [project.md](project.md) | System context, the four processes, communication and data ownership at a glance, cross-cutting concerns, the important flows, risks, the index of decisions |
| [service-communication.md](service-communication.md) | The edge, gRPC over mutual TLS, the run's authority, the proto layout, metadata and identity, interceptors, deadlines and errors, outbound requests, startup order |
| [data-architecture.md](data-architecture.md) | The three stores and their Go drivers, entities, money, fake data, reset, transactions |
| [api-design.md](api-design.md) | The one schema, the gateway's REST routes, schema and route parity, the Go-only operations, errors, conventions |
| [security-model.md](security-model.md) | Trust boundaries with mTLS inside, the functional baseline in Go, the safety rails, how a deliberate flaw is added — with its switch line and its key-only marker — the HTTP-sink rule |
| [testing-strategy.md](testing-strategy.md) | Test layers under `go test`, the harness and its certificates, the swapped copy and both wirings, races under `-race`, Newman, ground truth with spans, CI in both trees |
| [repository-layout.md](repository-layout.md) | Modules, the tree, tooling and versions, conventions |
| [decisions/](decisions/README.md) | Decision records |

## Levels

These are project-level documents. Design that belongs to one deliverable lives in the step's [specification](../specifications/README.md). The API of each service, its RPCs and its scenarios live in its [service specification](../project/services/README.md).
