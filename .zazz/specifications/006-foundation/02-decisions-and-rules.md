# 006-foundation, part 2 — decisions and rules

## Contents

- [4. Decisions](#4-decisions)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)

## 4. Decisions

Each decision answers "why this over the obvious alternative?" They are common to the nine units; a schedule adds its own beside them.

### D-1 — Every operation is built safe; one that will carry a scenario is built as its safe path

**Decision.** Every RPC and every operation of the gateway is built in this step as safe code that answers with the fake data. For an operation whose row carries a scenario, the safe code is **its safe path**: what the row's Switch cell of the port map says the swap calls or applies — the protected counterpart, called directly; the counterpart through a short adapter; or the operation's own code with the counterpart's technique where the weak line will be. So when Step 2b writes the weakness, the safe body moves to a key-only file and the weak line takes its place, and no layout moves. **The safe line is written in the shape the weak line will take.** By the owner's word of 2026-12-16, in the console, a weakness is to be hard for a static scanner to find; the weak line that replaces the safe one can be quiet only if the code around it lets a plain choice be the weak one — the same store method or helper taking the caller's value instead of the bound one. The lead names that shape for each operation of a row in the unit's brief, and the builder writes the safe line so that the weak line needs no layout of its own. `007-form-of-a-weakness` holds the requirement, as its D-13; it is named by text, for this branch was cut before that record's.

**Why.** The plan's own order ([section 4](../../project/implementation-plan.md#4-step-2--the-services-in-parallel)) is the proto, the store, the seed and every safe operation first. An operation built now by any other safe code would be written a second time in Step 2b. Building it as its safe path costs nothing more now — it is one way of writing the feature safely — and it makes Step 2b one line and one file per scenario, which is the form 001a's D-5 fixes.

### D-2 — Every setting stands at its hardened value

**Decision.** The server-settings table of each service specification (its section 6) names, per setting, the value the weak application has and the hardened value. In this step every one stands at its hardened value, as plain code: one listener, TLS 1.3 at the least, grpc-go's own limits, both interceptor chains, the recovery interceptor, the internal token in constant time, the caller's name checked, reflection not registered, the gateway-only list filled, no committed key material, the `http.Server`'s timeouts, the limits on GraphQL, the security headers, a body limit on every route. Each setting that has a row is a field of the assembled value of its process, set on the line of the start that assembles it and read where its Sink cell names, so that the switch line reaches it ([D-10](#d-10--a-start-assembles-what-a-row-replaces-the-operations-and-the-settings)).

**Why.** A builder of this step writes the application a careful engineer would: there is no reason for it to open a cleartext listener. Step 2b then moves each setting to the weak value on the line of the process's start and keeps the hardened value in the key-only function (001a's D-4), so that in `VCX-go` the weak setting reads as a plain choice of configuration. Rejected: building the weak settings now behind the switch — it would put a weakness in the code before the foundation is finished, against the owner's order of work.

### D-3 — The API is VCX-nestjs's; the RPCs behind it are the service specifications'

**Decision.** The gateway's schema and routes are those of `VCX-nestjs` plus the Go-only lists, and `go tool parity check` proves it at every head. Which RPC stands behind an operation, and with what request and reply, is the service specifications' (their sections 4 and 5); this step changes none of them. The reference for what an operation *does* is `VCX-nestjs-key`, read only; where its behaviour and a row of a service specification disagree, the row is put to the lead, who puts it to the owner: the tables are the owner's.

**Why.** The owner's words: "we want the gateway API to be the same GraphQL, and the other services just need to satisfy that outward-facing API". The services are this lab's own behind the gateway, within the star; the surface is not.

### D-4 — Where the code goes: the file and the function the port map names

**Decision.** Every operation has a handler function, in the file and by the name the port map gives it — safe and vulnerable alike, for the map gives every operation one. A sink's file and function are where the operation's work is written, with the counterpart's technique in place of the weak line; a counterpart's file and function are where it is written. A helper's name and a file's name inside its package may be refined as 002a to 002d allow, provided no sink moves.

