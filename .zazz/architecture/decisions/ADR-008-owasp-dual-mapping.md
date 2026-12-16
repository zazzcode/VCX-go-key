# ADR-008 — OWASP Top 10:2025 and 2021, beside the API Security Top 10; the catalogue's seven new fields

**Status:** Accepted as the default of Q11, 2026-12-03. Each row's 2025 value is checked in Step 0's port map. The table's first five fields were settled by the owner on 2026-12-05, answering [OQ-5 of 001](../../specifications/001-foundation/05-completion-and-prompt.md#10-open-questions): `span` an array of one or two values with `direct` only beside another, `labs` the repositories' names. The sixth, `signpost`, is the lead's default, awaiting the owner's yes ([000a-two-repositories, D-19](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)). The seventh, `sites`, is the lead's ruling of 2026-12-10, awaiting the owner's yes.
**Date:** 2026-12-03

## Context

VCX-nestjs maps every scenario to the OWASP Top 10:2021 and the OWASP API Security Top 10:2023. The Top 10:2025 is current, and has the two categories this lab is strongest in: A03 Software Supply Chain Failures and A10 Mishandling of Exceptional Conditions. A10 has no 2021 counterpart.

## Decision

The catalogue keeps **both editions** and the API list: `owasp.top10_2025`, `owasp.top10` (2021) and `owasp.api`. Tables write them as `2025 / 2021 · API`.

A carried row's 2025 value follows its 2021 category:

| 2021 | 2025 |
| --- | --- |
| A01 Broken Access Control | A01 |
| A02 Cryptographic Failures | A04 |
| A03 Injection | A05 |
| A04 Insecure Design | A06 |
| A05 Security Misconfiguration | A02 |
| A06 Vulnerable and Outdated Components | A03 |
| A07, A08, A09 | unchanged |
| A10 Server-Side Request Forgery | A01 |

A Go row better described by A10:2025 says so (`ERR-001`, `GRPC-008`). **Step 0 checked every row** against the CWE lists OWASP publishes for 2025: a CWE a 2025 category lists takes that category, and an unlisted one keeps the mechanical value above. 21 rows moved, CWE-209 to A10 among them (`SHARED-003` to A06 with CWE-362). The catalogue holds the checked value, and each service specification notes its moves under its table ([port map §5](../../project/port-map/README.md#5-owasp-2025-checked)).

### The catalogue schema's seven new fields

Five go to both labs: VCX-nestjs's schema takes them in the companion change of [OQ-4 of 001](../../specifications/001-foundation/05-completion-and-prompt.md#10-open-questions), so that one schema serves both labs. The sixth and the seventh are the key's own, hand-recorded with the row as `span` is:

| Field | Holds |
| --- | --- |
| `owasp.top10_2025` | The 2025 category, beside the 2021 one |
| `span` | An array of one or two values from the key of [ADR-006](ADR-006-scanners-semgrep-ce-and-zazzles.md): `["store", "rpc"]`; `direct` only beside another |
| `labs` | The labs a scenario is built in: `["vcx-nestjs", "vcx-go"]`, `["vcx-go"]` |
| `formerly` | The ID an operation carried in the other lab: `"PROTO-002"` |
| `status: "not-ported"` with `reason` | An ID the other lab has and this one does not build |
| `signpost` | `true` where the weak operation's own name gives a hint; absent elsewhere. The lead's default, awaiting the owner's yes |
| `sites` | The paths of the files that hold the row's pairs, a live line and the switch line under it: one for each site its Sink cell names. Required of an active entry, absent from a `not-ported` one; the ground-truth check counts the row's switch lines against it. The lead's ruling of 2026-12-10, awaiting the owner's yes |

## Options considered

| Option | Why not |
| --- | --- |
| 2021 alone, as the first lab | Hides A03 and A10:2025, which the Go and `GRPC` rows are for |
| 2025 alone | The two labs would no longer be comparable row by row |

## Consequences

- `go tool coverage check` asks for every category of all three lists.
- VCX-nestjs's 77 entries gain `top10_2025` in the same companion change (ambiguities A7).
- A10:2021 (SSRF) rows read A01 in 2025; the `SSRF` family stays a family.
- The catalogue and its fields exist in the key only: `VCX-go` carries no catalogue, and the check refuses a catalogue ID in it ([000a-two-repositories, D-13](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-13--the-check)).
- The schema's sixth new field is `signpost`, which says whether the weak operation's own name gives a hint: the lead's default, awaiting the owner's yes ([000a-two-repositories, D-19](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-19--the-catalogue-marks-a-name-that-gives-a-hint)).
- The schema's seventh new field is `sites`: the port map is prose, which a tool cannot read, so the row names the files of its pairs itself, the ground-truth check counts its switch lines against them, and a reviewer reads them against the row's Sink cell. The lead's ruling of 2026-12-10, awaiting the owner's yes.
