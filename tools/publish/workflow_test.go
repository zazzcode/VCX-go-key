// key-only: tools/publish/workflow_test.go

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// aCommand is what the application's workflow runs of go: the command with its arguments, where, whether the job goes
// on when the command fails, and the file its output is kept in when its line of run hands it to a file.
type aCommand struct {
	where string   // "each", the services of its matrix, or the working directory of its step
	args  []string // the command and its arguments, as it runs and as the list holds it
	into  string   // the file the command's output is redirected to; "" when none is
	keeps bool     // continue-on-error: the job goes on when the command fails
}

// goWords are the first words of a line of run that the reader reads without `go` before them: gofmt, and the tools of
// the root module the workflow names by their own name.
var goWords = []string{"gofmt", "staticcheck", "buf", "parity"}

// asTheShellReads is a word of a line of run without the double quotes the shell would take off it, when a pair closes
// around the whole of it.
func asTheShellReads(word string) string {
	if len(word) > 1 && strings.HasPrefix(word, `"`) && strings.HasSuffix(word, `"`) {
		return word[1 : len(word)-1]
	}
	return word
}

// workflowCommands reads what the workflow runs of go: each line of run that is a command of go, on a line of its own or
// among the lines of the block that follows one, by the working directory of its step and the service matrix of its job.
// A command is given as it runs, as the list holds it; a line that hands the command's output to a file names the file
// too, and each word as the shell reads it. A line of run of its own that is no command of go is given apart, unread; the
// other lines of a block are the runner's setup, and are not read.
func workflowCommands(text string) (commands []aCommand, unread []string) {
	var services []string
	for _, line := range strings.Split(text, "\n") {
		if list, is := strings.CutPrefix(strings.TrimSpace(line), "service: ["); is {
			services = strings.Split(strings.TrimSuffix(list, "]"), ", ")
		}
	}
	where, keeps, block := ".", false, -1
	read := func(line string, alone bool) {
		inEach := strings.HasPrefix(line, "go tool each ")
		command, into, redirected := strings.Cut(line, " > ")
		args := strings.Fields(command)
		switch {
		case len(args) == 0:
			return
		case inEach: // what follows "--" is the command as it runs
			args = args[4:]
		case args[0] == "go" && len(args) > 2 && args[1] == "tool":
			args = args[2:]
		case args[0] != "go" && !slices.Contains(goWords, args[0]):
			if alone {
				unread = append(unread, line)
			}
			return
		}
		for i, word := range args {
			args[i] = asTheShellReads(word)
		}
		at := where
		if inEach {
			at = each
		} else if strings.Contains(where, "matrix.service") {
			at = strings.Join(services, ", ")
		}
		if redirected {
			into = asTheShellReads(into)
		}
		commands = append(commands, aCommand{where: at, args: args, into: into, keeps: keeps})
	}
	for _, line := range strings.Split(text, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if block >= 0 && indent > block {
			read(s, false)
			continue
		}
		block = -1
		if item, is := strings.CutPrefix(s, "- "); is {
			s, where, keeps = item, ".", false // a step begins: what the last one set is not this one's
		}
		run, is := strings.CutPrefix(s, "run:")
		switch run = strings.TrimSpace(run); {
		case is && (run == "" || strings.TrimRight(run, "-+") == "|" || strings.TrimRight(run, "-+") == ">"):
			block = indent
		case strings.HasPrefix(s, "service: ["):
		case strings.HasPrefix(s, "continue-on-error:"):
			keeps = strings.TrimSpace(strings.TrimPrefix(s, "continue-on-error:")) == "true"
		case strings.HasPrefix(s, "working-directory:"):
			where = strings.TrimSpace(strings.TrimPrefix(s, "working-directory:"))
		case is:
			read(run, true)
		}
	}
	return commands, unread
}

