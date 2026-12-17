// Command trading is the trading service of the lab: the markets. The launcher starts it and gives it its certificate,
// the run's secrets and its settings on its standard input. It opens its store, makes its tables, loads the fake data,
// and serves over mutual TLS until it is told to end; then it stops and closes the store.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/trading/internal/api"
	"github.com/zazzcode/VCX-go/trading/internal/reports"
	"github.com/zazzcode/VCX-go/trading/internal/seed"
	"github.com/zazzcode/VCX-go/trading/internal/server"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// The service's settings of its own, beside what the launcher gives every process and the port the registry reads:
// where its engine listens and where its reports are stored.
const (
	engineVar  = "MYSQL_ADDRESS"
	reportsVar = "REPORTS_DIR"
)

func main() {
	if err := run(); err != nil {
		slog.Error("trading ends", "error", err)
		os.Exit(1)
	}
}

// run is the start of the service, in the lab's order: the pipe, the settings, the material, the store's two pools,
// the server and its listener. The service keeps the record of what it asks for outside itself and, however it ends,
// hands it back to the launcher when it ends, after the store is closed.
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
	address, origins, err := engine(values)
	if err != nil {
		return err
	}
	record := labnet.NewRecorder()
	defer func() { err = errors.Join(err, labconfig.HandBack(record.Dialed(), record.LookedUp())) }()
	// Told to end by a signal, the service stops: the context ends and the stop below follows.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	markets, err := store.Open(ctx, address, record.Dialer(origins...))
	if err != nil {
		return err
	}
	err = serve(ctx, cfg, material, markets, values[reportsVar])
	end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return errors.Join(err, markets.Close(end))
}

// serve loads the fake data, builds the server and the handlers, opens the listener and serves on it until the context
// ends. An error before the listener opens ends the service. The reports are stored under the directory named, or a
// folder of the service's own under the temporary folder of the run, gone when the service ends.
func serve(ctx context.Context, cfg *labconfig.Config, material *labtls.Material, markets *store.Store, named string) error {
	dir := named
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "vcx-trading-reports")
	}
	files, err := reports.Open(dir)
	if err != nil {
		return err
	}
	if _, err := seed.Put(ctx, markets, files); err != nil {
		return errors.Join(err, os.RemoveAll(dir))
	}
	handlers, err := api.New(markets, files)
	if err != nil {
		return err
	}
	options := server.Options{
		Material:      material,
		InternalToken: cfg.InternalToken,
		Verifier:      rpcauth.NewVerifier(cfg.JWTSecret, nil),
		Trading:       handlers,
		Lab:           handlers,
	}
	options = api.WithSafePaths(options, labconfig.Environ()) //switch
	srv := server.New(options)
	listener, err := server.Listen(cfg.Registry[labconfig.Trading].Port)
	if err != nil {
		return err
	}
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = srv.Serve(listener)
	}()
	select {
	case <-served: // the listener closed under the server
	case <-ctx.Done():
		srv.Stop()
		<-served
	}
	return errors.Join(os.RemoveAll(dir))
}

// engine is where the service's engine listens, from its settings: an address on the loopback, the one the service may
// reach.
func engine(values labconfig.Values) (string, []labnet.Origin, error) {
	address := values[engineVar]
	if address == "" {
		return "", nil, fmt.Errorf("%s is not set: the launcher gives the service its engine's address", engineVar)
	}
	if err := labconfig.AssertLoopback(address); err != nil {
		return "", nil, err
	}
	origins, err := labnet.OriginsOf(address)
	if err != nil {
		return "", nil, err
	}
	return address, origins, nil
}
