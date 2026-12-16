package labtest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// The stand-in's settings, the stand-in's own, written here; the variable that makes the test binary the process
// TestTheTemporaryFolderIsTheTestsOwn starts.
const (
	engineVar = "STANDIN_ENGINE"
	delayVar  = "STANDIN_DELAY"
	recordVar = "STANDIN_RECORD"
	helperVar = "LABTEST_HELPER_PROCESS"
)

// standIn is the stand-in, started under the name of accounts and given the engine named, when there is one.
func standIn(engine launcher.Engine) Service {
	return Service{
		Name: labtls.Accounts, Dir: "internal/labtest", Main: "./standin", Engine: engine,
		Settings: func(addr string) labconfig.Values { return labconfig.Values{engineVar: addr} },
	}
}

// TestTheHarnessStartsAServiceWithItsEngineAndStopsIt starts the stand-in as a service's tests start the service,
// with each real engine: built from its module, on a port of its own on the loopback, given the address of its engine.
// The service answers grpc.health.v1 over mutual TLS while its engine listens, and the close leaves no process and no
// directory. An engine that cannot be had skips its case, and says why.
func TestTheHarnessStartsAServiceWithItsEngineAndStopsIt(t *testing.T) {
	for _, engine := range launcher.Engines() {
		t.Run(string(engine), func(t *testing.T) {
			if !toBeHad(t, engine) {
				return
			}
			folder := OwnFolder(t)
			HoldsNothing(t, folder, "before the start")
			h, err := Start(t.Context(), standIn(engine), Options{})
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				if err := h.Close(ctx); err != nil {
					t.Errorf("the test's end closed the harness and got %v", err)
				}
			})

			host, port, err := net.SplitHostPort(h.Addr())
			if err != nil || host != labconfig.Loopback || port == "3101" {
				t.Errorf("the service listens on %q, not on the loopback and at a port of its own", h.Addr())
			}
			if !alive(h.Pid()) {
				t.Fatalf("the service, pid %d, is not running", h.Pid())
			}
			// The listener is the loopback's alone: no other address of this machine reaches the port.
			if elsewhere := heardElsewhere(t, port); len(elsewhere) > 0 {
				t.Errorf("the service is reached on %q, and not on the loopback alone", elsewhere)
			}
			// A socket of MySQL's is named under the harness's directory, and a socket's path is short.
			if len(filepath.Join(h.dir, "mysql", "mysql.sock")) > 104 {
				t.Errorf("the harness's directory %s is too long for a socket's path", h.dir)
			}
			probe, err := h.connect(labtls.Launcher)
			if err != nil {
				t.Fatal(err)
			}
			defer probe.Close()
			answer, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
			if err != nil || answer.Status != grpc_health_v1.HealthCheckResponse_SERVING {
				t.Errorf("the service does not answer the launcher's probe with SERVING: %v, %v", answer, err)
			}
			if !listens(t, h.Engine()) {
				t.Errorf("the engine does not listen on %s while the service runs", h.Engine())
			}
			if host, _, _ := net.SplitHostPort(h.Engine()); host != labconfig.Loopback {
				t.Errorf("the engine listens on %s, not on the loopback", h.Engine())
			}
			// The service was given its engine's address, and reaches it: Lab/Health names the store by it.
			lab, err := commonv1.NewLabClient(h.Gateway()).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
			if err != nil {
				t.Fatalf("the gateway's call to Lab/Health: %v", err)
			}
			if len(lab.Entries) != 2 || lab.Entries[0].GetName() != "accounts" || lab.Entries[1].GetName() != h.Engine() ||
				lab.Entries[1].GetStatus() != commonv1.ServingStatus_SERVING_STATUS_SERVING {
				t.Errorf("Lab/Health answers %v, not the stand-in and the store at %s, both serving", lab.Entries, h.Engine())
			}
			for _, made := range []string{string(engine), "service"} {
				if _, err := os.Stat(filepath.Join(h.dir, made)); err != nil {
					t.Errorf("the harness's directory does not hold %s: %v", made, err)
				}
			}

			pid, engineAddr, dir := h.Pid(), h.Engine(), h.dir
			if err := h.Close(t.Context()); err != nil {
				t.Fatalf("Close: %v", err)
			}
			// Read at the stop: what the harness dialed, to wait for the service and to call it, is on the loopback alone.
			holdsTheLoopbackAlone(t, h)
			if alive(pid) {
				t.Errorf("the service, pid %d, is running after the close", pid)
			}
			if listens(t, engineAddr) {
				t.Errorf("the engine still listens on %s after the close", engineAddr)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the harness's directory %s is there after the close", dir)
			}
			HoldsNothing(t, folder, "after the close")
		})
	}
}

