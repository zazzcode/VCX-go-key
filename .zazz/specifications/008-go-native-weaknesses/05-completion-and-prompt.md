# 008-go-native-weaknesses, part 5 — completion and prompt

## Contents

- [9. The Twelve In Plain Words](#9-the-twelve-in-plain-words)
- [10. Open Questions](#10-open-questions)
- [11. Definition Of Done](#11-definition-of-done)
- [12. Run Log Protocol, And The Prompt Of The Rows' Pull Request](#12-run-log-protocol-and-the-prompt-of-the-rows-pull-request)

## For the owner

On 2026-12-16, in the console, you said:

> we are going ot add more examples so staying arounf 60% sefe routes in fine, and we need to make it triickey for the SAST to find the vulnerable code or pattern

> this whould be in the hand off as a task to srec a detailed spec of when to do and where to implement, and you can use neon for the spec until the other models credits run out

This is that specification. It adds nothing by itself. It answers each of the twelve classes of weakness that are Go's own — the list `007-form-of-a-weakness` put in its D-11 — three ways: **a row**, written as it would stand in your three tables, for your word; **no row**, where a weakness that exists already is the same line or the same class; and **what each costs**, in operations, in counts and in the units that build it.

What is yours to decide is [section 10](#10-open-questions). No table changes before you answer.

## 9. The Twelve In Plain Words

| The candidate, as `007-form-of-a-weakness` lists it | What this record proposes | Where |
| --- | --- | --- |
| A file written with permissions too open (732, 276) | **Row `FS-006`**: the bundle import writes an entry's file with the entry's own permissions, beside `FS-005` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| A symbolic link followed out of its directory (59) | **No row**: the link is how `FS-007` is shown, and its write-up names 59 | [D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row) |
| A check and then a use, in two steps (367) | **Row `FS-007`**: a report is asked for with `os.Stat` and then opened by name, beside `FS-004` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| A decoder of XML or gob read into `any` without a limit (776, 502) | **Row `DESER-004`**: a new pair on `notifications`, modelled on the gzip import; XML stays absent | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| The `Host` header trusted in a link (644) | **Row `REDIR-002`**: a new pair in the gateway, a reset link built on the caller's `Host` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| A JWT header trusted to name its key (347) | **Row `AUTH-006`**: `whoAmI` takes the key the token's `kid` names, beside `AUTH-001` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| An error left unhandled after a write (390, 252) | **Row `ERR-003`**: `withdrawFast` writes the ledger entry and never reads the debit's result, beside `ERR-001` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| An answer with a token left cacheable (525) | **Row `COOKIE-004`**: the token route's response is sent cacheable, beside `COOKIE-001`; the sign-in gains `no-store` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| A field name suggested in an error (209) | **No row**: `INFO-002`, `GQL-004` and `GRPC-004` carry it | [D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row) |
| An integer narrowed on the way (197) | **Row `INT-002`**: a second narrowing in `placeLotOrder`, beside `INT-001` | [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) |
| A slice cut by a caller's number (125, 129) | **No row**: `GRPC-008`'s own line is it | [D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row) |
| A token from a weak random source (338) | **No row**: `CRYPTO-002` carries it, and the remember cookie is signed, so a weak source there shows nothing gained | [D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row) |

**The lead's choices, in one place.** Eight rows and four no rows. Six rows stand beside a weakness that exists and change no count of operations; two are new pairs, one on `notifications` and one in the gateway, and keep the share of safe routes at 61%. With all eight the catalogue holds 109 rows and the lab 195 operations. Every row is written to be hard for a static scanner to find, by the four points of `007-form-of-a-weakness`'s D-13. The owner's word on a row is wanted before the unit of Step 2a that builds the row's operation: units 4, 5, 6, 7 and 9 of that step.

## 10. Open Questions

Each is answered in the console and logged in both run logs, verbatim and dated. Each is a one-line question with the lead's recommendation; the smallest reply that settles them all is **"all yes"**.

- **OQ-1** — Are the eight rows added, as [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) writes them? Recommend yes: each is a class your tables do not hold, each stands where one line changes, and none moves a safe operation. The cost of no: the class stays without an example, and the share of safe routes stays where it is.
- **OQ-2** — Do the four no rows stand as no rows ([D-6](02-decisions-and-rules.md#d-6--four-candidates-are-no-row))? Recommend yes: no cell changes, and each class is already a finding a scanner is asked for. The cost of no: a second marker on a line that has one, or a row whose test shows nothing gained.
- **OQ-3** — Is `INT-002` a second row beside `INT-001`, and not one write-up naming both? Recommend yes: 190 and 197 are two weaknesses, and a scanner is asked for two findings. The cost of no: one row fewer, and 197 named in `INT-001`'s write-up alone.
- **OQ-4** — Does trading's second unit of Step 2b stay one unit, of seventeen rows? Recommend yes: one pull request fewer. The cost of no: a tenth unit, which costs a run of the three checks, two readers and a pull request of its own.
- **OQ-5** — Does `REDIR-002` keep the CWE 644, the number the candidate list gave, read A05 / A03? Recommend yes: it is the number already before you. The other is 646, which names the decision more nearly and reads A06 / A04.
- **OQ-6** — Does the sign-in, a safe operation, gain `Cache-Control: no-store` in Step 2a, as `COOKIE-004`'s counterpart ([D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand))? Recommend yes: it adds a header and turns no weak line. The cost of no: `COOKIE-004` has no counterpart it can name, and so is no row.

**Answered on 2026-12-17.** The owner wrote in the console, at about 00:35Z: "just do you recomendation and don;t wait for me.... documenti your descion and reasoning in the PR... I am not available for question.. push through and try to complete the work and goal". So each is answered as recommended: OQ-1 to OQ-6, yes. Each decision and its reason is written in [the change log](06-change-log.md#13-implementation-and-review-change-log) and in the body of the rows' pull request. The owner merges.

## 11. Definition Of Done

This record:

- [ ] The twelve candidates are each answered: eight rows, four no rows (AC1).
- [ ] Every file a proposed row names is placed, in a map page or in a unit (AC2).
- [ ] No row stands on an operation safe today (AC3).
- [ ] Each row names a counterpart, and the counts after the eight are 119 safe and 76 weak (AC4).
- [ ] Each row names its quiet shape (AC5).
- [ ] Its row stands in the specifications index; its change log holds every answer of the owner, verbatim and dated.

The rows' pull request, after the owner's word:

- [ ] Each row written is preceded, in both run logs, by the owner's word on it (AC6).
- [ ] The Go-only list is as it was, and `GOWORK=off go tool parity check` is green (AC7: its four lines are Step 2a's).
- [ ] Every page that counts reads 109 rows and 195 operations (AC8).
- [ ] No code changed, and no cell of a row that exists (AC9).
- [ ] The lead's three checks on a clean clone of its head read 0, 0, 0; two readers have read it; their findings are closed.

Nothing else is this record's: the weaknesses themselves are Step 2b's, one commit a row.

## 12. Run Log Protocol, And The Prompt Of The Rows' Pull Request

This specification uses the two run logs of the repository, local only and ignored by Git: `.zazz/ephemeral/000-plan-and-port-map-run-log.md` and `.zazz/ephemeral/001-foundation-run-log.md`. The agent appends; it never rewrites a line. Every commit and every push has its line in both, in the same shell command.

The entries this specification needs: the owner's answers, verbatim and dated; the commit of the rows, with its hash and each command's exit code; each deviation from this specification with its reason; the readers' findings and how each was closed; and the three checks on a clean clone of each head.

Session start: read this specification end to end; read the last sixty lines of both logs; confirm which rows the owner said yes to from the last entry that names one; begin with [8.3](04-execution-sequence.md#83-the-rows-pull-request).

**The prompt of the rows' pull request**, for the lead's session that writes it:

```text
You write the rows' pull request of 008-go-native-weaknesses. Read .zazz/specifications/008-go-native-weaknesses/ whole, then the last sixty lines of both run logs, and take the rows the owner said yes to from the logs: no other row is written.

Work on phase-8-the-rows, from main, in the clone /Users/michael/Dev/zazzcode/VCX-go-key. One commit. You change documents only: no code, no pin, no module file, no line of gql/go-only-routes.txt, no cell of a row that exists, no scenario the owner did not say yes to. Each row is written as part 2's D-3 gives it, in the three tables, after the row of its family; the pages that count read as D-5 says.

Before the commit: GOWORK=off go tool parity check from the root, with the gateway's routes as its row in AGENTS.md says, exit 0. The commit's line goes into both run logs in the same shell command. You push nothing, open no pull request, merge nothing, publish nothing, and post nothing as the owner. In a report, say "document correction" or "review finding", never "fix" or "cure".

Halt and write to the lead if a row cannot be written as proposed, if a file outside part 1's In Scope table needs a change, or if the parity check is red. At the end, write what you changed and each command with its exit code to .zazz/ephemeral/008-rows-run-1/REPORT.md.
```
