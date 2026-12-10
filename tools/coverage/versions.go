// key-only: tools/coverage/versions.go

package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// buildLists gives, for each service of the lab, the version its build list selects for each module in it:
// `GOWORK=off go list -m -json all`, run in the service's directory, as a pin is confirmed selected (ADR-013). The
// build list of a service that cannot be read is an error that names the service.
func buildLists(ctx context.Context, root string) (map[string]map[string]string, error) {
	lists := map[string]map[string]string{}
	for _, service := range modules.Services {
		dir := filepath.Join(root, filepath.FromSlash(service))
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
			return nil, fmt.Errorf("%s is not a module of the repository: %w", service, err)
		}
		cmd := exec.CommandContext(ctx, "go", "list", "-m", "-json", "all")
		cmd.Dir = dir
		cmd.Env = environment(os.Environ())
		var out, problem bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &problem
		err := cmd.Run()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			return nil, fmt.Errorf("the build list of %s cannot be read: %v: %s", service, err, strings.Join(strings.Fields(problem.String()), " "))
		}
		selected, err := readList(out.Bytes())
		if err != nil {
			return nil, fmt.Errorf("the build list of %s: %w", service, err)
		}
		lists[service] = selected
	}
	return lists, nil
}

// readList reads what `go list -m -json all` writes, one object per module of the build list, into the version
// selected for each module's path. A module that a replace directive points at a folder for has no version, and is not
// kept. What is not the command's JSON is an error.
func readList(data []byte) (map[string]string, error) {
	selected := map[string]string{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var one struct {
			Path    string `json:"Path"`
			Version string `json:"Version"`
		}
		err := decoder.Decode(&one)
		if errors.Is(err, io.EOF) {
			return selected, nil
		}
		if err != nil {
			return nil, fmt.Errorf("go list wrote what is not its JSON: %w", err)
		}
		if one.Path != "" && one.Version != "" {
			selected[one.Path] = one.Version
		}
	}
}

// environment is the environment of the command: the one the coverage runs in, with any GOWORK taken out and
// GOWORK=off put in, so that a workspace named by the environment is not read.
func environment(environ []string) []string {
	env := make([]string, 0, len(environ)+1)
	for _, one := range environ {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	return append(env, "GOWORK=off")
}

// before says whether version a comes before version b, as semver orders the versions of a Go module: v1.79.2 before
// v1.79.3, v1.79.3-rc1 before v1.79.3, and the build metadata after a plus counted for nothing. A version that is not
// written vX.Y.Z, with or without what may follow, is taken as coming before the other, so that it is never a patch.
func before(a, b string) bool { return compare(a, b) < 0 }

// compare orders two versions of a Go module as before says: -1, 0 or 1.
func compare(a, b string) int {
	numbers, pre, ok := [2][3]uint64{}, [2]string{}, [2]bool{}
	for i, version := range [2]string{a, b} {
		numbers[i], pre[i], ok[i] = parse(version)
	}
	switch {
	case !ok[0] && !ok[1]:
		return 0
	case !ok[0]:
		return -1
	case !ok[1]:
		return 1
	}
	for i := range 3 {
		if numbers[0][i] != numbers[1][i] {
			return cmp.Compare(numbers[0][i], numbers[1][i])
		}
	}
	return comparePre(pre[0], pre[1])
}

// parse reads a version into its three numbers and its pre-release, and says whether it is written as semver writes a
// version. The build metadata is dropped here.
func parse(version string) ([3]uint64, string, bool) {
	var numbers [3]uint64
	rest, found := strings.CutPrefix(version, "v")
	if !found {
		return numbers, "", false
	}
	rest, _, _ = strings.Cut(rest, "+")
	core, pre, hasPre := strings.Cut(rest, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return numbers, "", false
	}
	for i, part := range parts {
		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil || (len(part) > 1 && part[0] == '0') {
			return numbers, "", false
		}
		numbers[i] = number
	}
	if hasPre && pre == "" {
		return numbers, "", false
	}
	return numbers, pre, true
}

// comparePre orders two pre-releases as semver does: a version that has none comes after one that has; identifiers
// are compared one by one, a numeric one before an alphabetic one, numerically or in the order of the code points; a
// shorter one comes first when all it has is equal.
func comparePre(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	one, other := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(one) && i < len(other); i++ {
		x, errX := strconv.ParseUint(one[i], 10, 64)
		y, errY := strconv.ParseUint(other[i], 10, 64)
		switch {
		case errX == nil && errY == nil && x != y:
			return cmp.Compare(x, y)
		case errX == nil:
			return -1
		case errY == nil:
			return 1
		case one[i] != other[i]:
			return strings.Compare(one[i], other[i])
		}
	}
	return cmp.Compare(len(one), len(other))
}
