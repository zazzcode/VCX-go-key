# 002a-accounts, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

### 2026-12-06 — The two repositories: the switch line of every row

**Source.** The owner's decision of 2026-12-06, in chat, that VCX-go becomes two repositories: `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things. The owner's words, as the lead relayed them:

> One named VCX-go-key that would have all the twin safe routes commented out so a student could go look at the code and run the vulnerable code and then comment out the vulnerable route and uncomment the safe one, recompile build and see the difference ... and then for VCX-go we would not even have the safe twin routes and code ... it would not be in the repo. this way the VCX-go is a true test and training without the answers ... this would mean the safe twin routes would have the same API and only one is expected to be live.

**Two readings of these words were open when this entry was written, and the owner had not answered them.** Each is written in this specification as the lead's default, awaiting the owner's word:

- *What `VCX-go` loses.* Default: the application stays whole, and only the five things are removed — no safe code is removed. Read to the letter, the safe operations that are counterparts would go too, and with them ordinary sign-in, API parity with VCX-nestjs (G1, SC12) and the one user interface that is to serve both applications. This specification is written on the default and depends on nothing in the other reading.
- *What changes on GitHub.* Default: nothing, until the owner says so. Today's `zazzcode/VCX-go` becomes `VCX-go-key` by a rename the owner does, and `VCX-go` is created new with a history of its own.

The design is [`000a-two-repositories`](../000a-two-repositories/README.md); this specification carries its part. Made on `phase-0a-two-repositories`, by one agent of the lead's, on the lead's rulings of the same day where the design left a reading open.

**What changed.**

- §1.c: `000a-two-repositories` in the required reading. §1.d: fifteen invariants.
- §2: a new INVARIANT 11 — each weak operation has its switch line, and a key-only file begins with the marker. INVARIANT 3, 6 and 8 take one sentence each.
- §3: the switch line of each row, its key-only file and the scenario tests are in scope, each with its scenario; the publication, the harness's swapped copy and the scenario requests are out.
- §4: [D-7](02-decisions-and-rules.md#d-7--tls-003s-cleartext-listener) no longer says the launcher's probe moves to the cleartext listener: it finds every service ready on the mTLS listener in both wirings. [D-13](02-decisions-and-rules.md#d-13--the-switch-line-of-each-row) is new: per row, where the switch line stands, what its statement calls or applies, its key-only file, what the swapped wiring refuses and what the honest use answers; and every reading that was open, with the reason.
- §5: the builder writes the switch lines of its own rows and the marker of its own key-only files (the new "Switch Lines And Key-Only Files"); "one scenario, one commit" names the switch line and the marker; halt condition 10 names the switch line, and 12 to 15 are new.
- §6: AC4 says its scratch change is not the row's switch line; AC10 to AC13 are new. The scenario matrix of §6.1 is unchanged.
- §7: the tests assert by `labtest.Swapped` and pass in both wirings; the honest use of each weak operation is the functional suite's; the settings' hardened values.
- §8: the TDD entry point; phases 4.1, 4.3, 6.1 and 6.2. §9: four items. §12: a rule and the verifier's reading of AC10 to AC13.
- By the lead's ninth ruling of the same day, applied after this specification was first written: INVARIANT 6 says the two places a flaw is named in the key, the sink marker and the switch line under the live one (`AGENTS.md`, invariant 10).

**Verification impact.** Nothing changes in the committed wiring or in its counts. The suites run once more, against the swapped copy (AC12). AC10, AC11 and AC13 are read, and counted by the ground-truth check once it counts switch lines.

### 2026-12-03 — Drafted

Drafted on `phase-0-plan-and-port-map`; the revision that opens this deliverable's own branch records its changes here.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
