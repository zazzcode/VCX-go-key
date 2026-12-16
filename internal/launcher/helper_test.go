package launcher

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// TestMain is the tests' own main, and the stand-in of an engine and of a process of the lab. A test packs this
// executable into an archive of its own as bin/mongod or bin/mysqld, and the launcher starts it as the engine; run
// under that name it acts as one, by the arguments the launcher gave it, and refuses what the lab's rules refuse: a
// listener anywhere but 127.0.0.1, a socket or a pid file outside its directory, and MySQL's X plugin left on, which
// opens a second listener on every interface. VCX_TEST_ENGINE says how it behaves: absent, it listens; "die", it ends
// at once; "hang", it never listens; "stubborn", it ignores SIGTERM; "hang-stubborn", it never listens and ignores
// SIGTERM. "die" and "hang" hold where mysqld is asked to initialize its directory, before any listener is opened, and
// "hang-stubborn" hangs there and ignores SIGTERM. Copied under the name standin, it is a process
// of the lab: it takes the launcher's pipe as a service does, and listens over TLS with what it was given, or refuses
// to listen, as a service does, when the pipe does not carry what it needs; VCX_TEST_STANDIN "stubborn" makes it
// ignore SIGTERM; and at its end it hands its outbound record back to the launcher as a process of the lab does, as
// VCX_TEST_RECORD asks: absent, a record that holds nothing; "elsewhere", one that holds a name looked up and an
// address off the loopback; "withheld", none; "twice", two lines, the last holding nothing; "twice-elsewhere", two
// lines, the last off the loopback. VCX_TEST_NOTES names a file where each stand-in writes what happened to it, a line
// each.
func TestMain(m *testing.M) {
	switch filepath.Base(os.Args[0]) {
	case "mongod", "mysqld":
		os.Exit(standInEngine())
	case "standin":
		os.Exit(standInProcess())
	}
	os.Exit(m.Run())
}

// standInEngine is the engine a stand-in makes of itself, by the arguments it was given.
func standInEngine() int {
	given := map[string]string{}
	initialize := false
	for i := 1; i < len(os.Args); i++ {
		name, value, _ := strings.Cut(os.Args[i], "=")
		if value == "" && i+1 < len(os.Args) && !strings.HasPrefix(os.Args[i+1], "--") {
			i++
			value = os.Args[i]
		}
		if name == "--initialize-insecure" {
			initialize = true
		}
		given[name] = value
	}
	engine := filepath.Base(os.Args[0])
	data, bind := given["--dbpath"], given["--bind_ip"]
	var refused []string
	if engine == "mysqld" {
		data, bind = given["--datadir"], given["--bind-address"]
	}
	if info, err := os.Stat(data); err != nil || !info.IsDir() {
		refused = append(refused, "its directory "+data+" is not there")
	}
	// To initialize its directory an engine opens no listener and makes no socket: nothing of a listener is asked
	// of it then, only that it read no settings file and stayed in its directory.
	if initialize {
		if os.Args[1] != "--no-defaults" {
			refused = append(refused, "it was not told to read no settings file")
		}
	} else {
		if bind != labconfig.Loopback {
			refused = append(refused, "its listener is not on "+labconfig.Loopback+" but on "+bind)
		}
		if engine == "mysqld" {
			if given["--mysqlx"] != "OFF" {
				refused = append(refused, "the X plugin is left on")
			}
			for _, name := range []string{"--socket", "--pid-file"} {
				if !strings.HasPrefix(given[name], data+"/") {
					refused = append(refused, "its "+name+" is not under its directory")
				}
			}
		} else if _, socketless := given["--nounixsocket"]; !socketless {
			refused = append(refused, "a socket outside its directory is left to it")
		}
	}
	if len(refused) > 0 {
		fmt.Fprintf(os.Stderr, "the stand-in refuses: %s\n", strings.Join(refused, "; "))
		noteAs(engine, "refused", strings.Join(refused, "; "))
		return 2
	}
	// An engine told to die or to hang does so before anything else, at its initialization too: a mysqld can stall
	// there, before any listener is opened. "hanging" is noted once the signal is waited for, so that a signal sent
	// after the note is not lost to the default action.
	switch mode := os.Getenv("VCX_TEST_ENGINE"); mode {
	case "die":
		fmt.Fprintln(os.Stderr, "the engine cannot start")
		noteAs(engine, "died", "")
		return 3
	case "hang", "hang-stubborn":
		standInEnds(mode == "hang-stubborn", func() { noteAs(engine, "hanging", "") })
		return 0
	}
	if initialize {
		if err := os.WriteFile(filepath.Join(data, "initialized"), []byte("yes\n"), 0o600); err != nil {
			noteAs(engine, "refused", err.Error())
			return 2
		}
		noteAs(engine, "initialized", data)
		return 0
	}
	// It listens where it was told to, which the rules above made the loopback; the constant is on the line.
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, given["--port"]))
	if err != nil {
		noteAs(engine, "refused", err.Error())
		return 2
	}
	defer listener.Close()
	noteAs(engine, "listening", listener.Addr().String())
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_, _ = conn.Write([]byte("a stand-in for an engine\n"))
			conn.Close()
		}
	}()
	standInEnds(os.Getenv("VCX_TEST_ENGINE") == "stubborn", nil)
	return 0
}

