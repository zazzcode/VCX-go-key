package labstart

import (
	"errors"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// TestTheTableNamesTheLabAsItIsStarted: four processes in the order they are started, the three services each with its
// engine and its own setting, and the gateway with neither; and what each is given, its port and its engine's address.
func TestTheTableNamesTheLabAsItIsStarted(t *testing.T) {
	want := []Process{
		{Name: labtls.Accounts, Module: "accounts", Main: "./cmd/accounts", Engine: launcher.MongoDB, Setting: "MONGODB_ADDRESS"},
		{Name: labtls.Trading, Module: "trading", Main: "./cmd/trading", Engine: launcher.MySQL, Setting: "MYSQL_ADDRESS"},
		{Name: labtls.Notifications, Module: "notifications", Main: "./cmd/notifications"},
		{Name: labtls.Gateway, Module: "gateway", Main: "./cmd/gateway"},
	}
	if !slices.Equal(Processes, want) {
		t.Errorf("the table is %+v, not %+v", Processes, want)
	}
	if got := Services(); !slices.Equal(got, want[:3]) {
		t.Errorf("the services are %+v", got)
	}
	if got := Gateway(); got != want[3] {
		t.Errorf("the gateway is %+v", got)
	}
	if got := Engines(); !slices.Equal(got, []launcher.Engine{launcher.MongoDB, launcher.MySQL}) {
		t.Errorf("the engines are %q", got)
	}
	ports, err := PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range Processes {
		// Each is given the lab's four addresses, which it reads as its registry, and the address of its engine.
		want := labconfig.Values{}
		for _, service := range labconfig.Services() {
			want[labconfig.PortVar(service)] = strconv.Itoa(ports[service].Port)
		}
		if p.Setting != "" {
			want[p.Setting] = "127.0.0.1:1"
		}
		if given := settings(p, ports, "127.0.0.1:1"); !maps.Equal(given, want) {
			t.Errorf("%s is given %v, not %v", p.Name, given, want)
		}
	}
}

// TestThePortsAreReadFromTheEnvironmentWithTheFirstLabsAsDefaults: each port comes from its variable, and is the first
// lab's when the variable is not set; a variable that is not a port is refused by name.
func TestThePortsAreReadFromTheEnvironmentWithTheFirstLabsAsDefaults(t *testing.T) {
	for _, service := range labconfig.Services() {
		t.Setenv(labconfig.PortVar(service), "")
	}
	first := map[labconfig.Service]int{labconfig.Gateway: 3000, labconfig.Accounts: 3101, labconfig.Trading: 3102, labconfig.Notifications: 3103}
	ports, err := portsOf(Options{})
	if err != nil {
		t.Fatalf("the ports of the environment: %v", err)
	}
	for service, port := range first {
		if got := ports[service]; got.Port != port || got.Host != labconfig.Loopback {
			t.Errorf("%s is read at %s, not the first lab's %d on %s", service, got, port, labconfig.Loopback)
		}
	}
	t.Setenv(labconfig.PortVar(labconfig.Gateway), "13000")
	if ports, err = portsOf(Options{}); err != nil || ports[labconfig.Gateway].Port != 13000 || ports[labconfig.Accounts].Port != 3101 {
		t.Errorf("with GATEWAY_PORT set the ports are %v, %v", ports, err)
	}
	t.Setenv(labconfig.PortVar(labconfig.Accounts), "noport")
	if _, err = portsOf(Options{}); err == nil || !strings.Contains(err.Error(), "ACCOUNTS_PORT") {
		t.Errorf("a variable that is not a port answered %v", err)
	}
}

// standIns are the options of a lab whose processes are stand-ins and whose engines are none.
func standIns(t *testing.T, ports labconfig.Registry) Options {
	t.Helper()
	return Options{Ports: ports, PersonFiles: true, build: standInBuild, noEngines: true}
}

// TestTheLabIsStartedAndStoppedWithStandIns: the four processes are started in the lab's order and each serves on the port
// it was given; the probe's record holds their addresses on the loopback and no name; a person's files are three under
// tls/ of the run's directory; and the stop leaves no process and no directory, and answers nothing.
func TestTheLabIsStartedAndStoppedWithStandIns(t *testing.T) {
	ports, err := PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	lab, err := Start(t.Context(), standIns(t, ports))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		if err := lab.Stop(t.Context()); err != nil {
			t.Errorf("the test's end stopped the lab and got %v", err)
		}
	})
	var pids []int
	for _, name := range Names() {
		proc := lab.Process(name)
		if proc == nil || !alive(proc.Pid()) {
			t.Fatalf("%s is not a process of the lab that runs", name)
		}
		pids = append(pids, proc.Pid())
		if !listens(t, lab.Addr(labconfig.Service(name))) {
			t.Errorf("%s does not listen on %s", name, lab.Addr(labconfig.Service(name)))
		}
	}
	dialed := lab.Probe().Dialed()
	for _, name := range Names() {
		if service := lab.Addr(labconfig.Service(name)); !slices.Contains(dialed, service) {
			t.Errorf("the probe's record does not hold the address of %s, %s: %q", name, service, dialed)
		}
	}
	if off := launcher.OffLoopback(dialed, lab.Probe().LookedUp()); len(off) > 0 {
		t.Errorf("the probe's record holds what is not the loopback's: %q", off)
	}
	for _, name := range []string{"ca.pem", "tool.pem", "tool-key.pem"} {
		if _, err := os.Stat(lab.Files + string(os.PathSeparator) + name); err != nil {
			t.Errorf("a person's file %s is not under %s: %v", name, lab.Files, err)
		}
	}
	dir := lab.Run.Dir()
	if err := lab.Stop(t.Context()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := lab.Stop(t.Context()); err != nil {
		t.Errorf("a second Stop answered %v", err)
	}
	for _, pid := range pids {
		if alive(pid) {
			t.Errorf("the process of pid %d is running after the stop", pid)
		}
	}
	if entries, err := os.ReadDir(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the run's directory %s is there after the stop: %v, %q", dir, err, entries)
	}
}

