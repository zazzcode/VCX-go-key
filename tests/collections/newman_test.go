package collections

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// newmanVersion is the version of Newman that npx is asked for: the newest the npm registry named on 2026-12-11, and
// the first lab's.
const newmanVersion = "6.2.3"

// A runner runs one command in a directory and answers what it wrote to its two streams; one that fails is an error
// naming the command with the last of what it wrote. The suite takes it as a value, so that no unit test runs Newman.
type runner func(ctx context.Context, dir, name string, args ...string) (string, error)

// tail is how many lines of what a command wrote an error carries.
const tail = 30

// runCommand is the runner of a real run.
func runCommand(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return string(out), ctx.Err()
		}
		return string(out), fmt.Errorf("%s %s: %w:\n%s", name, strings.Join(args, " "), err, lastLines(string(out), tail))
	}
	return string(out), nil
}

// lastLines gives the last n lines of what a command wrote.
func lastLines(out string, n int) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// A failure is one assertion of a request that did not hold, or a request that did not go through.
type failure struct {
	Request string
	Test    string // the assertion's name; empty for a request that did not go through
	Message string
}

// String is the failure on one line: the request, its assertion and what was found.
func (f failure) String() string {
	if f.Test == "" {
		return f.Request + ": " + f.Message
	}
	return f.Request + ": " + f.Test + ": " + f.Message
}

// A reading is what one run of a collection comes to: the requests Newman made, the assertions it ran, and each that did
// not hold, with the request it is of.
type reading struct {
	Requests   int
	Assertions int
	Failures   []failure
}

