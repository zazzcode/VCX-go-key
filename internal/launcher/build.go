package launcher

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Build builds one main package of the repository into dir, under name, and answers where the binary is. module is the
// directory of its module from the repository's root, "accounts", or "." for the root module's; main is the package from
// that directory, "./cmd/accounts". The go command runs with GOWORK=off from the module's directory, as every go command
// of this repository does: the binary is built from its module's own build list, and a workspace the environment names
// is ignored. The go command is the one on the path: a test binary is run by it, and the build is made by no other.
func Build(ctx context.Context, module, main, dir, name string) (string, error) {
	if main == "" {
		return "", fmt.Errorf("launcher: %s has no main package to build", name)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		return "", fmt.Errorf("launcher: the go command, which builds %s, is not on the path: %w", main, err)
	}
	bin := filepath.Join(dir, name)
	cmd := exec.CommandContext(ctx, goBin, "build", "-o", bin, main)
	cmd.Dir = filepath.Join(root(), filepath.FromSlash(module))
	env := make([]string, 0, len(os.Environ())+1)
	for _, one := range os.Environ() {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	cmd.Env = append(env, "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("launcher: building %s of %s, with GOWORK=off: %v\n%s", main, module, err, out)
	}
	return bin, nil
}

// root is the repository's root: the directory above internal/launcher, where this package's sources are.
func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
