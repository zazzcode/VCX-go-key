package rpcauth

import (
	"context"
	"testing"
	"time"
)

// TestAVerifierReadsWhatIssueWrites: a token Issue writes on a secret, Verify reads on the same: the caller's identifier,
// session and role, and the moment it ends.
func TestAVerifierReadsWhatIssueWrites(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	now := time.Date(2026, time.May, 1, 12, 0, 0, 0, time.UTC)
	want := &Claims{Subject: "u-alice", Session: "s-7f3a", Role: "USER", ExpiresAt: now.Add(time.Hour)}
	token, err := Issue(secret, want, now)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	// The verifier reads the clock the token was written on, not the machine's.
	verifier := NewVerifier(secret, nil)
	verifier.now = func() time.Time { return now }
	got, err := verifier.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify of what Issue wrote: %v", err)
	}
	if *got != *want {
		t.Errorf("Verify reads %+v, and Issue wrote %+v", *got, *want)
	}
}
