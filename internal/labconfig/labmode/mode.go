// key-only: internal/labconfig/labmode/mode.go

// Package labmode reads how the key is to run, which the key alone can be told: vulnerable, or safe. A process reads it
// once, at its start, from its own environment: the launcher sets nothing, so a child inherits the launcher's environment
// and the lab is one mode as a whole (001a D-1). The publication drops the package, and no file it keeps names the variable.
package labmode

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// Var is the variable the key is told by. Unset, or vulnerable, the key runs as VCX-go does; safe, it runs safe
// (the owner's word of 2026-12-17).
const Var = "VCX_LAB_MODE"

// The two values the variable takes. Each is read as it is written, in lower case and with nothing beside it: any other
// value, in any other case or spelling, ends the process before it listens.
const (
	Safe       = "safe"
	Vulnerable = "vulnerable"
)

// Parse says whether the process is to run vulnerable. Any other value is an error naming it: a misspelt value is never
// read as safe, for a student would then conclude that a weakness does not work.
func Parse(v labconfig.Values) (vulnerable bool, err error) {
	switch v[Var] {
	case "", Vulnerable:
		return true, nil
	case Safe:
		return false, nil
	}
	return false, fmt.Errorf("labmode: %s is %q; %s or %s", Var, v[Var], Safe, Vulnerable)
}

// Read is Parse as the start of a process uses it, once: a value that is neither ends the process, with the status 1 and
// after one line that names the variable and the value, before anything listens. The line is written with the default
// logger, as every process of the lab writes.
func Read(v labconfig.Values) bool {
	vulnerable, err := Parse(v)
	if err != nil {
		slog.Error("the lab cannot start", "error", err)
		os.Exit(1)
	}
	return vulnerable
}