// TestAServiceThatEndsAtItsStartIsNamedWithItsLastWordsAndNothingIsLeft: a service that refuses its settings and ends
// is not waited for until the timeout; the start fails naming the service and what it wrote last, and no process and
// no directory is left.
func TestAServiceThatEndsAtItsStartIsNamedWithItsLastWordsAndNothingIsLeft(t *testing.T) {
	folder := OwnFolder(t)
	service := standIn("")
	service.Settings = func(string) labconfig.Values { return labconfig.Values{engineVar: "nowhere"} }
	began := time.Now()
	h, err := Start(t.Context(), service, Options{})
	if err == nil || h != nil {
		t.Fatalf("Start answered %v and %v for a service that ends at its start", h, err)
	}
	for _, want := range []string{"accounts", "ended before it served", engineVar, "nowhere"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	if took := time.Since(began); took > 20*time.Second {
		t.Errorf("the start took %s to name a service that had ended", took)
	}
	HoldsNothing(t, folder, "after the failed start")
}

// TestAServiceThatCannotBeBuiltIsNamedAndNothingIsLeft: the error names the package that is not there, the build's
// own words, and that the build was made alone, with GOWORK=off.
func TestAServiceThatCannotBeBuiltIsNamedAndNothingIsLeft(t *testing.T) {
	folder := OwnFolder(t)
	service := standIn("")
	service.Main = "./nowhere"
	h, err := Start(t.Context(), service, Options{})
	if err == nil || h != nil {
		t.Fatalf("Start answered %v and %v for a package that is not there", h, err)
	}
	for _, want := range []string{"./nowhere", "GOWORK=off", "directory not found"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	HoldsNothing(t, folder, "after the failed start")
}

// TestAServiceWhosePortIsNotOneIsRefusedBeforeItStarts: the port is read by labconfig, which names what is wrong.
func TestAServiceWhosePortIsNotOneIsRefusedBeforeItStarts(t *testing.T) {
	folder := OwnFolder(t)
	service := standIn("")
	service.Settings = func(string) labconfig.Values { return labconfig.Values{"ACCOUNTS_PORT": "0"} }
	h, err := Start(t.Context(), service, Options{})
	if err == nil || h != nil {
		t.Fatalf("Start answered %v and %v for a port that is not one", h, err)
	}
	if !strings.Contains(err.Error(), `ACCOUNTS_PORT is "0"`) {
		t.Errorf("the error does not name the port:\n%v", err)
	}
	HoldsNothing(t, folder, "after the refused start")
}

// TestOnlyAServiceIsStarted: the gateway is started by nobody's tests, and nor is the launcher or the tool.
func TestOnlyAServiceIsStarted(t *testing.T) {
	folder := OwnFolder(t)
	for _, name := range []labtls.Name{labtls.Gateway, labtls.Launcher, labtls.Tool, labtls.Name("nobody")} {
		service := standIn("")
		service.Name = name
		h, err := Start(t.Context(), service, Options{})
		if err == nil || h != nil || !strings.Contains(err.Error(), "is not a service of the lab") {
			t.Errorf("%s: Start answered %v and %v", name, h, err)
		}
	}
	HoldsNothing(t, folder, "after the refused starts")
}

// TestTheTemporaryFolderIsTheTestsOwn: a folder made while a test runs is the temporary folder of the rest of it.
// os.TempDir() reads TMPDIR at each call, in this process and in a process it starts, so the folder OwnFolder makes is
// where the harness's directory, the run's and the engines' are made from then on, and nowhere else.
func TestTheTemporaryFolderIsTheTestsOwn(t *testing.T) {
	before := os.TempDir()
	folder := OwnFolder(t)
	if got, set := os.TempDir(), os.Getenv("TMPDIR"); got != folder || set != folder {
		t.Fatalf("with TMPDIR %q os.TempDir() is %q: the test's folder is %q, and it was %q before", set, got, folder, before)
	}
	// A process the test starts has the same one: this executable, asked for the folder it reads.
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	cmd.Env = append(os.Environ(), helperVar+"=1")
	out, err := cmd.CombinedOutput()
	if got := strings.TrimSpace(string(out)); err != nil || got != folder {
		t.Fatalf("a process the test started reads its temporary folder as %q, not %q: %v", got, folder, err)
	}
}

// TestHelperProcess is not a test: it is the process the test above starts. Started with the variable set, it prints
// its temporary folder and ends; without the variable, it ends at once.
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperVar) == "" {
		return
	}
	fmt.Println(os.TempDir())
	os.Exit(0)
}

// A service under test whose stand-in ends in a way of its own as to its outbound record: without handing it back, or
// with one that holds a name looked up and an address off the loopback. A service hands its record to the launcher on
// the record pipe when it stops; the stop reads it, and these two prove that it does.
func standInEndingWith(record string) Service {
	service := standIn("")
	service.Settings = func(string) labconfig.Values { return labconfig.Values{recordVar: record} }
	return service
}

