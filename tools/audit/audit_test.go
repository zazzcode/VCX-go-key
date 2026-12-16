// key-only: tools/audit/audit_test.go

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// held is what a snapshot written into a lab decodes to.
func held(t *testing.T, data []byte) *Snapshot {
	t.Helper()
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		t.Fatalf("the snapshot is not what update writes: %v\n%s", err, data)
	}
	return &snapshot
}

func TestCheckIsSilentWhenTheReductionIsTheSnapshot(t *testing.T) {
	l := newLab(t, ".", "accounts", "internal/one")
	l.answers["."] = answerThree
	l.answers["accounts"] = answerStandardLibrary
	tool := l.tool()
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("update: %v and %q", err, problems)
	}
	l.asked = nil
	problems, err := tool.Check(t.Context())
	if err != nil || len(problems) > 0 {
		t.Fatalf("check: %v and %q", err, problems)
	}
	if text(t, l.asked) != text(t, []string{".", "accounts", "internal/one"}) {
		t.Fatalf("the modules asked of the runner are %s", text(t, l.asked))
	}
	if tool.rows != 4 {
		t.Fatalf("the reading counts %d row(s), and is to count 4", tool.rows)
	}
}

func TestUpdateTwiceWritesTheSameBytes(t *testing.T) {
	l := newLab(t, ".", "accounts")
	l.answers["."] = answerThree
	l.answers["accounts"] = answerStandardLibraryAlone
	tool := l.tool()
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("the first update: %v and %q", err, problems)
	}
	first := l.file(t)
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("the second update: %v and %q", err, problems)
	}
	second := l.file(t)
	l.answers["."] = answerThreeOtherOrder // the same findings, in another order
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("the third update: %v and %q", err, problems)
	}
	third := l.file(t)
	if !bytes.Equal(first, second) || !bytes.Equal(first, third) {
		t.Fatalf("two runs over one tree write other bytes:\n%s\n%s\n%s", first, second, third)
	}
	if !bytes.HasPrefix(first, []byte("{\n  \"modules\": {\n    \".\": [\n")) || !bytes.HasSuffix(first, []byte("\"retired\": []\n}\n")) {
		t.Fatalf("the file is not indented by two spaces, in order, with a newline at the end:\n%s", first)
	}
}

func TestCheckNamesARowWithoutReachability(t *testing.T) {
	l := newLab(t, "accounts")
	l.answers["accounts"] = answerThree
	blank := rowCalled
	blank.Reachability = ""
	spelled := rowImported
	spelled.Reachability = "reached"
	l.hold(t, snapshotOf(map[string][]Row{"accounts": {blank, spelled, rowRequired}}))
	problems, err := l.tool().Check(t.Context())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	want := []string{
		`accounts: example.org/token/v4 v4.5.0: GO-2024-0001 differs: the snapshot says fixed v4.5.1, nothing; govulncheck says fixed v4.5.1, called`,
		`accounts: example.org/token/v4 v4.5.0: GO-2024-0001 has no reachability: it says "", and a row says called, imported or required`,
		`accounts: example.org/store/v2 v2.3.0: GO-2025-0002 differs: the snapshot says fixed v2.4.0, reached; govulncheck says fixed v2.4.0, imported`,
		`accounts: example.org/store/v2 v2.3.0: GO-2025-0002 has no reachability: it says "reached", and a row says called, imported or required`,
	}
	if text(t, problems) != text(t, want) {
		t.Fatalf("check names\n  %s\nand not\n  %s", text(t, problems), text(t, want))
	}
}

func TestCheckNamesEachRowThatDiffers(t *testing.T) {
	l := newLab(t, ".", "accounts")
	l.answers["accounts"] = answerChanged
	l.hold(t, snapshotOf(map[string][]Row{"accounts": {rowRequired, rowImported, rowCalled}, "trading": nil}))
	problems, err := l.tool().Check(t.Context())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	want := []string{
		`.: a module govulncheck read and the snapshot does not hold`,
		`accounts: example.org/store/v2 v2.3.0: GO-2025-0002 is in the snapshot and is no longer reported`,
		`accounts: example.org/token/v4 v4.5.0: GO-2024-0001 differs: the snapshot says fixed v4.5.1, called; govulncheck says fixed v4.5.1, imported`,
		`accounts: example.org/xml v1.0.0: GO-2027-0005 is reported and is not in the snapshot`,
		`trading: a module of the snapshot that govulncheck did not read`,
	}
	if text(t, problems) != text(t, want) {
		t.Fatalf("check names\n  %s\nand not\n  %s", text(t, problems), text(t, want))
	}
}

func TestUpdateAddsAnAdvisoryFreely(t *testing.T) {
	l := newLab(t, "accounts")
	tool := l.tool()
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("update without a snapshot: %v and %q", err, problems)
	}
	l.hold(t, snapshotOf(map[string][]Row{"accounts": {rowCalled}}))
	l.answers["accounts"] = answerThree
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("update with two advisories more: %v and %q", err, problems)
	}
	snapshot := held(t, l.file(t))
	if text(t, snapshot.Modules) != text(t, map[string][]Row{"accounts": {rowRequired, rowImported, rowCalled}}) || len(snapshot.Retired) != 0 {
		t.Fatalf("the snapshot holds %s", text(t, snapshot))
	}
}

