# 002c-notifications, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — Every outbound request goes through `internal/labnet`](#d-1--every-outbound-request-goes-through-internallabnet)
  - [D-2 — The webhook receiver](#d-2--the-webhook-receiver)
  - [D-3 — `OS-001` and `OS-002`](#d-3--os-001-and-os-002)
  - [D-4 — `SHARED-003` and `GRPC-008` end the process](#d-4--shared-003-and-grpc-008-end-the-process)
  - [D-5 — `CRYPTO-004`](#d-5--crypto-004)
  - [D-6 — `CRYPTO-005`](#d-6--crypto-005)
  - [D-7 — `TLS-002`](#d-7--tls-002)
  - [D-8 — `XSS-001`](#d-8--xss-001)
  - [D-9 — Pins](#d-9--pins)
  - [D-10 — Documentation reproductions](#d-10--documentation-reproductions)
  - [D-11 — The key is what is built; nothing safe is left out](#d-11--the-key-is-what-is-built-nothing-safe-is-left-out)
  - [D-12 — A switch line swaps one line, and both wirings build](#d-12--a-switch-line-swaps-one-line-and-both-wirings-build)
  - [D-13 — An adapter](#d-13--an-adapter)
  - [D-14 — One test per scenario, passing in both wirings, and the honest use is the functional suite's](#d-14--one-test-per-scenario-passing-in-both-wirings-and-the-honest-use-is-the-functional-suites)
  - [D-15 — The 17 switch lines](#d-15--the-17-switch-lines)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — Every outbound request goes through `internal/labnet`

**Decision.** the recorded dialer and resolver; the guarded client for the counterparts. `SSRF-004` is a guard of this service's own that checks one lookup and dials after another; the test's resolver answers differently on the second lookup, with no network.

**Why.** The record is how the lab proves nothing left the machine (SC13); a resolver the test controls proves `SSRF-004` without a network.

### D-2 — The webhook receiver

**Decision.** of every test is a loopback HTTP server on a free port; the fake data's `4010` URLs are rewritten to it by the test's configuration.

**Why.** A free port avoids collisions with a running lab or another builder.

### D-3 — `OS-001` and `OS-002`

**Decision.** run a `notify` helper the test builds into its temporary directory and puts first on `PATH`; markers are files in that directory. No shell, no system binary is touched.

**Why.** The command must really run to prove the injection, and must touch nothing outside the test. Rejected: a real system binary.

### D-4 — `SHARED-003` and `GRPC-008` end the process

**Decision.** The test declares the stop to `labtest`, which restarts the service (B8); every counterpart test proves the service stays up.

**Why.** A fatal error cannot be recovered in-process; the harness's restart hook (B8) lets the rest of the suite continue.

### D-5 — `CRYPTO-004`

**Decision.** this service's internal-token check compares with `==`; the test finds the comparison by its source line and measures a timing difference only as supporting evidence, never as the assertion.

**Why.** Timing measurements are noisy on a shared machine; the source line is deterministic.

### D-6 — `CRYPTO-005`

**Decision.** AES-GCM with a nonce derived from the user's id; two sealed secrets with one nonce, their XOR recovered. The counterpart draws a random nonce.

**Why.** A nonce derived from the id repeats by construction, which is the flaw; a random nonce is the counterpart.

### D-7 — `TLS-002`

**Decision.** the authority, key and certificate under `notifications/deploy/` are fake and made for the lab; the service uses them only when the launcher's material is missing, which the test arranges.

**Why.** The committed material is the flaw; it must be fake and used only as a fallback so a normal run never depends on it.

### D-8 — `XSS-001`

**Decision.** builds the announcement page's bytes here; the gateway writes them (the one HTTP-response row kept in a service, [ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)).

**Why.** The one HTTP-response row kept in a service ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)); naming it keeps the gateway's rule honest.

### D-9 — Pins

**Decision.** `expr-lang/expr` at the version Step 4 confirms (O1); `x/net` below 0.33.0 if Step 4 places it here.

**Why.** The advisory number is unconfirmed (O1); `DESER-002` does not depend on the version.

### D-10 — Documentation reproductions

**Decision.** as `accounts`' decision 11.

**Why.** As `accounts`.

### D-11 — The key is what is built; nothing safe is left out

**Decision.** Step 2c builds `VCX-go-key`: every operation of the service specification, each vulnerable operation with its switch line, each file that exists only for the key marked as such. `VCX-go` is produced from the key, later and by a tool that removes five things and nothing else; nothing is written twice and nothing is left out here.

**Why.** The owner decided the split on 2026-12-06. What `VCX-go` loses had two readings; the owner answered the same day, and what goes beyond the owner's words is the lead's default, awaiting the owner's yes. A safe operation is the counterpart of a weakness and a feature of the shared UI at once — `previewWebhook`, `rotateWebhookSecret`, `alerts` — so building the weak application without its counterparts would break the UI and end API parity with VCX-nestjs. Rejected: building the two repositories apart, which would let them drift.

### D-12 — A switch line swaps one line, and both wirings build

**Decision.** Each row's switch line is one comment line in the form [`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md) fixes (its D-6): the prefix `//switch`, the row's ID, a colon, one statement. It stands directly under the live line it swaps with, in the function the [map's Switch column](../../project/port-map/notifications.md#2-rows) names; the line above it is never blank or a comment; a line inside a call's argument list may be one of the two, and a line inside a composite literal or an import block may not ([`000a-two-repositories`, D-6](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form)). Illustrative:

```go
	page, err := pages.Text(announcement) // XSS-001 / CWE-79: text/template builds the page
	//switch XSS-001: page, err := pages.HTML(announcement)
```

Swapped, the statement does one of two things: it returns the counterpart's reply, and every name the lines below it use is declared above the live line; or it declares the same names as the live line, and the lines below are the same in both wirings. The switch line lands in the same commit as its scenario — its marker, its test, its documentation and its catalogue entry — with its adapter where the row has one. As committed, nothing is imported for the statement alone: a statement that needs another package calls an adapter of the file's own package (D-13). Swapped, nothing the live line alone used is left unused: where the live line is the only use of an import, the statement keeps that name alive, as `_ = <name>;` before what follows, and that line is live only in the copy.

**Why.** The harness comments one line and uncomments one line, and nothing else: a name only the commented line declared, or an import only it used, fails the copy's build. Rejected: a switch line that replaces a block, which a student could not swap by hand and the harness could not find.

### D-13 — An adapter

**Decision.** The swapped line calls the counterpart directly where the request and the reply are the same, or are made the same by the builder's proto: a twin RPC may reuse its counterpart's request and reply messages, which is preferred (`OS-002`, `CRYPTO-005`, `RES-005`, `SHARED-003`). Where the API gives the twin and the counterpart different requests or replies, the switch line goes through an adapter: a short function in a file of its own, named for its operation (`test_webhook_switch.go`), a key-only file. It builds the counterpart's request from the twin's and the twin's reply from the counterpart's, and does nothing more: it composes the counterpart and holds no logic of its own. Direct or through an adapter is one rule, the line calling the counterpart either way ([`000a-two-repositories`, D-3](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-3--what-the-swapped-line-does)). As committed its only caller is a comment, and a `//lint:ignore` stands over a sink line only, so each adapter has a test of its own beside it — `test_webhook_switch_test.go`, key-only too — which is its use: the row's payload through the adapter answers the counterpart's refusal, and the honest request answers the twin's reply message. A switch line names no package its file does not already import for live code; where it would — a setting's line may, for `crypto/subtle`, `internal/labtls` or `internal/rpcauth` — the call goes through the row's adapter in the same package, which carries the import.

**Why.** The gateway, the schema and the route's reply stay as they are: only the inside of the operation changes. An adapter stands only where the API itself makes the two differ: `send` answers the announcement and its deliveries where `broadcastAnnouncement` answers the announcement (`OS-001`, `DESER-003`); `fetch` answers what was fetched where `import-url` answers the alerts imported (`SSRF-003`); `testWebhook` and `alertsOf` answer a delivery where their counterparts answer the user's settings (`SSRF-001`, `ACCESS-006`). Where the API gives the two one input and one reply, the proto gives them one request and one reply message, and the call is direct. Rejected also: silencing the linter on the adapter's line, which is no sink line; the test is the use, and it proves the adapter before the swapped copy does.

### D-14 — One test per scenario, passing in both wirings, and the honest use is the functional suite's

**Decision.** Each row's test (`Test<ID>`) is one test, and it passes in both wirings. It sends the same request to the weak operation's own route and asserts by the constant `Swapped` of `internal/labtest` — false without the build tag `swapped`, true with it: as committed, the exploit, what was gained; swapped, the refusal at that route and the honest use. The counterpart's own route is tested in both wirings, with the identical payload. The honest use of each of the 11 vulnerable operations is in `functional_test.go`, which is not key-only: `testWebhook` and `pingWebhook` deliver to a URL the check allows; `POST /alerts/fetch` and `fetchAlertFeed` answer the alerts of a feed at an allowed address; `POST /admin/announcements/send` sends a plain title and body once and answers an `Announcement`; `createSmartAlert` then `evaluateAlerts` cross a smart alert on the price alone and deliver; `GET /announcements/:id.html` answers a plain announcement's page bytes; `createLabeledAlert` answers an `Alert` that carries a label without a newline and a symbol with a `-`; `alertsOf` with the caller's own id answers the caller's alerts and webhook URL; `setWebhookSecret` sets the secret, and a delivery signed with it is verified; `POST /alerts/import.gz` imports a small archive. Each answers the same reply message as committed and once swapped. By the owner's decision of 2026-12-06 nothing in `functional_test.go` says which operations are weak: it sends only safe inputs, tests the honest use of every operation, weak and safe, in one style, beside every safe RPC, and asserts only what holds in both wirings ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). By the lead's default reading of that decision, awaiting the owner's yes, it asserts no refusal: every test that asserts a refusal is key-only, whoever's operation it is, so `authz_test.go` is key-only and begins with the marker.

**Why.** The whole suite passes in both wirings ([AC11d](03-criteria-and-tests.md)): the copy is built and tested with the tag, no harness reads a test's name or its parts, and no test is expected to fail. The honest use lives outside the key-only files because it reveals nothing — `000a-two-repositories` keeps a test of honest use in the published tree — and `VCX-go` needs it as much as the key.

### D-15 — The 17 switch lines

Where each line stands, under which live line, what it does swapped, its adapter, what the operation answers swapped, and the reading taken where two were open. The proof of each row in both wirings is the [map's §2a](../../project/port-map/notifications.md#2a-switch-lines); the payloads are [§6.1](03-criteria-and-tests.md#61-scenario-matrix-17)'s, as they were. In the table, `api/` is `notifications/internal/api/` and `server/` is `notifications/internal/server/`.

| ID | The switch line stands in | Directly under the live line that | Swapped, the line | Its adapter, a key-only file | Swapped, the operation answers | Reading taken, and why |
| --- | --- | --- | --- | --- | --- | --- |
| SSRF-001 | `api/test_webhook.go` · `(*Server).TestWebhook` | sends the first attempt through `(*Client).Post` | declares the same delivery and error | `test_webhook_switch.go` · `testWebhookRegistered`, which calls `(*Server).RegisterWebhook` | `RegisterWebhook`'s refusal of that URL, naming its rule; no dial | `RegisterWebhook` over `SetWebhookUrl`: it checks the URL when it is used, as the twin makes its request |
| SSRF-003 | `api/fetch_alerts.go` · `(*Server).FetchAlerts` | calls `http.Get` | returns the counterpart's reply | `fetch_alerts_switch.go` · `fetchAlertsImported`, which calls `(*Server).ImportAlertsFromUrl` | `ImportAlertsFromUrl`'s refusal, from the guarded dialer; no dial | An adapter: the API gives the two routes different replies, what was fetched and the alerts imported (D-13) |
| OS-001 | `api/send_announcement.go` · `(*Server).SendAnnouncement` | builds the shell command | returns the counterpart's reply | `send_announcement_switch.go` · `sendAsBroadcast`, which calls `(*Server).BroadcastAnnouncement` | `BroadcastAnnouncement`'s `Announcement`: the title one argument of `notify`, `<tmp>/os-001` not written | The second sink line of the handler: with both lines swapped it stands after a return |
| OS-002 | `api/ping_webhook.go` · `(*Server).PingWebhook` | runs `exec.Command("curl", url)` | returns `(*Server).PreviewWebhook` | none: the same request and the same reply | `PreviewWebhook`'s refusal of the URL; the file untouched | — |
| DESER-002 | `api/evaluate_alerts.go` · `(*Server).EvaluateAlerts` | runs the stored expression through `rules.Run` | declares the same result, from `rules.RunOnPrice` | none: the same result | an error: the expression has nothing to call; no delivery forged | `EvaluateAlerts` over `CreateSmartAlert`: the swap is one line where the expression runs, leaves the safe operation whole, and needs no parser to turn an expression into a rule |
| DESER-003 | `api/send_announcement.go` · `(*Server).SendAnnouncement` | runs `text/template` | returns the counterpart's reply | `send_announcement_switch.go` · `sendAsBroadcast` | `BroadcastAnnouncement`'s `Announcement`: the body sent and stored as written, nothing reached | The first sink line of the handler: the one that returns |
| XSS-001 | `api/announcement_html.go` · `(*Server).AnnouncementHtml` | calls `pages.Text` | declares the same page bytes, from `pages.HTML` | none: the same bytes and error | the page bytes escaped by `html/template`, and answered with the CSP of the page's own route | A pair at each of the row's two sites: this one, in the service, where the bytes are built; the second in the gateway, under `announcementHTML`'s line that writes them as `text/html`, which [`002d`](../002d-gateway/02-decisions-and-rules.md#d-15--the-switch-lines-of-the-26-rows) writes. The row is kept here ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)). Below |
| INJECT-002 | `api/create_labeled_alert.go` · `(*Server).CreateLabeledAlert` | calls `log.Printf` | returns the counterpart's reply | `create_labeled_alert_switch.go` · `createAlertFromLabeled`, which calls `(*Server).CreateAlert` | `CreateAlert`'s `Alert`: one `slog` record, no forged line | — |
| ACCESS-006 | `api/alerts_of.go` · `(*Server).AlertsOf` | reads by `userId` with no check | returns the counterpart's reply | `alerts_of_switch.go` · `myAlertsAsOf`, which calls `(*Server).MyAlerts` | `MyAlerts` for the caller: Alice's own alerts and webhook URL, none of Bob's | The counterpart answers the caller's own and gives no error: refused here means none of Bob's |
| SHARED-003 | `api/test_webhook.go` · `(*Server).TestWebhook` | starts the three retries on the package-level map | declares the same delivery and error, from `(*Server).PreviewWebhook` | none: the same request and the same reply | `PreviewWebhook`'s `Delivery`; the process stays up | `PreviewWebhook` over `(*Counter).Add`: the counter is the sink's helper, not an entry |
| CRYPTO-004 | `server/token.go` · `internalToken` | compares the token with `==` | declares the same comparison, in constant time | none where `token.go` imports `crypto/subtle` for live code; else `internal_token_switch.go`; the comparison is `InternalToken`'s | the token compared in constant time; every RPC answered as before | The sink's own line, not the wiring in `New`: the comparison is the flaw, and a line that swaps it is seen where the flaw is |
| CRYPTO-005 | `api/set_webhook_secret.go` · `(*Server).SetWebhookSecret` | seals with the nonce of zeros | returns `(*Server).RotateWebhookSecret` | none: the same request and the same reply | `RotateWebhookSecret`'s `UserSettings`: a random nonce each, the XOR not the secrets' | — |
| SSRF-004 | `api/fetch_alert_feed.go` · `(*Server).FetchAlertFeed` | calls `delivery.Fetch` | declares the same alerts and error | `fetch_alert_feed_switch.go` · `fetchAlertFeedGuarded`: the guarded client of `internal/labnet`, whose `Control` is `control` | the guarded client's refusal of the address dialed, after one lookup | Not `(*Server).PreviewWebhook`: it answers a delivery, not a feed |
| RES-005 | `api/import_alerts_gzip.go` · `(*Server).ImportAlertsGzip` | calls `io.ReadAll` | returns `(*Server).ImportAlertsGzipLimited` | none: the same request and the same reply | `ImportAlertsGzipLimited`'s refusal naming the limit: the read stopped there | — |
| GRPC-001 | `server/server.go` · `New` | registers reflection | registers nothing: its statement only keeps `reflection` alive | none | `ServerReflectionInfo` answers `Unimplemented` | The hardened value is an absence: the one line of the 17 that calls no counterpart |
| GRPC-008 | `server/server.go` · `New` | builds the interceptor chain | declares the same chain, `Recover` first | none where `server.go` imports `internal/rpcauth` for live code; else `chain_switch.go` | an error from `Recover`; the process stays up | `New` over the handler's `strings.Split` line: a `GRPC` counterpart is an interceptor (invariant 9), and the chain is wired on one line |
| TLS-002 | `server/keys.go` · `loadKeys` | falls back to `notifications/deploy/` | declares the same material and error, from `FromLauncher` | none where `keys.go` imports `internal/labtls` for live code; else `keys_switch.go` | `FromLauncher`'s refusal: the service does not start | The fallback line, not a line of `New`: the map places `loadKeys` in package `server`, and the hardened loader is the counterpart the cell names |

**`GQL-007`'s second site has its pair here.** The row is the `accounts` page's, catalogued once there (A4), and its Sink cell names two sites: the empty `gatewayOnly` list of `accounts` and this service's own. In `server/server.go`, under the line that sets the list empty, the switch line lists `UserAlerts`, `UserSettings` and `Lab/Health` as gateway-only: the hardened value of `trading`'s `gatewayOnly`, for `rpcauth.InternalToken` to ask the run's token. So `New` carries two pairs and `gatewayOnly` a third, and the swapped copy of this service serves its gateway-only RPCs as `trading` does. The builder of this service writes the line, the file being its module's; the row's test and write-up are counted on the `accounts` page, one end-to-end test covering both sites ([000a-two-repositories, D-2](../../specifications/000a-two-repositories/02-decisions-and-rules.md#d-2--where-a-switch-line-is): a pair at each site).

**`XSS-001`'s second site has its pair in the gateway.** The row is this page's, and its Sink cell names two sites: this service's building of the page bytes with `text/template`, and the gateway's writing of them as `text/html`. This deliverable writes the first pair, under `AnnouncementHtml`'s call to `pages.Text`. The second stands in `gateway/rest/announcement_html.go`, under the line that writes the bytes as `text/html`; swapped, that line writes them as `announcementPage` writes its own, with the CSP that counterpart adds. The builder of the gateway writes it, the file being that module's ([`002d`, D-15](../002d-gateway/02-decisions-and-rules.md#d-15--the-switch-lines-of-the-26-rows)). The row's one test, `xss_test.go`, covers both sites: swapped, the bytes hold the payload escaped and the route answers that CSP.

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. The builder writes the switch lines of its own 17 rows, and the line of `GQL-007`'s second site, in the form [`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md) fixes, and the marker on each key-only file it writes; a `//lint:ignore` stands over a sink line only. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2c-notifications`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `notifications/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd notifications
GOWORK=off go test ./...
GOWORK=off go test -tags integration -race ./test/...
GOWORK=off go vet ./...
gofmt -l .
# staticcheck, buf, audit: through the root module's tools, as AGENTS.md lists them
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the proto (pushed at once, for the gateway builder), the store and fake data, each safe operation group, **each scenario (one scenario, one commit: its switch line under its live line, its adapter, its test)**, each documentation module — and every file that exists only for the key begins with the marker from its first commit. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the RPCs of the service specification §4–§5; the delivery signature `X-VCX-Signature`; the fake data.
- The two repositories: the switch lines, the adapters and the key-only files of §4 (D-11 to D-15), in the form `000a-two-repositories` fixes.
- Conventions in §1.d.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Run Log

Maintain the run log at `.zazz/ephemeral/002c-notifications-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002c-notifications-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `notifications` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

All implementation happens in the single active worktree named above. The Lead Agent is a designated Contributor Agent and coordinates execution against the current specification. If it delegates work, it remains responsible for file-conflict serialization, integration, evidence quality, run-log updates, and PR-ready output. Contributor Agents may perform only the delegated phases or tasks below and must return concise evidence and changed-file summaries to the Lead Agent before integration.

Order work so overlapping file ownership is serialized. When two tasks may touch the same file, the Lead Agent sequences them and reconciles the diff before continuing.

| Phase / task | Responsible agent | Allowed scope | Required evidence |
| --- | --- | --- | --- |
| All phases | Lead Agent (the builder) | §3 | AC1–ACn, each exit code |
| Shared files, catalogue merge | Step 2 coordinator (the lead) | everything shared | merged catalogue; answers to halts |
| Review | Verifier Agents | read only | PASS/FAIL per AC and per axis |

### Independent QA / Verification Agents

Use two fresh-context `service-reviewer` agents ([`.zcode/agents/service-reviewer.md`](../../../.zcode/agents/service-reviewer.md)), one per axis of the `pr-review` skill: **Standards** (AGENTS.md and the §1.d conventions) and **Spec** (this specification and the service specification). Each reads only the specification, the run log, the evidence and the focused code scope; neither modifies code; each returns PASS/FAIL findings with the file and line behind each. A fresh verifier sub-agent also runs §12's per-AC check.

### Halt Conditions

The Lead Agent or assigned Contributor Agent must stop and surface to the Deliverable Owner if any of these occur:

1. Any Open Question in §10 is unresolved before code change.
2. Same automated test fails 3 iterations in a row.
3. `gofmt`, `go vet` or `staticcheck` fails for a reason not addressable by the obvious fix in 2 iterations.
4. Scope verification shows a file outside §3.
5. Implementation surfaces a need to modify outside the strict scope.
6. A convention of §1.d conflicts with this specification.
7. Reference data or a required local engine is unavailable (an engine download fails its digest, VCX-nestjs cannot be read).
8. A needed deviation changes scope, public contract, ACs, approved review topology, or an invariant.
9. A shared file blocks a scenario (ask the lead; do not edit it).
10. A row cannot be built where the port map places it.
11. A count of the service specification §8 cannot hold.
12. A row's swap cannot be one line under the live one, or one of the two lines is not complete on its own.
13. A counterpart cannot serve the route through a short adapter, and the swap would need a key-only copy of the operation that changes more than one line ([D-13](#d-13--an-adapter)).
14. A swap leaves the copy not building for a reason D-12's two rules do not cover: a name the live line alone used, which the statement can neither declare nor keep alive.
15. A file this deliverable needs would exist only for the key and could carry no marker, outside the paths [`000a-two-repositories`](../../specifications/000a-two-repositories/02-decisions-and-rules.md) drops by path (its D-15). The scenario requests are Step 3's, in a collection of their own.
