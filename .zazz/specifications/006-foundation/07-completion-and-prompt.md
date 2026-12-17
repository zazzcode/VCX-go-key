# 006-foundation, part 7 — completion and prompt

## Contents

- [For the owner](#for-the-owner)
- [14. Definition Of Done](#14-definition-of-done)
- [15. Open Questions](#15-open-questions)
- [16. Run Log Protocol](#16-run-log-protocol)
- [17. Agent Implementation Prompt](#17-agent-implementation-prompt)

## For the owner

On 2026-12-16, in chat, you asked for the foundation first:

> finish this (not vulnerable foundation), which should include tests and Postman collections to call the gateway services

> `VCX-nestjs` is our example: we want the gateway API to be the same GraphQL, and the other services just need to satisfy that outward-facing API.

**What this step gives you, in plain words.** An exchange that works. Today the gateway knows every route and every field of `VCX-nestjs` and answers almost all of them with "not implemented"; the three services hold two RPCs each. After this step every route and every field answers with the lab's fake data: you can sign in, see a wallet, place an order, set an alert, read an announcement. Each call has a test and a Postman request. No weakness is in it yet. `VCX-go` is produced from the key by a tool that removes five things, and this step adds nothing to the five: every file it writes is published as it is, save the tests that assert a refusal.

**How it is built.** Not in one pull request: the work is 147 service calls and 174 gateway operations. It is nine small pull requests in a fixed order — for each service its data layer, then its calls; then the gateway a service at a time — of about fifteen to forty-five files each, a unit split in two before it is built if its count would pass forty-eight; each is begun when the one before is in review. You see the first one working soon and each one after it.

**What is prepared for the weaknesses, without writing any.** An operation that will carry a weakness in Step 2b is written now in its safe form, and every server setting is at its safe value. Step 2b then changes one line and adds one file per weakness. That is the owner-approved order — the foundation first — and it saves writing those 74 operations twice. And each start of the lab assembles what a weakness will replace, so that the switch line can put the safe path back: the gateway's value takes its handlers through interfaces, and every setting that has a row is a field of its process's value ([D-10](02-decisions-and-rules.md#d-10--a-start-assembles-what-a-row-replaces-the-operations-and-the-settings)).

**The lead's choices, each awaiting your yes.** None is your word: each is the lead's default, and each is written as the lead's everywhere it appears.

| # | The choice | Recommend | The cost of no |
| --- | --- | --- | --- |
| F1 | One specification with a schedule a builder, and not four specifications that repeat the common rules | yes | Four folders that say the same ten decisions four times |
| F2 | Nine review units in the order of [§3](01-reading-and-scope.md#3-scope-and-review-shape)'s table | yes | Four pull requests at the cap of about fifty files, or twenty-five small ones |
| F3 | An operation that will carry a scenario is built now as its safe path, and every setting at its hardened value | yes | About 74 operations written twice, once now and once in Step 2b |
| F4 | The builder of a gateway slice writes that service's Postman requests, though the folder is the service's | yes | Requests written red, or asserting nothing, until the gateway answers |
| F5 | No pin and no catalogue entry in this step; `go tool coverage check` stays red by design | yes | A weakness before the foundation is finished |
| F6 | The numbering: `006-foundation`, its branch `phase-6-specification`, the units `phase-6a` to `phase-6i` | yes | A rename before anything builds on them |
| F7 | Each start assembles what a weakness replaces: the gateway's value takes its REST handlers and its GraphQL resolver through interfaces, made in the start, and every setting that has a row is a field of its process's value | yes | The gateway's 26 weaknesses and every setting's would have no safe path the switch can reach; the first of them would halt in Step 2b, with code already built on the wrong shape |

**The smallest reply:** "all yes" to F1 to F7. The owner merged #12 and #10 on 2026-12-16, whose bodies held the seven choices of `001a-the-switch` (L1 to L7) and the fifteen of pull request #10, each with what it trades.

**Asked beside this record, because it is your table:** "about 30% of all routes should be safe in both cases". The port map makes 117 of 191 operations safe (61%) and 74 weak (39%). You answered in the console on 2026-12-16, between 21:44Z and 21:48Z: about 60% safe stays, because more examples are to be added. This step changes no row; the record of the answer is in the specification of a weakness (`007-form-of-a-weakness`, drafted beside this one). The same answer asked that a weakness be hard for a static scanner to find; this step prepares it in one thing only — the safe line is written in the shape the weak line will take ([D-1](02-decisions-and-rules.md#d-1--every-operation-is-built-safe-one-that-will-carry-a-scenario-is-built-as-its-safe-path)).

## 14. Definition Of Done

The whole step is done when every box is true. The boxes are the owner's to tick.

- [ ] The nine units are merged, each after its readers on both axes and its round.
- [ ] No resolver and no handler of the gateway answers `NOT_IMPLEMENTED` ([AC-G10](06-gateway.md#124-unit-9--phase-6i-gateway-rest-the-rest-and-nothing-left-unimplemented)).
- [ ] Every operation of the schema and every route answers with fake data through the gateway, and `GOWORK=off go tool parity check` is green ([AC-G11](06-gateway.md#124-unit-9--phase-6i-gateway-rest-the-rest-and-nothing-left-unimplemented)).
- [ ] Each service's unit and integration tests pass, the service started alone; the end-to-end suite passes through the gateway with safe inputs and honest answers ([AC-A6](03-accounts.md#63-unit-2--phase-6b-accounts-operations-every-rpc-answering), [AC-T5](04-trading.md#83-unit-4--phase-6d-trading-operations-every-rpc-answering), [AC-N5](05-notifications.md#103-unit-6--phase-6f-notifications-operations-every-rpc-answering), [AC-G12](06-gateway.md#124-unit-9--phase-6i-gateway-rest-the-rest-and-nothing-left-unimplemented)).
- [ ] The four collections hold a request for every route and every GraphQL operation of the gateway, and one command runs them all under Newman, green ([AC-G13](06-gateway.md#124-unit-9--phase-6i-gateway-rest-the-rest-and-nothing-left-unimplemented)).
- [ ] `gofmt`, `go vet`, `staticcheck` and the size check are clean, and after a stop nothing is left running.
- [ ] No weakness is in the code: the catalogue gains no active entry, `go tool scenario check` and `go tool audit check` are green, no pin is touched, and no test of the published tree sends an attack payload, asserts what an attack gains or asserts that an attack is refused.
- [ ] The scenario tables and the port map cells are byte-equal to the base.
- [ ] The documents that the step made untrue are corrected in the last unit: the implementation plan's section 3 and the key's README's "State"; every command they name was run.
- [ ] A fresh verifier read the whole of this definition on a clean clone of the last unit's head and returned all-pass.
- [ ] The implementation plan's boxes of Step 2a are ticked, by the owner.

## 15. Open Questions

Resolve these before the first unit is built. Log each answer in both run logs, verbatim.

- **OQ-1** — Is the review shape nine units in the order of [§3](01-reading-and-scope.md#3-scope-and-review-shape), with the split line each schedule names? Default proposed: yes.
- **OQ-2** — Is this one specification with four schedules? Default proposed: yes.
- **OQ-3** — May the builder of a gateway slice write the three services' collections ([D-8](02-decisions-and-rules.md#d-8--the-collections-one-request-for-every-call-to-the-gateway-written-by-the-unit-that-makes-it-pass))? Default proposed: yes.
- **OQ-4** — Is 001a-the-switch merged before unit 1 is built, or do the units take its switch line and its key-only file from its branch? Default proposed: merged first; it is small. **In part, 2026-12-16:** the decision record is merged, #12 at 21:49:57Z; its code is the first code of Step 2 and is not built at this entry. The question stands for that code.

## 16. Run Log Protocol

Both run logs of the repository, local only and ignored by Git: `.zazz/ephemeral/000-plan-and-port-map-run-log.md` and `.zazz/ephemeral/001-foundation-run-log.md`. The agent appends and never rewrites. Every commit and every push has its line in both, in the same shell command, and each unit's lines begin with its branch's name.

The entries this specification needs: the owner's answers, verbatim and dated; each unit's end, with its head and each command's exit code; each split of a unit at its schedule's line; each deviation; the readers' findings and how each was closed; the count of the collection's requests against the parity lists; and the three checks on a clean clone of each head.

Session start: read [parts 1](01-reading-and-scope.md) and [2](02-decisions-and-rules.md) and the schedule of the unit; read the last sixty lines of both logs; confirm the unit from the last entry that names one; begin.

## 17. Agent Implementation Prompt

Paste this into a fresh `service-builder` session for one unit, after the greenlight:

```text
You are starting fresh in the clone at /Users/michael/Dev/zazzcode/VCX-go-key, on the branch <the unit's branch>.
Your task is to build <the unit: its number and its name> of the not-vulnerable foundation.

Specification: .zazz/specifications/006-foundation/ — README.md, 01-reading-and-scope.md, 02-decisions-and-rules.md,
  and the schedule of this unit (03-accounts.md, 04-trading.md, 05-notifications.md or 06-gateway.md)
Run logs: .zazz/ephemeral/000-plan-and-port-map-run-log.md and .zazz/ephemeral/001-foundation-run-log.md
Execution tracking: local run log only
Implementation coordination: the lead dispatched you; you are the one builder at a time
Companion skills to load: spec-driven, pr-builder, doc-check

Read the four files above before doing anything else; then the last sixty lines of both run logs; then the sections the
schedule's reading names: the service specification (never its scenario table), the port map page of your module, and
AGENTS.md of the key. VCX-nestjs-key at /Users/michael/Dev/zazzcode/VCX-nestjs-key is read only: it is the reference
for what an operation does.
After a restart a shell lacks go and node:
  export PATH="/usr/local/go/bin:$HOME/go/bin:$HOME/.nvm/versions/node/v24.21.0/bin:/opt/homebrew/bin:$PATH"

TRACKING SYSTEM
- Local run log only. Every commit and every push has its line in both logs, in the same shell command.

NON-NEGOTIABLE RULES
1. No weakness is written. No attack payload, no assertion of what an attack gains and no assertion that an attack is
   refused is in any test of this step. The flaws are the product, and they are the next half's work.
2. No scenario table, port map cell or catalogue ID is edited. A cell made untrue is a question to the lead.
3. Nothing is added to gql/schema.graphql or gql/go-only.graphql. gql/go-only-routes.txt gains the four lines of the two Go-only pairs of 008-go-native-weaknesses, each with the commit that registers its route.
4. No pin is installed or changed; go.mod and go.sum change only by the three commands AGENTS.md allows a builder.
5. Every Go command with GOWORK=off, from the module it names. No command is written into a document before it has run.
6. A test that asserts a refusal is in a key-only file, which begins with the marker. A published test sends a safe
   input from an entitled caller and asserts the honest answer, in one style for every operation alike.
7. You write only inside your unit's scope table. For anything shared you stop and ask the lead.
8. You merge nothing and publish nothing. gh is signed in as the owner: post no words of theirs, no approval, no merge.
9. In a report, say "document correction" or "review finding", never "fix" or "cure".
10. Stop and surface to the lead on any halt condition of part 2.

ORDER OF WORK
1. Read; confirm the open questions are answered in the run logs and the units below yours are merged or in review.
2. Start with the schedule's TDD entry point; follow its steps in order, each green before the next.
3. Verify the unit's criteria, then C1 to C6, each with the command or test beside it.
4. Run the lead's three checks only if the lead asks; otherwise hand the head to the lead with the files changed, the
   commands run, their exit codes, and what you would have done differently.
5. Prepare the pull request with pr-builder: a short body, the evidence in comments. Do not merge.

VERIFIER SUB-AGENT (the last unit only, after the definition of done is green; fifty tool calls)
  "You are verifying the not-vulnerable foundation, 006-foundation, at the head named, in a clean clone. Read
  .zazz/specifications/006-foundation and the last sixty lines of both run logs. For each box of the definition of done
  in part 7, run what cites it and read the result. Do not modify code or the run logs. Return PASS or FAIL per box with
  the evidence. Say 'review finding', never 'fix'."
```
