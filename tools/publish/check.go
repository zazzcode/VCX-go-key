// key-only: tools/publish/check.go

package main

import (
	"cmp"
	"context"
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
			if reason := checkForbiddenPath(relSlash); reason != "" {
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
		if reason := checkForbiddenPath(relSlash); reason != "" {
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

func findForbiddenIDInPath(relSlash string) string {
	for _, m := range reIDShape.FindAllStringSubmatch(relSlash, -1) {
		if !isAllowedIDToken(m[1], false) {
			return m[1]
		}
	}
	for _, m := range reFamilyID.FindAllStringSubmatch(relSlash, -1) {
		if !isAllowedIDToken(strings.ToUpper(m[1]), false) {
			return m[1]
		}
	}
	return ""
}

func checkFileBytes(relSlash string, data []byte) []Finding {
	var findings []Finding
	isGo := strings.HasSuffix(relSlash, ".go")
	isApp := isApplicationFile(relSlash)
	isReadme := relSlash == "README.md"

	lines := strings.Split(string(data), "\n")
	for i, raw := range lines {
		lineNo := i + 1
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimSpace(line)

		if reKeyOnlyLine.MatchString(trimmed) {
			findings = append(findings, Finding{
				Rule:    "key-only-marker",
				File:    relSlash,
				Line:    lineNo,
				Message: "key-only marker line survived",
			})
		}
		if reSwitchLine.MatchString(line) {
			findings = append(findings, Finding{
				Rule:    "switch-line",
				File:    relSlash,
				Line:    lineNo,
				Message: "switch line survived",
			})
		}
		if reLintIgnore.MatchString(line) {
			findings = append(findings, Finding{
				Rule:    "lint-ignore",
				File:    relSlash,
				Line:    lineNo,
				Message: "//lint:ignore line survived",
			})
		}
		if reSinkMarker.MatchString(line) {
			findings = append(findings, Finding{
				Rule:    "sink-marker",
				File:    relSlash,
				Line:    lineNo,
				Message: "sink marker comment survived",
			})
		}
		if isGo && reCounterpart.MatchString(line) {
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
		if isApp {
			findings = append(findings, checkLineIDTokens(relSlash, lineNo, line, isReadme, "application-id")...)
		}
	}

	if isGo {
		findings = append(findings, checkGoCommentIDs(relSlash, data)...)
	}
	return findings
}

func checkLineIDTokens(relSlash string, lineNo int, text string, allowCWE bool, rule string) []Finding {
	var out []Finding
	seen := map[string]bool{}
	for _, m := range reIDShape.FindAllStringSubmatch(text, -1) {
		tok := m[1]
		if isAllowedIDToken(tok, allowCWE) || seen[tok] {
			continue
		}
		seen[tok] = true
		out = append(out, Finding{
			Rule:    rule,
			File:    relSlash,
			Line:    lineNo,
			Message: fmt.Sprintf("scenario ID token %q", tok),
		})
	}
	for _, m := range reFamilyID.FindAllStringSubmatch(text, -1) {
		tok := m[1]
		upper := strings.ToUpper(tok)
		if isAllowedIDToken(upper, allowCWE) || seen[tok] || seen[upper] {
			continue
		}
		seen[tok] = true
		out = append(out, Finding{
			Rule:    rule,
			File:    relSlash,
			Line:    lineNo,
			Message: fmt.Sprintf("scenario ID token %q", tok),
		})
	}
	return out
}

// checkGoCommentIDs scans Go comments with go/scanner and reports any catalogue ID token (allowlisted tokens aside).
func checkGoCommentIDs(relSlash string, data []byte) []Finding {
	fset := token.NewFileSet()
	file := fset.AddFile(relSlash, fset.Base(), len(data))
	var s scanner.Scanner
	var findings []Finding
	s.Init(file, data, nil, scanner.ScanComments)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT {
			continue
		}
		baseLine := fset.Position(pos).Line
		for off, sub := range strings.Split(lit, "\n") {
			findings = append(findings, checkLineIDTokens(relSlash, baseLine+off, sub, false, "catalogue-id-comment")...)
		}
	}
	return findings
}
