// key-only: tools/publish/check.go

package main

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// Finding is one violation reported by publish check, naming the rule, file, and 1-based line (0 for path-level issues).
type Finding struct {
	Rule    string
	File    string
	Line    int
	Message string
}

func (f Finding) String() string {
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d: [%s] %s", f.File, f.Line, f.Rule, f.Message)
	}
	return fmt.Sprintf("%s: [%s] %s", f.File, f.Rule, f.Message)
}

// Check scans a published tree and returns every finding that violates the clean-repository rules.
// It skips .git/ so it can check both a plain make output directory and a git clone of VCX-go.
func Check(ctx context.Context, dir string) ([]Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("check: resolve %q: %w", dir, err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("check: stat %s: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("check: %s is not a directory", root)
	}

	var findings []Finding
	present := map[string]bool{}

	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == "." {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if relSlash == ".git" {
				return filepath.SkipDir
			}
			if reason := marks.ForbiddenDirectory(relSlash); reason != "" {
				findings = append(findings, Finding{Rule: "dropped-path", File: relSlash, Message: reason})
				return filepath.SkipDir
			}
			if tok := findForbiddenIDInPath(relSlash); tok != "" {
				findings = append(findings, Finding{
					Rule:    "catalogue-id-path",
					File:    relSlash,
					Message: fmt.Sprintf("path contains scenario ID token %q", tok),
				})
			}
			return nil
		}

		present[relSlash] = true
		if reason := marks.CheckForbiddenPath(relSlash); reason != "" {
			findings = append(findings, Finding{Rule: "dropped-path", File: relSlash, Message: reason})
			return nil
		}
		if tok := findForbiddenIDInPath(relSlash); tok != "" {
			findings = append(findings, Finding{
				Rule:    "catalogue-id-path",
				File:    relSlash,
				Message: fmt.Sprintf("path contains scenario ID token %q", tok),
			})
		}

		data, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("check: read %s: %w", relSlash, err)
		}
		findings = append(findings, checkFileBytes(relSlash, data)...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, req := range ApplicationFiles {
		if !present[req] {
			findings = append(findings, Finding{
				Rule:    "missing-application-file",
				File:    req,
				Message: "required application file is missing",
			})
		}
	}

	slices.SortFunc(findings, func(a, b Finding) int {
		if c := cmp.Compare(a.File, b.File); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Line, b.Line); c != 0 {
			return c
		}
		return cmp.Compare(a.Rule, b.Rule)
	})
	return findings, nil
}

// findForbiddenIDInPath names the first ID token of a path that the allow-list does not pass, or "".
func findForbiddenIDInPath(relSlash string) string {
	for _, tok := range marks.IDTokens(relSlash) {
		if !marks.IsAllowedIDToken(strings.ToUpper(tok), false) {
			return tok
		}
	}
	return ""
}

func checkFileBytes(relSlash string, data []byte) []Finding {
	var findings []Finding
	isGo := strings.HasSuffix(relSlash, ".go")
	isReadme := relSlash == "README.md"

	lines := strings.Split(string(data), "\n")
	for i, raw := range lines {
		lineNo := i + 1
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimSpace(line)

		if marks.IsKeyOnlyLine(trimmed) {
			findings = append(findings, Finding{
				Rule:    "key-only-marker",
				File:    relSlash,
				Line:    lineNo,
				Message: "key-only marker line survived",
			})
		}
		if marks.IsSwitch(line) {
			findings = append(findings, Finding{
				Rule:    "switch-line",
				File:    relSlash,
				Line:    lineNo,
				Message: "switch line survived",
			})
		}
		if marks.IsLintIgnore(line) {
			findings = append(findings, Finding{
				Rule:    "lint-ignore",
				File:    relSlash,
				Line:    lineNo,
				Message: "//lint:ignore line survived",
			})
		}
		if _, _, ok := marks.Sink(line); ok {
			findings = append(findings, Finding{
				Rule:    "sink-marker",
				File:    relSlash,
				Line:    lineNo,
				Message: "sink marker comment survived",
			})
		}
		if isGo && strings.Contains(strings.ToLower(line), "counterpart") {
			findings = append(findings, Finding{
				Rule:    "counterpart-word",
				File:    relSlash,
				Line:    lineNo,
				Message: "Go file names a counterpart",
			})
		}
		if isReadme && strings.Contains(line, ReadmeWeaknessesMarker) {
			findings = append(findings, Finding{
				Rule:    "unrendered-readme",
				File:    relSlash,
				Line:    lineNo,
				Message: "unrendered weaknesses marker in README.md",
			})
		}
		// A catalogue ID, as a whole word and in any case, is refused in every file read as bytes (000a D-13, rule 5):
		// a comment, a test's name, a document, a request. The allow-list passes a token of the same shape; CWE-<n> is
		// passed in README.md alone, where the rendered list names it. The check reads a substring of a Go file for the
		// word counterpart in any case, a plural and an identifier holding it alike (001-foundation, section 5).
		findings = append(findings, checkLineIDTokens(relSlash, lineNo, line, isReadme, "catalogue-id")...)
	}
	return findings
}

// checkLineIDTokens names, once each, the ID tokens of a line that the allow-list does not pass. A token found by
// both shapes, in capitals and in another case, is named once.
func checkLineIDTokens(relSlash string, lineNo int, text string, allowCWE bool, rule string) []Finding {
	var out []Finding
	seen := map[string]bool{}
	for _, tok := range marks.IDTokens(text) {
		upper := strings.ToUpper(tok)
		if marks.IsAllowedIDToken(upper, allowCWE) || seen[tok] || seen[upper] {
			continue
		}
		seen[tok], seen[upper] = true, true
		out = append(out, Finding{
			Rule:    rule,
			File:    relSlash,
			Line:    lineNo,
			Message: fmt.Sprintf("scenario ID token %q", tok),
		})
	}
	return out
}