// asALine is how the two tests name a command: where, the command, the file its output is kept in, and whether the job
// goes on when it fails.
func asALine(where string, args []string, into string, keeps bool) string {
	line := where + ": " + strings.Join(args, " ")
	if into != "" {
		line += " > " + into
	}
	return line + " (the job " + map[bool]string{true: "goes on", false: "stops"}[keeps] + ")"
}

// TestTheWorkflowReaderReadsWhatTheWorkflowWrites: a command on a line of run of its own, with the step's dash before it
// or not, and one in a block of lines; after `go tool each --`; in the directory of a matrix; under continue-on-error;
// one that hands its output to a file, and one that reads a quoted word; and a line of run of its own that is no command
// of go, given apart as unread.
func TestTheWorkflowReaderReadsWhatTheWorkflowWrites(t *testing.T) {
	text := "jobs:\n  a:\n    strategy:\n      matrix:\n        service: [accounts, trading]\n    steps:\n" +
		"      - name: Format check\n        run: go tool each -- gofmt -l .\n" +
		"      - continue-on-error: true\n        run: go tool each -- staticcheck ./...\n" +
		"      - working-directory: ${{ matrix.service }}\n        run: |\n          go test -race ./...\n" +
		"          go vet ./...\n" +
		"      - name: The system libraries\n        run: |\n          sudo apt-get install -y libaio1\n" +
		"      - working-directory: gateway\n        run: go run ./cmd/gateway -print-routes > \"$RUNNER_TEMP/gateway-routes.json\"\n" +
		"      - run: go tool parity check -dir gql -routes \"$RUNNER_TEMP/gateway-routes.json\"\n" +
		"      - run: go build ./...\n" +
		"      - run: newman run collection.json\n"
	want := []string{
		"each: gofmt -l . (the job stops)",
		"each: staticcheck ./... (the job goes on)",
		"accounts, trading: go test -race ./... (the job stops)",
		"accounts, trading: go vet ./... (the job stops)",
		"gateway: go run ./cmd/gateway -print-routes > $RUNNER_TEMP/gateway-routes.json (the job stops)",
		".: parity check -dir gql -routes $RUNNER_TEMP/gateway-routes.json (the job stops)",
		".: go build ./... (the job stops)",
	}
	commands, unread := workflowCommands(text)
	var got []string
	for _, c := range commands {
		got = append(got, asALine(c.where, c.args, c.into, c.keeps))
	}
	if !slices.Equal(got, want) {
		t.Errorf("the reader read:\n%s\nand was to read:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if wanted := []string{"newman run collection.json"}; !slices.Equal(unread, wanted) {
		t.Errorf("the lines unread: %v; %v was expected", unread, wanted)
	}
}

// TestTheListIsWhatTheApplicationsWorkflowRuns: a command the workflow runs that the list does not hold, or one the list
// holds that the workflow does not run, fails here, so the two cannot drift apart (000a D-14).
func TestTheListIsWhatTheApplicationsWorkflowRuns(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "application", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("the workflow of the application: %v", err)
	}
	var got, want []string
	commands, unread := workflowCommands(string(data))
	for _, c := range commands {
		got = append(got, asALine(c.where, c.args, c.into, c.keeps))
	}
	for _, run := range unread {
		t.Errorf("the workflow runs a line of run that is no command of go, and this test does not read it: %s\nRead it here and put it on the list, or say on the list why the publication runs it not.", run)
	}
	for _, s := range steps {
		where := s.Where
		if where == services {
			where = strings.Join(serviceModules, ", ")
		}
		into := ""
		if s.Into != "" {
			into = runFolder + "/" + s.Into
		}
		want = append(want, asALine(where, s.Args, into, s.Keeps))
	}
	slices.Sort(got)
	slices.Sort(want) // the order is each one's own: the workflow's is its jobs', the publication's fails first
	if !slices.Equal(got, want) {
		t.Errorf("the workflow and the list have drifted apart.\nthe workflow runs:\n%s\nthe list holds:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, s := range steps {
		if !s.Runs && s.Why == "" {
			t.Errorf("%s: the publication runs it not and says not why", s.Name)
		}
	}
}
