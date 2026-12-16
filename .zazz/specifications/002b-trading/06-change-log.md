# 002b-trading, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

No changes recorded before 2026-12-06. Drafted on `phase-0-plan-and-port-map`, 2026-12-03; the revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — The two repositories: each row's switch line, and the key-only files

**Source.** The owner's decision of 2026-12-06, in chat, as the lead relayed it to the drafting: "One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live." The owner decided on 2026-12-06 the split itself: `VCX-go` becomes two repositories, `VCX-go-key` and `VCX-go`. The design is [`000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md)'s; this revision is its part for 002b, made on `phase-0a-two-repositories` before any code exists.

**Two readings of those words were open when this entry was written; the owner answered them the same day, in the entry below.** Both were written here as the lead's default until then, never as the owner's decision: what `VCX-go` loses — the application stays whole in both repositories, weak and safe alike, and only the five things are removed; and what changes on GitHub — nothing, until the owner says so.

**Sections changed.** [README](README.md): §0 and the Drafted line. [Part 1](01-reading-and-scope.md): §1.b, §1.c, the new INVARIANT 10, §3. [Part 2](02-decisions-and-rules.md): D-6, D-7 and D-10 extended; D-8 by one sentence; D-11 to D-16 new; Commit And Push, Autonomy Boundaries and Halt Conditions 12 to 15. [Part 3](03-criteria-and-tests.md): AC3 and AC4 amended; AC10 new; the paragraph over §6.1, the honest-use paragraph under it, and §7. [Part 4](04-execution-sequence.md): the TDD entry point and Phases 1, 3, 4 and 6. [Part 5](05-completion-and-prompt.md): the Definition of Done, OQ-2, the run log's sections and the prompt.

**What changed.** Each vulnerable operation has its switch line where the [map's Switch column](../../project/port-map/trading.md#2-rows) says: 26 rows have one, each under one live line, returning what its protected counterpart returns or what a key-only copy of the operation answers; `GRPC-006` has none, because nothing wires it to an entry. A twin returns its counterpart's response message, so four adapters suffice. Four rows whose counterpart is another operation — `SQL-005`, `SQL-006`, `ACCESS-007` and `LOGIC-005` — call a key-only copy of their own operation with its weak line replaced by the counterpart's technique (D-14), as the lead's first ruling of 2026-12-06 asks; the row's Note names the line that differs. Every file that exists only for the key begins with the marker: the scenario tests, the adapters and their tests, the write-ups. One test per scenario passes in both wirings, asserting by `labtest.Swapped` — the lead's fourth ruling — and the honest use of every vulnerable operation moves into the functional suite, which is published. `TLS-004`'s switch line is read to stand in `callerName` itself, against the letter of 000a D-2 for an interceptor.

**Unchanged.** The scenario matrix of §6.1, line for line; the counts; the IDs; the service specification's operation and scenario tables; every cell of the map's 27 rows but the Switch cell and four Note cells that say the row uses a key-only copy.

**Verification impact.** AC10 is new and is verified by searches and by the swapped copy, built and tested with the build tag `swapped`, in which every test passes; AC3's one test asserts by the constant; AC4's scratch change is made by hand, since the copy is no scratch change. The scenario matrix lines remain byte-equal to `main` at `2e95588`. No code, no command and no marker text is new here: `go tool publish` is planned and no command of it is given.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the entry above left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-11's "Why"; [Part 5](05-completion-and-prompt.md), OQ-2; this section.

**Rationale.** A reading is open only until the owner answers it. The rename and the key's visibility are the owner's decision, with their date. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — The reconciliation's leftovers

**Source.** The reconciliation's report of 2026-12-06, section 6, item 5, and the lead's brief to the finish agent.

**Changed sections.** [Part 1](01-reading-and-scope.md): §1.d counts fifteen invariants. [Part 2](02-decisions-and-rules.md): §5's hard constraints hold one line for the switch lines, the fuller one. [Part 4](04-execution-sequence.md): step 4.3 no longer says a script of the builder's makes the copy until the harness exists; the harness's function is Step 1's phase 7's ([000a-two-repositories, D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). This section.

**Rationale.** Three texts of this revision disagreed with `AGENTS.md` or with 000a's rulings: a count, a line written twice, and a step older than the ruling that made the copy the harness's.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — No test that is published says which operations are weak

**Source.** The owner's decision of 2026-12-06, in chat: the tests of `VCX-go` send only safe inputs, and do not give a clue to the flaws ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)).

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-15; [Part 3](03-criteria-and-tests.md), the line of `functional_test.go`; [Part 4](04-execution-sequence.md), step 4.3. This section.

**Rationale.** The owner decided on 2026-12-06 that no test of `VCX-go` sends an attack payload or marks a weak operation. The honest use of every operation stays tested, in the service's ordinary test files, in one style.

**Verification impact.** None: no criterion changes.

### 2026-12-06 — Every test that asserts a refusal is key-only

**Source.** The lead's reading of 2026-12-06 of the first part of [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): every test that asserts a refusal is key-only, whoever's operation it is. It is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-15; [Part 3](03-criteria-and-tests.md), the lines of `functional_test.go` and `authz_test.go`; [Part 4](04-execution-sequence.md), step 4.3. This section.

**Rationale.** By the letter of the owner's decision, a refusal asserted of a safe operation is an attack refused. The reading was left open; read two ways by four builders, it would leave the weak operations standing apart in `VCX-go` by the absence of their refusals.

**Summary.** `authz_test.go` is key-only now, where this specification said it was not: its matrix asserts refusals, so it begins with the marker and `VCX-go` does not have it; it still asserts no setting a switch line changes, and passes in both wirings. `functional_test.go` and `app_test.go` stay; the first asserts no refusal, and keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer. The second keeps its proof that the service starts alone and speaks mTLS, which is of no operation. Read with the entry below, of 2026-12-07: what stays is the lab's machinery that no row names, mutual TLS as a transport among it, and a test that asserts a refusal or a containment of a counterpart is key-only.

**Verification impact.** AC2 is verified by `authz_test.go` in the key, as before; in `VCX-go` no refusal is tested. No criterion's text changes.

### 2026-12-07 — A counterpart's proof is key-only too

**Source.** The lead's correction of 2026-12-07, made on the Step 1 branch for [D-20 of `000a-two-repositories`](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs): the port map names functions of the shared libraries as protected counterparts, and a test of one that asserts a refusal or a containment is the counterpart's proof. The reading is the lead's default, awaiting the owner's yes.

**Changed sections.** None in the body: D-15 of [Part 2](02-decisions-and-rules.md) and the lines of `functional_test.go` and `authz_test.go` in [Part 3](03-criteria-and-tests.md) say that every test that asserts a refusal is key-only, whoever's operation it is, which this reading keeps and extends. The Summary of the entry above, which restated the exception. This section.

**Rationale.** As the entry above wrote it, `app_test.go`'s proof that the service starts alone and speaks mTLS was "of no operation". Read so, a test could stay in `VCX-go` that asserts what a counterpart refuses, and such a test tells which technique guards which weakness.

**Summary.** A test that asserts a refusal or a containment of a counterpart — a function or a setting a row's Counterparts cell names, this service's own hardened settings and helpers among them — is key-only too, whoever wrote it and in whichever package. What may assert a refusal and stay is the lab's machinery that no row names. No file of this specification moves: `app_test.go` stays, its proof being of the honest start and of mutual TLS as a transport; `authz_test.go` is key-only and `functional_test.go` stays, as the entry above has them.

**Verification impact.** None: no criterion changes. AC19 of `000a-two-repositories`, carried here by number, asks it of this step.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