// readReport reads what Newman wrote of one run to its JSON reporter. A failure the reporter lists without its request
// is the error a request ended with, and is given the request whose error it is; a request that did not go through and
// is named by no failure is one of its own.
func readReport(file string) (out reading, err error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return out, err
	}
	var report struct {
		Run struct {
			Stats struct {
				Assertions struct {
					Total int `json:"total"`
				} `json:"assertions"`
			} `json:"stats"`
			Failures []struct {
				Source struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"source"`
				Error struct {
					Test    string `json:"test"`
					Message string `json:"message"`
				} `json:"error"`
			} `json:"failures"`
			Executions []struct {
				Item struct {
					Name string `json:"name"`
				} `json:"item"`
				RequestError string `json:"requestError"`
			} `json:"executions"`
		} `json:"run"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return out, fmt.Errorf("%s: not what Newman's reporter writes: %w", filepath.Base(file), err)
	}
	for _, one := range report.Run.Failures {
		f := failure{Request: one.Source.Name, Test: one.Error.Test, Message: one.Error.Message}
		if f.Request == "" {
			for _, made := range report.Run.Executions {
				if made.RequestError == f.Message {
					f.Request = made.Item.Name
				}
			}
		}
		out.Failures = append(out.Failures, f)
	}
	for _, made := range report.Run.Executions {
		if made.RequestError == "" || slices.ContainsFunc(out.Failures, func(f failure) bool { return f.Request == made.Item.Name && f.Message == made.RequestError }) {
			continue
		}
		out.Failures = append(out.Failures, failure{Request: made.Item.Name, Message: made.RequestError})
	}
	out.Requests, out.Assertions = len(report.Run.Executions), report.Run.Stats.Assertions.Total
	return out, nil
}

// An outcome is one collection under Newman: what it wrote, how many requests were made and which assertions did not
// hold.
type outcome struct {
	Collection string
	Last       string // the last line Newman wrote
	reading           // what its report says of the run
}

// under runs one collection under Newman: by npx, at the version named, with the environment of the run, from dir, where
// its report is written. A run whose report cannot be read is an error naming the collection with the last of what
// Newman wrote. A Newman that ends with another status and lists nothing names what it wrote as the one failure.
func under(ctx context.Context, run runner, dir, collection, environment string) (outcome, error) {
	report := filepath.Join(dir, "report.json")
	args := []string{"--yes", "newman@" + newmanVersion, "run", collection, "-e", environment,
		"--reporters", "cli,json", "--reporter-json-export", report, "--color", "off", "--disable-unicode"}
	wrote, ended := run(ctx, dir, "npx", args...)
	out := outcome{Collection: filepath.Base(collection), Last: lastLines(wrote, 1)}
	read, err := readReport(report)
	if err != nil {
		if ended == nil {
			ended = err
		}
		return out, fmt.Errorf("%s under Newman: %w; the last of what it wrote:\n%s", out.Collection, ended, lastLines(wrote, tail))
	}
	out.reading = read
	if ended != nil && len(read.Failures) == 0 {
		out.Failures = append(out.Failures, failure{Message: "Newman ended with " + lastLines(ended.Error(), 1)})
	}
	return out, nil
}

// A fake is a runner that runs nothing: it keeps each command it was asked, writes its report where the command names
// it, and answers the error it is given.
type fake struct {
	calls  []string
	report string // written where the command names its report; nothing when empty
	err    error  // answered with what it wrote
}

func (f *fake) run(_ context.Context, _ string, name string, args ...string) (string, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	for i, one := range args {
		if i > 0 && args[i-1] == "--reporter-json-export" && f.report != "" {
			if err := os.WriteFile(one, []byte(f.report), 0o600); err != nil {
				return "", err
			}
		}
	}
	return "a line of what Newman wrote\nthe last line of what Newman wrote\n", f.err
}

// TestAnAssertionThatDidNotHoldIsReadWithItsRequest: what Newman's reporter writes of three requests, an assertion that
// did not hold and two requests that did not go through, is read as three requests, the count of its assertions and
// four failures, each with its request; a failure listed without its request is given the request whose error it is.
func TestAnAssertionThatDidNotHoldIsReadWithItsRequest(t *testing.T) {
	report := `{"run": {"stats": {"assertions": {"total": 7}}, "failures": [
		{"source": {"id": "one", "name": "Health"}, "error": {"test": "answers 200", "message": "expected 200 to be 500"}},
		{"error": {"name": "Error", "message": "Error: nothing listens there"}},
		{"source": {"id": "two", "name": "Reset"}, "error": {"name": "JSONError", "message": "\"undefined\" is not valid JSON"}}
	], "executions": [
		{"item": {"name": "Health"}, "requestError": null},
		{"item": {"name": "Reset"}, "requestError": "Error: nothing listens there"},
		{"item": {"name": "Ticker"}, "requestError": "Error: the answer never came"}
	]}}`
	file := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(file, []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readReport(file)
	want := []failure{
		{Request: "Health", Test: "answers 200", Message: "expected 200 to be 500"},
		{Request: "Reset", Message: "Error: nothing listens there"},
		{Request: "Reset", Message: "\"undefined\" is not valid JSON"},
		{Request: "Ticker", Message: "Error: the answer never came"},
	}
	if err != nil || got.Requests != 3 || got.Assertions != 7 || !slices.Equal(got.Failures, want) {
		t.Errorf("the report reads as %+v, %v; 3 requests, 7 assertions and the failures %+v were expected", got, err, want)
	}
	if _, err := readReport(filepath.Join(t.TempDir(), "gone.json")); err == nil {
		t.Errorf("a report that is not there reads without an error")
	}
}

// TestOneCollectionIsRunOnceByNewmanWithTheEnvironmentOfTheRun: npx is asked once, for Newman at the version named, with
// the collection, the environment and a report in the folder of the run; and the outcome is read from that report.
func TestOneCollectionIsRunOnceByNewmanWithTheEnvironmentOfTheRun(t *testing.T) {
	f := &fake{report: `{"run": {"stats": {"assertions": {"total": 2}}, "failures": [], "executions": [{"item": {"name": "Health"}}]}}`}
	dir := t.TempDir()
	out, err := under(t.Context(), f.run, dir, filepath.Join(dir, "a.postman_collection.json"), filepath.Join(dir, "environment.json"))
	want := "npx --yes newman@" + newmanVersion + " run " + filepath.Join(dir, "a.postman_collection.json") + " -e " + filepath.Join(dir, "environment.json") +
		" --reporters cli,json --reporter-json-export " + filepath.Join(dir, "report.json") + " --color off --disable-unicode"
	if err != nil || len(f.calls) != 1 || f.calls[0] != want {
		t.Errorf("Newman was asked %q, %v; once, as %q, was expected", f.calls, err, want)
	}
	if out.Collection != "a.postman_collection.json" || out.Requests != 1 || out.Assertions != 2 || len(out.Failures) != 0 || out.Last != "the last line of what Newman wrote" {
		t.Errorf("the outcome is %+v; one request, two assertions, no failure and Newman's last line were expected", out)
	}
}

// TestARunWhoseReportCannotBeReadIsAnErrorNamingWhatNewmanWrote: with no report written, the collection is named with the
// last of what Newman wrote, whether Newman ended well or ill; and one that ends ill, listing nothing, has that as its
// one failure.
func TestARunWhoseReportCannotBeReadIsAnErrorNamingWhatNewmanWrote(t *testing.T) {
	for _, ended := range []error{nil, errors.New("exit status 1")} {
		dir := t.TempDir()
		if _, err := under(t.Context(), (&fake{err: ended}).run, dir, filepath.Join(dir, "a.postman_collection.json"), ""); err == nil ||
			!strings.Contains(err.Error(), "a.postman_collection.json under Newman") || !strings.Contains(err.Error(), "the last line of what Newman wrote") {
			t.Errorf("with Newman ending %v: %v; an error naming the collection and its last line was expected", ended, err)
		}
	}
	f := &fake{err: errors.New("exit status 1"), report: `{"run": {"failures": [], "executions": [{"item": {"name": "Health"}}]}}`}
	dir := t.TempDir()
	out, err := under(t.Context(), f.run, dir, filepath.Join(dir, "a.postman_collection.json"), "")
	if err != nil || len(out.Failures) != 1 || !strings.Contains(out.Failures[0].Message, "exit status 1") {
		t.Errorf("Newman ending ill and listing nothing: %+v, %v; one failure naming how it ended was expected", out, err)
	}
}

// TestTheRealRunnerNamesACommandThatFailsWithItsLastLines: the runner of a real run answers what a command wrote, and for
// one that fails an error naming the command with the last of what it wrote.
func TestTheRealRunnerNamesACommandThatFailsWithItsLastLines(t *testing.T) {
	dir := t.TempDir()
	if out, err := runCommand(t.Context(), dir, "go", "version"); err != nil || !strings.HasPrefix(out, "go version") {
		t.Errorf("go version: %q, %v", out, err)
	}
	_, err := runCommand(t.Context(), dir, "go", "no-such-command")
	if err == nil || !strings.Contains(err.Error(), "go no-such-command") || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("a command that fails: %v; the command and what it wrote were expected", err)
	}
}
