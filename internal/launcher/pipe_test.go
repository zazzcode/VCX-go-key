package launcher

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// aRun is a run with both engines started, and the directory the test gave it.
func aRun(t *testing.T) (*Run, string) {
	t.Helper()
	o := standIns(t).options
	journaled(t)
	dir := t.TempDir()
	o.Dir, o.Cache = dir, t.TempDir()
	r, err := Begin(t.Context(), o)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	t.Cleanup(func() {
		// A test that fails midway leaves no process behind: the test's own end stops the run.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.Stop(ctx); err != nil {
			t.Errorf("the test's end stopped the run and got %v", err)
		}
	})
	if _, err := r.Engines(t.Context()); err != nil {
		t.Fatalf("Engines: %v", err)
	}
	return r, dir
}

// filesUnder lists the files under a directory with what they hold, by their paths from it.
func filesUnder(t *testing.T, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(dir, path)
		found[filepath.ToSlash(relative)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// writtenOf fails for each file that holds one of the run's secrets: a secret is never written.
func writtenOf(t *testing.T, r *Run, files map[string]string) {
	t.Helper()
	for name, data := range files {
		for which, secret := range r.secrets {
			if strings.Contains(data, secret) {
				t.Errorf("%s holds the run's %s", name, which)
			}
		}
	}
}

// listeningStandIns waits until count stand-in processes have noted that they listen, and answers their notes.
func listeningStandIns(t *testing.T, count int) []event {
	t.Helper()
	soon(t, fmt.Sprintf("%d stand-in processes listening", count), func() bool { return len(of(t, "standin", "listening")) >= count })
	return of(t, "standin", "listening")
}

// noted is what each listening stand-in noted, by the name on its certificate: its address, the print of its
// certificate, the print of the authority's, and its own settings.
func noted(t *testing.T, notes []event) map[labtls.Name][4]string {
	t.Helper()
	got := map[labtls.Name][4]string{}
	for _, note := range notes {
		var name string
		var fields [4]string
		if _, err := fmt.Sscanf(note.what, "%s on %s as %s under %s with %s", &name, &fields[0], &fields[1], &fields[2], &fields[3]); err != nil {
			t.Errorf("the stand-in's note %q does not read as one: %v", note.what, err)
			continue
		}
		got[labtls.Name(name)] = fields
	}
	return got
}

func TestAProcessIsGivenItsOwnMaterialOnThePipeAndNothingIsWritten(t *testing.T) {
	r, dir := aRun(t)
	command := processOf(t)
	for _, name := range []labtls.Name{labtls.Accounts, labtls.Trading} {
		if _, err := r.Start(t.Context(), name, command, labconfig.Values{"VCX_SERVICE": string(name)}); err != nil {
			t.Fatalf("Start %s: %v", name, err)
		}
	}
	given := noted(t, listeningStandIns(t, 2))
	accounts, trading := given[labtls.Accounts], given[labtls.Trading]
	// Each process has its own certificate, both under the one authority; each was given its own settings.
	if accounts[0] == "" || trading[0] == "" || accounts[1] == "" || trading[1] == "" || accounts[1] == trading[1] {
		t.Errorf("the certificates' prints are %q and %q: not two", accounts[1], trading[1])
	}
	if accounts[2] == "" || accounts[2] != trading[2] {
		t.Errorf("the authorities' prints are %q and %q: not one", accounts[2], trading[2])
	}
	if accounts[3] != "VCX_SERVICE=accounts" || trading[3] != "VCX_SERVICE=trading" {
		t.Errorf("the processes were given %q and %q", accounts[3], trading[3])
	}

	// Each serves what it was given: a caller with a certificate of the run completes a mutual TLS 1.3 handshake with
	// it and is answered. A caller without a certificate is refused, and in TLS 1.3 learns it by what it reads: the
	// server's refusal follows the client's last message of the handshake, so the handshake is not where it shows.
	gateway, err := r.Material(labtls.Gateway)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(gateway.Authority)
	bare := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: labtls.Accounts.DNS()}
	for _, name := range []labtls.Name{labtls.Accounts, labtls.Trading} {
		address := given[name][0]
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", address, labtls.ClientConfig(gateway, name))
		if err != nil {
			t.Errorf("a caller of the run is refused by %s on %s: %v", name, address, err)
			continue
		}
		if conn.ConnectionState().Version != tls.VersionTLS13 {
			t.Errorf("the handshake with %s was not TLS 1.3", name)
		}
		if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
			t.Errorf("%s answered nothing: %v", name, err)
		}
		conn.Close()
		bare.ServerName = name.DNS()
		dialer := &tls.Dialer{NetDialer: &net.Dialer{Timeout: 3 * time.Second}, Config: bare}
		if conn, err := dialer.DialContext(t.Context(), "tcp", address); err == nil {
			// Not refused at the handshake: the refusal must come with what is read.
			_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
			if _, err := conn.Read(make([]byte, 1)); err == nil {
				t.Errorf("a caller without a certificate is answered by %s", name)
			}
			conn.Close()
		}
	}

	// While the run goes and before a person's files are asked for, the run's directory holds no file of the lab's.
	// The stand-in engines write the one file MySQL is initialized with.
	for name, data := range filesUnder(t, dir) {
		if strings.Contains(data, "BEGIN") {
			t.Errorf("%s holds a certificate or a key and no person's files were asked for", name)
		}
	}
	writtenOf(t, r, filesUnder(t, dir))

	person, err := r.PersonFiles(t.Context())
	if err != nil {
		t.Fatalf("PersonFiles: %v", err)
	}
	if person != filepath.Join(dir, "tls") {
		t.Errorf("the person's files are in %s, not under tls/ of the run's directory", person)
	}
	var keys, certificates []string
	for name, data := range filesUnder(t, dir) {
		if strings.Contains(data, "PRIVATE KEY") {
			keys = append(keys, name)
		}
		if strings.Contains(data, "BEGIN CERTIFICATE") {
			certificates = append(certificates, name)
		}
	}
	sort.Strings(keys)
	sort.Strings(certificates)
	// The find the specification asks of a run: three files under tls/, and no other certificate or key of the lab's.
	if strings.Join(keys, " ") != "tls/tool-key.pem" {
		t.Errorf("the files holding a key of the lab's are %q, and tls/tool-key.pem alone was looked for", keys)
	}
	if strings.Join(certificates, " ") != "tls/ca.pem tls/tool.pem" {
		t.Errorf("the files holding a certificate of the lab's are %q", certificates)
	}
	writtenOf(t, r, filesUnder(t, dir))
	tool, err := labtls.FromLauncher([]byte(read(t, filepath.Join(person, ToolFile))), []byte(read(t, filepath.Join(person, ToolKeyFile))), []byte(read(t, filepath.Join(person, AuthorityFile))))
	if err != nil || tool.Name != labtls.Tool {
		t.Errorf("the person's files do not make the tool's material: %v, %+v", err, tool)
	}
	if info, err := os.Stat(filepath.Join(person, ToolKeyFile)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the tool key's mode: %v, %v", info, err)
	}
	if again, err := r.PersonFiles(t.Context()); err != nil || again != person {
		t.Errorf("a second PersonFiles answered %s, %v", again, err)
	}

	if err := r.Stop(t.Context()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	// The processes first, then the engines, in the reverse of their order; and nothing left.
	var order []string
	for _, e := range notesOf(t) {
		if e.did == "ended" {
			order = append(order, e.who)
		}
	}
	if strings.Join(order, " ") != "standin standin mysqld mongod" {
		t.Errorf("the order in which the run's processes ended: %q", order)
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
	noStandInLeft(t)
}

// read is a file's contents.
func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestAPersonsFilesAreWrittenUnderTheRunsContext: the context is read first, as it is wherever a run does I/O. One that
// has ended writes nothing and answers its error; the run then stops as cleanly as one that wrote them.
func TestAPersonsFilesAreWrittenUnderTheRunsContext(t *testing.T) {
	dir := t.TempDir()
	r, err := Begin(t.Context(), Options{Dir: dir, Cache: t.TempDir()})
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	made := len(r.made)
	person, err := r.PersonFiles(ended)
	if !errors.Is(err, context.Canceled) || person != "" {
		t.Errorf("PersonFiles with a context that has ended answered %q, %v", person, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tls")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a context that has ended left a person's files behind: %v", err)
	}
	if len(r.made) != made {
		t.Errorf("a context that has ended put %d path(s) among what the run made", len(r.made)-made)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("Stop: %v", err)
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
}

func TestAProcessThatIsNotGivenTheSecretsDoesNotListen(t *testing.T) {
	r, _ := aRun(t)
	command := processOf(t)
	kept := r.secrets
	t.Cleanup(func() { r.secrets = kept })
	for caseName, c := range map[string]struct {
		given labconfig.Values
		names string
	}{
		"neither secret":   {nil, "JWT_SECRET INTERNAL_SERVICE_TOKEN"},
		"the token alone":  {labconfig.Values{labconfig.InternalTokenVar: kept[labconfig.InternalTokenVar]}, "JWT_SECRET"},
		"a short secret":   {labconfig.Values{labconfig.JWTSecretVar: "too short", labconfig.InternalTokenVar: kept[labconfig.InternalTokenVar]}, "JWT_SECRET"},
		"the secret alone": {labconfig.Values{labconfig.JWTSecretVar: kept[labconfig.JWTSecretVar]}, "INTERNAL_SERVICE_TOKEN"},
	} {
		t.Run(caseName, func(t *testing.T) {
			r.secrets = c.given
			before := len(of(t, "standin", "listening"))
			proc, err := r.Start(t.Context(), labtls.Notifications, command, nil)
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			soon(t, "the process ending", func() bool { ended, _ := proc.Exited(); return ended })
			if ended, how := proc.Exited(); !ended || how == nil {
				t.Fatalf("the process has not ended: %v", how)
			}
			for _, name := range strings.Fields(c.names) {
				if !strings.Contains(proc.Tail(), name) {
					t.Errorf("the process's last words do not name %s: %q", name, proc.Tail())
				}
			}
			if len(of(t, "standin", "listening")) != before {
				t.Error("a process without what it needs listened")
			}
			// The test expected its end: it says so by stopping it, and the run's own stop says nothing of it.
			if err := proc.Stop(t.Context()); err != nil {
				t.Errorf("stopping an ended process answered %v", err)
			}
		})
	}
	r.secrets = kept

	// And one started by no launcher at all, whose pipe is not there.
	byNoOne := exec.Command(command[0])
	output, err := byNoOne.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "no pipe from the launcher") {
		t.Errorf("a process started by no launcher: %v, %q", err, output)
	}
	if n := len(of(t, "standin", "listening")); n != 0 {
		t.Errorf("%d processes listened", n)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("Stop: %v", err)
	}
}

func TestAProcesssOwnSettingsDoNotNameWhatTheLauncherGives(t *testing.T) {
	r, _ := aRun(t)
	command := processOf(t)
	for _, reserved := range []string{labconfig.JWTSecretVar, labconfig.InternalTokenVar, labconfig.CertificateVar, labconfig.KeyVar, labconfig.AuthorityVar} {
		before := len(notesOf(t))
		if _, err := r.Start(t.Context(), labtls.Accounts, command, labconfig.Values{reserved: "a caller's"}); err == nil || !strings.Contains(err.Error(), reserved) {
			t.Errorf("a caller's %s was %v, and was expected to be refused by name", reserved, err)
		}
		if len(notesOf(t)) != before {
			t.Errorf("a process was started for a caller's %s", reserved)
		}
	}
	if _, err := r.Start(t.Context(), labtls.Accounts, nil, nil); err == nil {
		t.Error("a process with no command was started")
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("Stop: %v", err)
	}
}

func TestNoEngineIsStartedOnceAProcessListens(t *testing.T) {
	r, _ := aRun(t)
	if _, err := r.Start(t.Context(), labtls.Notifications, processOf(t), nil); err != nil {
		t.Fatalf("Start: %v", err)
	}
	listeningStandIns(t, 1)
	if _, err := r.Engines(t.Context()); !errors.Is(err, ErrOrder) {
		t.Errorf("Engines after a process listens answered %v, and ErrOrder was looked for", err)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("Stop: %v", err)
	}
}

func TestStopNamesAProcessThatEndedBeforeTheStop(t *testing.T) {
	r, _ := aRun(t)
	proc, err := r.Start(t.Context(), labtls.Notifications, processOf(t), labconfig.Values{"VCX_TEST_EXIT": "now"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	soon(t, "the process ending", func() bool { ended, _ := proc.Exited(); return ended })
	if err := r.Stop(t.Context()); !errors.Is(err, ErrEnded) || !strings.Contains(err.Error(), "notifications") {
		t.Errorf("Stop answered %v, and was expected to name the process with ErrEnded", err)
	}
}
