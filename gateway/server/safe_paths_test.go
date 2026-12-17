// key-only: gateway/server/safe_paths_test.go

package server

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
)

// TestWithSafePaths: in each mode the function writes one line naming the mode and answers the dependencies it was given,
// the very ones. It places no safe path today: the dependencies hold the three connections and nothing a safe path takes
// the place of (001a D-4).
func TestWithSafePaths(t *testing.T) {
	given := Dependencies{Clients: &clients.Clients{}}
	for _, c := range []struct {
		name   string
		values labconfig.Values
		mode   string
	}{
		{"nothing in the variable", labconfig.Values{}, labmode.Vulnerable},
		{"safe", labconfig.Values{labmode.Var: labmode.Safe}, labmode.Safe},
		{"vulnerable", labconfig.Values{labmode.Var: labmode.Vulnerable}, labmode.Vulnerable},
	} {
		t.Run(c.name, func(t *testing.T) {
			var logged bytes.Buffer
			before := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
			t.Cleanup(func() { slog.SetDefault(before) })

			if got := WithSafePaths(given, c.values); got != given {
				t.Errorf("told %s, the dependencies answered are %+v; the very ones given were expected", c.mode, got)
			}
			if n := strings.Count(logged.String(), `msg="gateway runs" mode=`+c.mode); n != 1 || strings.Count(logged.String(), "gateway runs") != 1 {
				t.Errorf("%d line(s) of the log name the mode %s, where exactly one was expected; the log holds:\n%s", n, c.mode, logged.String())
			}
		})
	}
}