func TestUpdateRefusesAndWritesNothingWhenOneIsGoneAndNotNamed(t *testing.T) {
	l := newLab(t, ".", "accounts")
	l.hold(t, snapshotOf(map[string][]Row{".": {rowLibrary}, "accounts": {rowLibrary, rowCalled}}))
	kept := l.file(t)
	l.answers["."] = answerNothing // the standard library's advisory is gone in both modules
	l.answers["accounts"] = answerThree
	problems, err := l.tool().Update(t.Context(), nil)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	want := []string{"GO-2026-0004 is no longer reported in ., accounts; if that is intended, name it with -retire GO-2026-0004"}
	if text(t, problems) != text(t, want) {
		t.Fatalf("update names\n  %s\nand not\n  %s", text(t, problems), text(t, want))
	}
	if !bytes.Equal(l.file(t), kept) {
		t.Fatal("the snapshot was written, and nothing was to be")
	}
}

func TestRetireLetsAnAdvisoryGoAndTheSnapshotKeepsIt(t *testing.T) {
	l := newLab(t, ".", "accounts")
	l.hold(t, snapshotOf(map[string][]Row{".": {rowLibrary}, "accounts": {rowLibrary, rowCalled}}))
	l.answers["."] = answerNothing
	l.answers["accounts"] = answerThree
	tool := l.tool()
	if problems, err := tool.Update(t.Context(), []string{"GO-2026-0004"}); err != nil || len(problems) > 0 {
		t.Fatalf("update with the advisory named: %v and %q", err, problems)
	}
	letGo := []LetGo{{In: ".", Row: rowLibrary}, {In: "accounts", Row: rowLibrary}}
	kept := &Snapshot{Modules: map[string][]Row{".": {}, "accounts": {rowRequired, rowImported, rowCalled}}, Retired: letGo}
	if text(t, held(t, l.file(t))) != text(t, kept) || tool.letGo != 2 {
		t.Fatalf("the snapshot holds %s and %d row(s) let go", text(t, held(t, l.file(t))), tool.letGo)
	}
	if problems, err := tool.Check(t.Context()); err != nil || len(problems) > 0 {
		t.Fatalf("check after it: %v and %q", err, problems)
	}
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("update again: the rows let go stay, and no advisory is gone any more: %v and %q", err, problems)
	}
	l.answers["accounts"] = answerThree + libraryFindings // reported again: a finding again
	problems, err := tool.Check(t.Context())
	wantProblem := `accounts: stdlib go1.27.3: GO-2026-0004 is reported and is not in the snapshot`
	if err != nil || text(t, problems) != text(t, []string{wantProblem}) {
		t.Fatalf("check names %q and %v, and is to name the advisory reported again", problems, err)
	}
	if problems, err := tool.Update(t.Context(), nil); err != nil || len(problems) > 0 {
		t.Fatalf("update: %v and %q", err, problems)
	}
	again := held(t, l.file(t))
	rows := []Row{rowRequired, rowImported, rowCalled, rowLibrary}
	if text(t, again.Retired) != text(t, letGo[:1]) || text(t, again.Modules["accounts"]) != text(t, rows) {
		t.Fatalf("reported again, the row is a finding again and leaves the retired: %s", text(t, again))
	}
}

func TestAnIDNamedThatIsNotGoneIsRefused(t *testing.T) {
	l := newLab(t, ".", "accounts")
	l.hold(t, snapshotOf(map[string][]Row{".": {rowLibrary}, "accounts": {rowCalled}}))
	kept := l.file(t)
	l.answers["."] = answerNothing
	l.answers["accounts"] = answerThree
	problems, err := l.tool().Update(t.Context(), []string{"GO-2026-0004", "GO-2025-0002"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	want := []string{"GO-2025-0002 is named with -retire and is not gone: there is nothing to retire"}
	if text(t, problems) != text(t, want) {
		t.Fatalf("update names\n  %s\nand not\n  %s", text(t, problems), text(t, want))
	}
	if !bytes.Equal(l.file(t), kept) {
		t.Fatal("the snapshot was written, and nothing was to be")
	}
	l.hold(t, snapshotOf(map[string][]Row{".": {rowLibrary, rowCalled}, "accounts": {rowCalled}}))
	problems, err = l.tool().Update(t.Context(), nil)
	want = []string{
		"GO-2024-0001 is no longer reported in .; if that is intended, name it with -retire GO-2024-0001",
		"GO-2026-0004 is no longer reported in .; if that is intended, name it with -retire GO-2026-0004",
	}
	if err != nil || text(t, problems) != text(t, want) {
		t.Fatalf("two gone and none named: %v and\n  %s\nand not\n  %s", err, text(t, problems), text(t, want))
	}
}

func TestAModuleThatCannotBeReadIsNamedAndNothingIsWritten(t *testing.T) {
	l := newLab(t, ".", "accounts", "trading")
	l.hold(t, snapshotOf(map[string][]Row{".": {rowLibrary}}))
	kept := l.file(t)
	l.answers["."] = answerThree
	l.lost["accounts"] = true
	l.answers["trading"] = "go: downloading example.org/one@v1.0.0\n"
	lost := "accounts: govulncheck ended with exit status 2: a package cannot be loaded"
	illRead := "trading: govulncheck wrote what is not its JSON: "
	for _, read := range []func(context.Context) ([]string, error){
		func(ctx context.Context) ([]string, error) { return l.tool().Update(ctx, nil) },
		l.tool().Check,
	} {
		l.asked = nil
		problems, err := read(t.Context())
		if err != nil || len(problems) != 2 || problems[0] != lost || !strings.HasPrefix(problems[1], illRead) {
			t.Fatalf("the problems are %q and %v", problems, err)
		}
		if text(t, l.asked) != text(t, []string{".", "accounts", "trading"}) {
			t.Fatalf("a module that cannot be read hides the others: %s", text(t, l.asked))
		}
	}
	if !bytes.Equal(l.file(t), kept) {
		t.Fatal("the snapshot was written, and nothing was to be")
	}
}
