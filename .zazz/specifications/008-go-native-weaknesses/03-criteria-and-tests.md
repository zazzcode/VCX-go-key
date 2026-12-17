# 008-go-native-weaknesses, part 3 — criteria and tests

## Contents

- [6. Acceptance Criteria](#6-acceptance-criteria)
- [7. The Test Of Each Row, In Both Modes](#7-the-test-of-each-row-in-both-modes)

## 6. Acceptance Criteria

Each criterion names the behaviour, the boundary, the expected result and how it is verified. The first five are this record's, the last four the rows' pull request's.

- **AC1 — The twelve are each answered.** For each candidate of `007-form-of-a-weakness`'s D-11, part 2 holds either a row written out in its three forms or a place where a weakness that exists today shows its class. Boundary: no thirteenth candidate, and none dropped. Expected: eight rows and four no rows. Verified by: one reader on the Spec axis of `pr-review`, who counts them.
- **AC2 — Every file a proposed row names is placed.** Each file and function in a row's three lines is either named in its map page on `main` today, or named by the row as new with the unit that builds it. Expected: no name left to be found later. Verified by: the same reader, against the four map pages.
- **AC3 — No safe operation turns weak.** A row beside names the row it stands beside and the line it takes; a row on a new operation names its safe twin. Expected: 117 safe operations today, and not one of them a row's operation. Verified by: the same reader, against the port map's counts.
- **AC4 — Each row has a counterpart a client reaches, and the ratio holds.** Expected: after the eight, 119 safe and 76 weak, 1.57. Verified by: the arithmetic of [D-5](02-decisions-and-rules.md#d-5--what-the-rows-do-to-the-counts), read by the same reader.
- **AC5 — Each row names its quiet shape.** By the four points of `007-form-of-a-weakness`'s D-13. Expected: a quiet shape under each of the eight. Verified by: the same reader.
- **AC6 — No row is written before the owner's word on it.** Boundary: any table of the owner's. Expected: for each row written, a line in both run logs quoting the owner's answer and its date, written before the commit that writes the row. Verified by: `grep` of each ID in both logs against the commit's time.
- **AC7 — Each new route is listed with the commit that registers it.** Boundary: the four routes of the two new pairs. Expected: four lines in `gql/go-only-routes.txt`, each in the commit of its unit of Step 2a that registers its route, and `GOWORK=off go tool parity check` green from the root after each. Verified by: that command, in those units; and the rows' pull request leaves the list as it is, for the check refuses a line that names a route the gateway does not register.
- **AC8 — Every page that counts reads as D-5 says.** Boundary: the catalogue's section 1 and its family headings, the port map's README, the services README, the units of `007-form-of-a-weakness`, the numbers of `006-foundation`. Expected: 109 rows, 195 operations, 119 safe and 76 weak. Verified by: one reader on each axis of `pr-review`.
- **AC9 — The rows' pull request changes no code and no cell of a row that exists.** Expected: `git diff main --stat` lists documents and the Go-only list alone, and every added line carries a new ID. Verified by: the same two readers.

## 7. The Test Of Each Row, In Both Modes

Each row's weakness, built in Step 2b, comes with the test `007-form-of-a-weakness` asks for: the lab started in the vulnerable mode and the weak operation's own entry asked; the same request in the safe mode, refused by the counterpart; and an honest use answered in both. The numbers are the builder's to refine; what is gained is the row's.

| ID | In the vulnerable mode | In the safe mode, the same request | An honest use, in both |
| --- | --- | --- | --- |
| `FS-006` | A bundle whose one entry carries the mode `0o666` is imported: the report is written, and its mode reads `0o666` | Written at `0o600` | A bundle whose entries carry `0o600`: imported |
| `FS-007` | A link planted under the reports' directory, to a file of the lab's own folder holding `zazzles-lab-marker`, asked for by name: the file's content is answered | Refused: not a regular file inside the root | The user's own report: answered |
| `DESER-004` | A `gob` body of about twenty bytes that declares a long array: decoded with no limit, and the allocation is the declared one | Refused at the limit | A small typed body: imported |
| `REDIR-002` | Asked with `Host: zazzles-lab-marker.example`: the link answered names that host | The link names the address the gateway listens on | Asked with the lab's own `Host`: the same link |
| `AUTH-006` | A token signed by the retired pair, its `kid` naming it, claiming another user: `whoAmI` answers that user, `42`'s balance | Refused | A token signed by the active key: answered |
| `ERR-003` | A wallet that holds `10`, asked `withdrawFast(42)`: the ledger holds the entry, and the wallet keeps its `10` | Refused, and no entry written | `withdrawFast(10)` from a wallet that holds `100`: `90`, and an entry |
| `COOKIE-004` | `POST /api/v1/auth/token`: `Cache-Control: private, max-age=300` on the response | `Cache-Control: no-store` | The token is answered |
| `INT-002` | A lot count whose notional in cents passes what `int32` holds: the order is recorded with a wrapped notional | Refused: the range checked | A small lot order: placed |
