# 006-foundation, part 8 — change log

## Contents

- [18. Implementation And Review Change Log](#18-implementation-and-review-change-log)

## 18. Implementation And Review Change Log

Accepted steering, review findings, or a bug found in implementation that changes the contract update the affected sections in place and are recorded here. The current contract is the body of the specification.

### 2026-12-16 — First draft

**Source.** The owner's words of 2026-12-16, in chat ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)); the lead's drafting, by the handoff the lead before wrote at 16:10Z of that day, which made the specifications the first task of the session.

**Changed sections.** All: the specification is new.

**Rationale.** Step 2 is delivered in two halves by the owner's word. The first — every operation answering, with tests and Postman collections, and no weakness — had no contract of its own: the four deliverable specifications of Step 2 were written for scenarios and counterparts together.

**Summary.** One specification with a schedule a builder. Every operation is built safe, an operation that will carry a scenario as its safe path ([D-1](02-decisions-and-rules.md#d-1--every-operation-is-built-safe-one-that-will-carry-a-scenario-is-built-as-its-safe-path)); every setting at its hardened value ([D-2](02-decisions-and-rules.md#d-2--every-setting-stands-at-its-hardened-value)); the API is `VCX-nestjs`'s ([D-3](02-decisions-and-rules.md#d-3--the-api-is-vcx-nestjss-the-rpcs-behind-it-are-the-service-specifications)); the code goes where the port map puts it ([D-4](02-decisions-and-rules.md#d-4--where-the-code-goes-the-file-and-the-function-the-port-map-names)). Nine review units in a fixed order ([D-5](02-decisions-and-rules.md#d-5--nine-units-in-a-fixed-order-and-what-each-proves-before-the-next), [§3](01-reading-and-scope.md#3-scope-and-review-shape)); what is taken from 002a to 002d ([D-6](02-decisions-and-rules.md#d-6--what-step-2a-takes-from-002a-to-002d-and-what-it-leaves)); the tests and the collections ([D-7](02-decisions-and-rules.md#d-7--the-tests-the-honest-use-of-every-operation-in-one-style-a-refusal-key-only), [D-8](02-decisions-and-rules.md#d-8--the-collections-one-request-for-every-call-to-the-gateway-written-by-the-unit-that-makes-it-pass)); no weakness, no pin, no entry ([D-9](02-decisions-and-rules.md#d-9--no-weakness-no-pin-no-entry-the-coverage-check-stays-red-by-design)).

**Verification impact.** The counts this draft stands on were read by scripts on 2026-12-16: 60, 53 and 34 RPCs in the three service specifications' tables, behind 69, 56 and 38 operations; 26 routes of the gateway's own; the files and functions of the four map pages. The step is checked by the criteria of its four schedules once the owner gives the greenlight, and as a whole by [part 7](07-completion-and-prompt.md#14-definition-of-done).

**The owner's answers.** None yet: the four open questions of [part 7](07-completion-and-prompt.md#15-open-questions) wait, and the six choices of [its table](07-completion-and-prompt.md#for-the-owner).

### 2026-12-16 — The first reading

**Source.** One reader over the three specifications of the day, on the facts, the owner's words, consistency, the rules of the repository and what a builder would have to ask; each finding was read against the tree before anything was changed. The findings are the pull request's first comment and the remediation its second.

**Changed sections.** The README (the review shape, the decomposition, the integration branch, the drafting, section 0); [§3](01-reading-and-scope.md#3-scope-and-review-shape); [C4](02-decisions-and-rules.md#what-every-unit-shows-to-be-done); [§6.2](03-accounts.md#62-unit-1--phase-6a-accounts-store-the-proto-the-store-the-seed); [§8.1](04-trading.md#81-in-numbers) and [§8.3](04-trading.md#83-unit-4--phase-6d-trading-operations-every-rpc-answering); [§10.1](05-notifications.md#101-in-numbers); [AC-G4](06-gateway.md#122-unit-7--phase-6g-gateway-accounts-the-operations-of-accounts); the two paragraphs under [for the owner](07-completion-and-prompt.md#for-the-owner) that come before its table; this log's first entry.

**Rationale.** A number the README gave was not the number its own schedules give; a criterion said three and named four; a file was named that no map names; and one name of the lead's was never explained. None of it changes what is built or what the owner decides.

**Summary.** The work is 147 RPCs (60, 53 and 34), not 149. Each service's proto holds two RPCs today, not one. The nine units are of about fifteen to forty-eight files, a unit split at forty-eight, not of seventeen to twenty-six. AC-G4 names the seven operations of `accounts` whose scenario has its sink in the gateway: the four with a sink in each, and the three whose sink is the gateway's alone. `trades_named.go` is out of unit 4's split, and `trades.go` stands among the store files the map names. `retry.go`, a scenario's own file, is not among the helpers of this step, so that no delivery retries. C4 says what the three checks are. Unit 1 answers `Lab/Health` to any caller the listener accepts; the gateway-only list that asks its token is unit 2's, with the caller table. The README no longer says that the plan or its pull request names this specification.

**Verification impact.** None on a count a criterion stands on (60, 53, 34; 63, 56, 37; 69, 56, 38; 81; 93; 26; 103): each was as it was. Documents only; no code, no scenario table and no port map cell.

### 2026-12-16 — The plan and the switch's record are merged; the safe line takes the weak line's shape

**Source.** GitHub, read by the lead at 21:53Z: the owner merged #10 at 21:48:18Z, #11 at 21:48:34Z and #12 at 21:49:57Z; GitHub moved this record's base onto `main` at 21:48:37Z. And the owner's answer of 2026-12-16, in the console, between 21:44Z and 21:48Z — as written, "we need to make it triickey for the SAST to find the vulnerable code or pattern" — recorded whole in `007-form-of-a-weakness`, its part 1 and its change log.

**Changed sections.** The README: its integration branch and its greenlight. [Part 1](01-reading-and-scope.md): the line of §1.c on `001a-the-switch`. [Part 2](02-decisions-and-rules.md): one passage of [D-1](02-decisions-and-rules.md#d-1--every-operation-is-built-safe-one-that-will-carry-a-scenario-is-built-as-its-safe-path). [Part 7](07-completion-and-prompt.md): the smallest reply, the paragraph on the share of safe routes and OQ-4.

**Rationale.** Three lines said this record waits on merges that happened. And the owner's requirement on a weakness reaches back into this step: a weak line can be quiet only if the safe line it replaces stands in code whose shape lets a plain choice be the weak one, and that shape is written here.

**Summary.** `001a-the-switch`'s decision record is on `main`; this record still names it by text, for its branch was cut before that merge, and its units wait for the switch's code. The share of safe routes stays about 60%, as the port map has it. D-1 gains one passage: the safe line is written in the shape the weak line will take, the lead naming that shape in each unit's brief. The requirement itself, and what it trades, is 007's D-13.

**Verification impact.** None: documents only. Each unit's brief names the shape of each safe line of a row, and the reader of a unit reads it against D-1. The workflow ran no job on this branch while its base was the plan's branch; its five jobs run on its next push.

---

*End of specification. Implementation proceeds from this specification and the run logs; no separate execution document is created.*