**Why.** The port map binds the builder already ([its section 2](../../project/port-map/README.md#2-how-to-read-a-row)), and a weakness in Step 2b is one line where the map says. An operation written elsewhere now would be moved then, and a move is the change a reviewer cannot check by a diff.

### D-5 — Nine units in a fixed order, and what each proves before the next

**Decision.** The order is [§3](01-reading-and-scope.md#3-scope-and-review-shape)'s table. A store unit is done when its proto is pushed and generated, its store and its seed are tested against a real engine, and reset restores the fake data. An operations unit is done when every RPC answers in its integration tests, the service started alone. A gateway slice is done when its operations answer against stub services and through the whole lab, and its collection passes under Newman. The last unit is done when nothing answers `NOT_IMPLEMENTED`, parity is green and the end-to-end suite answers a query whose fields come from all three services.

**Why.** Each unit's proof is possible without the units after it. Rejected: all three protos and stores first, so that the gateway could begin earlier — it puts two store units in a row before anything is seen to work through the gateway, and the owner asked for serial work at a pace they can follow.

### D-6 — What Step 2a takes from 002a to 002d, and what it leaves

**Decision.** The four deliverable specifications were written in Step 0 for scenarios and counterparts together. This step takes their shape of the service — the proto, the store, the seed, the functional and authorization tests, reset and stop, static and scope — and their decisions that describe the honest application. It leaves to Step 2b every decision that describes a weakness, and every criterion of a scenario, a switch line, a catalogue entry, a documentation module or both wirings. A builder reads a decision's text before it applies it; the titles below are as they stood on 2026-12-16.

| Specification | Taken in Step 2a | Left for Step 2b (and Step 4 for the pins) |
| --- | --- | --- |
| [002a-accounts](../002a-accounts/README.md) | D-1 the key pair made at start; D-3 session revocation; D-4 seeded password hashes. AC1 every RPC; AC2 authorization; AC7 reset and stop; AC9 static and scope; AC6 read as: every operation exists | D-2, D-5 to D-8, D-10 to D-13; AC3 to AC5, AC8, AC10 to AC13 |
| [002b-trading](../002b-trading/README.md) | D-2 GORM where the counterparts use it; D-3 money; D-4 daily limits; D-8 its half that holds (`Withdraw` and `TickPrices` under goroutines); D-9 reports and bundles; D-12 a twin's messages | D-1 two pools (one here); D-5 to D-7; D-10, D-11, D-13 to D-16 |
| [002c-notifications](../002c-notifications/README.md) | D-1 every outbound request through `internal/labnet`; D-2 the webhook receiver of the tests | D-3 to D-15 but D-9 (the pins, Step 4) |
| [002d-gateway](../002d-gateway/README.md) | D-1 built against pushed protos and stub services; D-2 `graphCall` and `restCall` as Step 1 wrote them; D-8 error mapping | D-3 to D-7, D-9 to D-15 |

**Why.** One specification per deliverable: the four remain the contract of Step 2b for their service, revised as the first commit of that half's branch against what this step delivered. Writing a fifth set for the weaknesses would be two contracts for one thing.

### D-7 — The tests: the honest use of every operation, in one style; a refusal, key-only

**Decision.** Each service's integration tests hold one functional test per RPC: a safe input from a caller entitled to it, and the honest answer, by the fake data — for the sixty, the fifty-three and the thirty-four alike, in the same files, in the same style, in the order of the service specification's tables. Nothing in a published test says which operation will carry a scenario. The tests that assert a refusal — a caller not entitled, an input rejected, a certificate the table does not list — are in a key-only file, by [000a, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs). The gateway's mapping tests stand on stub services; its own endpoints are tested against the handler alone.

**Why.** `VCX-go` keeps the functional tests, and they must be a map to nothing. The honest use of an operation that will be weak is its feature, and it holds in both modes, so testing it beside every safe one tells nothing.

### D-8 — The collections: one request for every call to the gateway, written by the unit that makes it pass

**Decision.** By the end of the last unit, the four collections hold one request for each of the 81 REST routes and each of the 93 GraphQL operations, plus the seven Go-only routes and the ten Go-only operations, each asserting the honest answer with the fake data, and `GOWORK=off go test -count=1 -tags collections ./tests/collections/...` is green. A request is written by the gateway unit that lights its operation: the `accounts` collection in unit 7, the `trading` collection in unit 8, and the `notifications` and `gateway` collections in unit 9. A service's store and operations units write no request.

**Why.** A request can assert an honest answer only once the gateway answers it; written earlier it would be red or assert nothing. The rule that a folder of the collections is its service's gives way here to the rule that a pull request is green: the gateway's builder writes the three services' collections, by this decision, and the lead owns the Postman environment.

### D-9 — No weakness, no pin, no entry; the coverage check stays red by design

**Decision.** `go tool coverage check` exits 1 at the end of every unit, as it does today: it reads a catalogue with no active entry. It is not a finding of this step and it is not quieted. No vulnerable dependency is installed: the pins are Step 4's.

**Why.** The check's purpose is to say when the lab is covered; until a scenario exists it cannot. Quieting it would mean adding a scenario, which is the next half's work.

### D-10 — A start assembles what a row replaces: the operations and the settings

**Decision.** In every process of the lab, an operation or a setting that has a row is reached through the value its start assembles, and nowhere else, so that the switch line can put a safe path in its place (001a-the-switch, D-4). What that asks of this step:

1. **The three services** take their handlers through the interfaces `server.Options` already holds, as today. Each setting that has a row is a field of `server.Options`, set on the line of the start that assembles it and read where its Sink cell names — `New`, `tlsConfig`, `ListenPlain`, `loadKeys` — at its hardened value in this step. A setting decided today inside such a function moves onto the value in the unit that builds it.
2. **The gateway** takes its REST handlers and its GraphQL resolver through `server.Dependencies`: the start makes both, the value holds each through an interface — an interface of the handlers' own, one method a route, and gqlgen's `ResolverRoot` — and `NewMux` registers what the value holds, so that a method replaced on the value is the one that answers. Today the value holds three connections, and `NewMux` makes both inside itself, where the switch line cannot reach them. Each setting that has a row is a field of `Dependencies` likewise — the `http.Server`'s timeouts, the GraphQL settings, the batch rule, the public scope — read in `Run`, `defaultSettings`, `(batchTransport).Do` and `publicMux` as its Sink cell names.

**Why.** The switch is one line in each start, after the value is assembled; what the line cannot reach, it cannot make safe. The proof of 001a was one service whose value already took its handlers through an interface. The gateway's does not, and in all four processes the hardened settings stand inside functions: the lead read it on the code of `main` on 2026-12-16, before the switch's code was built. To build the value so now costs a field and an interface; to build it in Step 2b would cost a layout, with weaknesses already written on the old one. Rejected: a field holding a function, one per operation, which in `VCX-go` would mark each weak operation (001a-the-switch, D-4).

**Built in.** The unit that builds a setting gives the value its field and the start its line; the gateway's first unit (7) gives `Dependencies` its two interfaces and `NewMux` its registrations; its last (9) gives `Dependencies` the fields of its settings. Each unit's brief names the rows whose setting the unit builds.

### What every unit shows to be done

Besides its own criteria, each of the nine shows these six; a schedule does not repeat them.

- **C1 — Static and scope clean.** `GOWORK=off go tool each -- gofmt -l .` prints nothing; `go vet` and `staticcheck` are clean in every module; `GOWORK=off go tool size check` exits 0; `git diff <the unit's base> --stat` lists only the unit's scope table.
- **C2 — The rails.** After each suite that starts a process: no engine process, no temporary directory, no certificate file; the outbound record holds loopback only.
- **C3 — Nothing else moved.** `go tool scenario check` and `go tool audit check` exit 0; no `go.mod` or `go.sum` differs from the base but by the three commands a builder may run; the scenario tables and the port map cells are byte-equal to the base.
- **C4 — The lead's three checks on a clean clone of the head**: the lab's invariants script, the whole of Step 1's suites, and a dry run of the publication that reads the tree it makes — 0, 0 and 0; and the workflow's run at the head green in every job.
- **C5 — Read on both axes.** One reader on each; the round as a comment and the remediation as another; the body short.
- **C6 — Every command a document names has been run**, with the day beside it.

## 5. Agent Implementation Rules

### Team Integration

Commit and push only to the unit's branch. Do not merge; the owner merges, from the bottom of the stack up. Nothing is published to `VCX-go` by this step.

### Command Working Directory

Every Go command with `GOWORK=off`, from the module it names; the repository's commands are those of [AGENTS.md](../../../AGENTS.md#repository-commands).

### Commit And Push

One coherent green commit a group of operations, its line in both run logs in the same shell command. The proto of a store unit is its first commit after the specification's, generated by command and pushed before any handler of another module is built on it.

### Scope Verification

`git diff <the unit's base> --stat` lists the files of the unit's scope table and no other.

### Autonomy Boundaries

Hard constraints: the schedule's scope, [§2](01-reading-and-scope.md#2-invariants), the decisions of this part, the schedule's criteria, the service specification's rows, and the halt conditions. Adaptive guidance: the schedule's phases and skeletons, a helper's name, a file's name inside its package, the order of tests inside a file.

### Run Log

Both run logs of the repository, appended to and never rewritten: each commit, each command's exit code, each answer of the owner, each deviation.

### Execution Tracking

Local run log only.

### Lead Agent / Contributor Agent Coordination

One `service-builder` at a time, on one unit, in the clone or — only if the lead holds the clone for a check — in a worktree the lead removes when the run ends. The lead makes every shared change a unit needs *before* dispatching it: a type of `proto/common/`, a helper of `internal/`, the Postman environment, a change to `gql/`'s generated code. The lead reads the unit on both axes before its push is marked ready.

| Who | May write | Asks the lead for |
| --- | --- | --- |
| The builder of a service unit | Its module, its protos, its specification's schedule | Anything under `internal/`, `proto/common/`, `gql/`, `catalog/`, `tests/`, `tools/`, the root `go.mod` |
| The builder of a gateway unit | `gateway/`, and by [D-8](#d-8--the-collections-one-request-for-every-call-to-the-gateway-written-by-the-unit-that-makes-it-pass) the three services' collections | The same, and any change to a pushed proto |
| The lead | Everything shared; the three commands of a shared change | The owner, for a cell made untrue |

### Independent QA / Verification Agents

One `service-reviewer` on each axis per unit, scoped to fifty tool calls each; a fresh verifier for the last unit, which proves the definition of done of the whole step.

### Halt Conditions

Stop and surface to the owner, through the lead, if any of these occurs:

1. A shared file needs a change the lead has not made.
2. An RPC's name, request or reply would change after its proto is pushed.
3. A row of a service specification or a cell of the port map is untrue to `VCX-nestjs-key`, or cannot be built as written.
4. A file outside the unit's scope needs a change.
5. The same automated test fails three iterations in a row.
6. A weakness would be written, or a test would send an attack payload, assert what an attack gains or assert that an attack is refused — in a published file or at all in this step.
7. A pin would change.
8. The unit would pass about fifty files, or need a second branch beyond one not yet reviewed.
