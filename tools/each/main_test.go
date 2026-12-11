package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/modules"
)

func TestACallWhoseContextHasEndedIsRefused(t *testing.T) {
	// The context comes first in rootDirectory and resolve: a call whose context has ended answers that error, before the
	// file system is read and before `go tool -n` is asked or anything is looked for on the path.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := modules.RootDirectory(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("rootDirectory with a context that has ended: %v; context.Canceled was expected in it", err)
	}
	if _, err := resolve(ctx, t.TempDir(), "gofmt", nil); !errors.Is(err, context.Canceled) {
		t.Errorf("resolve with a context that has ended: %v; context.Canceled was expected in it", err)
	}
}

func TestEveryModuleAnswersWithGOWORKOff(t *testing.T) {
	// In the repository itself: `go env GOWORK` answers "off" once for every module, and each is named before it runs.
	root, err := modules.RootDirectory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	list, err := modules.Find(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"--", "go", "env", "GOWORK"}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if answers := strings.Fields(stdout.String()); !slices.Equal(answers, slices.Repeat([]string{"off"}, len(list))) {
		t.Errorf("the modules answer %v; \"off\" %d times was expected", answers, len(list))
	}
	for _, module := range list {
		if !strings.Contains(stderr.String(), "== "+module.Path+"\n") {
			t.Errorf("%s is not named before it runs", module.Path)
		}
	}
}

func TestGofmtListingNamesWhatIsNotFormatted(t *testing.T) {
	// A tree of two modules; one file of the second is not formatted. `gofmt -l .` names it by its path from the
	// root and fails the run; formatted, the run passes.
	tree := t.TempDir()
	files := map[string]string{
		"go.mod":     "module example.invalid/root\n\ngo 1.27\n",
		"a.go":       "package root\n",
		"b/go.mod":   "module example.invalid/b\n\ngo 1.27\n",
		"b/b.go":     "package   b\n",
		"b/inner.go": "package b\n",
	}
	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(tree, name)), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tree, name), []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(filepath.Join(tree, "b"))
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"--", "gofmt", "-l", "."}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "b/b.go") {
		t.Errorf("the run did not name the file that is not formatted: %v", err)
	}
	if stdout.String() != "b/b.go\n" {
		t.Errorf("gofmt -l printed %q; \"b/b.go\" was expected", stdout.String())
	}
	if err := os.WriteFile(filepath.Join(tree, "b/b.go"), []byte("package b\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if err := run(context.Background(), []string{"--", "gofmt", "-l", "."}, &stdout, &stderr); err != nil || stdout.Len() != 0 {
		t.Errorf("the run over a formatted tree: %v, %q", err, stdout.String())
	}
}

func TestAFailingCommandEndsTheRun(t *testing.T) {
	// A package that does not compile fails the build in its module, and the run ends there with the module's path.
	tree := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.invalid/root\n\ngo 1.27\n",
		"good/go.mod":  "module example.invalid/good\n\ngo 1.27\n",
		"good/good.go": "package good\n",
		"zz/go.mod":    "module example.invalid/zz\n\ngo 1.27\n",
		"zz/broken.go": "package zz\n\nfunc Broken( {\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(tree, name)), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tree, name), []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(tree)
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"--", "go", "build", "./..."}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "zz") || strings.Contains(err.Error(), "good") {
		t.Errorf("the run ended with %v; the module that fails was expected to be named, and only it", err)
	}
	for _, usage := range [][]string{nil, {"--"}, {"go", "test"}} {
		if err := run(context.Background(), usage, &stdout, &stderr); err == nil {
			t.Errorf("run accepted the arguments %v", usage)
		}
	}
}
