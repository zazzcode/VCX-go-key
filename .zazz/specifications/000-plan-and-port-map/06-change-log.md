# 000-plan-and-port-map, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

### 2026-12-03 — Plan part delivered

**Source.** Implementation (the plan part of Step 0).

**Changed Sections.** [§1.b](01-reading-and-scope.md#1b-feature--milestone-context), [§3](01-reading-and-scope.md#3-scope), [§4](02-decisions-and-rules.md#4-decisions).

**Rationale.** VCX-nestjs's design documents name operations it never built; the gateway needed two call helpers to make `ACCESS-005` reachable; operations whose sink and counterpart sit in two services needed a counting rule.

**Summary.** The specifications follow the built API (requirements FR-4.4, FR-4.5 and FR-6.2 corrected); ambiguities A13, A15 and A16 recorded; the counting rule added to the services README.

**Verification Impact.** AC2 and the link script run on the plan part: clean.

### 2026-12-03 — Port map delivered

**Source.** Implementation (the port map part of Step 0).

**Changed Sections.** None of this specification's contract; the [port map](../../project/port-map/README.md) is new, and the service specifications, the catalogue, the ambiguities note, ADR-008 and ADR-012 are updated as §3 allows.

**Rationale.** AC4 to AC6: each row placed, each 2025 value checked, the operations counted again.

**Summary.** 101 rows placed in file and function, every span kept. OWASP 2025's published lists confirm 53 rows, move 21 (CWE-209 to A10: B1 settled) and leave 27 unlisted, which keep the proposal's value; the service tables stay verbatim and note their moves. The AC3 script found `POST /api/v1/auth/introspect` missing from `accounts` §4; it is added, so the lab counts 117 safe and 74 vulnerable operations (1.58). The skeleton of §8 follows the map. No row was added, dropped or moved to another service.

**Verification Impact.** AC2, AC3, AC5, AC6, the link and size scripts: clean (the port map's §8). The verifier's read of AC4 to AC6 is the owner's review of the PR.

### 2026-12-04 — Verified after the merge; the owner's decisions

**Source.** An independent verification of the merged branch on 2026-12-04 (the checks rebuilt, and three fresh-context reviews), then Deliverable Owner decisions.

**Changed Sections.** [README](README.md) (review artifact, approved review shape, greenlight), [§3](01-reading-and-scope.md#3-scope) (review shape, the in-scope table), [§4 D-3](02-decisions-and-rules.md#4-decisions), [§6 AC1](03-criteria-and-tests.md#6-acceptance-criteria), [§8](04-execution-sequence.md#8-tdd-entry-point--prescriptive-execution-sequence) (the skeleton), [§10](05-completion-and-prompt.md#10-open-questions), and [§9](05-completion-and-prompt.md#9-definition-of-done) (its Definition of Done, ticked after the verifier's read); the specifications' [index](../README.md).

**Rationale.** The verification confirmed AC1 to AC4 and AC6 to AC8 against their sources, and found AC5 failing on one value: the catalogue's §7 example for `GRPC-003` said `A01` where its own row says `A06`. It found the port map naming one file on both sides of a row for 76 of the 101 — 70 of the 87 rows whose counterpart is a handler or a helper, and 6 of the 14 whose hardened value is a setting's — against security-model §5 and `project.md`: a conflict of a convention §1.d names (halt condition 6), which §8's own skeleton repeated and no "For the owner" had raised. It found five smaller disagreements. The owner had not been asked: §10 had no answer, and the previous entry had made the owner's review of the pull request stand in for the verifier §5 names.

**Summary.** The owner decided on 2026-12-04: a twin's code goes in files of its own, so that the code used for training and the code used for remediation are in different files; every default of the ambiguities note's section A stands, which closes OQ-1 and OQ-2 and makes ADR-001 decided; and this deliverable has a second pull request for its corrections, [#2](https://github.com/zazzcode/VCX-go-key/pull/2). In place here: the review shape and the in-scope table name the follow-up; D-3 binds a twin's separation from its counterpart; AC1 no longer lists ADR-001 as proposed; the skeleton's row puts its sink in a file of its own; §10 records both resolutions. On the branch: the port map's rows re-filed so that no row names a file on both of its sides; the owner's answers written into the ambiguities note; and the smaller corrections made: the catalogue's example; the three shared changes a builder makes where `implementation-plan.md` named two; a table of contents in five decisions parts; `/debug/pprof/` counted as the Go-only route its row says it is; `CRYPTO-003`'s sink named as the function an `fn` row needs; and `evaluateAlerts` described by what it does with a smart alert, not by its counterpart's technique. With them: ADR-001's status line and the decisions index say decided; the rule and its reason are in security-model §5 and the builder agent's definition; the notes index says section A is answered. Then, on the owner's word that every place the work had fallen short be fixed: 26 tool subcommands in six planning documents (`project-plan.md`, `requirements.md`, `implementation-plan.md`, `testing-strategy.md`, ADR-008, ADR-013) written as the deliverable specifications write them, `go tool audit update`, where they kept the first lab's script form; and three commit messages corrected, the commits rebuilt with the same trees. Then, found by the session that revised `001`: two sentences still called A3 open after the owner had answered it, `requirements.md` FR-7.8 and `service-communication.md` §4; both say now that the owner approved it (a third pull request). And a disagreement inside the plan, left for the owner as OQ-5 of `001`: ADR-008 and the catalogue's §7 define the `span` and `labs` fields differently.

**Two changes beyond those the owner approved**, each where it can be dropped alone: the `evaluateAlerts` cell, in a commit of its own, and one row of the notes index. **Seen and left alone, and reported to the owner:** `evaluateAlerts` is listed safe, as the first lab lists it, although `DESER-002`'s sink runs in it; and the 21 moves of OWASP 2025 were not among the defaults the owner approved.

**Verification Impact.** AC2, AC3, AC6 and AC8 are unaffected by the re-filing: it changes which files the rows name — the packages and every span are as they were, and every function but one sink, `CRYPTO-003`'s, now named as a function — and the counts are read from the specifications' tables. AC4 and the §1.d conventions gain one assertion, that no row of the map names a file on both of its sides, and the invariants one more, that no tool subcommand is written in the first lab's script form. AC5 passes once the example carries `A06`. A fresh-context verifier reads the branch again before it is marked ready (§9).

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
