// key-only: internal/launcher/refused_test.go

package launcher

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

func TestAProcessThatIsNotGivenTheSecretsDoesNotListen(t *testing.T) {
	r, _ := aRun(t)
	command := processOf(t)
	kept := r.secrets
	t.Cleanup(func() { r.secrets = kept })
	for caseName, c := range map[string]struct {
		given labconfig.Values
		names string
	}{
		"neither secret":   {nil, "JWT_SECRET INTERNAL_SERVICE_TOKEN"},
		"the token alone":  {labconfig.Values{labconfig.InternalTokenVar: kept[labconfig.InternalTokenVar]}, "JWT_SECRET"},
		"a short secret":   {labconfig.Values{labconfig.JWTSecretVar: "too short", labconfig.InternalTokenVar: kept[labconfig.InternalTokenVar]}, "JWT_SECRET"},
		"the secret alone": {labconfig.Values{labconfig.JWTSecretVar: kept[labconfig.JWTSecretVar]}, "INTERNAL_SERVICE_TOKEN"},
	} {
		t.Run(caseName, func(t *testing.T) {
			r.secrets = c.given
			before := len(of(t, "standin", "listening"))
			proc, err := r.Start(t.Context(), labtls.Notifications, command, nil)
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			soon(t, "the process ending", func() bool { ended, _ := proc.Exited(); return ended })
			if ended, how := proc.Exited(); !ended || how == nil {
				t.Fatalf("the process has not ended: %v", how)
			}
			for _, name := range strings.Fields(c.names) {
				if !strings.Contains(proc.Tail(), name) {
					t.Errorf("the process's last words do not name %s: %q", name, proc.Tail())
				}
			}
			if len(of(t, "standin", "listening")) != before {
				t.Error("a process without what it needs listened")
			}
			// The test expected its end: it says so by stopping it, and the run's own stop says nothing of it.
			if err := proc.Stop(t.Context()); err != nil {
				t.Errorf("stopping an ended process answered %v", err)
			}
		})
	}
	r.secrets = kept

	// And one started by no launcher at all, whose pipe is not there.
	byNoOne := exec.Command(command[0])
	output, err := byNoOne.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "no pipe from the launcher") {
		t.Errorf("a process started by no launcher: %v, %q", err, output)
	}
	if n := len(of(t, "standin", "listening")); n != 0 {
		t.Errorf("%d processes listened", n)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("Stop: %v", err)
	}
}
