# 008-go-native-weaknesses, part 4 — execution sequence

## Contents

- [8. The Order Of The Work](#8-the-order-of-the-work)

## 8. The Order Of The Work

Nothing is built under this record. Its order is the order of its documents, and then of the units other records already hold.

### 8.1 This record

Drafted on `phase-8-go-native-weaknesses`, from `main`, with `spec-builder`: the document check over its seven files, the lead's three checks on a clean clone of its head, the push, and a draft pull request. Documents only: no code, no table, no pin.

### 8.2 The owner's word

Each row goes to the console in the form [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand) writes it, with [part 5](05-completion-and-prompt.md#10-open-questions)'s questions beside it. The owner answers a row at a time or all at once; each answer is written verbatim and dated in both run logs and in [the change log](06-change-log.md#13-implementation-and-review-change-log).

### 8.3 The rows' pull request

One branch, `phase-8-the-rows`, from `main` once this record is merged, or on this record's branch if the owner's word comes first. One commit: the rows said yes, in the three tables; the pages that count, as [D-5](02-decisions-and-rules.md#d-5--what-the-rows-do-to-the-counts) lists them; one clause in each of `007-form-of-a-weakness` and `006-foundation`, on their own branches. [AC6](03-criteria-and-tests.md#6-acceptance-criteria)'s reading of the run logs is made before the commit; [AC7](03-criteria-and-tests.md#6-acceptance-criteria) is Step 2a's, for the Go-only list is not touched here. The lead's three checks on a clean clone of its head, two readers, and a draft pull request whose body stays short.

### 8.4 Step 2a: each operation in the shape its weak line takes

`006-foundation` builds every operation in its safe form, and its D-1 asks that the safe line be written in the shape the weak line will take. So the owner's word on a row is wanted before the unit that builds the row's operation, and after that unit the pair costs a revision of it.

| Unit of Step 2a | What it builds | The rows whose word is wanted before it |
| --- | --- | --- |
| 2 | `accounts`: every RPC answering, `whoAmI` among them | `AUTH-006` — and it can wait: no new operation, and its weakness is Step 2b's |
| 4 | `trading`: the reports, the bundle, `withdrawFast`, `placeLotOrder` | `FS-006`, `FS-007`, `ERR-003`, `INT-002` — each a line's shape in code the unit writes |
| 5 | `notifications`: the proto with every RPC | `DESER-004` — two methods more, or none |
| 6 | `notifications`: every RPC answering | `DESER-004` |
| 7 | The gateway: the operations of `accounts`, the sign-in among them | `COOKIE-004` — the `no-store` on the sign-in |
| 9 | The gateway: the operations of `notifications`; its own routes | `DESER-004` — two routes of `notifications`; `REDIR-002` — two routes of the gateway's own |

Each unit that registers a new route writes its line in `gql/go-only-routes.txt` in the same commit, and `GOWORK=off go tool parity check` green is part of that unit's end.

### 8.5 Step 2b: one commit a row

Each row's weakness is one commit in the unit its service has, as [D-3](02-decisions-and-rules.md#d-3--each-proposed-row-written-as-it-would-stand)'s table says, in the form `007-form-of-a-weakness` fixes: the marker, the switch line, the test in both modes, the Postman request, the documentation and the catalogue entry. The rows that stand beside write into a file and a safe path that exist.

### 8.6 Step 3

The catalogue's entries and the ground truth are written by command, as every row's are. This record adds nothing to that step.
