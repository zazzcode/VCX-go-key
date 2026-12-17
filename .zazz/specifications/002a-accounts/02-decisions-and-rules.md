# 002a-accounts, part 2 — decisions and rules

*Sections 4 and 5 of the specification's [index](README.md).*

**A dated note, 2026-12-16: since [001a-the-switch](../001a-the-switch/README.md).** A switch line is now the one line of a process's start, and a row's swap is its safe path in a key-only file ([001a-the-switch, D-5](../001a-the-switch/02-decisions-and-rules.md#d-5--the-scale-of-a-safe-path-the-operation-or-the-helper-that-holds-the-weak-line)): where this part describes a commented line, a pair or a swap, it has the form before that record. This specification is revised whole as the first commit of its own branch.

## Contents

- [4. Decisions](#4-decisions)
  - [D-1 — `AUTH-001`'s key pair](#d-1--auth-001s-key-pair)
  - [D-2 — `CRYPTO-003`'s secret](#d-2--crypto-003s-secret)
  - [D-3 — Session revocation](#d-3--session-revocation)
  - [D-4 — Seeded password hashes](#d-4--seeded-password-hashes)
  - [D-5 — `DESER-001`](#d-5--deser-001)
  - [D-6 — `SHARED-002`'s observation](#d-6--shared-002s-observation)
  - [D-7 — `TLS-003`'s cleartext listener](#d-7--tls-003s-cleartext-listener)
  - [D-8 — `ACCESS-005`'s `Me`](#d-8--access-005s-me)
  - [D-9 — Pins](#d-9--pins)
  - [D-10 — `SSRF-002`'s observer](#d-10--ssrf-002s-observer)
  - [D-11 — Documentation reproductions](#d-11--documentation-reproductions)
  - [D-12 — `AUTH-001`'s counterparts](#d-12--auth-001s-counterparts)
  - [D-13 — The switch line of each row](#d-13--the-switch-line-of-each-row)
- [5. Agent Implementation Rules](#5-agent-implementation-rules)
  - [Team Integration](#team-integration)
  - [Command Working Directory](#command-working-directory)
  - [Commit And Push](#commit-and-push)
  - [Scope Verification](#scope-verification)
  - [Autonomy Boundaries](#autonomy-boundaries)
  - [Switch Lines And Key-Only Files](#switch-lines-and-key-only-files)
  - [Run Log](#run-log)
  - [Execution Tracking](#execution-tracking)
  - [Lead Agent / Contributor Agent Coordination](#lead-agent--contributor-agent-coordination)
  - [Independent QA / Verification Agents](#independent-qa--verification-agents)
  - [Halt Conditions](#halt-conditions)

## 4. Decisions

Each decision answers "why this over the obvious alternative?"

### D-1 — `AUTH-001`'s key pair

**Decision.** is made by the service at start (RSA 2048, fake, per run) and published by `PublicKey` (`GET /api/v1/auth/public-key`). Nothing persisted.

**Why.** A key made per run keeps runs apart and persists nothing; publishing the public key is the precondition the exploit needs. Rejected: a committed key pair, which would be a second, unplanned flaw.

### D-2 — `CRYPTO-003`'s secret

**Decision.** is a `const` in the legacy guard's source, used when `VCX_LEGACY_JWT_SECRET` is unset; the launcher never sets it. Counterparts verify with the run's `JWT_SECRET` through `rpcauth`.

**Why.** The flaw is the fallback, so the run must exercise it; setting the variable would hide it. Rejected: a secret read from a file, which is a different weakness.

### D-3 — Session revocation

**Decision.** The `Identity` interceptor asks this service's session store; a `sid` with no record is allowed (tokens minted by tests and the collection), a revoked one refused. The scoped claim: a revoked session's token no longer works.

**Why.** Tests and the collection mint tokens without creating sessions; refusing them would break every request. The claim stays scoped to revoked sessions, as in VCX-nestjs.

### D-4 — Seeded password hashes

**Decision.** are scrypt with a salt fixed per user from `labdata`, so every run seeds identical records; runtime hashes use a random salt. `CRYPTO-001`'s twin is SHA-1, unsalted.

**Why.** Identical seeds make every run and every reset reproducible (NFR-4). Rejected: random salts at seed time, which change the hashes on every run.

### D-5 — `DESER-001`

**Decision.** decodes an unsigned gob value from the `vcx_resume` cookie into the session type and believes its `Role`; the write-up says gob runs no code and what is gained is a forged identity (ambiguities note, C1).

**Why.** Go's gob runs no code, so the honest Go form of the flaw is a forged identity (ambiguities note, C1). Rejected: a hook that runs a command, which gob does not have.

### D-6 — `SHARED-002`'s observation

**Decision.** needs a fresh process: the test asks `labtest` for a service of its own, sets `{"admin": true}` as one user and reads it as another. `Lab.Reset` reseeds the store and leaves the package-level map as it is, which the write-up says.

**Why.** The polluted map is process state that every later test would see; a fresh process keeps the other tests honest. Rejected: resetting the map in `Lab.Reset`, which would make reset fix the flaw.

### D-7 — `TLS-003`'s cleartext listener

**Decision.** A cleartext listener on `ACCOUNTS_PLAIN_PORT` (default `3201`) serves the same services as the TLS one with no credentials; `TLS-005`'s TLS listener accepts TLS 1.0. Both are opened here. The launcher's probe uses the cleartext listener, as [B5](../../project/notes/2026-12-03T00-00-00Z_proposal-ambiguities.md) has it: Step 3 points it there, so that as committed the health check speaks cleartext, and that is the weakness. The probe is the row's second site: its dial line, in `tools/start`, carries the row's second pair, swapped for a dial of the TLS listener with the `launcher` certificate, so that the swapped lab is found ready. That pair is the lead's, written in Step 3 — the lead's default, awaiting the owner's yes — and not this builder's, who writes the listener's pair alone ([003-integration](../003-integration/02-decisions-and-rules.md#d-6--the-launchers-probe-is-tls-003s-second-site), D-6; [000a-two-repositories](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy), D-7).

**Why.** The scenario needs a listener with no credentials; serving the same services makes it the same API. The owner's row says what the listener is for, the launcher's health check, and what its counterpart is: one listener, the health check speaking TLS. Both pairs swapped give exactly that — the listener is never opened, and the probe dials the TLS listener — for a readiness signal may rest on a weakness only when its pair is swapped with it.

### D-8 — `ACCESS-005`'s `Me`

**Decision.** believes `x-user-id` from incoming metadata; it is reached from the edge only through the gateway's `restCall` (`GET /api/v1/me/summary`). The integration test sends the metadata directly with the `gateway` certificate.

**Why.** Without a route to it, `ACCESS-005` would exist only for a gRPC client; the Go-only route through `restCall` makes it reachable from the edge (A13).

### D-9 — Pins

**Decision.** (service specification §8): `github.com/golang-jwt/jwt/v4` for the legacy guard, `jwt/v5` below 5.2.2, `mongo-driver/v2` below 2.4.2, each installed with the first operation that imports it; confirmed with `GOWORK=off go list -m` (B7). `regexp2` at a current version.

**Why.** Each pin is a target for the dependency scanner; installing it with the first importer gives the reachability column a real `called` or `imported`. `go list -m` proves minimum version selection kept it (B7).

### D-10 — `SSRF-002`'s observer

**Decision.** is an HTTP stub the test starts on loopback; the guarded client's allowlist comes from `AVATAR_ALLOWED_ORIGINS`, and a test starts the service with the stub allowed to prove the counterpart fetches (VCX-nestjs's 002a change log, 8).

**Why.** A loopback stub proves the request without a network; starting the service with the stub allowed proves the counterpart can fetch at all, which VCX-nestjs learned it had to (its 002a change log, 8).

### D-11 — Documentation reproductions

**Decision.** use `go tool grpcurl` against the service with the run's `gateway` certificate written by the harness for the builder, and are recorded in the run log; the curl reproduction through the gateway is written now and run in Step 3.

**Why.** In Step 2 the gateway is built in parallel, so a curl reproduction cannot run yet; `grpcurl` with a harness certificate can. Step 3 runs the curl form.

### D-12 — `AUTH-001`'s counterparts

**Decision.** pin the method of the key each holds (ambiguities note, A16): `me` verifies HS256 with the run's secret through `rpcauth`; `sessionInfo` verifies with the published RSA key and `WithValidMethods([]string{"RS256"})`. Both refuse the forged token, each for its own reason, which the test names.

**Why.** The proposal's RS256 pin on `me` would refuse every real (HS256) session token (A16); pinning the method of the key held keeps both counterparts honest.

### D-13 — The switch line of each row

**Decision.** With each scenario, in the same commit as its marker, its test, its documentation module and its catalogue entry, the builder writes the row's **switch line** and the marker on each key-only file. The switch line is one commented-out line, in the form [`000a-two-repositories`, D-6](../000a-two-repositories/02-decisions-and-rules.md#d-6--the-switch-lines-exact-form) fixes, directly under the live line it swaps with, in the function the row's Switch cell of [the map page](../../project/port-map/accounts.md#2-rows) names: one physical line of live code, and a swap that keeps the function valid Go. As committed the weak operation is live and only that line is a comment: nothing safe is commented out. Swapped by the harness in a copy of the tree, never by hand, the same request is refused at the weak operation's own route ([D-7](../000a-two-repositories/02-decisions-and-rules.md#d-7--both-wirings-are-proven-and-the-harness-makes-the-swapped-copy)).

**Where the line stands.** For a row sunk in a helper that the row says a handler calls, the handler's last statement, which calls for that work. For a setting, and for `CRYPTO-003`, which is sunk in the function that decides a secret, the wiring line or the sink's own weak line, whichever the row's Sink or Counterparts cell names. For every other row, the statement of the handler that carries its marker: its last statement, which calls for the weak work, or where the table says so the one statement of its own before it (`AUTH-003`, `RE-001`, `MONGO-002`, `FS-003`, and `INFO-001`'s in `QuickSignIn`). Three functions carry two rows — `QuickSignIn`, `FindUsers`, `UploadDocumentLegacy` — and have two live lines each, for a switch line's live line is the line right above it: each line swaps its own row and leaves the other as it is, and with both swapped the first return answers, which in each function is the counterpart that leaves both rows clean. A row whose Sink cell names two sites has one pair per site: `INFO-001` has two entry functions and a line in each; `GQL-007`'s second site, in `notifications`, is that service's. `TLS-003`'s second site is the launcher's dial line, in `tools/start`, which is Step 3's to write and not this builder's: its Sink cell, its Switch cell and its Note name it ([D-7](#d-7--tls-003s-cleartext-listener)).

**What the statement calls: one rule.** The swapped line calls the row's protected counterpart. Outright where the two RPCs' messages are the same — and the builder's proto makes them the same wherever the API gives the two one input and one reply: `QuickSignIn`, `IssueToken` and `SignIn`; `SignOutLegacy` and `SignOut`; `CheckAccount` and `RequestPasswordReset`; `Refresh` and `Resume`; `Me` and `CurrentUser`; `FindUsersByName`, `UsersAll` and `ListUsers`; `UpdateDisplayName` and `UpdateProfile`; `UpdateNotificationSettings` and `ImportSettings`; `DocumentFile` and `DocumentByName`; `UploadDocumentLegacy` and `UploadDocument`, and `UploadDocumentChecked`; `ImportAvatar` and `FetchAvatar`. Otherwise through a short **adapter**: a key-only file beside the entry function, named for its operation (`<operation>_switch.go`), holding one exported function, `<Operation>As<Counterpart>`, which builds the counterpart's request from the operation's and the operation's reply from the counterpart's. An adapter composes existing safe operations and holds no logic of its own: a value the counterpart has no field for is dropped, not interpreted. For a setting the statement applies the hardened value.

**Where the counterpart cannot serve the route.** `CRYPTO-001` and `CRYPTO-002`: the counterpart is the administrator's and the route is public, so from that route it would refuse everybody and the honest use would no longer answer. The swapped line there calls a key-only function that is the weak operation's own code with its weak line replaced by the counterpart's technique; the row's Note on the map page says so and names the line. An adapter and such a function are exported because as committed only a comment calls them, and a `//lint:ignore` stands over a sink line alone.

**Key-only files.** The files that hold a scenario's exploit tests are key-only — the scenario test files and the helpers only they use — and so are the adapters, the two stand-in functions and the documentation modules; the honest use of a weak operation is the functional suite's and stays. Each begins with the marker as its first line ([`000a-two-repositories`, D-5](../000a-two-repositories/02-decisions-and-rules.md#d-5--a-file-that-exists-only-for-the-key-begins-with-the-marker)). By the owner's decision of 2026-12-06 nothing in `functional_test.go` says which operations are weak: it sends only safe inputs, tests the honest use of every operation, weak and safe, in one style, beside every safe RPC, and asserts only what holds in both wirings ([`000a-two-repositories`, D-20](../000a-two-repositories/02-decisions-and-rules.md#d-20--the-tests-of-vcx-go-send-only-safe-inputs)). By the lead's default reading of that decision, awaiting the owner's yes, it asserts no refusal: every test that asserts a refusal is key-only, whoever's operation it is, so `authz_test.go` is key-only and begins with the marker.

**Both wirings build.** The copy compiles with a line swapped alone and with the other line of its function. A swapped line that returns stands only where every name the lines below it use is declared above its live line, and otherwise it declares the same names as the live line. Nothing before a row's live line does that row's weak work: its write, its token, its log line and its reading of the value it should not trust are in the live line's call or after it, in a function of the same file that only the twin calls. No import of the entry function's file rests on the live line alone: a swapped line uses what the file already imports, or goes through a key-only file. A line inside a call's argument list may be one of the two (`GRPC-005`); a line inside a composite literal or an import block may not.

**Per row.** An entry is in `accounts/internal/api/` and a key-only file is a file of that directory, unless the row says otherwise. The statements are illustrative in their names. *Swapped* is what the request of the row's exploit then gets at the weak operation's own route; *honest use* is what the same route then answers, which `functional_test.go` asserts in both wirings.

| ID | Switch line: file · function | The statement, made live | The key-only file, and what it does | Swapped | Honest use |
| --- | --- | --- | --- | --- | --- |
| AUTH-001 | `who_am_i.go` · `(*Server).WhoAmI` | `WhoAmIAsCurrentUser(ctx, s, req)` | `who_am_i_switch.go`: verifies the bearer token with `(*Verifier).Verify`, answers `CurrentUser`'s record of that caller, as a `UserRecord` with no password hash | `Unauthenticated` | a real token answers its own caller's record |
| AUTH-002 | `decode_token.go` · `(*Server).DecodeToken` | `DecodeTokenAsIntrospect(ctx, s, req)` | `decode_token_switch.go`: the token to `Introspect`, its answer as `DecodeToken`'s reply | `Introspect`'s refusal | a real token answers its own caller |
| AUTH-003 | `quick_sign_in.go` · `(*Server).QuickSignIn`, under the line that issues the token | `payload, err := s.SignIn(ctx, req)`, the same names | none: the messages are shared | locked after five failures | the right password answers a token |
| AUTH-004 | `sign_out_legacy.go` · `(*Server).SignOutLegacy` | `return s.SignOut(ctx, …)` | none | the session is revoked, and `me` refuses the token | the call answers `true` |
| AUTH-005 | `check_account.go` · `(*Server).CheckAccount` | `return s.RequestPasswordReset(ctx, …)` | none | `true` for either address: the one answer | an existing account answers `true` |
| CRYPTO-001 | `sign_up.go` · `(*Server).SignUp` | `SignUpHashed(ctx, s, req)` | `sign_up_switch.go`: `SignUp`'s own code, its hashing line replaced by `passwords.Hash` | two scrypt hashes with two salts | a sign-up answers a token |
| CRYPTO-002 | `recover_password.go` · `(*Server).RecoverPassword` | `RecoverPasswordRandom(ctx, s, req)` | `recover_password_switch.go`: `RecoverPassword`'s own code, the line that draws the code replaced by `crypto/rand.Text()` | the technique is on the code: `crypto/rand.Text()`'s, no longer derivable | a user's own recovery answers a code that resets |
| CRYPTO-003 | `accounts/internal/tokens/legacy.go` · `(*Legacy).secret` | the run's secret, in place of the constant | `legacy_switch.go`, only if the guard holds the run's secret for no live code | `Unauthenticated` | as `AUTH-001` |
| DESER-001 | `refresh.go` · `(*Server).Refresh` | `return s.Resume(ctx, req)` | none: the messages are shared | the HMAC check refuses the cookie | a cookie `Remember` minted answers a session |
| INFO-001 | `issue_token.go` · `(*Server).IssueToken`; and `quick_sign_in.go` · `(*Server).QuickSignIn`, under its log line: one pair per site | `return s.SignIn(ctx, req)`, in each | none: the messages are shared | the password and the token are not in the log | a token is answered |
| GQL-007 | `accounts/internal/server/server.go` · `gatewayOnly`; the second site, in `notifications`, is that service's | the list of gateway-only methods, as `trading`'s | none | the run's token is asked, as `trading` asks it | the gateway's call with the token answers |
| MONGO-001 | `login.go` · `(*Server).Login` | `LoginAsSignIn(ctx, s, req)` | `login_switch.go`: the body's `email` and `password` as `SignIn`'s request when both are strings, any other value left empty | refused | an email and a password answer a token |
| MONGO-002 | `find_users.go` · `(*Server).FindUsers`, under the line that runs the filter | `return FindUsersAsSearchUsers(ctx, s, req)` | `find_users_switch.go`: the filter's `displayName` or `email` value as the query, every other key dropped | refused to a plain user | an administrator's search answers users by the allowed fields |
| MONGO-003 | `filter_users.go` · `(*Server).FilterUsers` | `FilterUsersAsSearchUsers(ctx, s, req)` | `filter_users_switch.go`: the `q` value of the raw query string as the query, every other key dropped | no bracket key is read | `q=Alice` answers alice |
| MONGO-004 | `find_users_by_name.go` · `(*Server).FindUsersByName` | `return s.ListUsers(ctx, …)`, the same `q` and `limit` | none | a literal `.*` matches none | an administrator's call with `Alice` answers alice |
| MONGO-005 | `find_users.go` · `(*Server).FindUsers`, under its last statement | `return FindUsersAsListUsers(ctx, s, req)` | `find_users_switch.go`: `sortBy` as the order where it names one of `ListUsers`'s values, `fields` dropped | no hash is answered | an administrator's call answers users |
| MONGO-006 | `update_preferences_all.go` · `(*Server).UpdatePreferencesAll` | `UpdatePreferencesAllAsUpdatePreferences(ctx, s, req)` | `update_preferences_all_switch.go`: each typed field from the value of the same name, every other key dropped | the role is not written | `{"theme":"light"}` answers the user with the theme |
| ACCESS-001 | `user_preferences.go` · `(*Server).UserPreferences` | `UserPreferencesAsCurrentUser(ctx, s, req)` | `user_preferences_switch.go`: `CurrentUser`'s `preferences` as the reply's JSON | the caller's own, and none of `u-bob`'s | alice asking for `u-alice` answers hers |
| ACCESS-003 | `create_user_account.go` · `(*Server).CreateUserAccount` | `return s.CreateUser(ctx, …)`: the three shared fields, no `role` | none | `PermissionDenied` | an administrator creates a user account |
| ACCESS-004 | `patch_profile.go` · `(*Server).PatchProfile` | `PatchProfileAsReplaceProfile(ctx, s, req)` | `patch_profile_switch.go`: the body decoded by `ReplaceProfile`'s rule, two fields and an unknown one refused | the unknown field is refused | `{"displayName":"Alice"}` answers the profile |
| ACCESS-005 | `me.go` · `(*Server).Me` | `return s.CurrentUser(ctx, …)` | none | alice's own summary | alice's `Me` answers alice |
| RES-001 | `users_all.go` · `(*Server).UsersAll` | `return s.ListUsers(ctx, …)`, the same limit | none | the cap holds | `usersAll(10)` answers ten users |
| RE-001 | `update_display_name.go` · `(*Server).UpdateDisplayName`, under the `regexp2` match | `return s.UpdateProfile(ctx, …)`, the name as its display name | none | refused in under a second | `Alice` answers the user with the name |
| SHARED-002 | `update_notification_settings.go` · `(*Server).UpdateNotificationSettings` | `return s.ImportSettings(ctx, req)` | none: the messages are shared | a clone of the defaults is merged; nothing crosses | `{"email": false}` answers her own settings |
| FS-001 | `document_file.go` · `(*Server).DocumentFile` | `return s.DocumentByName(ctx, …)`, the same name | none: the reply message is shared | `root.Open` refuses the escape | the name of alice's PDF answers its bytes |
| FS-002 | `upload_document_legacy.go` · `(*Server).UploadDocumentLegacy`, under its last statement | `return s.UploadDocument(ctx, …)`: the body and the content type, not the name | none | a generated name inside the directory | a PNG is stored and answered |
| FS-003 | the same function, under the line that stores the uploader's content type, which stands first | `return s.UploadDocumentChecked(ctx, …)` | none | the allowlist refuses the upload | a PNG is stored as `image/png` |
| SSRF-002 | `import_avatar.go` · `(*Server).ImportAvatar` | `return s.FetchAvatar(ctx, …)`, the same URL | none: the messages are shared | the guarded client refuses the origin, and no dial is made | with the stub allowed (D-10), the avatar is fetched |
| GRPC-005 | `accounts/internal/server/server.go` · `New`, under the option's own line | `grpc.MaxRecvMsgSize(4 << 20)`: grpc-go's default, as `trading`'s and `notifications`' `New` hold it | none | refused at 4 MiB | a small upload is accepted |
| TLS-003 | `accounts/internal/server/listen.go` · `ListenPlain`, under the line that opens the cleartext socket; the row's second site is the launcher's dial line in `tools/start`, which is Step 3's ([D-7](#d-7--tls-003s-cleartext-listener)) | returns at once: one listener, as `trading`'s `Listen` | none | nothing listens on `3201`; its second pair swapped too, the launcher's probe dials the TLS listener | the TLS listener answers as before |
| TLS-005 | `accounts/internal/server/listen.go` · `tlsConfig`, under the statement that sets `MinVersion` | `tls.VersionTLS13`: the value `labtls.ServerConfig` holds | none | the TLS 1.0 handshake is refused | a TLS 1.3 handshake is answered |

**Why.** One line under one line is the least a tool can remove and the least a student can swap, and it leaves the counterpart the only safe code at the entry: nothing of it is copied into the line (`000a`, D-3). A thin handler — its validation, then one call that does the weak work — makes "nothing before the live line does the weak work" true without a reader's judgement, and it is the shape of Step 1's pattern handler. The two rows whose counterpart cannot serve their route keep that route honest with a key-only copy of their own code and one line changed; a swap to the administrator's RPC would leave a public feature answering nobody. Rejected: a switch line in the counterpart's file or at the route's registration, which hide code both repositories need or move the answer to another route (`000a`, D-2).

**Where the readings were open.** The owner answered both on 2026-12-06; what follows goes beyond the owner's words and is the lead's default, awaiting the owner's yes.

- **`CRYPTO-001` and `CRYPTO-002` call a key-only copy of their own code**, not the counterpart's RPC: `CreateUser` and `ResetPassword` are the administrator's.
- **`CRYPTO-003`'s line is in `(*Legacy).secret`, not in `WhoAmI`.** The row's Sink cell names the function that decides the secret, and `WhoAmI` carries `AUTH-001`'s line. The statement returns the run's secret, which `Load` refused to start without, in place of the constant: from what the guard already holds, or else through `legacy_switch.go`.
- **`ACCESS-001` swaps to `CurrentUser`, not to `GetUser`.** `me` is first in the cell, and it answers a plain user's own ID — the honest use — where `user(id)` refuses a plain user even for their own ID. Swapped, `me` answers the caller's own and none of `u-bob`'s, with no error.
- **`ACCESS-005`: `Me` asks a token**, as the route it serves is a user's, and answers for the verified caller when `x-user-id` is absent. Without both, the swapped line would find no caller and the honest use would not answer.
- **`TLS-003`'s line is in `ListenPlain`, and its statement returns at once.** The row names that function. The statement is not the empty one: the function must stay valid Go and must not serve a nil listener, and the names the lines below use are declared above the live line.
- **`GRPC-005` and `TLS-005` name a value rather than remove a line**: a swap cannot remove an option, and `grpc.MaxRecvMsgSize(4 << 20)` is what a `New` that sets none holds. `GRPC-005`'s line stands in the server's argument list, which is allowed; `tlsConfig` sets `MinVersion` by an assignment, for a line inside a `tls.Config` literal is not.
- **The marker of a row sunk in its handler is on its live line**, so that the sink stays in the function and the file the port map names.
- **Where the counterpart is the administrator's, the honest use is an administrator's call**: `FindUsers`, `FilterUsers`, `FindUsersByName`, `UsersAll`, `CreateUserAccount`. A plain user's call is refused after the swap, which is the counterpart's own rule.
- **The functional test asserts only what holds in both wirings.** `checkAccount` answers `true` for an existing account; that it answers `false` for another address is the flaw, which the scenario's test asserts as committed only.
- **An adapter drops, it does not interpret.** For `MONGO-002` the filter's `displayName` or `email` value becomes the query; a filter that has neither becomes an empty query, and `SearchUsers` answers or refuses by its own rule.
- **`UploadDocumentChecked` generates its stored name**, as `UploadDocument` does, so that `FS-003`'s line, which stands first, leaves `FS-002` clean when both are swapped.
- **The suites pass in both wirings.** A scenario's test asserts by `labtest.Swapped`, the constant `internal/labtest` holds with the build tag `swapped`: as committed the exploit, swapped the refusal and the honest use. The counterpart's own route is tested in both, and no harness reads a test's parts (§7).

---

## 5. Agent Implementation Rules

These rules apply throughout implementation. Specification-specific halt conditions add to this list.

### Team Integration

Commit and push only to `phase-2a-accounts`. Do not merge to `main`; all integration happens through human PR review: submit the PR to `main` and the owner merges it.

### Command Working Directory

Every Go command runs with `GOWORK=off` from the module it names ([ADR-001](../../architecture/decisions/ADR-001-go-modules-one-per-service.md)). For this deliverable, from `accounts/` (the forms `AGENTS.md` lists after Step 1):

```bash
cd accounts
GOWORK=off go test ./...
GOWORK=off go test -tags integration -race ./test/...
GOWORK=off go vet ./...
gofmt -l .
# staticcheck, buf, audit: through the root module's tools, as AGENTS.md lists them
```

Adjust only when `AGENTS.md` "Repository commands" names a different form; record the difference in the run log.

### Commit And Push

This repository departs from the template's default of one commit at the end, as `AGENTS.md` and the `spec-driven` skill's "Checkpoints: Committed Work Is Not Lost Work" say: an agent can be stopped at any moment, so **commit and push at every green checkpoint** — the specification's revision, the proto (pushed at once, for the gateway builder), the store and fake data, each safe operation group, **each scenario (one scenario, one commit: its marker, its switch line, its key-only file where [D-13](#d-13--the-switch-line-of-each-row) names one and its honest-use test, each key-only file beginning with the marker)**, each documentation module. A checkpoint commit builds, its tests pass, and its message (Conventional Commits, the module as scope) says what changed and why. Nothing red is pushed. The draft PR is open from the first checkpoint.

### Scope Verification

`git diff main --stat` lists exactly the paths of §3, unless the Deliverable Owner approved a contract change and the change is recorded in §13.

### Autonomy Boundaries

Hard constraints:

- Scope in §3.
- Approved review shape in §3.
- Invariants in §2.
- Public contracts / user-visible behavior: the RPCs of the service specification §4–§5, which the gateway builder builds against; the fake data of `internal/labdata`.
- Conventions in §1.d.
- The switch lines and the key-only files, as [D-13](#d-13--the-switch-line-of-each-row) and `000a-two-repositories` say: their form, their place and their marker are not the builder's to adapt.
- Acceptance criteria in §6.
- Halt conditions below.

Adaptive guidance:

- helper names, file names inside a package, test organization
- exact syntax, skeleton bodies
- internal implementation mechanics

The agent may adapt guidance when verified local evidence supports it, provided hard constraints still hold. Meaningful deviations go in the run log. Contract-changing deviations require Deliverable Owner sign-off, in-place specification updates, and a §13 change-log entry.

### Switch Lines And Key-Only Files

The builder writes the switch line of each of its 31 rows, where the row's Switch cell of [the map page](../../project/port-map/accounts.md#2a-switch-lines) says and as [D-13](#d-13--the-switch-line-of-each-row) states it, and the marker as the first line of each key-only file it writes. Both land with the scenario, in the same commit. For the form it copies the pattern switch line of Step 1, in `CurrentUser`. It writes no `//lint:ignore` that does not stand over a sink line. It swaps no line by hand: the swapped copy is the harness's, built and tested with the build tag `swapped`. In a file the publication keeps it writes a scenario ID in a switch line or a sink marker only.

### Run Log

Maintain the run log at `.zazz/ephemeral/002a-accounts-run-log.md`. Append entries after OQ resolutions, phase completions, every commit and push, every check with its exit code, deviations, manual evidence, QA findings, rework references, and load-bearing issues. The time of a line comes from `date`, in the same command as the append.

### Execution Tracking

Use the local run log only as the execution tracking system for this specification.

- **Authoritative record:** `.zazz/ephemeral/002a-accounts-run-log.md` and the pull request.
- **Required updates:** a line per checkpoint; the PR body's evidence section updated as ACs are met.
- **Companion skill:** N/A — no tracker. `spec-driven` for the lifecycle, `pr-builder` for the PR body.
- **Fallback:** N/A.

### Lead Agent / Contributor Agent Coordination

Implementation uses Lead Agent (the `accounts` builder, `.zcode/agents/service-builder.md`) working alone; the Step 2 coordinator owns shared files.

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
10. A row cannot be built where the port map places it, or its switch line where the map page's Switch cell says.
11. A count of the service specification §8 cannot hold.
12. A switch line would be a third copy of an operation's logic — other than the two stand-in functions [D-13](#d-13--the-switch-line-of-each-row) names, which replace one line — or an adapter would have to interpret a value to build the counterpart's request.
13. A switch line could stand only where the swap does not keep the function valid Go: with the line alone, with the other line of its function, or on a line inside a composite literal or an import block.
14. A key-only file that can carry no marker would have to be created outside the paths [`000a-two-repositories`, D-15](../000a-two-repositories/02-decisions-and-rules.md#d-15--which-files-exist-only-for-the-key) drops whole.
15. The constant `Swapped` of `internal/labtest`, or the harness's function that makes the swapped copy, is not on `main` when Phase 4 begins.
