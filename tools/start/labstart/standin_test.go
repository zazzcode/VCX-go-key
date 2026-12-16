package labstart

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// recordVar tells a stand-in how it is to end as to its outbound record: "withheld", it hands none back; "elsewhere",
// it asks first for a name and for an address off the loopback, each refused by its own dialer before a connection is
// made and recorded all the same; "ends", it ends at once, before it serves. endsVar names the one process whose
// stand-in ends at once, before it serves, as "ends" makes them all. notesVar names a file where each stand-in writes
// its process id when it starts, a line each. healthVar, "503", makes the gateway's stand-in answer that to
// GET /api/v1/health.
const (
	recordVar = "LABSTART_STANDIN_RECORD"
	endsVar   = "LABSTART_STANDIN_ENDS"
	notesVar  = "LABSTART_STANDIN_NOTES"
	healthVar = "LABSTART_STANDIN_HEALTH"
)

// TestMain is the tests' own main, and the stand-in of a process of the lab: this test executable, copied under the name
// on a process's certificate and started by the launcher as that process. It does what a process of the lab does at its
// start and at its end, and nothing more: it takes what the launcher gives on the pipe; the gateway answers
// GET /api/v1/health over HTTP and each service answers grpc.health.v1 over mutual TLS, on the port the registry gives
// it; told to end by a signal, it stops and hands its outbound record back.
func TestMain(m *testing.M) {
	switch filepath.Base(os.Args[0]) {
	case string(labtls.Gateway), string(labtls.Accounts), string(labtls.Trading), string(labtls.Notifications):
		os.Exit(standIn())
	}
	os.Exit(m.Run())
}

// standInBuild answers, for a process, a copy of this test executable under its name in dir: the stand-in of that
// process, which the launcher starts as it starts the process.
func standInBuild(_ context.Context, p Process, dir string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return "", err
	}
	target := filepath.Join(dir, string(p.Name))
	if err := os.WriteFile(target, data, 0o755); err != nil {
		return "", err
	}
	return target, nil
}

func standIn() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := serve(ctx, os.Getenv(recordVar)); err != nil {
		fmt.Fprintln(os.Stderr, "stand-in:", err)
		return 1
	}
	return 0
}

// serve is the start of a process of the lab: the pipe, the settings, the material, the listener, the server; and at its
// end, however it ends, the record handed back to the launcher.
func serve(ctx context.Context, how string) (err error) {
	values, err := labconfig.Pipe()
	if err != nil {
		return err
	}
	cfg, err := labconfig.Load(values)
	if err != nil {
		return err
	}
	material, err := labtls.FromLauncher([]byte(values[labconfig.CertificateVar]), []byte(values[labconfig.KeyVar]), []byte(values[labconfig.AuthorityVar]))
	if err != nil {
		return err
	}
	if path := os.Getenv(notesVar); path != "" {
		if file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = fmt.Fprintln(file, strconv.Itoa(os.Getpid()))
			_ = file.Close()
		}
	}
	record := labnet.NewRecorder()
	if how != "withheld" {
		defer func() { err = errors.Join(err, labconfig.HandBack(record.Dialed(), record.LookedUp())) }()
	}
	if how == "elsewhere" {
		ask, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, _ = record.Dialer().DialContext(ask, "tcp", "localhost:80")
		_, _ = record.Dialer().DialContext(ask, "tcp", "203.0.113.1:80")
		cancel()
	}
	if how == "ends" || os.Getenv(endsVar) == string(material.Name) {
		fmt.Fprintln(os.Stderr, "stand-in: told to end before it serves")
		return nil
	}
	// Where it listens: the port the registry gives it, on the loopback and nowhere else.
	port := strconv.Itoa(cfg.Registry[labconfig.Service(material.Name)].Port)
	if material.Name == labtls.Gateway {
		return answerHTTP(ctx, port, os.Getenv(healthVar))
	}
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return err
	}
	server := grpc.NewServer(grpc.Creds(credentials.NewTLS(labtls.ServerConfig(material))))
	grpc_health_v1.RegisterHealthServer(server, health.NewServer())
	go func() {
		<-ctx.Done()
		server.Stop()
	}()
	return server.Serve(listener)
}

// answerHTTP is the gateway's stand-in: GET /api/v1/health answers 200, or 503 when LABSTART_STANDIN_HEALTH says so, and
// nothing else is served.
func answerHTTP(ctx context.Context, port, health string) error {
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return err
	}
	status := http.StatusOK
	if health == "503" {
		status = http.StatusServiceUnavailable
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/health" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		http.NotFound(w, r)
	})}
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	return server.Serve(listener)
}
