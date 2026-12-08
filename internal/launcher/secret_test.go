package launcher

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// TestTheRunsSecretIsTheOneEachProcessIsGiven: JWTSecret is the secret Begin made for the run, which Start puts on every
// process's pipe beside the run's token; it is long enough to be one, and two runs make two.
func TestTheRunsSecretIsTheOneEachProcessIsGiven(t *testing.T) {
	begun := func() *Run {
		t.Helper()
		r, err := Begin(t.Context(), Options{Dir: t.TempDir(), Cache: t.TempDir()})
		if err != nil {
			t.Fatalf("Begin: %v", err)
		}
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := r.Stop(ctx); err != nil {
				t.Errorf("the test's end stopped the run and got %v", err)
			}
		})
		return r
	}
	one, two := begun(), begun()
	if got, want := string(one.JWTSecret()), one.secrets[labconfig.JWTSecretVar]; got != want || len(got) < labconfig.MinSecret {
		t.Errorf("JWTSecret is %d bytes and %t the secret the pipe gives a process", len(got), got == want)
	}
	if bytes.Equal(one.JWTSecret(), two.JWTSecret()) || bytes.Equal(one.JWTSecret(), one.InternalToken()) {
		t.Errorf("the secret of two runs, or a run's secret and its token, are the same")
	}
}
