// Command start starts the lab from the repository's root, prints where it listens and what a person needs to call into
// it, and stops it when it is told to end, by Ctrl-C or by SIGTERM. It stops clean and exits 0, or exits 1 and says
// what the stop could not do.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"github.com/zazzcode/VCX-go/tools/start/labstart"
)

func main() {
	os.Exit(run(os.Stdout, os.Stderr))
}

// run is the command: the ports read, the lab started, what it printed, the wait for the signal, the stop, and what the
// stop answered. The exit is 0 when the stop was clean and 1 otherwise.
func run(out, errOut io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ports, err := labconfig.NewRegistry(labconfig.Environ())
	if err != nil {
		fmt.Fprintln(errOut, "start:", err)
		return 1
	}
	lab, err := labstart.Start(ctx, labstart.Options{Ports: ports, PersonFiles: true, Out: errOut})
	if err != nil {
		fmt.Fprintln(errOut, "start:", err)
		return 1
	}
	describe(out, lab)
	<-ctx.Done()
	fmt.Fprintln(out, "stopping the lab.")
	// The stop has a context of its own: the one that ended with the signal would cut every grace.
	ended, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	err = lab.Stop(ended)
	if err != nil {
		fmt.Fprintln(out, "the lab stopped, and the stop answered:")
		report(out, lab, err)
		return 1
	}
	fmt.Fprintln(out, "the lab stopped; no process, no directory and no certificate file is left.")
	return 0
}

// describe prints, each on its own line, the gateway's address with /graphql named, each service's, a person's files
// with their three names, the grpcurl line that uses them, and that Ctrl-C stops the lab.
func describe(out io.Writer, lab *labstart.Lab) {
	fmt.Fprintln(out, "the lab is up.")
	fmt.Fprintf(out, "  gateway:        %s   (GraphQL at %s/graphql)\n", lab.URL(), lab.URL())
	for _, service := range []labconfig.Service{labconfig.Accounts, labconfig.Trading, labconfig.Notifications} {
		fmt.Fprintf(out, "  %-15s %s\n", string(service)+":", lab.Addr(service))
	}
	if lab.Files != "" {
		authority, tool, key := filepath.Join(lab.Files, launcher.AuthorityFile), filepath.Join(lab.Files, launcher.ToolFile), filepath.Join(lab.Files, launcher.ToolKeyFile)
		fmt.Fprintf(out, "  a person's files: %s   (%s, %s, %s)\n", lab.Files, launcher.AuthorityFile, launcher.ToolFile, launcher.ToolKeyFile)
		fmt.Fprintf(out, "  go tool grpcurl -cacert %s -cert %s -key %s %s list\n", authority, tool, key, lab.Addr(labconfig.Accounts))
	}
	fmt.Fprintln(out, "Ctrl-C stops the lab.")
}

// report prints what the stop answered, a line a person reads for each process of the lab: what went wrong with it when
// something did, and that it ended when it was told to otherwise. The stop's error has one line for each thing that went
// wrong; a line that names no process is printed as it is.
func report(out io.Writer, lab *labstart.Lab, err error) {
	var lines []string
	for _, one := range strings.Split(err.Error(), "\n") {
		if strings.TrimSpace(one) != "" {
			lines = append(lines, one)
		}
	}
	for _, name := range append(namesOf(lab), string(launcher.MongoDB), string(launcher.MySQL)) {
		var mine, rest []string
		for _, line := range lines {
			if strings.Contains(line, name) {
				mine = append(mine, line)
			} else {
				rest = append(rest, line)
			}
		}
		if len(mine) == 0 {
			fmt.Fprintf(out, "  %s: ended when it was told to\n", name)
			continue
		}
		for _, line := range mine {
			fmt.Fprintf(out, "  %s\n", line)
		}
		lines = rest
	}
	for _, line := range lines {
		fmt.Fprintf(out, "  %s\n", line)
	}
}

// namesOf lists the lab's processes by the names on their certificates.
func namesOf(lab *labstart.Lab) []string {
	names := []string{}
	for _, name := range labstart.Names() {
		names = append(names, string(name))
	}
	return names
}
