package launcher

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestABinaryIsBuiltFromItsModuleAlone: a main package of the repository is built with GOWORK=off from its module's
// directory, into the directory given and under the name given, whatever workspace the environment names. The binary is
// there and it is a program: started without the launcher's pipe, it refuses and says so.
func TestABinaryIsBuiltFromItsModuleAlone(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOWORK", filepath.Join(t.TempDir(), "nowhere.work"))
	bin, err := Build(t.Context(), "internal/labtest", "./standin", dir, "built")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if want := filepath.Join(dir, "built"); bin != want {
		t.Fatalf("Build answered %q, not %q", bin, want)
	}
	info, err := os.Stat(bin)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 {
		t.Fatalf("the binary is not a program at %s: %v, %v", bin, info, err)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err == nil || !strings.Contains(string(out), "no pipe from the launcher") {
		t.Errorf("the binary built, started without the launcher, answered %v and wrote %q", err, out)
	}
}

// TestAMainPackageThatIsNotThereIsNamedWithTheGoCommandsWords: the error names the package, its module, that the build
// was made alone, with GOWORK=off, and what the go command said; a main package not named is refused before it.
func TestAMainPackageThatIsNotThereIsNamedWithTheGoCommandsWords(t *testing.T) {
	_, err := Build(t.Context(), "internal/labtest", "./nowhere", t.TempDir(), "built")
	if err == nil {
		t.Fatal("Build answered no error for a package that is not there")
	}
	for _, want := range []string{"./nowhere", "internal/labtest", "GOWORK=off", "directory not found"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	if _, err := Build(t.Context(), "internal/labtest", "", t.TempDir(), "built"); err == nil || !strings.Contains(err.Error(), "built has no main package to build") {
		t.Errorf("Build answered %v for no main package named", err)
	}
}
