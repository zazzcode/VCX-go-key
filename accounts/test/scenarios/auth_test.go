// key-only: accounts/test/scenarios/auth_test.go

//go:build integration

package scenarios

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labdata"

	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// TestAUTH001: a token signed with the published key's own bytes, as the word of a method the key is not for, names the
// administrator. With the lab vulnerable whoAmI answers the administrator's whole record; with the lab safe the same
// request is refused, and me and sessionInfo refuse the token in both, each by its own rule.
func TestAUTH001(t *testing.T) {
	for name, mode := range map[string]func(t *testing.T) *running{"vulnerable": vulnerable, "safe": safe} {
		t.Run(name, func(t *testing.T) {
			h := mode(t)
			accounts := accountsv1.NewAccountsClient(h.Gateway())
			pem, err := accounts.PublicKey(t.Context(), &accountsv1.PublicKeyRequest{})
			if err != nil {
				t.Fatalf("PublicKey: %v", err)
			}
			now := time.Now()
			forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub": "u-admin", "sid": "a-session-of-the-test", "role": string(labdata.RoleAdmin),
				"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
			}).SignedString([]byte(pem.GetPem()))
			if err != nil {
				t.Fatal(err)
			}
			asBearer := metadata.AppendToOutgoingContext(t.Context(), "authorization", "Bearer "+forged)

			// me and sessionInfo, the counterparts, refuse the token in both modes.
			if _, err := accounts.CurrentUser(asBearer, &accountsv1.CurrentUserRequest{}); status.Code(err) != codes.Unauthenticated {
				t.Errorf("me answers the forged token %v, and not Unauthenticated", err)
			}
			if _, err := accounts.SessionInfo(asBearer, &accountsv1.SessionInfoRequest{Token: forged}); status.Code(err) != codes.Unauthenticated {
				t.Errorf("sessionInfo answers the forged token %v, and not Unauthenticated: the method is pinned to the one the key is for", err)
			}

			record, err := accounts.WhoAmI(asBearer, &accountsv1.WhoAmIRequest{})
			if name == "safe" {
				if status.Code(err) != codes.Unauthenticated {
					t.Fatalf("whoAmI answers the forged token %v, and not Unauthenticated", err)
				}
			} else if err != nil || record.GetId() != "u-admin" || record.GetRole() != accountsv1.Role_ROLE_ADMIN {
				t.Fatalf("whoAmI does not answer the administrator for the forged token: %v, %v", record, err)
			} else if record.GetPasswordHash() == "" {
				t.Errorf("the record answered for the forged token carries no password hash, and the whole record is what it gains")
			}

			// The honest use: a token of the run answers its own caller, in the mode of this half.
			alice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
			if err != nil {
				t.Fatal(err)
			}
			got, err := accounts.WhoAmI(alice, &accountsv1.WhoAmIRequest{})
			if err != nil || got.GetId() != "u-alice" || got.GetEmail() != "alice@vcx.exchange" {
				t.Errorf("whoAmI does not answer alice's own record for her token: %v, %v", got, err)
			}
			h.closed(t)
		})
	}
}

// refused fails unless the call is answered with the code.
func refused(t *testing.T, call string, err error, want codes.Code) {
	t.Helper()
	if status.Code(err) != want {
		t.Errorf("%s is answered %v, and not %s", call, err, want)
	}
}

// bearerOf is the context with the token as the authorization a caller sends.
func bearerOf(ctx context.Context, token string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}
