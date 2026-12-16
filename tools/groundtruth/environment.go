// key-only: tools/groundtruth/environment.go

package groundtruth

import "strings"

// Environment is the environment of a command of the tools: the one they run in, with any GOWORK taken out and
// GOWORK=off put in, so that a workspace named by the environment is not read.
func Environment(environ []string) []string {
	env := make([]string, 0, len(environ)+1)
	for _, one := range environ {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	return append(env, "GOWORK=off")
}

// OrNone names value, and none where it is empty.
func OrNone(value, none string) string {
	if value == "" {
		return none
	}
	return value
}
