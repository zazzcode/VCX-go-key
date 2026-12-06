# 000a-two-repositories, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## Contents

- [2026-12-06 — First draft](#2026-12-06--first-draft)
- [2026-12-06 — What a swap leaves unused](#2026-12-06--what-a-swap-leaves-unused)
- [2026-12-06 — The lead's rulings, made after seven agents had reported](#2026-12-06--the-leads-rulings-made-after-seven-agents-had-reported)
- [2026-12-06 — The owner's answers](#2026-12-06--the-owners-answers)
- [2026-12-06 — A publication is a branch and a pull request](#2026-12-06--a-publication-is-a-branch-and-a-pull-request)
- [2026-12-06 — The README of `VCX-go`, and the mark of a name that gives a hint](#2026-12-06--the-readme-of-vcx-go-and-the-mark-of-a-name-that-gives-a-hint)
- [2026-12-06 — The links follow the rename](#2026-12-06--the-links-follow-the-rename)
- [2026-12-06 — The reconciliation's leftovers](#2026-12-06--the-reconciliations-leftovers)
- [2026-12-06 — The `TLS-003` cell is the owner's; the probe's ruling is the lead's default](#2026-12-06--the-tls-003-cell-is-the-owners-the-probes-ruling-is-the-leads-default)
- [2026-12-06 — The tests of `VCX-go` send only safe inputs](#2026-12-06--the-tests-of-vcx-go-send-only-safe-inputs)
- [2026-12-06 — The launcher's probe is `TLS-003`'s second site](#2026-12-06--the-launchers-probe-is-tls-003s-second-site)
- [2026-12-06 — How D-20's first part is read](#2026-12-06--how-d-20s-first-part-is-read)
- [2026-12-06 — The second site of `TLS-003` is named in its Sink cell](#2026-12-06--the-second-site-of-tls-003-is-named-in-its-sink-cell)
- [2026-12-06 — `application/` holds `SECURITY.md`, the application's own](#2026-12-06--application-holds-securitymd-the-applications-own)
- [2026-12-06 — The README of `VCX-go` says where the answers are](#2026-12-06--the-readme-of-vcx-go-says-where-the-answers-are)
- [2026-12-06 — 001's AC10, as Step 3 makes it](#2026-12-06--001s-ac10-as-step-3-makes-it)
- [2026-12-06 — Which errors a test that stays in `VCX-go` maps](#2026-12-06--which-errors-a-test-that-stays-in-vcx-go-maps)
- [2026-12-06 — The second reviews' counts and words](#2026-12-06--the-second-reviews-counts-and-words)
- [2026-12-06 — The sixth rule is narrowed for three prose files; `AGENTS.md` says where the answers are](#2026-12-06--the-sixth-rule-is-narrowed-for-three-prose-files-agentsmd-says-where-the-answers-are)

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

### 2026-12-06 — First draft

**Source.** The owner's decision in chat, 2026-12-06, that `VCX-go` becomes two repositories; drafted by the lead with Contributor Agents on `phase-0a-two-repositories`.

**Changed Sections.** All of it: §0 to §12 are new, with ADR-015.

**Rationale.** The answer key and the weak application must say the same thing in a dozen documents, and a builder's switch line must be the line the tool removes. Two readings of the owner's words were open and unanswered, so both are written as the lead's default and put to the owner first.

**Summary.** The contract of the two repositories: where a switch line is and what it does, the marker of a key-only file, what the publication does and what the check refuses, the folder of the application's own files, who publishes and when, and where each later step lands. This step writes no code and moves no row.

**Verification Impact.** AC1 to AC9 are verified on this pull request. AC10 to AC18 are carried into Steps 1, 2, 3 and 5 and verified there; the edits the Step 1 branch owns are listed in [§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns).

### 2026-12-06 — What a swap leaves unused

**Source.** The drafting of the port map's Switch column, in the same run: a row whose wiring is one line of an imported package — `GRPC-001` registers reflection in `New` — showed that the swapped copy would not build, and the point was routed to the lead.

**Changed Sections.** [D-3](02-decisions-and-rules.md#d-3--what-the-swapped-line-does), [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form), [AC4](03-criteria-and-tests.md#61-this-pull-request), [AC14](03-criteria-and-tests.md#62-carried-into-later-steps), [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order), [§8.3](04-execution-sequence.md#83-what-each-revised-specification-carries), [§9](05-completion-and-prompt.md#9-definition-of-done).

**Rationale.** A swap changes one line and parses no Go. So each file must compile in both wirings as it is written: as committed, the statement is a comment and cannot be an import's only use; swapped, the live line is a comment and cannot be one either.

**Summary.** An adapter has a second use — where the counterpart is reached through a package the handler's file does not already import — and is a function of the handler's own package. Where the live line is the only use of an import, the statement keeps that name alive (`_ = <name>;` before what follows), which is live only in the copy. The drafting run's fifth commit is this one.

**Verification Impact.** AC14 gains a boundary. Nothing else changes for this pull request.

### 2026-12-06 — The lead's rulings, made after seven agents had reported

**Source.** The lead's ten rulings of 2026-12-06. Seven agents wrote the rest of the change from an earlier brief, and where they worked they disagreed with each other and with this specification as it stood: whether a row whose counterpart is another operation has a switch line, where a setting's line stands, how many lines a row has, how the swapped copy proves anything, and where the launcher's probe listens. The rulings settle each point and are the contract; this entry brings the text to them. Two points more were settled while the text was being reconciled: what happens if the key's `main` moves between the rehearsal of the publication and the publication itself, and that the scenario collections are run as committed only. None of the two open readings is touched: when these rulings were made both were still the lead's default, awaiting the owner's word; the owner answered them later that day, in the entry below.

**Changed Sections.** [Part 1](01-reading-and-scope.md): INVARIANT 1 and 3, §3's table. [Part 2](02-decisions-and-rules.md): D-2, D-3, D-4, D-5, D-6, D-7, D-10, D-15, D-16 and halt condition 5. [Part 3](03-criteria-and-tests.md): AC2, AC4, AC10, AC14, AC15, AC16 and §7. [Part 4](04-execution-sequence.md): §8.1 to §8.5. [Part 5](05-completion-and-prompt.md): §12. [ADR-015](../../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md) and `AGENTS.md`'s invariant 10 say their part in commits of their own.

**Summary, ruling by ruling, in the lead's order.**

1. **Every row a client can reach has a pair** ([D-2](02-decisions-and-rules.md#d-2--where-a-switch-line-is)). "None" is allowed only where nothing wires the weak operation to an entry and a direct gRPC caller picks the RPC: one row, `GRPC-006`. Where the counterpart cannot serve the route through a short adapter, the swapped line calls a key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique; the row's Note says so and names the line. This is the third thing a swapped line may call ([D-3](02-decisions-and-rules.md#d-3--what-the-swapped-line-does)), where D-3 had said "never a third copy"; an adapter composes existing safe operations and holds no logic of its own. D-15 lists the copy among the key-only files.
2. **Direct call or adapter** ([D-3](02-decisions-and-rules.md#d-3--what-the-swapped-line-does)). The call is direct when the request and the reply are the same, or are made the same by the builder's proto — a twin RPC may reuse its counterpart's messages, preferred; otherwise a short key-only adapter converts. Both are one rule.
3. **Where a pair stands** ([D-2](02-decisions-and-rules.md#d-2--where-a-switch-line-is), [D-6](02-decisions-and-rules.md#d-6--the-switch-lines-exact-form)). A pair is a live line and the switch line under it. For a setting, the line is the wiring line or the sink's own weak line, whichever the row's cells name. A line inside a call's argument list is allowed. A pair may stand on an import line only where the import is the weakness itself, and its statement is then empty — the one case of the empty statement, which D-6 had set against `_ = reflection.Register`. A row whose Sink cell names two sites has a pair at each. D-6's illustration declares its names on both lines, so that it compiles when swapped. AC16 counts at least one pair per site, not exactly one line per row. [D-10](02-decisions-and-rules.md#d-10--the-plans-words) gains the word "pair", because "its switch line" alone no longer says how many lines a row has.
4. **One test per scenario, passing in both wirings** ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). The harness's copy is built and tested with the build tag `swapped`; `internal/labtest` holds the constant `Swapped`. A scenario's test asserts by it: as committed the exploit, swapped the refusal and the honest use at the weak operation's own route. The whole suite passes in both wirings; no harness reads a test's parts and no test is expected to fail. The words "exploit sub-test fails in the copy" go.
5. **The scenario matrices** of 002a to 002d stay byte-equal to `main`. This specification already said so ([INVARIANT 1](01-reading-and-scope.md#invariant-1--no-row-is-added-dropped-or-moved-the-operation-and-scenario-tables-are-unchanged), AC5); nothing changed here.
6. **A service's readiness signal is never one of the lab's weaknesses** ([D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)). The launcher's probe was to use the mTLS listener in both wirings, never the cleartext one; whether that listener is open is `TLS-003`'s own test. §3's scope named the pages where a sentence said otherwise. Revised later the same day, by the entry titled "The launcher's probe is `TLS-003`'s second site".
7. **The first lab's gateway collection** ([AC15](03-criteria-and-tests.md#62-carried-into-later-steps)). SC12 is claimed for the committed wiring. The collection is also run against the swapped copy: a request that no longer passes there is one whose expected answer relied on a weakness, and 003 names each. The scenario collections — the exploit requests — are run against the committed lab only, as 003 already said.
8. **The schema parity check** passes in both wirings; in the swapped copy its client carries the credential the hardened settings ask for ([AC15](03-criteria-and-tests.md#62-carried-into-later-steps)).
9. **A flaw is named in two places in the key**: the marker on the sink line and the switch line under the live one. `AGENTS.md`'s invariant 10 says the two; [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order) lists the edit.
10. **One version number tags both repositories** at Step 5, each by the owner's hand; the key's tag message names the commit the publication took ([D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)). This specification had not said which repository is tagged. In the same decision, [D-16](02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github) now says, as the lead's default, that the publication takes the key's `main` at one commit and that a rehearsal made on another commit does not count.

**Verification Impact.** [AC2](03-criteria-and-tests.md#61-this-pull-request) allows the preamble's one word and invariant 10's sentence. [AC4](03-criteria-and-tests.md#61-this-pull-request) reads the Switch column by its header's first word, accepts the cells the rulings allow and the twelve Note cells that differ from `main`, and refuses any other changed cell. AC14, AC15 and AC16 are as above. Nothing else changes for this pull request.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the entry above left open; the words are in [§1.b](01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed Sections.** [Part 1](01-reading-and-scope.md): §1.b, INVARIANT 2, 6 and 7, §3's rows for `AGENTS.md` and the services pages, and its Out Of Scope. [Part 2](02-decisions-and-rules.md): D-1, D-16, halt condition 1. [Part 3](03-criteria-and-tests.md): AC1, AC3, AC6, AC9, AC17's boundary, §7. [Part 4](04-execution-sequence.md): §8.1's second edit of `AGENTS.md`, §8.5. [Part 5](05-completion-and-prompt.md): for the owner, §9, §10. The same sentences in [ADR-015](../../architecture/decisions/ADR-015-two-repositories-the-key-and-the-test.md), its row, `AGENTS.md`, `README.md`, the plan pages, the four map pages, 002a to 002d and 003 to 005, each in the commit of its kind.

**Rationale.** A reading is written as open only until the owner answers it. The owner answered both the same day; to keep calling them open would ask the owner a question already asked, and to write the lead's reading as the owner's decision would say more than the owner said.

**Summary.** The owner's decisions, each with its date: `VCX-go`, the application produced from the key by a tool that removes five things, holds no answer and is the test; the repository was renamed to `zazzcode/VCX-go-key`; the key is public for now, and the owner may change it; the README of `VCX-go` names every weakness by class, with the CWE and a count, and nothing more. The lead's defaults, awaiting the owner's yes: the application stays whole — the owner restated the architecture and did not contradict the reading when the lead stated it — the publication run by the lead after a merge, `VCX-go` created new, and the rest of the design.

**Verification Impact.** AC1 fails on a sentence that still calls a reading open, and reads every "the owner decided" as one of five decisions or an earlier one. AC3 reads the record's table by its three columns. AC6 asks the key's README for the rename and the visibility. AC9 says that the change itself renames, creates and publishes nothing.

### 2026-12-06 — A publication is a branch and a pull request

**Source.** The owner's decision of 2026-12-06, in chat, at about 17:40 UTC: "once all done we will need to push both the -go and -go-key branches to GH and create PRs for each repo with updates", as the lead reads it.

**Changed Sections.** [Part 1](01-reading-and-scope.md): §1.b, INVARIANT 6 and 7. [Part 2](02-decisions-and-rules.md): D-12's step 10, D-16 and its "Why". [Part 3](03-criteria-and-tests.md): AC1, AC13, AC17's boundary. [Part 4](04-execution-sequence.md): §8.1's fourth edit of `AGENTS.md`, §8.2's Step 5, §8.4. [Part 5](05-completion-and-prompt.md): for the owner, OQ-2. Outside this specification: `AGENTS.md`, `README.md`, `.zazz/README.md`, ADR-015, the project plan, the implementation plan, `project.md` and 005-release. A sweep made after that commit found five pages it had not reached — the implementation plan's §2a, the project plan's O4, the "Two Repositories" of 002c and 002d, 003's Out Of Scope — and a second commit brought them there, with 002c's, 002d's and 003's change logs.

**Rationale.** A publication was one commit written straight to `VCX-go`'s `main`. The owner decided it is a branch and a pull request, which they merge: each publication is then a pull request a person can read, carrying the check's result, and nothing reaches that `main` by one hand alone.

**Summary.** The owner's decision: a publication is a branch pushed to `VCX-go` and one pull request there, which the owner merges; nothing is ever written to that repository's `main` directly; `VCX-go` has no other branch and no other pull request; the pull request's body carries the check's result. The lead's default, awaiting the owner's yes: the lead runs the publication after a merge, and `VCX-go` — which does not exist on GitHub today — is created, empty and public, at the first publication, and only after the texts that still send a reader or a command to `zazzcode/VCX-go` are repointed ([§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns)).

**Verification Impact.** AC13 gains the branch, the pull request, and a refusal that pushes nothing. AC1 reads "the owner decided" of six decisions. AC17's boundary counts from the first publication.

### 2026-12-06 — The README of `VCX-go`, and the mark of a name that gives a hint

**Source.** The owner's decision of 2026-12-06, in chat, on what the README of `VCX-go` names, and the owner's question to the lead on the app's normal features staying beside the weak ones they were copied from ([§1.b](01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it)).

**Changed Sections.** [Part 2](02-decisions-and-rules.md): D-12's step 6; D-13, a sixth rule; D-18 and D-19, new. [Part 3](03-criteria-and-tests.md): AC6, AC10, AC11, AC12, AC17 and §7. [Part 4](04-execution-sequence.md): §8.1's second edit of `AGENTS.md`, §8.2, §8.4 and §8.5. [Part 5](05-completion-and-prompt.md): for the owner, the links of two items. Outside this specification: `README.md`, `AGENTS.md`, ADR-015, the testing strategy and the implementation plan.

**Rationale.** The owner decided what the README of `VCX-go` may say, and asked the lead what to do about the names of the safe operations. Each needed a decision here: the tool that renders the one and the catalogue that carries the other are written from this specification.

**Summary.** D-18: the README of `VCX-go` names every weakness by class, with the CWE and a count, and no scenario ID, no file, no function and no route — the owner's decision; the publication renders the list from the catalogue — the lead's default, awaiting the owner's yes. D-19: the catalogue's field `signpost` says, per row, whether the weak operation's name gives a hint; fifteen rows carry it today, and two of the rough count's were dropped — the lead's default, awaiting the owner's yes. The check's rule 6 reads the published README.

**Verification Impact.** AC6 asks the key's README for the rule. AC10 names the rendering among Step 1's pieces; AC12 gains the README's boundary; AC17 carries the rule and how it is verified. §7 names the fixture and the test's intent. None can be verified in this pull request but AC6.

### 2026-12-06 — The links follow the rename

**Source.** The owner renamed the repository on 2026-12-06: `zazzcode/VCX-go` is `zazzcode/VCX-go-key`.

**Changed Sections.** Nine links in five files, counted one to an occurrence: six in the three files of 000-plan-and-port-map, two in the specifications index and one in this specification's [part 1](01-reading-and-scope.md); they stand on six lines. §3's table gains the three files of 000 and says what changes in the index.

**Rationale.** A link that names the old repository reaches the key only while no other repository holds the old name; once `VCX-go` is created, it reaches that empty repository ([§8.4](04-execution-sequence.md#84-the-edits-the-step-1-branch-owns)).

**Summary.** Each of the nine links now names `github.com/zazzcode/VCX-go-key/pull/<number>`, to pull requests 1 to 4, and each of the four targets resolves there. What still reads `github.com/zazzcode/VCX-go/…` is the module path with a package after it, in eleven places of eight files: the services' modules, `proto`, `internal` and a `replace` line. [D-8](02-decisions-and-rules.md#d-8--the-module-path-stays-githubcomzazzcodevcx-go-in-both) keeps them.

**Verification Impact.** AC9's paths gain the three files of 000. Nothing else changes.

### 2026-12-06 — The reconciliation's leftovers

**Source.** The reconciliation's report of 2026-12-06, section 6, and the lead's brief to the finish agent: five judgment calls, and what the reconciliation would not decide without a ruling.

**Changed Sections.** [Part 1](01-reading-and-scope.md): INVARIANT 1 and §3's row for the services pages. [Part 3](03-criteria-and-tests.md): AC9. [Part 4](04-execution-sequence.md): §8.1's row 12. Outside this specification: one cell of the accounts service specification, put back by the next entry; and in 002b to 002d the count of the invariants, two duplicated passages, one step of 002b's, and the sentences that said `VCX-go` keeps a file without saying whose reading that is.

**Rationale.** The lead's ruling of 2026-12-06 was, when this entry was written, that the launcher's probe uses the mTLS listener in both wirings, and the owner's table of `accounts` says the cleartext listener is for that probe: one cell was changed to match the ruling. The lead put it back the same day: the next entry. The rest are places where two agents' texts stood side by side, or a text older than the rulings.

**Summary.** `TLS-003`'s weakness in the accounts service specification read, after this entry's commit, "A cleartext gRPC listener beside the TLS one, serving the same services", until the next entry put the proposal's wording back; the counterpart cell was not touched. The fourteen invariants are fifteen in 002b, 002c and 002d. 002b's hard constraints hold one line for the switch lines, 002d's helper rows one "Why", and 002b's step 4.3 makes the copy with the harness's function, as [D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy) rules. `DESER-002` keeps its one pair: its Sink cell names one site, the sink `Run`, and `CreateSmartAlert` only stores. In 002c parts 3 and 4, 002d part 3 and the notifications service specification's §9, the sentence that says `VCX-go` keeps a file now says whose reading it is.

**Verification Impact.** AC9 and INVARIANT 1 admitted that one cell until the next entry; Step 0's check holds the owner's tables word for word against the owner's proposal, and refused it.

### 2026-12-06 — The `TLS-003` cell is the owner's; the probe's ruling is the lead's default

**Source.** The lead's instruction of 2026-12-06 to the finish agent: the owner's scenario tables do not change without the owner (000's INVARIANT 2), and the ruling on the launcher's probe had gone past that when it changed one cell.

**Changed sections.** [Part 1](01-reading-and-scope.md): the last bullet of §1.b, [INVARIANT 1](01-reading-and-scope.md#invariant-1--no-row-is-added-dropped-or-moved-the-operation-and-scenario-tables-are-unchanged), §3's row for the services pages. [Part 2](02-decisions-and-rules.md): the last paragraph of [D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy). [Part 3](03-criteria-and-tests.md): AC9, byte-equal again. [Part 4](04-execution-sequence.md): §8.1's row 12, §8.3's row for `service-communication.md`, §8.5's row for the ambiguities note. [Part 5](05-completion-and-prompt.md): the lead's defaults, the probe's question first. Outside this specification: the two Notes of `TLS-003` in the accounts map page; the dated line under B5 of the ambiguities note; 002a's D-7; 003's D-6, AC3 and step 2.1, each with an entry in its §13.

**Rationale.** A cell of the owner's table was changed to match a ruling of the lead's. The ruling stayed, as the lead's default awaiting the owner's yes, and with it the clause that went with it, until the entry titled "The launcher's probe is `TLS-003`'s second site" replaced both later that day. The question went first in the pull request until then.

**Summary.** The weakness cell of `TLS-003` in the accounts service specification reads as the proposal does; the page is byte-equal to `main`.

**Verification Impact.** INVARIANT 1 and AC9: the operation and scenario tables byte-equal to `main`, no cell apart, and AC9's script admits none. Step 0's check, which holds those tables word for word against the proposal, refuses none of them.

### 2026-12-06 — The tests of `VCX-go` send only safe inputs

**Source.** the owner's decision of 2026-12-06, in chat, at about 17:50 UTC, as the lead relayed it: "for VCX-go we will have tests in place that do not give clues to the vulnerabilities ... these tests should only be in the -key repo. we do not want the 'test' repo to give the student or agent how to find the flaws based on tests"; "tests in VCX-go should not pass in exploits ... only safe examples"; "there are tests in VCX-go but they do not demonstrate exploits ... only safe inputs payloads".

**Changed sections.** [Part 1](01-reading-and-scope.md): the owner's words, §1.b's two lists, [INVARIANT 7](01-reading-and-scope.md#invariant-7--the-owner-decided-is-written-only-of-what-the-owner-decided), §3's row for `AGENTS.md` and the range of the carried criteria. [Part 2](02-decisions-and-rules.md): [D-13](02-decisions-and-rules.md#d-13--the-check)'s seventh rule, [D-15](02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)'s first row, [D-19](02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)'s rows in a sentence, and [D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs). [Part 3](03-criteria-and-tests.md): AC1, AC10, AC12, AC19 and §7. [Part 4](04-execution-sequence.md): §8.1's row 12 and its list of `AGENTS.md`'s edits, §8.2, §8.3, §8.4. [Part 5](05-completion-and-prompt.md): the owner's sixth decision, the lead's ninth default, §9. Outside this specification: the fourth of the five things, in every sentence that lists them; `AGENTS.md`'s invariant 15; the root `README.md`; ADR-015; the testing strategy; the implementation plan; the two agent definitions; 002a to 002d; 003; 005, each of the seven with an entry in its §13. This section.

**Rationale.** The owner decided that day that the tests of `VCX-go` do not give a clue to the flaws: they send only safe inputs, and such tests as demonstrate exploits exist only in the key. A test that sends an attack payload, asserts what an attack gains or asserts that an attack is refused is among the exploit tests, the fourth of the five things. What the publication can check, it does; the check is the lead's default, awaiting the owner's yes, and what it cannot check — names, comments and groupings — is the key's review's. D-19's table became a sentence so that this part stays under 400 lines.

**Verification impact.** AC1 counts seven decisions; AC10 gains (f); AC12 gains rule 7; AC19 is carried, by number, into 002a to 002d, 003 and 005, and verified in Steps 1, 2, 3 and 5.

### 2026-12-06 — The launcher's probe is `TLS-003`'s second site

**Source.** The lead's revised ruling of 2026-12-06, given to the amend agent, the eleventh: B5 stands as the plan has it, and the earlier ruling, which kept the launcher's probe off the cleartext listener, is replaced. It is the lead's default, awaiting the owner's yes; the owner's table is true as it stands, and no cell of it changes.

**Changed sections.** [Part 1](01-reading-and-scope.md): the last bullet of §1.b, [INVARIANT 1](01-reading-and-scope.md#invariant-1--no-row-is-added-dropped-or-moved-the-operation-and-scenario-tables-are-unchanged), §3's row for the services pages. [Part 2](02-decisions-and-rules.md): D-2, and D-7's paragraph on the readiness signal, which is two. [Part 3](03-criteria-and-tests.md): AC4 and AC16. [Part 4](04-execution-sequence.md): §8.1's list and its row 13, §8.2's Step 3, §8.4's row for `service-communication.md`, §8.5. [Part 5](05-completion-and-prompt.md): the lead's first default, which was the first question. This section. Outside this specification: the accounts map page — the row's Switch cell and Note, §2a and its Counts, 34 pairs for the 31 rows — the port map's README, the ambiguities note, the security model, the testing strategy, the implementation plan, 002a's D-7, D-13 and AC10, and 003's D-6, AC3, step 2.1 and scope, each of the two with an entry in its §13.

**Rationale.** The earlier ruling made the owner's `TLS-003` row untrue as committed: its weakness cell says the cleartext listener is there for the launcher's health check, and its counterpart cell that the health check speaks TLS. As B5 has it, both are true of one design: the probe's dial line carries the row's second pair, swapped with every other, so the swapped lab is found ready.

**Summary.** As committed, the launcher's probe of `accounts` dials `TLS-003`'s cleartext listener, and that is the weakness. Its dial line, in `tools/start`, carries the row's second pair: the live line dials the cleartext address; the switch line under it dials the TLS listener with the `launcher` certificate, as Step 1's probe does. The lead writes it in Step 3. A readiness signal may rest on a weakness only when its pair is swapped with it. `TLS-003` is the seventh row with two sites. At this entry it was the one whose Sink cell did not say so: that cell stayed as on `main`, and its Switch cell and its Note placed the pair, until the entry titled "The second site of `TLS-003` is named in its Sink cell", later the same day. The key holds 107 pairs for the lab's 101 rows. Every clause that said the owner's table read otherwise is gone, and so is the pull request's question.

**Verification impact.** AC4's script named each site of the seven rows with two and refused a changed Sink cell in `TLS-003`; its selftest gained the row. INVARIANT 1 admitted the Note of a row whose second site stood outside its Sink cell. Both read otherwise since the entry titled "The second site of `TLS-003` is named in its Sink cell", later the same day. AC9 is as it was: the operation and scenario tables are byte-equal to `main`.

### 2026-12-06 — How D-20's first part is read

**Source.** The lead's reading of 2026-12-06, given to the amend agent, of the first part of D-20 — the owner's decision that every test of `VCX-go` sends only safe inputs. It is the lead's default, awaiting the owner's yes; the owner's decision is no more than the owner's words.

**Changed sections.** [Part 1](01-reading-and-scope.md): the last bullet of §1.b. [Part 2](02-decisions-and-rules.md): D-20, a second bullet and a sentence of its "Why"; D-15's first row; D-10's table of words, which is a sentence now, so that this part stays under 400 lines. [Part 3](03-criteria-and-tests.md): AC19. [Part 4](04-execution-sequence.md): §8.1's list and its row 14, §8.2's Steps 2 and 3, §8.3's row for 002a to 002d, §8.4's row for 001's part 2, §8.5. [Part 5](05-completion-and-prompt.md): the lead's tenth default. This section. Outside this specification: ADR-015's bullet on the tests, the testing strategy's §1 and §8, the implementation plan's Step 1 Tests row and Step 2 done list, 002a to 002d where they name `authz_test.go` and `functional_test.go` (002d's `mapping_test.go`), 003's D-10, both agent definitions; 002a to 002d and 003, each with an entry in its §13.

**Rationale.** D-20 wrote the owner's words and no reading of them. By their letter, a test of a safe operation that asserts its refusal — a caller who is not entitled, an input that is rejected — is key-only, since it asserts that an attack is refused; the reading was left open. Read two ways by four builders, refusals would be asserted of the safe operations in `VCX-go` and of none other, and the weak operations would stand apart by the absence of their own.

**Summary.** Every test that asserts a refusal is key-only, whoever's operation it is. `VCX-go` keeps, for every operation alike, the tests that send a safe input from a caller entitled to it and assert the honest answer; the lab's own tests, which are of no operation — mutual TLS, a clean stop, the outbound record — stay. So a service's `authz_test.go` is key-only now, and `functional_test.go` keeps the honest answers alone: in `VCX-go` no refusal of any operation is tested, which is what keeps no operation from standing out. D-15's first row names a file of refusals among the key-only. In the sentences that carry the reading, it is named the lead's default, awaiting the owner's yes — the change's words — in a third commit of the same day.

**Verification impact.** AC19 asks that no test of the published tree assert a refusal, whoever's operation it is, and is verified as before, in Steps 1, 2, 3 and 5. Nothing changes for a criterion of this pull request: D-10's words are the same five.

### 2026-12-06 — The second site of `TLS-003` is named in its Sink cell

**Source.** The two reviews of draft pull request #5 on 2026-12-06 — the Standards axis's second rock, and the Spec axis's first point, known to the lead and confirmed — and the lead's instruction to the fix agent of that day: name the second site where the other six rows with two sites name theirs, so that "a pair at each site its Sink cell names" is true and no sentence carries an exception to it. It is the lead's work, put to the owner with the rest.

**Changed Sections.** [Part 1](01-reading-and-scope.md): INVARIANT 1, and §3's row for the port map. [Part 2](02-decisions-and-rules.md): D-2, D-7. [Part 3](03-criteria-and-tests.md): AC4, AC16. [Part 4](04-execution-sequence.md): §8.1, and §8.5's rows for the security model and the testing strategy. Two sentences of the entry titled "The launcher's probe is `TLS-003`'s second site", which now say what was so at that entry. This section. Outside this specification: the accounts map page, the port map's README, the security model, the testing strategy, the implementation plan, 002a's D-13 and 003's D-10, each of the two with an entry in its §13.

**Rationale.** About ten sentences said that `TLS-003`'s second site stood outside its Sink cell, so the specification's own invariant was false as written unless every sentence carried the exception. The owner's weakness cell of the `accounts` service specification says the cleartext listener is there "for the launcher's health check": the health check's dial is part of the weakness as the owner describes it, and a cell that names it says what the owner already wrote.

**Summary.** The `TLS-003` row's Sink cell names its second site, the launcher's probe of `accounts`, its dial line in `tools/start`, written in Step 3 with B5: `main`'s words, with the second site after them. INVARIANT 1 and AC4 admit that one changed Sink cell and no other; no row is added, dropped or moved, and no sink moves. INVARIANT 3, D-2 and D-4 say "a pair at each site its Sink cell names", and it is true of the seven rows with two sites; every exception sentence is gone. That the probe is the second site is still the lead's default, awaiting the owner's yes, and the owner's scenario table is untouched.

**Verification Impact.** AC4: four cells of each row byte-equal to `main` — ID, Counterparts, Span and 2025 — one Sink cell, and twelve Note cells. Its script asks each of the seven rows with two sites for both sites in its Sink cell and in its Switch cell, and admits a Sink cell only as `main`'s words with a second site after them; its selftest refuses the cell without its second site, the cell whose first site moved, and a second Sink cell changed. AC16 counts a pair at each site the Sink cell names, with no exception. AC9 is as it was.

### 2026-12-06 — `application/` holds `SECURITY.md`, the application's own

**Source.** The Spec axis's first rock of the two reviews of draft pull request #5 on 2026-12-06, and the lead's instruction to the fix agent of that day. The plan's layout gives the root a `SECURITY.md`, and it was decided by nobody: not among the files of `application/`, not key-only, not removed. What it says is the lead's default, awaiting the owner's yes.

**Changed Sections.** [Part 1](01-reading-and-scope.md): the last bullet of §1.b. [Part 2](02-decisions-and-rules.md): D-14, a decision beside the one on the folder. [Part 3](03-criteria-and-tests.md): AC10, AC11, AC17 and §7. [Part 4](04-execution-sequence.md): §8.1, §8.2. [Part 5](05-completion-and-prompt.md): the lead's eleventh default, and §12. This section. Outside this specification: the implementation plan's Documentation row; 005's scope, AC5, AC8 and §7, with an entry in its §13; the root `README.md` and `.zazz/README.md`.

**Rationale.** [D-12](02-decisions-and-rules.md#d-12--what-the-publication-does-step-by-step)'s step 3 copies every tracked file that is neither dropped nor key-only, and D-14's list held five. The key's root holds a `SECURITY.md`, so the publication would have copied it: against D-14's own reason, that the key's root files describe the key. A deliberately vulnerable application carries a warning, and `VCX-go` needs one that is its own.

**Summary.** `application/` holds six files, the sixth `SECURITY.md`, the application's own: do not deploy; loopback only; fake data; that the answers are in `VCX-go-key`; and no weakness named by file, function or route. The key's `SECURITY.md` is the key's own, and is never copied into `VCX-go`.

**Verification Impact.** None can be verified in this pull request: the folder is Step 1's. AC10, AC11 and AC17 count six files where they counted five, and §7's fixture tree holds six.

### 2026-12-06 — The README of `VCX-go` says where the answers are

**Source.** The Spec axis's second rock of the two reviews of draft pull request #5 on 2026-12-06, and the lead's instruction to the fix agent of that day. The owner's words of that day — "the user needs to look in the -key repo for how to solve or the answers" — were carried only for what the README of `VCX-go` may not say; nothing said that the README tells its reader where the key is. It is the owner's decision, and no more than the owner's words.

**Changed Sections.** [Part 1](01-reading-and-scope.md): the owner's fourth decision in §1.b. [Part 2](02-decisions-and-rules.md): D-18. [Part 3](03-criteria-and-tests.md): AC6, AC17 and §7's manual verification. [Part 4](04-execution-sequence.md): §8.1. [Part 5](05-completion-and-prompt.md): the owner's fourth decision. This section. Outside this specification: the testing strategy's §6, the implementation plan's Documentation row, 005's D-9 and AC8 with an entry in its §13, ADR-015 and the root `README.md`.

**Rationale.** A student given `VCX-go` alone could not find the answers the owner says they need to look for. The README says where they are in its first lines: a repository's name is neither a path of the published tree nor a route, so the check's rule 6 does not refuse it. The application's `SECURITY.md` says the same, by the entry above.

**Summary.** By the owner's decision of 2026-12-06, in chat, the README of `VCX-go` says in its first lines that it is a test with no answers in it, and that the answers are in `VCX-go-key`, naming `https://github.com/zazzcode/VCX-go-key`. Beside its list of weaknesses, by class with the CWE and a count, it names nothing else of the flaws: no scenario ID, no file, no function and no route. The first lines are written in `application/README.md`, and Step 5's rewrite of the README leaves them as it leaves the list. INVARIANT 7's list of the owner's decisions is the same seven: this is the fourth, said whole.

**Verification Impact.** AC6 asks the key's README for the sentence, and its script reads it there. AC17, at Step 5, reads the published README's first lines for it; none can be verified in this pull request but AC6.

### 2026-12-06 — 001's AC10, as Step 3 makes it

**Source.** The Standards axis's sixth rock of the two reviews of draft pull request #5 on 2026-12-06, known to the lead and confirmed, and the lead's instruction to the fix agent of that day. 001's AC10 says "the launcher's probe uses the `launcher` certificate and can call nothing else"; by [D-7](02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy) the probe of `accounts` dials `TLS-003`'s cleartext listener as committed from Step 3, and D-7 cited that criterion as standing. §8.4 listed for 001's part 3 only additions, so the Step 1 branch would not have made the edit.

**Changed Sections.** [Part 2](02-decisions-and-rules.md): D-7's citation of AC10. [Part 4](04-execution-sequence.md): §8.1, and §8.4's row for `001-foundation/03-criteria-and-tests.md`. This section. Outside this specification: 003's D-6, its citation of the same criterion, with an entry in its §13.

**Rationale.** A criterion that stands over the lab must be true of the lab as committed. From Step 3 AC10's sentence is untrue of `accounts`, and an edit written nowhere is an edit nobody makes.

**Summary.** §8.4 now names the edit 001's AC10 needs on the Step 1 branch's pull request: it keeps its sentence for every service but `accounts` as committed, and says of `accounts` that the probe carries `TLS-003`'s second pair, whose switch line dials the TLS listener with the `launcher` certificate; swapped, its first sentence holds there too. 001 is not edited in this pull request. D-7 and 003's D-6 cite AC10 as §8.4 revises it.

**Verification Impact.** None for a criterion of this pull request. AC10 checks the edit on the Step 1 branch, as it checks the rest of §8.4.

### 2026-12-06 — Which errors a test that stays in `VCX-go` maps

**Source.** The Standards axis's fifth rock of the two reviews of draft pull request #5 on 2026-12-06, known to the lead and confirmed, and the lead's reading given to the fix agent of that day. 002d's AC1 asks that every operation "maps the reply and each error to VCX-nestjs's shape", verified by `mapping_test.go`; the same file was said to assert no refusal, since by [D-20](02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)'s reading every test that asserts a refusal is key-only. An error's shape can be asserted only by provoking the error, so AC1's error half could not be verified by the file AC1 names. The reading is the lead's default, awaiting the owner's yes.

**Changed Sections.** [Part 2](02-decisions-and-rules.md): D-15's first row, D-20's third bullet and a sentence of its "Why". [Part 3](03-criteria-and-tests.md): AC19. [Part 4](04-execution-sequence.md): §8.1, and §8.3's row for 002a to 002d. [Part 5](05-completion-and-prompt.md): the lead's twelfth default. This section. Outside this specification: 002d's D-14, AC1, AC12, its list of test files and its step 3.1, with an entry in its §13.

**Rationale.** Read two ways, a builder would either keep in `VCX-go` a test that asserts a refusal, against D-20, or drop from it every test of an error, which would leave VCX-nestjs's error shape unproven where the honest answer is an error.

**Summary.** A test that maps an error stays in `VCX-go` when its errors come from safe inputs of entitled callers — a record that does not exist, a duplicate, the honest answer to an honest request. A test that maps a refusal — a caller not entitled, an input rejected, an attack — is key-only. 002d's AC1 is read so: `mapping_test.go`, which `VCX-go` keeps, maps the reply and those errors, and a refusal's shape is mapped in a key-only file; each scenario's test asserts the refusal at the weak operation's own route in the swapped wiring, as it did. D-15's first row names that file among the key-only.

**Verification Impact.** AC19 asks one thing more of the published tree, that the errors its tests map come from safe inputs of entitled callers, and is verified as before, in Steps 1, 2, 3 and 5. 002d's AC1, AC12 and its test files agree; none can be verified before the code exists.

### 2026-12-06 — The second reviews' counts and words

**Source.** The two reviews of draft pull request #5 on 2026-12-06: the Standards axis's first, third and fourth rocks and its two pebbles, and the Spec axis's two pebbles; and the lead's instruction to the fix agent of that day, who wrote the fixes. None of them changes what the owner decided.

**Changed Sections.** [The index](README.md): two counts. [Part 2](02-decisions-and-rules.md): D-10, D-13's sixth rule and its reason, D-14's sixth file and D-18's reason. [Part 3](03-criteria-and-tests.md): AC1, AC12, AC17 and §7. [Part 4](04-execution-sequence.md): §8.1, §8.2, §8.4's opening and §8.5. [Part 5](05-completion-and-prompt.md): the third default and §12. This section, and two of its own counts. Outside this specification: ADR-015, renamed, and every link to it; the accounts map page; the testing strategy; 005's AC8, with an entry in its §13.

**Rationale.** A count that disagrees with the table beside it, a second word for a fixed term, a title that gives two repositories one name, and a rule that reads one file of four are each read by the next builder as the contract.

**Summary.** §8.4 and §12's prompt count fourteen documents, as the table does: 001's seven files and seven others. The index counts twenty decisions and ten carried criteria. Part 5's third default says "switch line", the word D-10 fixes, and D-10 defines the swapped line beside the fixed terms. ADR-015 is "the key and the test", in its title and its path, and no link names the old path; this section says the key holds 107 pairs for the lab's 101 rows. Its count of Note cells is twelve, and its nine links are counted by occurrence, on six lines. The accounts page's rule for a pair on an import line carries the exception the shared rule has, `CONFIG-004`'s. §8.5 has a row for `requirements.md` and one for `project-plan.md`, so that AC7 reaches them. The check's sixth rule reads every prose file of `application/`: `README.md`, `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md`, none of which may name a path under the repository, a route, a field or a weak operation; the README's list is bounded as before. Narrowed later the same day for the three that are not the README, by the entry titled "The sixth rule is narrowed for three prose files; `AGENTS.md` says where the answers are": they must name paths to say how to build.

**Verification Impact.** AC1's script reads this specification's own files for its words and its names, and its selftest refuses a near-synonym there; AC12 and AC17 gain rule 6's prose files and the test that proves them; AC7 reads two rows more. AC8 reads one link more, to the record's new path. And the plan's words check, which asks every file that names the key to say what produces the tree of `VCX-go`, reads 005's part 3 and part 6 since this day's commits made them name it: each says so in one clause, in the commit after this.

### 2026-12-06 — The sixth rule is narrowed for three prose files; `AGENTS.md` says where the answers are

**Source.** The lead's two corrections of 2026-12-06, given to the agent the lead dispatched for them, on the fix agent's report of that day, which put both to the lead: its first item, the sixth rule's bound, and its third, the summary in `AGENTS.md`. The first is the lead's own correction, a default awaiting the owner's yes as the rest of the design is; no one else decided it. The second carries the owner's decision of 2026-12-06 on what the README of `VCX-go` names ([D-18](02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)), and says no more than that decision says.

**Changed Sections.** [Part 2](02-decisions-and-rules.md): [D-13](02-decisions-and-rules.md#d-13--the-check)'s sixth rule and its reason. [Part 3](03-criteria-and-tests.md): AC12, AC17 and §7. [Part 4](04-execution-sequence.md): §8.1, its list of `AGENTS.md`'s edits, its paragraph and rows 22 and 23; §8.5. This section, and one sentence of the entry titled "The second reviews' counts and words". Outside this specification: `AGENTS.md`; the testing strategy's §6; 005's AC8, with an entry in its §13.

**Rationale.** The sixth rule, as the twentieth commit wrote it, refused a path of the published tree in every prose file of `application/`. `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` must name module directories and commands to say how the application is built, started and tested, so no tree that said how to build could have passed: a rule stricter than the documents it reads can satisfy. And `AGENTS.md`'s "What this is" told half of what the README of `VCX-go` says: the owner decided on 2026-12-06 that that README tells its reader where the key is, and the file's own summary did not.

**Summary.** In `README.md` the sixth rule is as it was: any path of the published tree, any route of the application or any field of its schema, and the list against the catalogue. In `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` it refuses a path that is a sink's file, a route or a field of an operation that carries a row, and a weak operation — the catalogue's sinks and the operation tables of the four service specifications being what the tool reads in the key; another path the three may name. D-13's reason says why in one sentence, and AC12, AC17, §7, §8.5, the testing strategy and 005's AC8 say so; the tool's tests gain the boundary that proves it, a path that is no sink's file, which passes. `AGENTS.md`'s "What this is" line now says, by the owner's decision of 2026-12-06, that the README says in its first lines that the answers are in `VCX-go-key`; [§8.1](04-execution-sequence.md#81-this-pull-requests-commits-in-order)'s quote is the line as it stands, and no other line of the file changes. The implementation plan restates the rule nowhere, and is not touched.

**Verification Impact.** AC2 reads `AGENTS.md` as before: the line that changed is the second edit's, which §8.1 lists. AC12 and AC17 carry the narrowed rule and one boundary more; none can be verified in this pull request.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
