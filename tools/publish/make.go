// key-only: tools/publish/make.go

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
	"github.com/zazzcode/VCX-go/tools/modules"
)

// MakeOptions configures one run of publish make.
type MakeOptions struct {
	RepoDir   string // source key repository (default ".")
	Commit    string // commit SHA or ref to publish
	OutDir    string // destination directory: outside the repository, and absent or empty
	Run       runner // how the commands of the staged tree are run; nil is a real run
	RunFolder string // with a runner given: the folder of the run, in which the runner is asked where the list names the token; "" asks it as the list holds it, and nothing is kept in it
}

// Summary counts what publish make copied, replaced, and removed.
type Summary struct {
	Commit              string
	CopiedFiles         int
	ReplacedAppFiles    int
	DroppedByRule       map[string]int
	DroppedKeyOnly      int
	DroppedSwitchLines  int
	DroppedLintIgnores  int
	StrippedSinkMarkers int
	DroppedRootTools    []string
	ActiveWeaknesses    int
	Ran                 []ran // each step that ran in the staged tree before anything was written, and for how long
}

// Make produces the clean VCX-go tree from a clean checkout of opts.RepoDir at opts.Commit and writes it into
// opts.OutDir, which is outside the key's tree (000a D-12 step 1). The tree is staged in a directory of its own, where
// it is built, tested and checked before anything is written; on any refusal or error opts.OutDir is left untouched and
// the staged tree goes.
func Make(ctx context.Context, opts MakeOptions) (Summary, error) {
	var sum Summary
	sum.DroppedByRule = map[string]int{}
	if err := ctx.Err(); err != nil {
		return sum, err
	}
	if opts.Commit == "" {
		return sum, errors.New("make: -commit is required")
	}
	if opts.OutDir == "" {
		return sum, errors.New("make: -out is required")
	}
	repoDir := opts.RepoDir
	if repoDir == "" {
		repoDir = "."
	}
	repoAbs, err := filepath.Abs(repoDir)
	if err != nil {
		return sum, fmt.Errorf("make: resolve repo %q: %w", repoDir, err)
	}
	outAbs, err := filepath.Abs(opts.OutDir)
	if err != nil {
		return sum, fmt.Errorf("make: resolve out %q: %w", opts.OutDir, err)
	}
	// The publication writes into a new, empty directory, and nothing inside the key's tree (000a D-12 step 1): the
	// output is judged before anything is cloned or written.
	inside, err := outInside(ctx, repoAbs, outAbs)
	if err != nil {
		return sum, err
	}
	if inside {
		return sum, fmt.Errorf("make: -out %s is inside the repository %s", opts.OutDir, repoDir)
	}
	if err := ensureEmptyOrAbsent(ctx, outAbs); err != nil {
		return sum, err
	}

	// Refuse if the source repository has modifications to tracked files (000a D-12 step 1, AC25), naming each one.
	dirty, err := gitOutput(ctx, repoAbs, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return sum, fmt.Errorf("make: git status in %s: %w", repoAbs, err)
	}
	if changed := changedTracked(dirty); len(changed) > 0 {
		return sum, fmt.Errorf("make: source repository %s has uncommitted changes to tracked files:\n%s", repoAbs, strings.Join(changed, "\n"))
	}
	fullSHA, err := gitOutput(ctx, repoAbs, "rev-parse", "--verify", opts.Commit+"^{commit}")
	if err != nil {
		return sum, fmt.Errorf("make: resolve commit %q: %w", opts.Commit, err)
	}
	sum.Commit = strings.TrimSpace(fullSHA)

	// Step 1: clean checkout of the commit into a private temporary directory.
	workRoot, err := os.MkdirTemp("", "vcx-publish-")
	if err != nil {
		return sum, fmt.Errorf("make: temp dir: %w", err)
	}
	defer os.RemoveAll(workRoot)

	srcDir := filepath.Join(workRoot, "src")
	stageDir := filepath.Join(workRoot, "stage")
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return sum, err
	}
	if _, err := gitOutput(ctx, workRoot, "clone", "--quiet", "--no-hardlinks", repoAbs, srcDir); err != nil {
		return sum, fmt.Errorf("make: clone source repo: %w", err)
	}
	if _, err := gitOutput(ctx, srcDir, "checkout", "--quiet", "--detach", sum.Commit); err != nil {
		return sum, fmt.Errorf("make: checkout %s: %w", sum.Commit, err)
	}

	// Steps 2–5 read every file git tracks, in order: the list is the one reader's (tools/modules).
	tracked, err := modules.Tracked(ctx, srcDir)
	if err != nil {
		return sum, fmt.Errorf("make: the files of the clone: %w", err)
	}

	// Steps 2–5: drop by path, drop key-only files, drop switch lines and //lint:ignore lines, strip sink markers.
	for _, rel := range tracked {
		if err := ctx.Err(); err != nil {
			return sum, err
		}
		if rel == "" {
			continue
		}
		if reason := marks.DropReason(rel); reason != "" {
			sum.DroppedByRule[reason]++
			continue
		}
		if marks.IsApplicationFile(rel) {
			sum.DroppedByRule["replaced-by-application"]++
			continue
		}
		srcPath := filepath.Join(srcDir, filepath.FromSlash(rel))
		info, err := os.Lstat(srcPath)
		if err != nil {
			return sum, fmt.Errorf("make: stat %s: %w", rel, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return sum, fmt.Errorf("make: unsupported symlink %s", rel)
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return sum, fmt.Errorf("make: read %s: %w", rel, err)
		}
		firstLine, _, _ := strings.Cut(string(data), "\n")
		if named, isMarker := marks.ParseKeyOnlyFirstLine(firstLine); isMarker {
			if named != rel {
				return sum, fmt.Errorf("%s:1: key-only marker names %q, expected %q", rel, named, rel)
			}
			sum.DroppedKeyOnly++
			sum.DroppedByRule["key-only"]++
			continue
		}
		outData := data
		if strings.HasSuffix(rel, ".go") {
			var sw, li, sm int
			outData, sw, li, sm, err = cleanGoSource(rel, data)
			if err != nil {
				return sum, err
			}
			sum.DroppedSwitchLines += sw
			sum.DroppedLintIgnores += li
			sum.StrippedSinkMarkers += sm
		}
		mode := fs.FileMode(0o644)
		if info.Mode()&0o111 != 0 {
			mode = 0o755
		}
		if err := writeFileClean(ctx, filepath.Join(stageDir, filepath.FromSlash(rel)), outData, mode); err != nil {
			return sum, err
		}
		sum.CopiedFiles++
	}

	// Step 6: write application/'s six files over the staged tree, rendering README.md from catalog/catalog.json.
	entries, err := readCatalog(ctx, srcDir)
	if err != nil {
		return sum, err
	}
	for _, e := range entries {
		if e.Status == "active" {
			sum.ActiveWeaknesses++
		}
	}
	for _, appRel := range ApplicationFiles {
		if err := ctx.Err(); err != nil {
			return sum, err
		}
		appSrc := filepath.Join(srcDir, "application", filepath.FromSlash(appRel))
		data, err := os.ReadFile(appSrc)
		if err != nil {
			return sum, fmt.Errorf("make: missing application/%s: %w", appRel, err)
		}
		if appRel == "README.md" {
			rendered, err := renderReadme(string(data), entries)
			if err != nil {
				return sum, err
			}
			data = []byte(rendered)
		}
		if err := writeFileClean(ctx, filepath.Join(stageDir, filepath.FromSlash(appRel)), data, 0o644); err != nil {
			return sum, err
		}
		sum.ReplacedAppFiles++
	}

	// Step 7: make the root go.mod and go.sum true without adding or changing any require line (000a D-12 step 7).
	droppedTools, err := tidyPublishedRootModule(ctx, srcDir, stageDir)
	if err != nil {
		return sum, err
	}
	sum.DroppedRootTools = droppedTools

	// Steps 7 to 9: no other module's two files differ; the staged tree builds, is formatted, is vetted and passes every
	// suite the application's own workflow runs; and the check passes on it with all its rules.
	mods, err := sameModuleFiles(ctx, srcDir, stageDir)
	if err != nil {
		return sum, err
	}
	key, err := ReadKey(ctx, srcDir)
	if err != nil {
		return sum, fmt.Errorf("make: the key at %s: %w", repoAbs, err)
	}
	// The folder of the run, where a step keeps what another reads. A real run has one of its own, outside the staged
	// tree and gone with it; a caller that gives a runner may give the folder, and its runner is asked in it where the
	// list names the folder by its token.
	run, runDir := opts.Run, opts.RunFolder
	if run == nil {
		run, runDir = runCommand, filepath.Join(workRoot, "run")
	}
	if runDir != "" {
		if err := os.MkdirAll(runDir, 0o755); err != nil {
			return sum, err
		}
		run = inFolder(run, runDir)
	}
	if sum.Ran, err = prove(ctx, stageDir, runDir, key, mods, run); err != nil {
		return sum, err
	}

	// Step 10: the staged tree is written to outAbs only now that every step succeeded.
	if err := copyDirContents(ctx, stageDir, outAbs); err != nil {
		return sum, fmt.Errorf("make: write output %s: %w", outAbs, err)
	}
	return sum, nil
}

