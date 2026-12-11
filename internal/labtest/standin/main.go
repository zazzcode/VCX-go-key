// Command standin is the harness's stand-in for a service of the lab, and is not a service: no store, no seeded data
// and no RPC of a specification is here. It does what every service does at its start, so that the harness is proven
// before any service exists: it takes what the launcher gives on the pipe and refuses to start without what it needs;
// it listens on the port its settings give, which is on the loopback; and it serves over mutual TLS, with the
// interceptor chains of internal/rpcauth over a caller table, until it is told to end. Then it stops, and hands its
// outbound record back to the launcher.
//
// What it answers: grpc.health.v1, and the Lab service's Health and Reset. Health names the store by the address of
// the engine it was given, and says the store serves only while a connection to that address opens. Reset answers
// that nothing was removed.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// The stand-in's settings: the address of the engine it was given; how long to wait before it listens, as a service
// that opens its store slowly does; and how it is to end as to its outbound record, which a test asks for: "withheld",
// it hands none back; "elsewhere", it asks first for a name and for an address off the loopback, each refused by its own
// dialer before a connection is made and recorded all the same.
const (
	engineVar = "STANDIN_ENGINE"
	delayVar  = "STANDIN_DELAY"
	recordVar = "STANDIN_RECORD"
)

// table is the stand-in's caller table, as a service's is: the health probe is the launcher's, and the Lab service's
// methods are the gateway's alone, with the run's token.
var table = rpcauth.Table{
	"/grpc.health.v1.Health/Check": {Callers: []labtls.Name{labtls.Launcher}, Public: true},
	"/grpc.health.v1.Health/Watch": {Callers: []labtls.Name{labtls.Launcher}, Public: true},
	"/vcx.common.v1.Lab/Health":    {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
	"/vcx.common.v1.Lab/Reset":     {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "standin:", err)
		os.Exit(1)
	}
}

// run is the start of a service: the pipe, the settings, the material, the listener, the server. The stand-in keeps the
// record of what it asks for outside itself and, however it ends, hands it back to the launcher when it ends, after the
// server has stopped.
func run() (err error) {
	values, err := labconfig.Pipe()
	if err != nil {
		return err
	}
	cfg, err := labconfig.Load(values)
	if err != nil {
		return err
	}
	material, err := labtls.FromLauncher([]byte(values[labconfig.CertificateVar]), []byte(values[labconfig.KeyVar]),
		[]byte(values[labconfig.AuthorityVar]))
	if err != nil {
		return err
	}
	record := labnet.NewRecorder()
	if values[recordVar] != "withheld" {
		defer func() { err = errors.Join(err, labconfig.HandBack(record.Dialed(), record.LookedUp())) }()
	}
	if values[recordVar] == "elsewhere" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, _ = record.Dialer().DialContext(ctx, "tcp", "localhost:80")
		_, _ = record.Dialer().DialContext(ctx, "tcp", "203.0.113.1:80")
		cancel()
	}
	engine := values[engineVar]
	var origins []labnet.Origin
	if engine != "" {
		if origins, err = labnet.OriginsOf(engine); err != nil {
			return fmt.Errorf("%s is %q: %w", engineVar, engine, err)
		}
	}
	if wait := values[delayVar]; wait != "" {
		delay, err := time.ParseDuration(wait)
		if err != nil {
			return fmt.Errorf("%s is %q: %w", delayVar, wait, err)
		}
		time.Sleep(delay)
	}
	// Where it listens: the port the registry gives it, on the loopback and nowhere else. The constant is on the line
	// that opens the listener, where the repository's measure of the invariant reads it.
	port := strconv.Itoa(cfg.Registry[labconfig.Service(material.Name)].Port)
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, port))
	if err != nil {
		return fmt.Errorf("listening on %s, port %s: %w", labconfig.Loopback, port, err)
	}
	chains := rpcauth.NewChains(table, cfg.InternalToken, rpcauth.NewVerifier(cfg.JWTSecret, noSession))
	server := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(labtls.ServerConfig(material))),
		grpc.ChainUnaryInterceptor(chains.Unary...),
		grpc.ChainStreamInterceptor(chains.Stream...),
	)
	grpc_health_v1.RegisterHealthServer(server, health.NewServer())
	commonv1.RegisterLabServer(server, &lab{name: material.Name, engine: engine, dialer: record.Dialer(origins...)})
	// Told to end by a signal, the stand-in stops, as a service does: the context ends, the server is stopped and Serve
	// answers; then the record is handed back.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		server.Stop()
	}()
	return server.Serve(listener)
}

// noSession says that no session is known to the stand-in: it holds none.
func noSession(context.Context, string) (bool, error) {
	return false, nil
}

// A lab is the stand-in's Lab service: the name it serves under, the address of the engine it was given, and the
// lab's dialer, allowed that address.
type lab struct {
	commonv1.UnimplementedLabServer
	name   labtls.Name
	engine string
	dialer *labnet.Dialer
}

// Health says that the stand-in serves, and of the store only while a connection to the engine's address opens.
func (l *lab) Health(ctx context.Context, _ *commonv1.HealthRequest) (*commonv1.HealthResponse, error) {
	entries := []*commonv1.HealthEntry{{Name: string(l.name), Status: commonv1.ServingStatus_SERVING_STATUS_SERVING}}
	if l.engine != "" {
		status := commonv1.ServingStatus_SERVING_STATUS_NOT_SERVING
		if l.storeAnswers(ctx) {
			status = commonv1.ServingStatus_SERVING_STATUS_SERVING
		}
		entries = append(entries, &commonv1.HealthEntry{Name: l.engine, Status: status})
	}
	return &commonv1.HealthResponse{Entries: entries}, nil
}

// Reset answers that nothing was removed: the stand-in holds nothing.
func (l *lab) Reset(context.Context, *commonv1.ResetRequest) (*commonv1.ResetResponse, error) {
	return &commonv1.ResetResponse{Records: 0}, nil
}

// storeAnswers says whether a connection to the engine's address opens, made with the lab's dialer.
func (l *lab) storeAnswers(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	conn, err := l.dialer.DialContext(ctx, "tcp", l.engine)
	if err != nil {
		return false
	}
	return conn.Close() == nil
}
