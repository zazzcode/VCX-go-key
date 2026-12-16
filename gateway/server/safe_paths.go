// key-only: gateway/server/safe_paths.go

package server

import (
	"log/slog"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
)

// WithSafePaths answers the dependencies as the process is to run them, by its environment: as they came when the process
// runs vulnerable, and with the safe paths in place otherwise. It is what the start names on its switch line. It places
// none today: the dependencies hold the three connections and nothing a safe path takes the place of, and the gateway's
// handlers and its resolver are made in NewMux, out of the switch line's reach. So it writes the line that names the mode
// and answers the dependencies as they came, in both modes; each safe path joins with its row.
func WithSafePaths(d Dependencies, v labconfig.Values) Dependencies {
	if labmode.Read(v) {
		slog.Info("gateway runs", "mode", labmode.Vulnerable)
		return d
	}
	slog.Info("gateway runs", "mode", labmode.Safe)
	return d
}