// cleanGoSource removes switch lines, //lint:ignore lines, and sink markers from a kept Go file. A switch line is live code
// whose line comment is exactly //switch, and it is dropped whole (001a D-7, step 4). If any line changes, the file is
// formatted with go/format.Source; otherwise the original bytes are returned untouched.
func cleanGoSource(rel string, src []byte) (out []byte, switches, lintIgnores, sinkMarkers int, err error) {
	lines := strings.Split(string(src), "\n")
	kept := make([]string, 0, len(lines))
	changed := false
	for _, line := range lines {
		// 4. Drop every switch line: each line whose line comment is exactly //switch, whole.
		if marks.IsSwitch(line) {
			switches++
			changed = true
			continue
		}
		if marks.IsLintIgnore(line) {
			lintIgnores++
			changed = true
			continue
		}
		if _, at, ok := marks.Sink(line); ok {
			sinkMarkers++
			changed = true
			trimmed := strings.TrimRight(line[:at], " \t")
			if strings.TrimSpace(trimmed) == "" {
				continue
			}
			kept = append(kept, trimmed)
			continue
		}
		kept = append(kept, line)
	}
	if !changed {
		return src, 0, 0, 0, nil
	}
	joined := []byte(strings.Join(kept, "\n"))
	formatted, err := format.Source(joined)
	if err != nil {
		return nil, switches, lintIgnores, sinkMarkers, fmt.Errorf("%s: gofmt after stripping: %w", rel, err)
	}
	return formatted, switches, lintIgnores, sinkMarkers, nil
}

