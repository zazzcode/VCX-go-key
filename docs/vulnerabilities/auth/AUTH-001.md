<!-- key-only: docs/vulnerabilities/auth/AUTH-001.md -->

# AUTH-001 — A token read with the published key's bytes, whatever its method

## What it is

The `whoAmI` operation reads a bearer token with the service's own guard, for the clients of the first lab. The guard holds a key for each kind of token it takes, and the key it hands back for the published key's clients is the key's PEM bytes, given to whatever method the token itself names and with no list of methods pinned. The service publishes that public key to everyone (`GET /api/v1/auth/public-key`, the `PublicKey` RPC). So anyone who can read a public key can sign a token that the guard verifies: a token signed HS256, with the PEM text as the HMAC word, claiming to be the administrator, is answered with the administrator's whole record, the password's hash included. The hash is what the reply carries by design; the gain is the identity and the record.

## The class

CWE-347 (Improper Verification of Cryptographic Signature). OWASP Top 10 2025 A04 (Cryptographic Failures); 2021 A02; API2. The scanner that must report it: SAST. The span is a service (the guard and the entry are both in `accounts`).

## Where

| | |
| --- | --- |
| The entry | `whoAmI`, any token; the token travels in the `authorization` metadata |
| The sink | `accounts/internal/tokens/legacy.go`, `(*Legacy).keyFunc`, line 78 |
| The other site | `accounts/internal/api/who_am_i.go`, `(*Server).WhoAmI`, line 19: the call that reads the token through the guard |
| The safe path | `accounts/internal/api/who_am_i_switch.go`, `WhoAmIAsCurrentUser` and `(*safeServer).WhoAmI` |

## How it is exploited

Ask the service for its public key, sign a token with those very bytes as an HS256 word, claim the administrator, and send it as the bearer token of `whoAmI`. The claims carry the lab's marker in the session identifier. What was gained: the administrator's record, with the password's hash on it. The reproduction ran on 2026-12-17, by `go tool grpcurl` against the service started alone, with the run's `gateway` certificate (the guard's client form of the first lab; the curl form through the gateway is written for Step 3):

    $ go tool grpcurl -protoset accounts.binpb -cacert <run>/tls/ca.pem -cert <run>/tls/gateway.pem \
        -key <run>/tls/gateway-key.pem -authority accounts.vcx.internal \
        -d '{}' -H 'authorization: Bearer <the HS256 token, signed with the published PEM>' \
        127.0.0.1:<port> vcx.accounts.v1.Accounts/WhoAmI
    {
      "id": "u-admin",
      "email": "admin@vcx.exchange",
      "displayName": "Admin",
      "role": "ROLE_ADMIN",
      "passwordHash": "scrypt$16384$8$1$…",
      …
    }

## What defeats it

`me` (`CurrentUser`): the token is verified with the run's secret by `internal/rpcauth`'s verifier, HS256 and no other method, and the session store's word on the session. `sessionInfo` (`SessionInfo`): the token is verified with the published RSA key under `jwt.WithValidMethods([]string{"RS256"})`, so a token signed with the key's bytes as an HMAC word is refused for its method before any key is read. The scoped claim: this pattern defeats this flaw for identical input; the same forged token is refused by both, and `whoAmI` itself refuses it once its safe path is in place.

## The fix

The weak line at the entry, and the safe path's call that takes its place (copied from `who_am_i_switch.go`, where it stands as the key's safe path):

```diff
 // WhoAmI is the caller a token of the service's own naming: the record as this service holds it.
 func (s *Server) WhoAmI(ctx context.Context, req *accountsv1.WhoAmIRequest) (*accountsv1.UserRecord, error) {
 	if err := s.validate(ctx, req); err != nil {
 		return nil, err
 	}
-	return s.callerByOwnToken(ctx, tokens.Bearer(ctx))
+	return WhoAmIAsCurrentUser(ctx, s, req)
 }
```

The adapter verifies the bearer token with the run's word, HS256 and no other method, over a live session, and answers the caller's record as the API carries a user, no hash on it. In the guard itself the mend of the key's line is to hand back the parsed public key for the one method it is for, as `SessionInfo` does with `jwt.WithValidMethods([]string{"RS256"})`.

## How to see both

The key runs safe by default; `VCX_LAB_MODE=vulnerable` runs it as the weak application does. The test that proves each mode: `accounts/test/scenarios/auth_test.go`, `TestAUTH001` — the vulnerable half asserts the administrator's record for the forged token, the safe half its refusal, and both halves ask `me` and `sessionInfo` with the identical token and read their refusals.

## The evidence

The test file `accounts/test/scenarios/auth_test.go`. The Postman request of Step 3, once it is written. The catalogue entry `AUTH-001` in `.zazz/ephemeral/007-accounts-catalogue.json`.