// TestTheStopReadsTheRecordEachProcessHandedBack: each process hands its outbound record back when it stops, and the
// stop reads what each gave. A record withheld is named missing, each process by its name; one that holds a name looked
// up and an address off the loopback is named with what it holds.
func TestTheStopReadsTheRecordEachProcessHandedBack(t *testing.T) {
	for how, want := range map[string]string{"withheld": "gave no record", "elsewhere": "203.0.113.1:80"} {
		t.Run(how, func(t *testing.T) {
			t.Setenv(recordVar, how)
			ports, err := PortsNothingHolds()
			if err != nil {
				t.Fatal(err)
			}
			lab, err := Start(t.Context(), standIns(t, ports))
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			t.Cleanup(func() { _ = lab.Stop(t.Context()) })
			err = lab.Stop(t.Context())
			if !errors.Is(err, launcher.ErrRecord) {
				t.Fatalf("Stop answered %v, and was expected to name the records with ErrRecord", err)
			}
			for _, name := range Names() {
				if line := lineNaming(err, string(name)); !strings.Contains(line, want) {
					t.Errorf("the stop's line for %s does not name %q: %s", name, want, line)
				}
			}
			if how == "elsewhere" && !strings.Contains(err.Error(), "looked up localhost:80") {
				t.Errorf("the stop does not name the name looked up: %v", err)
			}
		})
	}
}

// TestTheGatewayIsWaitedForUntilHealthAnswers200: an answer of another status is not the lab up. A gateway that answers
// 503 is waited for until the timeout, the start fails naming the status, and what was started is stopped.
func TestTheGatewayIsWaitedForUntilHealthAnswers200(t *testing.T) {
	t.Setenv(healthVar, "503")
	// Short, and long enough for three stand-ins to come to serve under the race detector.
	before := StartTimeout
	StartTimeout = 5 * time.Second
	t.Cleanup(func() { StartTimeout = before })
	ports, err := PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	lab, err := Start(t.Context(), standIns(t, ports))
	if err == nil || lab != nil {
		_ = lab.Stop(t.Context())
		t.Fatalf("Start answered %v and %v for a gateway that answers 503 to its health", lab, err)
	}
	for _, want := range []string{"gateway", "503 Service Unavailable"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	if took := time.Since(began); took < 5*time.Second || took > 60*time.Second {
		t.Errorf("the start took %s: the gateway was to be waited for until the timeout", took)
	}
	if dir := filepath.Join(os.TempDir(), "vcx-run-"+strconv.Itoa(os.Getpid())); dirIsThere(dir) {
		t.Errorf("the directory of the run %s is there after the failed start", dir)
	}
}

// TestA200FromWhereTheGatewayIsNotIsNotTheLabUp: the gateway's stand-in ends before it serves, and a listener of the
// test's own holds the port it was given, answering 200 to the health once the stand-in has ended. The 200 is not the
// gateway's: Start answers an error that names the gateway with the last of what it wrote, and what was started is
// stopped: no process and no directory is left.
func TestA200FromWhereTheGatewayIsNotIsNotTheLabUp(t *testing.T) {
	t.Setenv(endsVar, string(labtls.Gateway))
	notes := filepath.Join(t.TempDir(), "pids")
	t.Setenv(notesVar, notes)
	ports, err := PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(ports[labconfig.Gateway].Port)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = foreign.Close() })
	go func() { _ = http.Serve(foreign, http.HandlerFunc(answerAfterAnEnd(notes))) }()
	lab, err := Start(t.Context(), standIns(t, ports))
	if err == nil || lab != nil {
		_ = lab.Stop(t.Context())
		t.Fatalf("Start answered %v and %v for a gateway that ended while another listener answers 200 on its port", lab, err)
	}
	for _, want := range []string{string(labtls.Gateway), "ended before it answered", "told to end before it serves"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	started, _ := os.ReadFile(notes)
	if ended := len(strings.Fields(string(started))); ended != len(Processes) {
		t.Errorf("%d stand-ins wrote that they started, not %d", ended, len(Processes))
	}
	for _, one := range strings.Fields(string(started)) {
		pid, _ := strconv.Atoi(one)
		if alive(pid) {
			t.Errorf("a stand-in of the test, pid %d, is still a process", pid)
		}
	}
	if dir := filepath.Join(os.TempDir(), "vcx-run-"+strconv.Itoa(os.Getpid())); dirIsThere(dir) {
		t.Errorf("the directory of the run %s is there after the failed start", dir)
	}
}