// standInEnds waits to be told to end: by SIGTERM and SIGINT, or by SIGINT alone when stubborn, as an engine that
// ignores the first does. ready, when not nil, is called once the signal is waited for.
func standInEnds(stubborn bool, ready func()) {
	told := make(chan os.Signal, 1)
	if stubborn {
		signal.Ignore(syscall.SIGTERM)
		signal.Notify(told, syscall.SIGINT)
	} else {
		signal.Notify(told, syscall.SIGTERM, syscall.SIGINT)
	}
	if ready != nil {
		ready()
	}
	ended := <-told
	noteAs(filepath.Base(os.Args[0]), "ended", ended.String())
}

// noteAs writes a line to the notes file, if a test named one: when, who, what, and the process's pid.
func noteAs(who, did, detail string) {
	path := os.Getenv("VCX_TEST_NOTES")
	if path == "" {
		return
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	pid := os.Getpid()
	if who != filepath.Base(os.Args[0]) {
		pid = 0 // the test's own process, writing for its source
	}
	// A note is one line: an error joined of two names a line break of its own.
	_, _ = fmt.Fprintf(file, "%d %s %s %s pid=%d\n", time.Now().UnixNano(), who, did, strings.ReplaceAll(detail, "\n", "; "), pid)
}

// An event is a line of a test's notes: when, which stand-in, what, and its pid (0 for the test's own source).
type event struct {
	at   int64 // nanoseconds of the clock
	who  string
	did  string
	what string
	pid  int
}

// notesOf reads a test's notes, in the order written.
func notesOf(t *testing.T) []event {
	t.Helper()
	data, err := os.ReadFile(os.Getenv("VCX_TEST_NOTES"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var events []event
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 || !strings.HasPrefix(fields[len(fields)-1], "pid=") {
			t.Fatalf("a note does not read as one: %q", line)
		}
		at, err := strconv.ParseInt(fields[0], 10, 64)
		pid, err2 := strconv.Atoi(strings.TrimPrefix(fields[len(fields)-1], "pid="))
		if err != nil || err2 != nil {
			t.Fatalf("a note does not read as one: %q", line)
		}
		events = append(events, event{at, fields[1], fields[2], strings.Join(fields[3:len(fields)-1], " "), pid})
	}
	return events
}

// self is this test executable, to be packed into an archive as an engine's executable.
func self(t *testing.T) []byte {
	t.Helper()
	name, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// standInProcess is a process of the lab a stand-in makes of itself: it takes the launcher's pipe as a service does,
// and, given what it needs, listens over mutual TLS on the loopback with its own certificate. It notes what it was
// given, each certificate by a fingerprint and never a key: its name, its address, its certificate, the authority's,
// and its own settings. VCX_TEST_EXIT "now" makes it end at once once it has read the pipe, and "now-saying" the
// same after one line on its output. Told by VCX_TEST_RECORD to ask for what is off the loopback, it does before it
// listens, through a dialer that reaches no origin: each dial is refused before a connection is made, and recorded all
// the same.
func standInProcess() int {
	values, err := labconfig.Pipe()
	if err == nil {
		_, err = labconfig.Load(values)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "refused:", err)
		noteAs("standin", "refused", err.Error())
		return 3
	}
	material, err := labtls.FromLauncher([]byte(values[labconfig.CertificateVar]), []byte(values[labconfig.KeyVar]), []byte(values[labconfig.AuthorityVar]))
	if err != nil {
		fmt.Fprintln(os.Stderr, "refused:", err)
		noteAs("standin", "refused", err.Error())
		return 4
	}
	switch values["VCX_TEST_EXIT"] {
	case "now":
		noteAs("standin", "exited", string(material.Name))
		return 7
	case "now-saying":
		// What it says reaches the run's writer, where a test can hold it: the launcher's wait for the stand-in returns
		// only once it is written on.
		fmt.Fprintln(os.Stdout, "the stand-in ends")
		noteAs("standin", "exited", string(material.Name))
		return 7
	}
	record := labnet.NewRecorder()
	if os.Getenv("VCX_TEST_RECORD") == "elsewhere" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, _ = record.Dialer().DialContext(ctx, "tcp", "localhost:80")
		_, _ = record.Dialer().DialContext(ctx, "tcp", "203.0.113.1:80")
		cancel()
	}
	var own []string
	for name, value := range values {
		if !strings.HasPrefix(name, "TLS_") && name != labconfig.JWTSecretVar && name != labconfig.InternalTokenVar && !strings.HasPrefix(name, "VCX_TEST_") {
			own = append(own, name+"="+value)
		}
	}
	sort.Strings(own)
	plain, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, "0"))
	if err != nil {
		noteAs("standin", "refused", err.Error())
		return 2
	}
	defer plain.Close()
	listener := tls.NewListener(plain, labtls.ServerConfig(material))
	noteAs("standin", "listening", string(material.Name)+" on "+listener.Addr().String()+" as "+printOf(material.Certificate.Raw)+
		" under "+printOf(material.Authority.Raw)+" with "+strings.Join(own, ","))
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_, _ = conn.Write([]byte("a stand-in for a process of the lab\n"))
			conn.Close()
		}
	}()
	standInEnds(os.Getenv("VCX_TEST_STANDIN") == "stubborn", nil)
	// At its end the record is handed back on the launcher's pipe, as a process of the lab does.
	pipe := os.NewFile(uintptr(labconfig.RecordFD), "record")
	switch os.Getenv("VCX_TEST_RECORD") {
	case "withheld":
	case "twice":
		_ = labconfig.WriteRecord(pipe, []string{"203.0.113.1:80"}, nil)
		_ = labconfig.WriteRecord(pipe, record.Dialed(), record.LookedUp())
	case "twice-elsewhere":
		_ = labconfig.WriteRecord(pipe, record.Dialed(), record.LookedUp())
		_ = labconfig.WriteRecord(pipe, []string{"203.0.113.1:80"}, nil)
	default:
		_ = labconfig.WriteRecord(pipe, record.Dialed(), record.LookedUp())
	}
	return 0
}

// printOf is a certificate's fingerprint: the first of the hex of its SHA-256, to tell one certificate from another.
func printOf(der []byte) string {
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])[:16]
}

// processOf copies this executable under the name a stand-in process is run by, and answers its command.
func processOf(t *testing.T) []string {
	t.Helper()
	target := filepath.Join(t.TempDir(), "standin")
	if err := os.WriteFile(target, self(t), 0o755); err != nil {
		t.Fatal(err)
	}
	return []string{target}
}

// soon fails unless what holds is so within a count of tries: a stand-in's note comes from another process.
func soon(t *testing.T, what string, holds func() bool) {
	t.Helper()
	for try := 0; try < 200; try++ {
		if holds() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("%s was not so in 5 seconds", what)
}
