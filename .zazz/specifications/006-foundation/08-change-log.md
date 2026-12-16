# 006-foundation, part 8 — change log

## Contents

- [18. Implementation And Review Change Log](#18-implementation-and-review-change-log)

## 18. Implementation And Review Change Log

Accepted steering, review findings, or a bug found in implementation that changes the contract update the affected sections in place and are recorded here. The current contract is the body of the specification.

### 2026-12-16 — First draft

**Source.** The owner's words of 2026-12-16, in chat ([part 1, §1.b](01-reading-and-scope.md#1b-the-owners-words-and-what-they-settle)); the lead's drafting, by the handoff of 16:10Z of that day, which made the specifications the first task of the session.

**Changed sections.** All: the specification is new.

**Rationale.** Step 2 is delivered in two halves by the owner's word. The first — every operation answering, with tests and Postman collections, and no weakness — had no contract of its own: the four deliverable specifications of Step 2 were written for scenarios and counterparts together.

**Summary.** One specification with a schedule a builder. Every operation is built safe, an operation that will carry a scenario as its safe path ([D-1](02-decisions-and-rules.md#d-1--every-operation-is-built-safe-one-that-will-carry-a-scenario-is-built-as-its-safe-path)); every setting at its hardened value ([D-2](02-decisions-and-rules.md#d-2--every-setting-stands-at-its-hardened-value)); the API is `VCX-nestjs`'s ([D-3](02-decisions-and-rules.md#d-3--the-api-is-vcx-nestjss-the-rpcs-behind-it-are-the-service-specifications)); the code goes where the port map puts it ([D-4](02-decisions-and-rules.md#d-4--where-the-code-goes-the-file-and-the-function-the-port-map-names)). Nine review units in a fixed order ([D-5](02-decisions-and-rules.md#d-5--nine-units-in-a-fixed-order-and-what-each-proves-before-the-next), [§3](01-reading-and-scope.md#3-scope-and-review-shape)); what is taken from 002a to 002d ([D-6](02-decisions-and-rules.md#d-6--what-step-2a-takes-from-002a-to-002d-and-what-it-leaves)); the tests and the collections ([D-7](02-decisions-and-rules.md#d-7--the-tests-the-honest-use-of-every-operation-in-one-style-a-refusal-key-only), [D-8](02-decisions-and-rules.md#d-8--the-collections-one-request-for-every-call-to-the-gateway-written-by-the-unit-that-makes-it-pass)); no weakness, no pin, no entry ([D-9](02-decisions-and-rules.md#d-9--no-weakness-no-pin-no-entry-the-coverage-check-stays-red-by-design)).

**Verification impact.** The counts this draft stands on were read by scripts on 2026-12-16: 60, 53 and 34 RPCs in the three service specifications' tables, behind 69, 56 and 38 operations; 26 routes of the gateway's own; the files and functions of the four map pages. The step is checked by the criteria of its four schedules once the owner gives the greenlight, and as a whole by [part 7](07-completion-and-prompt.md#14-definition-of-done).

**The owner's answers.** None yet: the four open questions of [part 7](07-completion-and-prompt.md#15-open-questions) wait, and the six choices of [its table](07-completion-and-prompt.md#for-the-owner).

---

*End of specification. Implementation proceeds from this specification and the run logs; no separate execution document is created.*
