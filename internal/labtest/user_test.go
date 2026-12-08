package labtest

import (
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"google.golang.org/grpc/metadata"
)

// TestTheHarnessCallsAServiceAsAUser: AsUser marks a call as a user's, with a session token in the authorization metadata
// as a client's reaches a service. The lab's own verifier reads it on the run's secret: the caller asked for, the role,
// a session of its own, and a time of ending that is still to come.
func TestTheHarnessCallsAServiceAsAUser(t *testing.T) {
	h := started(t)
	ctx, err := h.AsUser(t.Context(), "u-alice", "USER")
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	values, ok := metadata.FromOutgoingContext(ctx)
	if !ok || len(values["authorization"]) != 1 {
		t.Fatalf("the call carries %v in its metadata, and not one authorization", values)
	}
	token, ok := strings.CutPrefix(values["authorization"][0], "Bearer ")
	if !ok {
		t.Fatalf("the authorization is %q, and not a bearer token", values["authorization"][0])
	}
	claims, err := rpcauth.NewVerifier(h.run.JWTSecret(), nil).Verify(t.Context(), token)
	if err != nil {
		t.Fatalf("the token does not verify on the run's secret: %v", err)
	}
	if claims.Subject != "u-alice" || claims.Role != "USER" || claims.Session == "" || !claims.ExpiresAt.After(time.Now()) {
		t.Errorf("the token says %v, and not u-alice, USER, a session and a time to come", claims)
	}
}
