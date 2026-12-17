# `accounts` — service specification

**Module:** `github.com/zazzcode/VCX-go/accounts` · **Listener:** gRPC over mTLS, `127.0.0.1:3101` · **Store:** MongoDB, database `vcx_accounts`
**Proto:** `proto/accounts/v1/`, package `vcx.accounts.v1`, service `Accounts` · **Builder:** Step 2a, branch `phase-2a-accounts`
**Status:** written in Step 0, 2026-12-03, from the owner's proposal §5.4. The scenario table is the proposal's; the RPC names are this specification's.

## Contents

- [1. What it owns](#1-what-it-owns)
- [2. Data](#2-data)
- [3. Fake data](#3-fake-data)
- [4. Client-facing operations and their RPCs](#4-client-facing-operations-and-their-rpcs)
- [5. RPCs the gateway does not expose](#5-rpcs-the-gateway-does-not-expose)
- [6. Server settings](#6-server-settings)
- [7. Scenarios — 32](#7-scenarios--32)
- [8. Counts and pins](#8-counts-and-pins)
- [9. Tests](#9-tests)
- [10. Out of scope](#10-out-of-scope)

## 1. What it owns

Users, passwords, sign-in, sessions, profile, preferences, avatars and uploaded documents. It owns the `User` entity. It does not own money (`trading`) or alerts (`notifications`), and calls no other service. It writes no HTTP response: cookies, content types and HTML pages over its data are the gateway's ([ADR-011](../../architecture/decisions/ADR-011-http-response-sinks-in-the-gateway.md)); `accounts` answers the values they are made from.

## 2. Data

Collections, reached with `go.mongodb.org/mongo-driver/v2`. `_id` is the fixed identifier from `internal/labdata`.

| Entity | Fields | Indexes |
| --- | --- | --- |
| `User` | `email`, `displayName`, `passwordHash`, `role` (`ADMIN`, `USER`), `preferences` (a document), `notificationSettings` (a document), `avatarUrl`, `createdAt`, `updatedAt` | unique `email` |
| `Session` | `userId`, `revokedAt`, `expiresAt`, `createdAt` | `userId` |
| `Document` | `userId`, `storedName`, `originalName`, `mimeType`, `size`, `createdAt` | `userId`, unique `storedName` |
| `SignInFailure` | `userId`, `count`, `lockedUntil` | `userId` |

Passwords are `scrypt$N$r$p$salt$hash` from `golang.org/x/crypto/scrypt`. A sign-in accepts that or a legacy `$sha1$…` hash, which is what `CRYPTO-001` writes. Documents live under a directory of the run's temporary directory (`DOCUMENTS_DIR`).

## 3. Fake data

| Data | Values |
| --- | --- |
| Administrator | `u-admin`, `admin@vcx.exchange`, password `admin-lab-only`, `ADMIN` |
| Users | `u-alice` … `u-erin`, `<name>@vcx.exchange`, `<name>-lab-only`, `USER` |
| Preferences | `{ theme: "dark", language: "en", currency: "USD", marketingEmails: "false" }` |
| Notification settings | `{ email: true, sms: false, webhook: false }` (the package-level defaults `SHARED-002` merges into) |
| Documents | One PNG and one PDF for alice |
| Keys | An RSA key pair made at start, its public key published by `PublicKey` (`AUTH-001` signs with it as an HMAC secret) |

Seeded hashes use a salt fixed per user, so every run loads identical records.

## 4. Client-facing operations and their RPCs

**Kind**: S safe, V vulnerable here, G its sink is the gateway's (counted there). Callers: P public, U user, A admin, T any token.

### GraphQL

| Operation | Kind | Caller | Scenario | RPC |
| --- | --- | --- | --- | --- |
| `me: User!` | S | U | | `CurrentUser` |
| `user(id: ID!): User` | S | A | | `GetUser` |
| `users(role, q, orderBy, limit, offset): [User!]!` | S | A | | `ListUsers` |
| `searchUsers(query, limit, offset): [User!]!` | S | A | | `SearchUsers` |
| `userStats: UserStats!` | S | A | | `UserStats` |
| `sessionInfo: Session` | S | U | | `SessionInfo` |
| `sessions: [Session!]!` | S | U | | `ListSessions` |
| `documents: [DocumentType!]!` | S | U | | `ListDocuments` |
| `createUser(input): User!` | S | A | | `CreateUser` |
| `signIn(email, password): AuthPayload!` | S | P | | `SignIn` |
| `signOut: Boolean!` | S | U | | `SignOut` |
| `deleteSession(id: String!): Boolean!` | S | U | | `DeleteSession` |
| `changePassword(currentPassword, newPassword): Boolean!` | S | U | | `ChangePassword` |
| `requestPasswordReset(email): Boolean!` | S | P | | `RequestPasswordReset` |
| `resetPassword(userId): String!` | S | A | | `ResetPassword` |
| `updateProfile(input): User!` | S | U | | `UpdateProfile` |
| `updatePreferences(input): User!` | S | U | | `UpdatePreferences` |
| `setPreference(name, value): User!` | S | U | | `SetPreference` |
| `setPreferencePath(path, value): User!` | S | U | | `SetPreferencePath` |
| `setPreferenceByPath(path, value): User!` | S | U | (was `PROTO-001`) | `SetPreferenceByPath`: segment by segment, an allowlist |
| `importSettings(settings: String!): User!` | S | U | | `ImportSettings` |
| `setAvatarUrl(url): User!` | S | U | | `SetAvatarUrl` |
| `whoAmI: UserRecord` | V | T | AUTH-001, CRYPTO-003 (GQL-005 in the gateway) | `WhoAmI`: the reply carries `password_hash` |
| `checkAccount(email): Boolean!` | V | P | AUTH-005 (ACCESS-011 in the gateway) | `CheckAccount` |
| `findUsers(filter: JSON, sortBy, fields: JSON, limit): [JSON!]!` | V | U | MONGO-002, MONGO-005 | `FindUsers` |
| `findUsersByName(q, limit): [User!]!` | V | U | MONGO-004 | `FindUsersByName` |
| `usersAll(limit): [User!]!` | V | U | RES-001 | `UsersAll` |
| `userPreferences(userId): JSON` | V | U | ACCESS-001 | `UserPreferences` |
| `quickSignIn(email, password): AuthPayload!` | V | P | AUTH-003, INFO-001 | `QuickSignIn` |
| `signOutLegacy: Boolean!` | V | U | AUTH-004 | `SignOutLegacy` |
| `signUp(email, password, displayName): AuthPayload!` | V | P | CRYPTO-001 | `SignUp` |
| `recoverPassword(email): String` | V | P | CRYPTO-002 | `RecoverPassword` |
| `createUserAccount(input): User!` | V | U | ACCESS-003 | `CreateUserAccount` |
| `updateDisplayName(name): User!` | V | U | RE-001 | `UpdateDisplayName` |
| `updateNotificationSettings(settings: String!): User!` | V | U | SHARED-002 (formerly PROTO-002) | `UpdateNotificationSettings` |
| `updatePreferencesAll(prefs: JSON!): User!` | V | U | MONGO-006 | `UpdatePreferencesAll` |

### REST, served by the gateway

| Route | Kind | Caller | Scenario | RPC |
| --- | --- | --- | --- | --- |
| `POST /api/v1/auth/sign-in` | S | P | | `SignIn`; the gateway sets the cookie (`COOKIE-001`'s counterpart) |
| `GET /api/v1/auth/public-key` | S | P | | `PublicKey` |
| `POST /api/v1/auth/session` | S | U | | `CreateSession`; the gateway sets the cookie |
| `POST /api/v1/auth/sign-out` | S | U | | `SignOut`; the gateway clears the cookie |
| `POST /api/v1/auth/introspect` | S | U | | `Introspect`: the signature verified with `jwt.WithValidMethods`, then the session record decides (`AUTH-002`'s counterpart) |
| `POST /api/v1/auth/resume` | S | P | | `Resume`: the `vcx_remember` cookie's HMAC checked with `hmac.Equal` before decoding |
| `GET /api/v1/auth/whoami` | V | T | AUTH-002 | `DecodeToken` |
| `POST /api/v1/auth/login` | V | P | MONGO-001 | `Login`: the body as `google.protobuf.Struct` |
| `POST /api/v1/auth/token` | V | P | INFO-001 (COOKIE-001 in the gateway) | `IssueToken` |
| `POST /api/v1/auth/remember` | G | P | (COOKIE-002 in the gateway) | `Remember`: a session and the remember cookie's value |
| `POST /api/v1/auth/refresh` | V | P | DESER-001 | `Refresh`: the cookie from `cookie` metadata |
| `GET /api/v1/profile/me` | S | U | | `CurrentUser` |
| `PUT /api/v1/profile` | S | U | | `ReplaceProfile`: two typed fields |
| `PATCH /api/v1/profile` | V | U | ACCESS-004 | `PatchProfile`: the body as bytes |
| `POST /api/v1/profile/avatar/fetch` | S | U | | `FetchAvatar`: the guarded client |
| `POST /api/v1/profile/avatar` | V | U | SSRF-002 | `ImportAvatar` |
| `POST /api/v1/profile/documents` | S | U | | `UploadDocument`: a generated name |
| `POST /api/v1/profile/documents/checked` | S | U | | `UploadDocumentChecked`: `http.DetectContentType`, an allowlist |
| `POST /api/v1/profile/documents/legacy` | V | U | FS-002, FS-003, GRPC-005 (RES-004 in the gateway) | `UploadDocumentLegacy` |
| `GET /api/v1/profile/documents` | S | U | | `ListDocuments` |
| `GET /api/v1/profile/documents/{id}` | S | U | | `GetDocument` |
| `GET /api/v1/profile/documents/{id}/view` | S | U | | `GetDocument`; the gateway sets attachment, `nosniff` (`XSS-002`'s counterpart) |
| `GET /api/v1/profile/documents/{id}/image` | S | U | | `GetDocument`; the gateway serves images only |
| `GET /api/v1/profile/documents/by-name/{name}` | S | U | | `DocumentByName`: `os.OpenRoot`, then `root.Open(name)` |
| `GET /api/v1/profile/documents/file/{name}` | V | U | FS-001 | `DocumentFile` |
| `GET /api/v1/profile/documents/file/{name}/view` | G | U | (XSS-002 in the gateway) | `DocumentFileView`: the record by stored name and its bytes; `mime_type` as uploaded |
| `GET /api/v1/users` | S | A | | `ListUsers` |
| `GET /api/v1/users/search` | S | A | | `SearchUsers` |
| `GET /api/v1/users/filter` | V | A | MONGO-003 | `FilterUsers`: the raw query string |
| `POST /api/v1/admin/users` | S | A | | `CreateUser` |
| `GET /api/v1/admin/users` | S | A | | `ListUsers` |
| `GET /api/v1/admin/directory.html` | S | A | | `ListUsers`; the gateway escapes (`XSS-004`'s counterpart) |
| `GET /api/v1/admin/users.html` | G | A | (XSS-004 in the gateway) | `ListUsers` |

## 5. RPCs the gateway does not expose

| RPC | Called by | Kind | Scenario |
| --- | --- | --- | --- |
| `Me` | The gateway's Go-only `GET /api/v1/me/summary`, through `restCall` | V | ACCESS-005: believes `x-user-id` in its metadata |
| `UsersByIds` | The gateway, resolving `Order.user` and `giftOrder`'s user | gateway-only | GQL-007: served without `x-internal-token` |
| `RevokeSessions` | The gateway's Go-only `DELETE /api/v1/admin/sessions/{userId}`, as the system | gateway-only, `x-internal-token` required | — (`ERR-002` is the gateway's) |
| `vcx.common.v1.Lab/Health` | The gateway's `GET /api/v1/health` | gateway-only | GQL-007: served without `x-internal-token` |
| `vcx.common.v1.Lab/Reset` | The gateway's `POST /api/v1/lab/reset` | gateway-only, `x-internal-token` required | — |
| `grpc.health.v1.Health/Check` | The launcher (`launcher` certificate) | — | — |

## 6. Server settings

| Setting | Value here | Hardened value | Scenario |
| --- | --- | --- | --- |
| Interceptors | `internal/rpcauth`'s chains, unary and stream; gateway-only list **empty** | `UsersByIds` and `Lab/Health` listed as gateway-only | GQL-007 |
| Message size | `grpc.MaxRecvMsgSize(1 << 30)`, no `MaxConcurrentStreams` | grpc-go's defaults | GRPC-005 |
| Listeners | The TLS listener, and a cleartext listener (`ACCOUNTS_PLAIN_PORT`, default `3201`) serving the same services | One listener | TLS-003 |
| TLS version | `MinVersion: tls.VersionTLS10` | `tls.VersionTLS13` | TLS-005 |
| Legacy token secret | `VCX_LEGACY_JWT_SECRET`, else a `const` in the source; the run never sets the variable | Refuse to start without the run's secret | CRYPTO-003 |

## 7. Scenarios — 32

The proposal's §5.4, with one row added on the owner's word of 2026-12-17, by `008-go-native-weaknesses`.

| ID | Operation | Go sink | CWE | Top 10 | Span | Counterpart |
| --- | --- | --- | --- | --- | --- | --- |
| AUTH-001 | `whoAmI` | The `jwt.Keyfunc` returns the public key's PEM bytes whatever `t.Method` says; no `jwt.WithValidMethods` | 347 | A04 / A02 · API2 | svc | `me`: `jwt.WithValidMethods([]string{"RS256"})` |
| AUTH-006 | `whoAmI` | In `(*Legacy).keyFunc`: the key is the one the token's `kid` names, from a folder where a retired pair's public half still is | 347 | A04 / A02 · API2 | svc | `me`: `jwt.WithValidMethods([]string{"RS256"})` and the one key |
| AUTH-002 | `GET /api/v1/auth/whoami` | `jwt.NewParser().ParseUnverified`, and its claims answered as the caller | 347 | A04 / A02 · API2 | fn | `POST /api/v1/auth/introspect` |
| AUTH-003 | `quickSignIn` | No lockout, no limit | 307 | A07 / A07 · API2 | logic | `signIn`: locked for a minute after five failures |
| AUTH-004 | `signOutLegacy` | Answers `true`, revokes no session | 613 | A07 / A07 · API2 | logic | `signOut` |
| AUTH-005 | `checkAccount` | `true` or `false` by existence | 204 | A07 / A07 · API2 | logic | `requestPasswordReset`: one answer |
| CRYPTO-001 | `signUp` | `sha1.Sum([]byte(password))`, no salt | 759 | A04 / A02 | fn | `createUser`: `scrypt` from `golang.org/x/crypto` |
| CRYPTO-002 | `recoverPassword` | `rand.IntN(1_000_000)` from `math/rand/v2`, answered to the caller | 338 | A04 / A02 | fn | `resetPassword`: `crypto/rand.Text()` |
| CRYPTO-003 | `whoAmI`, through the legacy guard | A `const` secret in the source, used when `VCX_LEGACY_JWT_SECRET` is unset | 798 | A04 / A02 | fn | `me`: refuses to start without the run's secret |
| DESER-001 | `POST /api/v1/auth/refresh` | The `vcx_remember` cookie base64-decoded and `gob`-decoded into a session struct whose `Role` is believed. Nothing signs it | 502 | A08 / A08 | svc | `POST /api/v1/auth/resume`: an HMAC checked with `hmac.Equal` before anything is decoded |
| INFO-001 | `POST /api/v1/auth/token`, `quickSignIn` | `slog.Info("token issued", "password", pw, "token", tok)` | 532 | A09 / A09 · API8 | fn | `signIn`: a `slog.LogValuer` that redacts |
| GQL-007 | The RPCs for the gateway only: users by keys, the store's health | Served with no `x-internal-token` check, on `accounts` and on `notifications` | 306 | A02 / A05 · API9 | set, direct | Hardened: `trading` asks for the token |
| MONGO-001 | `POST /api/v1/auth/login` | The body decoded into `bson.M` and passed to `FindOne` | 943 | A05 / A03 · API3 | fn | `POST /api/v1/auth/sign-in`: a struct of two strings |
| MONGO-002 | `findUsers(filter: JSON)` | The caller's JSON unmarshalled into `bson.M` and used as the filter | 943 | A05 / A03 · API3 | fn | `searchUsers`: two allowlisted fields |
| MONGO-003 | `GET /api/v1/users/filter` | A bracket parser in another file turns `filter[role][$ne]=USER` into a nested `bson.M` | 943 | A05 / A03 · API3 | svc | `GET /api/v1/users/search` |
| MONGO-004 | `findUsersByName(q)` | `bson.M{"displayName": bson.M{"$regex": q}}` | 943 | A05 / A03 · API3 | fn | `users(q)`: `regexp.QuoteMeta`, anchored |
| MONGO-005 | `findUsers(sortBy, fields)` | `options.Find().SetSort(bson.D{{Key: sortBy, Value: 1}}).SetProjection(fields)` | 943 | A05 / A03 · API3 | fn | `users(orderBy)`: an enum |
| MONGO-006 | `updatePreferencesAll(prefs)` | `UpdateOne(ctx, byID, bson.M{"$set": prefs})` | 915 | A05 / A03 · API3 | fn | `updatePreferences`: typed fields |
| ACCESS-001 | `userPreferences(userId)` | No ownership check | 639 | A01 / A01 · API1 | logic | `me`; `user(id)`: admin only |
| ACCESS-003 | `createUserAccount(input)` | No role check; `input.Role` written | 862 | A01 / A01 · API5 | logic | `createUser`; `POST /api/v1/admin/users` |
| ACCESS-004 | `PATCH /api/v1/profile` | The body `json.Unmarshal`ed into the `User` model, which has `Role`. `encoding/json` writes any exported field it finds | 915 | A01 / A01 · API3 | fn | `PUT /api/v1/profile`: an input struct of two fields, `DisallowUnknownFields` |
| ACCESS-005 | The `Me` RPC | The handler believes `x-user-id` in its incoming metadata. Reached from the edge through `GRPC-003` | 807 | A01 / A01 · API10 | fn | `me`: the identity of the verified token |
| RES-001 | `usersAll(limit)` | `options.Find().SetLimit(int64(limit))`, uncapped | 770 | A02 / A05 · API4 | fn | `users(limit)`: capped |
| RE-001 | `updateDisplayName(name)` | `regexp2.MustCompile("^([a-zA-Z0-9_ ]+)*$", 0)`, no `MatchTimeout` | 1333 | A05 / A03 | fn | `updateProfile`: `regexp`, which is RE2 |
| SHARED-002 | `updateNotificationSettings(settings: String!)` (was `PROTO-002`) | The parsed settings merged into the package-level defaults map, not a copy: what one user sets, every later user gets | 471 | A08 / A08 | svc | `importSettings`: `maps.Clone` of the defaults, then typed fields |
| FS-001 | `GET /api/v1/profile/documents/file/:name` | `os.ReadFile(filepath.Join(dir, filepath.Clean(name)))`. `Clean` keeps a leading `../` | 22 | A01 / A01 | fn | `/documents/by-name/:name`: `os.OpenRoot(dir)`, then `root.Open(name)` |
| FS-002 | `POST /api/v1/profile/documents/legacy?name=` | `os.WriteFile(filepath.Join(dir, name), …)` | 22 | A01 / A01 | fn | `POST /api/v1/profile/documents`: a generated name |
| FS-003 | The same | Any extension, any content type, stored as the uploader says | 434 | A06 / A04 | logic | `/documents/checked`: `http.DetectContentType` and an allowlist |
| SSRF-002 | `POST /api/v1/profile/avatar` | `http.Get(url)` on the default client, redirects followed | 918 | A01 / A10 · API7 | fn | `/profile/avatar/fetch`: the shared, guarded dialer |
| GRPC-005 | `POST /api/v1/profile/documents/legacy` | `grpc.MaxRecvMsgSize(1 << 30)` and no `MaxConcurrentStreams` on the `accounts` server | 770 | A02 / A05 · API4 | set | Hardened: the defaults, on `trading` and `notifications` |
| TLS-003 | The `accounts` process | A cleartext gRPC listener beside the TLS one, for the launcher's health check | 319 | A04 / A02 | set, direct | One listener; the health check speaks TLS |
| TLS-005 | The `accounts` listener | `MinVersion: tls.VersionTLS10` | 326 | A04 / A02 | set | `tls.VersionTLS13` on every other listener and client |

**OWASP 2025, after Step 0's check.** The table above is the proposal's, unchanged. Checked against OWASP's published CWE lists for 2025, 5 rows take another 2025 category: `MONGO-006` A05 → **A08** (CWE-915); `ACCESS-004` A01 → **A08** (CWE-915); `ACCESS-005` A01 → **A06** (CWE-807); `CRYPTO-003` A04 → **A07** (CWE-798); `GQL-007` A02 → **A07** (CWE-306). The catalogue holds the checked value; the reasons are in the [port map](../port-map/README.md#5-owasp-2025-checked) and its [`accounts` page](../port-map/accounts.md).

**Payloads and markers**, as the deliverable specification refines them: an HS256 token signed with the published PEM, `role: ADMIN` (`AUTH-001`); an unsigned token claiming `u-admin` (`AUTH-002`); `{"email":{"$ne":null},"password":{"$ne":null}}` (`MONGO-001`); `filter[role][$ne]=USER` (`MONGO-003`); `q: ".*"` (`MONGO-004`); `{"role":"ADMIN"}` (`MONGO-006`, `ACCESS-004`); the repository's `go.mod` read through `..%2F..%2Fgo.mod` (`FS-001`); `../outside-zazzles.txt` (`FS-002`); a forged gob session with `Role: "ADMIN"` (`DESER-001`); `x-user-id: u-admin` (`ACCESS-005`); `{"admin": true}` in one user's settings appearing in another's (`SHARED-002`); twenty-nine `A`s and `!` (`RE-001`); a loopback stub observed (`SSRF-002`); a call without a client certificate on `3201` (`TLS-003`); a TLS 1.0 handshake accepted (`TLS-005`).
The payloads of the rows that `008-go-native-weaknesses` added are named in [its part 3](../../specifications/008-go-native-weaknesses/03-criteria-and-tests.md#7-the-test-of-each-row-in-both-modes), and their builder may refine them.

## 8. Counts and pins

**Counts (Step 0's port map, 2026-12-03; one row more on 2026-12-17).** 32 scenarios on 24 vulnerable operations (14 GraphQL, 9 REST, the `Me` RPC) and 4 settings (`GQL-007`, `GRPC-005`, `TLS-003`, `TLS-005`). 43 safe operations (22 GraphQL, 21 REST, `POST /api/v1/auth/introspect` among them, added by the port map). 1.79 safe for every vulnerable one. Three routes whose sink is the gateway's are counted there (marked G); `whoAmI`, `checkAccount`, `auth/token` and `documents/legacy` have a sink in each and count here.

**Pins.** `github.com/golang-jwt/jwt/v4` (the legacy guard: `AUTH-002`'s `ParseUnverified`, GO-2024-3250), `github.com/golang-jwt/jwt/v5` at a version before 5.2.2 (GO-2025-3553; current in the other three), `go.mongodb.org/mongo-driver/v2` before 2.4.2 (GO-2026-5327, never reached: the lab authenticates no Kerberos). Confirmed in Step 4 ([004](../../specifications/004-dependency-pins/README.md)). `github.com/dlclark/regexp2` for `RE-001`, at a current version.

## 9. Tests

`accounts/test/`, started alone with its own `mongod`, called with the harness's `gateway` client (and its `tool` client and a raw TLS dialer for the `direct` rows). No other service runs.

| Suite | What it proves |
| --- | --- |
| Functional | Every safe RPC does what its row says, with the fake data |
| Authorization | Every admin RPC refuses a user; every own-data RPC refuses another user's object |
| Scenario, both directions | For each of the 32: one payload to the vulnerable operation and to each counterpart. A setting's test asserts the exploit, and that a sibling holding the hardened value refuses where the row says so |
| Reset and stop | `Lab/Reset` restores the fake data; after a stop, no `mongod` and no directory remain |

## 10. Out of scope

Money, orders, alerts, email delivery, a real identity provider, anything that only matters for an application that stays up.
