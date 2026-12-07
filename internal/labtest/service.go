package labtest

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// StartTimeout is how long a service is given from its start until it answers that it serves. A variable for a test
// to shorten.
var StartTimeout = 60 * time.Second

// build builds the service's binary from its module, with GOWORK=off and from the module's directory, and answers
// where it is: in dir, which the harness removes.
func build(ctx context.Context, s Service, dir string) (string, error) {
	if s.Main == "" {
		return "", fmt.Errorf("labtest: %s has no main package to build", s.Name)
	}
	// The go command of the path: a test binary is run by it, and the build is made by no other.
	goBin, err := exec.LookPath("go")
	if err != nil {
		return "", fmt.Errorf("labtest: the go command, which builds %s, is not on the path: %w", s.Main, err)
	}
	bin := filepath.Join(dir, "service")
	cmd := exec.CommandContext(ctx, goBin, "build", "-o", bin, s.Main)
	cmd.Dir = filepath.Join(root(), filepath.FromSlash(s.Dir))
	env := make([]string, 0, len(os.Environ())+1)
	for _, one := range os.Environ() {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	cmd.Env = append(env, "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("labtest: building %s of %s, with GOWORK=off: %v\n%s", s.Main, s.Dir, err, out)
	}
	return bin, nil
}

// root is the repository's root: the directory above internal/labtest, where this package's sources are.
func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// launch starts the service: a port nothing holds, on the loopback, is chosen for it when none is given, and it is
// given in its settings; its own settings are added; and it is started by the run, which gives it its material and
// the secrets on a pipe. Then it is waited for until it serves, and the test's clients are made.
func (h *Harness) launch(ctx context.Context, bin string, port int) error {
	var err error
	if port < 0 {
		if port, err = launcher.FreePort(); err != nil {
			return err
		}
	}
	h.port = port
	variable := strings.ToUpper(string(h.service.Name)) + "_PORT"
	values := labconfig.Values{variable: strconv.Itoa(port)}
	if h.service.Settings != nil {
		for name, value := range h.service.Settings(h.engine) {
			values[name] = value
		}
	}
	registry, err := labconfig.NewRegistry(values)
	if err != nil {
		return err
	}
	h.addr = registry.Addr(labconfig.Service(h.service.Name))
	if want := (labconfig.Address{Host: labconfig.Loopback, Port: port}).String(); h.addr != want {
		return fmt.Errorf("labtest: %s would listen on %s, not on %s: %s does not name the port the harness chose",
			h.service.Name, h.addr, want, variable)
	}
	origin, err := labnet.OriginsOf(h.addr)
	if err != nil {
		return err
	}
	// One record for a harness, the first launch's and the next's: a restart starts the service again on the same
	// address, and what was dialed before it stays in the record that is read at the stop.
	if h.record == nil {
		h.record = labnet.NewRecorder()
		h.dialer = h.record.Dialer(origin...)
	}
	h.proc, err = h.run.Start(ctx, h.service.Name, append([]string{bin}, h.service.Args...), values)
	if err != nil {
		return err
	}
	if err := h.serving(ctx); err != nil {
		return err
	}
	return h.makeClients()
}

// serving waits until the service answers, to grpc.health.v1 and over mutual TLS, that it serves: the harness's
// clients are made after, as the gateway's are. A service that ends first is named with the last of what it wrote.
func (h *Harness) serving(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	probe, err := h.connect(labtls.Launcher)
	if err != nil {
		return err
	}
	defer probe.Close()
	health := grpc_health_v1.NewHealthClient(probe)
	for {
		answer, err := health.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
		if err == nil && answer.Status == grpc_health_v1.HealthCheckResponse_SERVING {
			return nil
		}
		last := "no answer"
		if err == nil {
			last = answer.Status.String()
		}
		if ended, how := h.proc.Exited(); ended {
			return fmt.Errorf("labtest: %s ended before it served on %s: %v; its last output:\n%s", h.service.Name, h.addr, how, h.proc.Tail())
		}
		if ctx.Err() != nil {
			return fmt.Errorf("labtest: %s does not answer that it serves on %s, and says %s: %v; its last output:\n%s",
				h.service.Name, h.addr, last, ctx.Err(), h.proc.Tail())
		}
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// connect is a client connection to the service, made through the lab's dialer and holding the certificate of the
// name's: the launcher's for the probe, the gateway's or the tool's for a test.
func (h *Harness) connect(name labtls.Name) (*grpc.ClientConn, error) {
	material, err := h.run.Material(name)
	if err != nil {
		return nil, err
	}
	return grpc.NewClient(h.addr,
		grpc.WithTransportCredentials(credentials.NewTLS(labtls.ClientConfig(material, h.service.Name))),
		grpc.WithContextDialer(h.dial),
	)
}

// dial connects to the service's address, and to no other: it is what a client connection of the harness is made with.
func (h *Harness) dial(ctx context.Context, _ string) (net.Conn, error) {
	return h.dialer.DialContext(ctx, "tcp", h.addr)
}
