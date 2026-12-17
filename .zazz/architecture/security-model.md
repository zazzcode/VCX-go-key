# Security model

**Status:** written in Step 0, 2026-12-03. §5 revised 2026-12-06, in Step 0a, for the two repositories, and 2026-12-16, by [001a-the-switch](../specifications/001a-the-switch/README.md), for the switch; §3, the safety rails, is unchanged.

## Contents

- [1. Two kinds of safety](#1-two-kinds-of-safety)
- [2. Trust boundaries](#2-trust-boundaries)
- [3. Safety rails](#3-safety-rails)
- [4. The functional baseline in Go](#4-the-functional-baseline-in-go)
- [5. How a deliberate flaw is added](#5-how-a-deliberate-flaw-is-added)
- [6. The HTTP-sink rule](#6-the-http-sink-rule)
- [7. Dependency pins](#7-dependency-pins)
- [8. What this model does not cover](#8-what-this-model-does-not-cover)
- [9. Running the lab safely](#9-running-the-lab-safely)

## 1. Two kinds of safety

As in VCX-nestjs: **the lab is dangerous on purpose**, and **the machine and the repository must stay safe**. Two layers: safety rails that never change, and the application's own security, written correctly in every safe operation and broken on purpose in labelled places. The application is a sample that lives for minutes, so the rails can be few.

## 2. Trust boundaries

```text
  ┌───────────────────────── the machine; every listener binds 127.0.0.1 ─────────────────────────┐
  │  other local processes ──HTTP/1.1──► gateway ──gRPC, mTLS (gateway cert)──► accounts ─► MongoDB │
  │         │                                    ├────────────────────────────► trading  ─► MySQL   │
  │         │                                    └────────────────────────────► notifications ─► SQLite
  │         └── gRPC with a certificate the run's authority signed (harness, `tool`) ─► any service  │
  │  notifications ──HTTP, guarded dialer──► a webhook URL a user chose (the receiver on :4010)      │
  └────────────────────────────────────────────────────────────────────────────────────────────────┘
```

| Boundary | What crosses it | What protects it in the baseline |
| --- | --- | --- |
| Machine → gateway | Requests from any local process | Authentication and authorization on every operation that needs them |
| Gateway → service | RPCs with the caller's metadata | mTLS; the certificate's name checked against the method; the JWT and session verified again by the service; `x-internal-token` for the system's calls |
| Local process → service, directly | Whatever a holder of a certificate sends | The certificate is required, and its name is read. What a direct caller gains is a scenario: `GQL-007`, `GRPC-001`, `GRPC-002`, `GRPC-006`, `TLS-003`, `TLS-004`, the `direct` rows |
| Service → store | Queries built by the service | Placeholders and typed filters |
| `notifications`, `accounts` → a URL | A request to a URL the caller chose | The guarded client of `internal/labnet` |
| Machine → outside | The two engine downloads, once | Nothing else is initiated; the outbound record proves it |

## 3. Safety rails

Invariants, never weakened for a scenario.

| Rail | Rule |
| --- | --- |
| Loopback only | Every listener binds `127.0.0.1`. Every client dials loopback, except the launcher's two downloads |
| Fake data | No real names, emails, keys, cards or files. `internal/labdata` and the seed code are the only source of data |
| Harmless markers | An exploit proves itself with `42`, `zazzles-lab-marker`, arithmetic, or a file the test created. Never a real file, a real secret, or a host that is not loopback |
| No real secrets | The launcher makes the run's tokens and certificates in memory. The one committed key (`TLS-002`) is fake, was generated for this lab, and signs nothing outside it |
| No telemetry | Nothing reports anywhere. The outbound record is asserted at stop |
| Nothing left behind | No engine process, temporary directory or certificate file after the stop |

## 4. The functional baseline in Go

Step 2 writes every safe operation correctly, before any vulnerable one. They are the counterparts, so they are real patterns.

| Concern | How the baseline does it |
| --- | --- |
| Passwords | `scrypt` from `golang.org/x/crypto`, one salt per user |
| Tokens | HS256 JWT, `jwt.WithValidMethods([]string{"HS256"})`, verified by each service; each token belongs to a session that sign-out revokes |
| Transport inside | TLS 1.3, mutual; the authority in `RootCAs` and `ClientCAs`; `ServerName` set; the caller's name read |
| Interceptors | Unary **and** stream chains; recovery; caller name; internal token in constant time; identity ([service-communication.md §7](service-communication.md#7-interceptors-and-server-options)) |
| Metadata | Only `authorization` and `cookie` are forwarded from a client; a handler treats its metadata as the caller's |
| Authorization | A role check for administration; an ownership check inside the service for anything chosen by `id` or `userId` |
| Input | Typed structs; `buf.validate` called by the handler; `DisallowUnknownFields` on any JSON a handler decodes |
| MongoDB | Filters built field by field from typed values; sort and projection from enums |
| SQL | Placeholders; GORM with bound conditions and an allowlisted `clause.OrderByColumn`; lists bound one `?` per value |
| Money | `int64` minor units; amounts checked positive after conversion; one conditional `UPDATE` per balance change |
| Errors | Every error checked. `errors.Is` for the expected ones; any other refuses |
| Shared state | No request state on a handler value or a package variable; a shared map behind a mutex; a default map cloned with `maps.Clone` |
| Integers | Checked after a conversion, or converted with a bounds check |
| Outbound requests | The guarded client: the address checked in the dialer's `Control`, no redirects, a timeout |
| Files | `os.OpenRoot` and `os.Root` for every path that includes input; generated names for uploads; `http.DetectContentType` and an allowlist |
| Archives | Entries created through `os.Root`; sizes read through `io.LimitReader` |
| HTML | `html/template`, user data as data; `nosniff`, CSP, and an allowlisted content type |
| Commands | `exec.Command` with an argument vector; no shell; no `curl` |
| Templates and expressions | A fixed `text/template`; `expr` with an environment of the price alone |
| Cookies | `HttpOnly`, `Secure`, `SameSite=Lax` or `Strict` |
| Cross-site requests | `http.CrossOriginProtection` (Go 1.25), or a bearer token and `application/json` |
| HTTP server | `http.Server` with its four timeouts; `http.MaxBytesReader`; no `net/http/pprof` on any listener |
| Cryptography | `crypto/rand`; `subtle.ConstantTimeCompare`; `hmac.Equal`; `cipher.NewGCMWithRandomNonce` |
| Logging | `log/slog`; secrets through a `slog.LogValuer` that redacts; input as an attribute, never formatted into the message |
| Rate limits | Keyed on `r.RemoteAddr`: nothing stands in front of the gateway |

## 5. How a deliberate flaw is added

In Step 2, after the safe operations of its service exist. Everything this section adds is written in the key. On 2026-12-06 the owner decided that `VCX-go` becomes two repositories: `VCX-go-key`, the answer key, and `VCX-go`, the weak application with no answers in it, produced from the key by a tool that removes five things ([ADR-015](decisions/ADR-015-two-repositories-the-key-and-the-test.md)). The application stays whole in `VCX-go` — the lead's default, awaiting the owner's yes — and the weak operation is the code the application is built on: the key runs vulnerable by default (`VCX_LAB_MODE` unset or `vulnerable`) and runs safe as a whole with `VCX_LAB_MODE=safe`; in `VCX-go`, which does not read the variable, the weak operation answers.

### As a twin operation

1. The functional operation stays as it is: it is the protected counterpart.
2. A twin is added in a **separate file**, with a feature-plausible name. No file holds both the twin and its counterpart, so that the code used for training and the code used for remediation are in different files: the twin's handler, and every function only it calls, are written in files that hold no counterpart ([port map, §2](../project/port-map/README.md#2-how-to-read-a-row); the owner, 2026-12-04).
3. The vulnerable line carries a marker: `// ACCESS-009 / CWE-862: no role check`. For a `logic` row, the marker sits where the missing check, lock or transaction belongs. A `//lint:ignore` may stand over a marked line, with the scenario's ID as its reason, and over no other line.
4. **The safe path.** The weak line is the code, in the published file; nothing safe is commented out. The operation's safe path is a method of the key-only type that embeds the handlers' type and overrides the twin's, where the row's Switch cell of the port map says, and it does what the row's Counterparts cell names: it calls the function or RPC the cell names; where the request or the reply differs, or the counterpart's package is not already imported, it goes through an adapter: a function of the handler's own package, in a key-only file. Where the counterpart cannot serve the route through a short adapter, it calls a key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique. Where the weak line is in a helper the handler calls, the helper is what exists twice: published with the weak line, key-only with the safe one. The start of the process joins the safe paths on its **switch line**, one line of live code that the publication removes whole. So the counterpart's code is live in both repositories and the safe path is live in the key, where the lab runs it with `VCX_LAB_MODE=safe`. The line's form is fixed in [000a-two-repositories](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form); what a safe path is and where it stands is fixed in [001a-the-switch](../specifications/001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line).
5. The twin is registered in `catalog/catalog.json` with its counterparts, its source, its flow, its span and its tests.
6. One test sends the identical payload to both and asserts the exploit succeeds on the twin and stays inert on the counterpart. The same test, which is key-only, passes in both modes: with the lab vulnerable it asserts the exploit; with the lab safe it asserts the refusal at the weak operation's own entry and that the honest use still answers the same API.
7. The documentation module is written, with a reproduction that was run.
8. **The key-only marker.** Every file that exists only for the key begins with it, and nothing else is on that line: the scenario's test file, the file that holds its safe path and its test, its adapter and the adapter's test, its key-only copy of an operation and the copy's test, its write-up. A file that can carry no comment sits under a path the publication drops ([000a, D-5](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker), [D-15](../specifications/000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key)). In a file the publication keeps, a scenario's ID is written on its sink marker, with the `//lint:ignore` over a sink line, and nowhere else: not in another comment, a test name, a document under `docs/`, or a request.
9. The snapshots are regenerated in the same commit, which holds all of it: the marker, the safe path, the test, the documentation and the catalogue entry.

### As a setting

For a process-wide value with no twin (`GQL-001` to `004`, `RES-003`, `GRPC-001`, `GRPC-005`, `TLS-001`, `TLS-002`, `TLS-003`, `TLS-005`, `GQL-007`, `GRPC-002`): the value is set in the one file that owns it, with a marker, and the start of its process sets it on the value it assembles, as `VCX-go` has it. Its safe path is the hardened value that counterpart holds, put on that assembled value by the key-only function the switch line calls, in a key-only file; it is never decided inside a function the switch line cannot reach. A row whose Sink cell names two sites has a safe path at each, `TLS-003`'s second, the lab's start's, among them: it is written in Step 3. The documentation records the hardened value. The test, which is key-only, asserts the exploit with the lab vulnerable and, with the lab safe, asserts that this service refuses and, where another service holds the hardened value, that that service refuses.

### The `GRPC` counterpart rule

A `GRPC` scenario's counterpart is an interceptor or an option, never a comment. The hardened value is code that runs: in the services that are not the row's sink, and in the row's own service once the lab runs safe. The safe path is the hardened value on the value the start assembles; a comment is never the counterpart itself.

## 6. The HTTP-sink rule

[ADR-011](decisions/ADR-011-http-response-sinks-in-the-gateway.md). Only the gateway has an `http.ResponseWriter`. A weakness that lives in the HTTP response — a cookie's attributes, a content type, a header, a page written unescaped — has its sink in the gateway, whichever service owns the data. `XSS-001` is the one row kept in its service on purpose: `notifications` builds the page and the gateway writes the bytes as `text/html`, so its span is the gRPC boundary itself, and the documentation says so. A weakness that ends inside a service — a query, a file read, a command, a fetch — stays where it is.

## 7. Dependency pins

[ADR-013](decisions/ADR-013-vulnerable-pins-and-govulncheck-snapshot.md). One module pinned in one service's `go.mod`, a patched version in a sibling where the lab uses the module, a `govulncheck` snapshot with reachability, a pin never upgraded. In Go no scenario depends on a pin being vulnerable: every pin is a target for the dependency scanner alone.

## 8. What this model does not cover

As in the first lab: token rotation and revocation families, long-lived sessions, rate limits between services, key rotation, retention. The run's authority lives for one run and is never rotated.

## 9. Running the lab safely

- Run it on a machine you control, on loopback, and stop it afterwards.
- Several scenarios execute commands or expressions on that machine: `OS-001` and `OS-002` (a shell and `curl`), `DESER-002` (`expr` with methods on its environment), `DESER-003` (`text/template` with methods on its data). Treat anyone who can reach `127.0.0.1:3000` as able to run commands as the lab's user.
- Do not keep real credentials or sensitive files on a machine where untrusted people can reach the lab's ports.
- Do not deploy it, publish it on another interface, or point a scenario at a host you do not own.