// tidyPublishedRootModule drops tool directives whose local packages were removed (such as tools/publish) from the
// staged root go.mod, runs go mod tidy with GOWORK=off, and verifies that no require line was added or changed version.
func tidyPublishedRootModule(ctx context.Context, srcDir, stageDir string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(stageDir, "go.mod")); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	origMod, err := modules.Read(ctx, srcDir)
	if err != nil {
		return nil, fmt.Errorf("make: read source root go.mod: %w", err)
	}
	origReqs := map[string]string{}
	for _, r := range origMod.Require {
		origReqs[r.Path] = r.Version
	}

	var dropped []string
	var editArgs []string
	for _, t := range origMod.Tool {
		relPkg, ok := strings.CutPrefix(t.Path, origMod.Module.Path+"/")
		if !ok {
			continue
		}
		if _, err := os.Stat(filepath.Join(stageDir, filepath.FromSlash(relPkg))); errors.Is(err, os.ErrNotExist) {
			dropped = append(dropped, t.Path)
			editArgs = append(editArgs, "-droptool="+t.Path)
		}
	}
	if len(editArgs) > 0 {
		args := append([]string{"mod", "edit"}, editArgs...)
		if err := runGo(ctx, stageDir, args...); err != nil {
			return nil, fmt.Errorf("make: drop removed tools from root go.mod: %w", err)
		}
	}
	if err := runGo(ctx, stageDir, "mod", "tidy"); err != nil {
		return nil, fmt.Errorf("make: go mod tidy in published root: %w", err)
	}
	newMod, err := modules.Read(ctx, stageDir)
	if err != nil {
		return nil, fmt.Errorf("make: read published root go.mod: %w", err)
	}
	for _, r := range newMod.Require {
		origVer, existed := origReqs[r.Path]
		if !existed {
			return nil, fmt.Errorf("make: published root go.mod added require %s %s", r.Path, r.Version)
		}
		if origVer != r.Version {
			return nil, fmt.Errorf("make: published root go.mod changed require %s from %s to %s", r.Path, origVer, r.Version)
		}
	}
	return dropped, nil
}

// changedTracked gives the path of each tracked file that git status --porcelain lists as changed, in its order: a line
// of it is two columns, a space and the path, which for a rename is the old path, an arrow and the new.
func changedTracked(status string) []string {
	var paths []string
	for _, line := range strings.Split(status, "\n") {
		if len(line) > 3 {
			paths = append(paths, line[3:])
		}
	}
	return paths
}

func gitOutput(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return stdout.String(), nil
}

func runGo(ctx context.Context, dir string, args ...string) error {
	_, err := goOutput(ctx, dir, "go", args...)
	return err
}
