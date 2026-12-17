// Command gateway is the lab's HTTP/1.1 edge: it serves the single GraphQL schema and every REST route on loopback,
// forwarding calls to the three backend services over mutual TLS.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/rest"
	"github.com/zazzcode/VCX-go/gateway/server"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// callTimeoutVar is the setting of one run that sets the deadline the gateway places on its outbound calls: a positive
// duration. Without it, clients.CallTimeout holds.
const callTimeoutVar = "GATEWAY_CALL_TIMEOUT"

func main() {
	printRoutes := flag.Bool("print-routes", false, "write the mux's registered routes as JSON to stdout and exit without listening")
	flag.Parse()
	if *printRoutes {
		if err := writeRoutes(); err != nil {
			slog.Error("gateway print-routes", "error", err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.Error("gateway ends", "error", err)
		os.Exit(1)
	}
}

func writeRoutes() error {
	_, routes := server.NewMux(dependencies(nil))
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"routes": routes})
}

// dependencies assembles the value the gateway runs with: the REST handlers and the GraphQL resolver, held through the
// interfaces the mux registers, and each setting that has a row on its own line, as the run sets it. No client is
// dialed where none is given, and nothing of the value is asked for a call.
func dependencies(conns *clients.Clients) server.Dependencies {
	h := &rest.Handlers{Clients: conns}
	return server.Dependencies{
		Clients:  conns,
		Routes:   h,
		Resolver: &graph.Resolver{Clients: conns},
		GraphQL: server.GraphQLSettings{
			Limits: server.StrictQueryLimits,
		},
		HTTP:          server.StrictTimeouts,
		PublicHeaders: true,
	}
}

// run is the start of the gateway: the pipe, the settings, the material, the connections to the three services, and the
// listener. The gateway keeps the record of what it asks for outside itself and, however it ends, hands it back to the
// launcher when it ends, after the listener is closed.
func run() (err error) {
	values, err := labconfig.Pipe()
	if err != nil {
		return err
	}
	cfg, err := labconfig.Load(values)
	if err != nil {
		return err
	}
	material, err := labtls.FromLauncher(
		[]byte(values[labconfig.CertificateVar]),
		[]byte(values[labconfig.KeyVar]),
		[]byte(values[labconfig.AuthorityVar]),
	)
	if err != nil {
		return err
	}
	record := labnet.NewRecorder()
	defer func() { err = errors.Join(err, labconfig.HandBack(record.Dialed(), record.LookedUp())) }()
	if raw := values[callTimeoutVar]; raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return fmt.Errorf("gateway: %s is %q, not a positive duration", callTimeoutVar, raw)
		}
		clients.CallTimeout = d
	}

	origins, err := labnet.OriginsOf(
		cfg.Registry.Addr(labconfig.Accounts),
		cfg.Registry.Addr(labconfig.Trading),
		cfg.Registry.Addr(labconfig.Notifications),
	)
	if err != nil {
		return err
	}
	dialer := record.Dialer(origins...)
	conns, err := clients.Dial(cfg, material, dialer)
	if err != nil {
		return err
	}

	deps := dependencies(conns)
	deps = server.WithSafePaths(deps, labconfig.Environ()) //switch
	mux, _ := server.NewMux(deps)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErr := server.Run(ctx, cfg.Registry[labconfig.Gateway].Port, mux, deps.HTTP)
	return errors.Join(serveErr, conns.Close())
}
