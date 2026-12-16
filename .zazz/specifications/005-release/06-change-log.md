# 005-release, part 6 — change log

*Section 13 of the specification's [index](README.md).*

## 13. Implementation And Review Change Log

Accepted steering, QA/UAT findings, PR review feedback, or implementation-discovered bugs that change the contract must update the affected sections above in place. This section records the audit trail; the current contract lives in the body of the specification.

Drafted on `phase-0-plan-and-port-map`, 2026-12-03. The revision that opens this deliverable's own branch records its changes here.

### 2026-12-06 — Two repositories: the publication, and `VCX-go` verified beside the key

**Source.** The owner's decision in chat on 2026-12-06 that VCX-go becomes two repositories (their words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it)); revised on `phase-0a-two-repositories` by the agent that wrote `003` to `005`, the root `README.md` and the agent definitions, before any code is written, as [000a's §8.3](../000a-two-repositories/04-execution-sequence.md#83-what-each-revised-specification-carries) lists. Two readings of that decision were open when this entry was written, and the owner answered both the same day, in the last entry of this section. This step rests on both: that the application stays whole in `VCX-go` is the lead's default, awaiting the owner's yes (D-10); on GitHub the owner decided on 2026-12-06 what D-11 holds, the rename and that the key is public.

**Changed sections.**

| Sections | Change |
| --- | --- |
| [README](README.md) §0 | Beside the key's proof, the same proof of `VCX-go`: built, started, exercised and stopped, from a clone of its own once it exists and until then from the directory the publication wrote |
| [01](01-reading-and-scope.md) §1.c, §1.d, §1.e, §2, §3 | `000a-two-repositories` and ADR-015 in the prior specifications; fifteen invariants; the publication and `application/` among the code references; invariant 4; `application/` in the scope; a push and a change in the published tree out of it |
| [02](02-decisions-and-rules.md) §4, §5 | A table of contents; D-9 (who publishes, when, what it refuses, and the tag), D-10 (`VCX-go` beside the key), D-11 (GitHub); the hard constraints; a row of the table; halt conditions 10 to 12 |
| [03](03-criteria-and-tests.md) §6, §7 | AC5 to AC9, carrying AC11, AC12, AC13 and AC17 of 000a by number; what this step reuses and what it reads by hand |
| [04](04-execution-sequence.md) §8 | A second first record; Phase 3, the publication; the publication once more after the documentation; what follows the merge |
| [05](05-completion-and-prompt.md) §9, §10, §12 | An item of the DoD; OQ-3 and OQ-4; the prompt's rule 7 and its verifier |

**Rationale.** The lab becomes an answer key and a weak application made from it. Step 5 is where the tool that makes the second from the first is run for real, and the only place that proves the published tree is the application and nothing else: built, started, exercised and stopped by a person who has the answers nowhere near.

**Added the same day, by the lead's ruling.** D-9 says what happens if the key's `main` moves between the rehearsal of the publication and the publication itself: the publication takes the key's `main` at one commit, named in the publication's commit; a rehearsal made on another commit does not count, so if `main` moves, the publication waits for a new rehearsal and for the owner's word. It is the lead's default, awaiting the owner's yes, as [`000a-two-repositories`, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github) writes it; [part 4](04-execution-sequence.md)'s paragraph after the merge says the same.

**Verification impact.** AC1 to AC4 stand as written. AC5 to AC9 are new; none can be verified in Step 0a's pull request. No command line is given for the publication or for its check: neither has been run ([invariant 3](01-reading-and-scope.md#invariant-3--never-document-a-command-that-has-not-been-run)). The scope gains `application/`.

### 2026-12-06 — The owner's answers

**Source.** The owner's answers of 2026-12-06, in chat, to the two readings the first entry left open: the words are in [000a-two-repositories, §1.b](../000a-two-repositories/01-reading-and-scope.md#1b-the-owners-decision-and-the-documents-around-it).

**Changed sections.** [Part 1](01-reading-and-scope.md): INVARIANT 4 and §3's Out Of Scope, which no longer speak of a rename. [Part 2](02-decisions-and-rules.md): D-10's "Why"; D-9's paragraph on the rehearsal; D-11, retitled and rewritten, and the table of contents's link to it; halt condition 12. [Part 5](05-completion-and-prompt.md): OQ-4; the prompt's rule 7. This section.

**Rationale.** A reading is open only until the owner answers it. The owner renamed the repository on 2026-12-06 and chose that the key be public for now; no document asks for private any more. That the application stays whole goes beyond what the owner said — the owner restated the architecture and did not contradict the reading when the lead stated it — so it stays the lead's default, awaiting the owner's yes; so does the publication's being the lead's, after a merge.

**Verification impact.** None: no criterion changes. The link to D-11 follows its new title.

### 2026-12-06 — A publication is a branch and a pull request

**Source.** The owner's decision of 2026-12-06, in chat: "once all done we will need to push both the -go and -go-key branches to GH and create PRs for each repo with updates", as the lead reads it ([000a-two-repositories, D-16](../000a-two-repositories/02-decisions-and-rules.md#d-16--who-publishes-when-and-what-changes-on-github)).

**Changed sections.** [README](README.md), the Integration branch line; [Part 2](02-decisions-and-rules.md): D-9, D-9's "Why" and D-11; [Part 3](03-criteria-and-tests.md): AC7; [Part 4](04-execution-sequence.md), the paragraph after the merge; [Part 5](05-completion-and-prompt.md): OQ-4. This section.

**Rationale.** A publication was one commit written straight to `VCX-go`'s `main`. The owner decided on 2026-12-06 that it is a branch and a pull request, which they merge: each publication is then a pull request a person can read, carrying the check's result, and nothing reaches that `main` by one hand alone.

**Verification impact.** AC7 carries AC13 of `000a-two-repositories` as it now reads: one branch, one pull request, and a refusal that pushes nothing. No command line is given for the publication's branch or for its pull request: neither has been run.

### 2026-12-06 — The README of `VCX-go` names each weakness once

**Source.** The owner's decision of 2026-12-06, in chat, on what the README of `VCX-go` names ([000a-two-repositories, D-18](../000a-two-repositories/02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)).

**Changed sections.** [Part 2](02-decisions-and-rules.md): D-10, one sentence. [Part 3](03-criteria-and-tests.md): AC8. This section.

**Rationale.** AC8 carries AC17 of `000a-two-repositories` by number, and AC17 now says what the published README holds.

**Verification impact.** None here: the list is the publication's to render and the check's to read, in Step 1's phase 7 and at Step 5.

### 2026-12-06 — The tests of `VCX-go` send only safe inputs

**Source.** the owner's decision of 2026-12-06, in chat, as [`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs) holds it.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-9; [Part 3](03-criteria-and-tests.md), the criterion that carries AC11, which carries AC19 with it. This section.

**Rationale.** What a publication verifies of `VCX-go` now includes that its tests give no clue.

**Verification impact.** None new: the criterion carries one more of 000a's, by number.

### 2026-12-06 — `application/` holds six files

**Source.** The Spec axis's first rock of the two reviews of draft pull request #5 on 2026-12-06, and the lead's instruction to the fix agent of that day: `SECURITY.md` was decided by nobody in 000a, and the publication would have copied the key's own into `VCX-go` ([000a-two-repositories, D-14](../000a-two-repositories/02-decisions-and-rules.md#d-14--the-folder-of-the-applications-own-files)). What that file says is the lead's default, awaiting the owner's yes.

**Changed sections.** [Part 1](01-reading-and-scope.md): §1.e, and the scope's row for `application/`. [Part 3](03-criteria-and-tests.md): AC5, AC8 and §7. This section; and two sentences of its first entries, which now carry their date in the sentence, as AC1 of `000a-two-repositories` asks of a document that names the key: this entry's one mention of the key made that criterion's script read this file, which it had never read.

**Rationale.** AC5 carries AC11 and AC8 carries AC17 of `000a-two-repositories`, and both now count six files where they counted five.

**Summary.** The six files of `application/` are what differs from the key in the tree of `VCX-go`, produced from the key by a tool that removes five things, besides the lines a switch line or a marker held and the root module, and the published tree holds them: its own `SECURITY.md` among them, saying do not deploy, loopback only, fake data, that the answers are in `VCX-go-key`, and naming no weakness by file, function or route. Step 5 rewrites the README and the setup document from the clone's run, and reads the warning as Step 1 wrote it.

**Verification impact.** None new: each criterion carries what 000a's does, by number.

### 2026-12-06 — The README of `VCX-go` says where the answers are

**Source.** The owner's decision of 2026-12-06, in chat — "the user needs to look in the -key repo for how to solve or the answers" — carried to this specification by the fix agent of that day, on the Spec axis's second rock of the two reviews of draft pull request #5 ([000a-two-repositories, D-18](../000a-two-repositories/02-decisions-and-rules.md#d-18--what-the-readme-of-vcx-go-names)).

**Changed sections.** [Part 2](02-decisions-and-rules.md): D-9, one clause. [Part 3](03-criteria-and-tests.md): AC8. This section.

**Rationale.** The README's first lines say where the answers are, and Step 5 rewrites that README from its run; what is the owner's decision's is not rewritten, as the list is not.

**Summary.** The publication's run leaves the README's first lines as it leaves its list, and AC8, which carries AC17 of `000a-two-repositories`, reads them: that the application is a test with no answers in it, and that the answers are in `VCX-go-key`.

**Verification impact.** AC8 reads one more thing at the same run. No command is documented.

### 2026-12-06 — The check reads every prose file of the application

**Source.** The Spec axis's second pebble of the two reviews of draft pull request #5 on 2026-12-06, and the lead's instruction to the fix agent of that day: the check's rule 6 bounded only `README.md`, and the other prose files of `application/` were bounded by nothing.

**Changed sections.** [Part 3](03-criteria-and-tests.md), AC8. This section.

**Rationale.** AC8 carries AC17 of `000a-two-repositories`, and that criterion now asks the same of every prose file of `application/`.

**Summary.** The published tree's `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` name no path under the repository, no route, no field and no weak operation, as its README names none of the three; the check's rule 6 reads all four. And AC8 and the entry above on `SECURITY.md` say in one clause each what produces the tree of `VCX-go`, as the plan's words check asks of a file that names the key. Narrowed later the same day for the three that are not the README, by the entry below: they must name paths to say how to build.

**Verification impact.** None new: the same rule, read at the same run.

### 2026-12-06 — The check's rule is narrower for three of the prose files

**Source.** The lead's correction of 2026-12-06, given to the agent that made it: the rule as the entry above wrote it refused any path of the published tree in `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md`, and the three must name module directories and commands to say how the application is built, started and tested. It is the lead's own, and not the owner's decision.

**Changed sections.** [Part 3](03-criteria-and-tests.md), AC8. This section, and one sentence of the entry above.

**Rationale.** AC8 carries AC17 of `000a-two-repositories`, and that criterion now asks of the three what a tree that says how to build can satisfy.

**Summary.** In the README the rule is as it was: any path of the published tree, any route or any field of the schema, and the list against the catalogue. In `AGENTS.md`, `SECURITY.md` and `docs/setup-and-testing.md` it refuses a path that is a sink's file, a route or a field of an operation that carries a row, and a weak operation; another path the three may name.

**Verification impact.** None new: the same run reads them. The tool's tests gain one boundary, a path that is no sink's file, which passes ([000a, AC12](../000a-two-repositories/03-criteria-and-tests.md#62-carried-into-later-steps)).

### 2026-12-16 — `VCX-go` is on GitHub; each publication waits for the owner's word

**Source.** The review of the whole branch of Step 1 ([#3](https://github.com/zazzcode/VCX-go-key/pull/3)) on the Spec axis, 2026-12-16, its finding 2: [D-11](02-decisions-and-rules.md#d-11--the-key-is-renamed-and-nothing-reaches-vcx-go-before-the-owners-yes) in [Part 2](02-decisions-and-rules.md) still said that `VCX-go` does not exist on GitHub today. The owner created `zazzcode/VCX-go` on GitHub on 2026-12-08 and merged its first publication that day, its pull request 1. The change is made on Step 1's branch, in its pull request; [000a-two-repositories](../000a-two-repositories/06-change-log.md#2026-12-16--vcx-go-is-on-github-nine-places-say-so-and-two-rules-stay) records it for the nine places.

**Changed sections.** [Part 2](02-decisions-and-rules.md), D-11: its third and its fourth sentence. This section.

**Rationale.** D-11's title is a rule, that nothing reaches `VCX-go` before the owner's yes, and a rule stays a rule; the dated fact under it did not stay true. The first publication was made on the owner's word of 2026-12-08, and each after it waits for the word again.

**Summary.** D-11 says the fact, and keeps its rule as each publication's: each waits for the owner's word, and until it is given is proven into a directory, with nothing pushed. The owner's decision of 2026-12-06 in D-11 stays word for word.

**Seen and left, and reported to the lead.** Not among the nine places, and each still saying of the creation, or of the repository's existing, what stood before 2026-12-08: [Part 2](02-decisions-and-rules.md)'s D-10 and its "Command Working Directory"; AC9 of [Part 3](03-criteria-and-tests.md); the paragraph "After the merge, and only on the owner's word" of [Part 4](04-execution-sequence.md); OQ-4 of [Part 5](05-completion-and-prompt.md); and [the index](README.md). The list is in the run's report.

**Verification impact.** None: no criterion changes.

### 2026-12-16 — `VCX-go` on GitHub since 2026-12-08: six sentences say so, and D-9 names the first publication the exception

**Source.** The entry above left six sentences under "Seen and left, and reported to the lead", and D-9 stated the lead's default of each publication without the exception the first publication is. The Lead Agent's brief of 2026-12-16 (15:15Z) for a second run of cures, on Step 1's branch; [000a-two-repositories](../000a-two-repositories/06-change-log.md#2026-12-16--the-sentences-of-the-same-class-say-so-vcx-go-on-github-since-2026-12-08-and-the-first-publication-the-exception) records it for the class. The facts are the record's: the owner created `zazzcode/VCX-go` on GitHub on 2026-12-08, by their word of that day, a `LICENSE` of theirs under the publication's commits, and merged its first publication that day, its pull request 1; that publication was made from the key's branch `phase-1-foundation`, not from a clean clone at the tip of `main`, and no second publication has been made.

**Changed sections.** [Part 2](02-decisions-and-rules.md): D-9, one sentence; D-10 and its "Command Working Directory", one date in each. [Part 3](03-criteria-and-tests.md): AC9. [Part 4](04-execution-sequence.md): the paragraph "After the merge, and only on the owner's word". [Part 5](05-completion-and-prompt.md): OQ-4. [The index](README.md). This section.

**Rationale.** The six sentences said, of a repository that has been on GitHub since 2026-12-08, that it was to be created, and when; and D-9 stated the default as if the first publication had followed it. A dated fact is made true in the sentence's own voice, a rule stays a rule, and a decision of the owner's is never rewritten.

**Summary.** `VCX-go` is verified from a clean clone of its own since the day the owner created it, and until that day in the directory the publication wrote: the rule as it was, with its date, in D-10, in its "Command Working Directory", in AC9, in the paragraph "After the merge, and only on the owner's word" and in the index. OQ-4 says what the owner did — they created `zazzcode/VCX-go` on GitHub on 2026-12-08, by their word of that day, a `LICENSE` of theirs under the publication's commits — and that the question is answered; the default's other clauses stand as what was proposed, and each publication is still proven into a directory before anything is pushed. D-9 says that the first publication was the exception to the default: made from the key's branch, by the owner's word of 2026-12-08, as [001](../001-foundation/06-change-log.md#2026-12-08--the-first-publication-the-tests-moved-77-toolspublish-78-application-79-and-vcx-go-on-github)'s §13 records. The owner's decision of 2026-12-06 in D-9, D-10 and D-11 stays word for word.

**Verification impact.** None: no criterion changes. AC9 asks what it asked, and is recorded from a clean clone of `VCX-go` since 2026-12-08.

---

*End of specification. Implementation proceeds from this specification and the run log; no separate execution document is created.*
