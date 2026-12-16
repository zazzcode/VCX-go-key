# Decision records

Each record is one decision that is expensive to reverse: what was chosen, what else was on the table, and what follows. A decision is not reversed silently in a specification.

| Record | Decision | Status |
| --- | --- | --- |
| [ADR-001](ADR-001-go-modules-one-per-service.md) | One Go module per service, each built, tested and scanned from its own build list (`GOWORK=off`); `main` in each service module | Decided by the owner 2026-12-04 |
| [ADR-002](ADR-002-star-services-never-call-each-other.md) | The star: services never call each other | Decided by the owner 2026-12-03 |
| [ADR-003](ADR-003-grpc-over-mutual-tls-inside.md) | gRPC over mutual TLS inside, a certificate per run; HTTP/1.1 cleartext at the edge; no HTTP on a service | Decided by the owner 2026-12-03 |
| [ADR-004](ADR-004-one-schema-in-the-gateway.md) | One GraphQL schema, owned by the gateway, with gqlgen | Accepted 2026-12-03 (Q3) |
| [ADR-005](ADR-005-ephemeral-stores-and-the-go-launcher.md) | Ephemeral stores, started by the lab's own launcher in Go | Accepted 2026-12-03 |
| [ADR-006](ADR-006-scanners-semgrep-ce-and-zazzles.md) | The scanners measured are Semgrep CE and zazzles; every row has a span | Decided by the owner 2026-12-03 |
| [ADR-007](ADR-007-proto-family-retired.md) | `PROTO-001` to `003` retired; `SHARED-002` formerly `PROTO-002` | Accepted 2026-12-03 (Q5) |
| [ADR-008](ADR-008-owasp-dual-mapping.md) | OWASP Top 10:2025 and 2021 beside the API list; the catalogue's seven new fields | Accepted 2026-12-03 (Q11) |
| [ADR-009](ADR-009-go-only-operations-outside-parity.md) | Go-only operations, listed and set aside by schema and route parity | Accepted 2026-12-03 (Q12) |
| [ADR-010](ADR-010-gorm-for-sql-002-and-004.md) | GORM in `trading`, for `SQL-002` and `SQL-004` | Accepted 2026-12-03 (Q13) |
| [ADR-011](ADR-011-http-response-sinks-in-the-gateway.md) | A sink that writes the HTTP response is in the gateway; `XSS-001` crosses the boundary on purpose | Accepted 2026-12-03 |
| [ADR-012](ADR-012-counterpart-and-one-and-a-half-safe-per-vulnerable.md) | A counterpart for every vulnerable operation; about one and a half safe per vulnerable | Carried from VCX-nestjs 2026-12-03 |
| [ADR-013](ADR-013-vulnerable-pins-and-govulncheck-snapshot.md) | Module pins, one service each, snapshotted by `govulncheck` with reachability; no toolchain pin | Accepted 2026-12-03 (Q6, Q10) |
| [ADR-014](ADR-014-one-http-idiom.md) | One HTTP idiom: `net/http` | Accepted 2026-12-03 (Q9) |
| [ADR-015](ADR-015-two-repositories-the-key-and-the-test.md) | Two repositories, by the owner's decision of 2026-12-06: `VCX-go-key`, the answer key; `VCX-go`, the weak application, published from the key, holding no answer and keeping the application whole as the lead reads that decision | Proposed 2026-12-06 by the lead, on the owner's decision of that day; the owner answered the two readings the same day |

## Format

Every record has **Status** and **Date**, **Context**, **Decision**, **Options considered** where there were options, **Consequences**, and where it matters **Verified facts**, which say what was checked, how, and on which date.
