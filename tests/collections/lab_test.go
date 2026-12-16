//go:build collections

package collections

import (
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/tests/labharness"
)

// A harness is the lab under one test of this suite: the lab's start, the token and the stop check are the package
// labharness's, the one home of the suites that need the whole lab.
type harness struct {
	lab *labharness.Harness
}

// start starts the lab on ports nothing holds, and registers the stop check at the test's end.
func start(t *testing.T) *harness {
	t.Helper()
	return &harness{lab: labharness.Start(t)}
}

// token is a session token for a user of the fake data, as a service of the lab signs one, signed with the secret of the
// run: the lab's harness mints it.
func (h *harness) token(t *testing.T, user labdata.User) string {
	t.Helper()
	return h.lab.Token(t, user)
}