// TestACloseNamesAServiceThatGaveNoRecord: the stand-in is told to end without handing its record back. The close, which
// reads the records once every process has stopped, names the service with ErrRecord; and nothing is left.
func TestACloseNamesAServiceThatGaveNoRecord(t *testing.T) {
	folder := OwnFolder(t)
	h, err := Start(t.Context(), standInEndingWith("withheld"), Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	pid := h.Pid()
	err = h.Close(t.Context())
	if !errors.Is(err, launcher.ErrRecord) || !strings.Contains(err.Error(), "accounts") || !strings.Contains(err.Error(), "no record") {
		t.Errorf("the close does not name the service that gave no record with ErrRecord: %v", err)
	}
	if alive(pid) {
		t.Errorf("the service, pid %d, is running after the close", pid)
	}
	HoldsNothing(t, folder, "after the close")
}

// TestACloseNamesAServiceWhoseRecordHoldsWhatIsNotTheLoopbacks: the stand-in asks for a name and for an address off the
// loopback, each refused by its own dialer before a connection is made and recorded all the same, and hands that record
// back. The close names the service, the name and the address; and nothing is left.
func TestACloseNamesAServiceWhoseRecordHoldsWhatIsNotTheLoopbacks(t *testing.T) {
	folder := OwnFolder(t)
	h, err := Start(t.Context(), standInEndingWith("elsewhere"), Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	pid := h.Pid()
	err = h.Close(t.Context())
	if err == nil {
		t.Fatal("the close answered no error for a service whose record holds what is not the loopback's")
	}
	if !errors.Is(err, launcher.ErrRecord) || !strings.Contains(err.Error(), "accounts") {
		t.Errorf("the close does not name the service whose record is not the loopback's with ErrRecord: %v", err)
	}
	for _, want := range []string{"looked up localhost:80", "dialed 203.0.113.1:80"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the close does not name %q:\n%v", want, err)
		}
	}
	if alive(pid) {
		t.Errorf("the service, pid %d, is running after the close", pid)
	}
	HoldsNothing(t, folder, "after the close")
}

// TestTheHarnessWaitsUntilTheServiceServes: Start answers only when the service listens. The stand-in is told to wait
// first, and one connection made at once after Start must open.
func TestTheHarnessWaitsUntilTheServiceServes(t *testing.T) {
	service := standIn("")
	service.Settings = func(string) labconfig.Values { return labconfig.Values{delayVar: "600ms"} }
	began := time.Now()
	h, err := Start(t.Context(), service, Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := h.Close(ctx); err != nil {
			t.Errorf("the test's end closed the harness and got %v", err)
		}
	})
	if took := time.Since(began); took < 600*time.Millisecond {
		t.Errorf("Start answered after %s, before the stand-in could listen", took)
	}
	dialer := net.Dialer{Timeout: 100 * time.Millisecond}
	if conn, err := dialer.Dial("tcp", h.Addr()); err != nil {
		t.Errorf("the service is not listening when Start has answered: %v", err)
	} else {
		_ = conn.Close()
	}
}

// TestTheServiceIsBuiltWithGOWORKOff: a workspace named by the environment is ignored by the harness's build, which
// is made with GOWORK=off. A workspace that is not there fails every other build of the module.
func TestTheServiceIsBuiltWithGOWORKOff(t *testing.T) {
	t.Setenv("GOWORK", filepath.Join(t.TempDir(), "nowhere.work"))
	started(t)
}

// heardElsewhere tries the port on every address of this machine that is not the loopback's, and lists those that
// reach it.
func heardElsewhere(t *testing.T, port string) []string {
	t.Helper()
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	var tried int
	var reached []string
	for _, one := range addresses {
		ipnet, ok := one.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		tried++
		addr := net.JoinHostPort(ipnet.IP.String(), port)
		dialer := net.Dialer{Timeout: 300 * time.Millisecond}
		if conn, err := dialer.Dial("tcp", addr); err == nil {
			_ = conn.Close()
			reached = append(reached, addr)
		}
	}
	t.Logf("the port tried on %d addresses of this machine that are not the loopback's", tried)
	return reached
}

// toBeHad says whether a real engine can be had on this machine, from the machine's cache or from its publisher. When
// it cannot, it skips the test and says why. What a publisher serves that is not what was pinned fails the test.
func toBeHad(t *testing.T, engine launcher.Engine) bool {
	t.Helper()
	release, err := launcher.ReleaseOf(engine, launcher.Platform())
	if err != nil {
		t.Skipf("%s cannot be had for %s here, so the harness is not tested with it: %v", engine, launcher.Platform(), err)
	}
	cache, err := labconfig.EngineCache(labconfig.Environ())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := launcher.Fetch(t.Context(), release, cache, launcher.Publishers()); err != nil {
		if errors.Is(err, launcher.ErrDigest) {
			t.Fatalf("%s: what the publisher serves is not what is pinned: %v", release.Archive, err)
		}
		t.Skipf("%s cannot be had from its publisher, so the harness is not tested with it here: %v", release.Archive, err)
	}
	return true
}

// alive says whether a process is running.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// listens says whether something accepts a connection on the address.
func listens(t *testing.T, addr string) bool {
	t.Helper()
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		return false
	}
	return conn.Close() == nil
}
