// key-only: tools/publish/tree_test.go

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOutInsideIsJudgedByTheFilesThemselves: the output is inside the repository when it is the repository or under it,
// by a path that reaches it through a parent or through a symbolic link, and not when it is elsewhere (000a D-12 step
// 1). It passes on every disk.
func TestOutInsideIsJudgedByTheFilesThemselves(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "the-key")
	for _, dir := range []string{filepath.Join(repo, "a", "b"), filepath.Join(base, "beside")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A link beside the repository to it, and one inside it to the folder beside.
	for _, link := range [][2]string{{filepath.Join(base, "link"), repo}, {filepath.Join(repo, "to-beside"), filepath.Join(base, "beside")}} {
		if err := os.Symlink(link[1], link[0]); err != nil {
			t.Fatal(err)
		}
	}
	here, up, made := string(filepath.Separator), "..", "made"
	for name, c := range map[string]struct {
		out    string
		inside bool
	}{
		"the repository itself":                       {repo, true},
		"a folder of it that is there":                {filepath.Join(repo, "a"), true},
		"one under it that is not there yet":          {filepath.Join(repo, made, "later"), true},
		"a path that reaches it through a parent":     {filepath.Join(repo, "a", "b") + here + up + here + up + here + made, true},
		"the output under a link to the repository":   {filepath.Join(base, "link", made), true},
		"the output under a link of the repository's": {filepath.Join(repo, "to-beside"), true},
		"a folder beside it":                          {filepath.Join(base, made), false},
		"a folder whose name holds its name":          {filepath.Join(base, "the-key-made"), false},
	} {
		inside, err := outInside(context.Background(), repo, c.out)
		if err != nil || inside != c.inside {
			t.Errorf("%s: %v, %v; %v was expected", name, inside, err, c.inside)
		}
	}
	// The repository named by the link to it, and the output under the folder itself.
	if inside, err := outInside(context.Background(), filepath.Join(base, "link"), filepath.Join(repo, made)); err != nil || !inside {
		t.Errorf("the repository named by a link to it: inside %v, %v; true was expected", inside, err)
	}
}

// TestOutInsideSeesAPathSpelledInAnotherCase: on a disk that does not tell one case from another, an output spelled in
// another case than the repository's folder is inside it all the same. On a disk that does, the test is skipped, saying so.
func TestOutInsideSeesAPathSpelledInAnotherCase(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "The-Key")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	here, err := os.Stat(repo)
	if err != nil {
		t.Fatal(err)
	}
	other := swapCase(repo)
	there, err := os.Stat(other)
	if err != nil || !os.SameFile(here, there) {
		t.Skipf("this disk tells one case from another: %s and %s are not one folder (%v)", repo, other, err)
	}
	if inside, err := outInside(context.Background(), repo, filepath.Join(other, "published")); err != nil || !inside {
		t.Errorf("an output under %s: inside %v, %v; true was expected", other, inside, err)
	}
	if inside, err := outInside(context.Background(), repo, filepath.Join(swapCase(base), "published")); err != nil || inside {
		t.Errorf("an output beside the repository: inside %v, %v; false was expected", inside, err)
	}
}

// swapCase gives the path with the case of each of its ASCII letters turned.
func swapCase(p string) string {
	var b strings.Builder
	for _, r := range p {
		switch {
		case 'a' <= r && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		case 'A' <= r && r <= 'Z':
			b.WriteRune(r - 'A' + 'a')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