// answerAfterAnEnd is what a listener of a test answers on a port of the gateway: to GET /api/v1/health, 200, and only
// once one of the stand-ins noted in notes has ended and the launcher that waited for it has had a beat to see it; to
// anything else, 404. When no stand-in has ended by the limit of a start, 503.
func answerAfterAnEnd(notes string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" {
			http.NotFound(w, r)
			return
		}
		deadline := time.Now().Add(StartTimeout)
		for !anEnd(notes) {
			if time.Now().After(deadline) {
				http.Error(w, "no stand-in ended", http.StatusServiceUnavailable)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		// The launcher reaps a process it waits for, and closes what says it ended right after: a beat covers the two.
		time.Sleep(50 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}
}

// anEnd says whether a stand-in noted in notes, a process id on each line, is a process no longer.
func anEnd(notes string) bool {
	started, err := os.ReadFile(notes)
	if err != nil {
		return false
	}
	for _, one := range strings.Fields(string(started)) {
		pid, _ := strconv.Atoi(one)
		if !alive(pid) {
			return true
		}
	}
	return false
}

// lineNaming is the line of err's text that names what: "" when there is none.
func lineNaming(err error, what string) string {
	for _, line := range strings.Split(err.Error(), "\n") {
		if strings.Contains(line, what) {
			return line
		}
	}
	return ""
}

// TestAFailedStartStopsWhatWasStartedAndNamesTheProcess: a service that ends before it serves is named with the last of
// what it wrote, the start fails, and what was started is stopped: no process and no directory is left.
func TestAFailedStartStopsWhatWasStartedAndNamesTheProcess(t *testing.T) {
	t.Setenv(recordVar, "ends")
	notes := filepath.Join(t.TempDir(), "pids")
	t.Setenv(notesVar, notes)
	ports, err := PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	lab, err := Start(t.Context(), standIns(t, ports))
	if err == nil || lab != nil {
		t.Fatalf("Start answered %v and %v for services that end before they serve", lab, err)
	}
	for _, want := range []string{"ended before it served", "told to end before it serves"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	started, _ := os.ReadFile(notes)
	if len(strings.Fields(string(started))) == 0 {
		t.Fatal("no stand-in wrote that it started")
	}
	for _, one := range strings.Fields(string(started)) {
		pid, _ := strconv.Atoi(one)
		if alive(pid) {
			t.Errorf("a stand-in of the test, pid %d, is still a process", pid)
		}
	}
	if dir := filepath.Join(os.TempDir(), "vcx-run-"+strconv.Itoa(os.Getpid())); dirIsThere(dir) {
		t.Errorf("the run's directory %s is there after the failed start", dir)
	}
}

// dirIsThere says whether a directory is there.
func dirIsThere(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}

// alive says whether a process is: its pid still answers.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// listens says whether something accepts a connection on the address.
func listens(t *testing.T, address string) bool {
	t.Helper()
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(t.Context(), "tcp", address)
	if err != nil {
		return false
	}
	return conn.Close() == nil
}
