// Command accounts is the accounts service of the lab: the users. The launcher starts it and gives it its certificate,
// the run's secrets and its settings on its standard input. It opens its store, loads the fake data, and serves over
// mutual TLS until it is told to end; then it stops and closes the store.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/zazzcode/VCX-go/accounts/internal/api"
	"github.com/zazzcode/VCX-go/accounts/internal/seed"
	"github.com/zazzcode/VCX-go/accounts/internal/server"
	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
)

// The service's own settings, beside what the launcher gives every process and the port the registry reads: where its
// engine listens, and where the users' documents live. The documents' directory, when the setting is empty, is one the
// service makes for itself under the run's temporary directory and removes when it ends.
const (
	engineVar    = "MONGODB_ADDRESS"
	documentsVar = "DOCUMENTS_DIR"
)

func main() {
	if err := run(); err != nil {
		slog.Error("accounts ends", "error", err)
		os.Exit(1)
	}
}

// run is the start of the service, in the lab's order: the pipe, the settings, the material, the store, the server and
// its listener. The service keeps the record of what it asks for outside itself and, however it ends, hands it back to
// the launcher when it ends, after the store is closed.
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
	documents := values[documentsVar]
	if documents == "" {
		made, err := os.MkdirTemp("", "accounts-documents-")
		if err != nil {
			return fmt.Errorf("the documents' directory: %w", err)
		}
		documents = made
		defer os.RemoveAll(documents)
	}
	record := labnet.NewRecorder()
	defer func() { err = errors.Join(err, labconfig.HandBack(record.Dialed(), record.LookedUp())) }()
	// Told to end by a signal, the service stops: the context ends and the stop below follows.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	users, err := store.Open(ctx, address, record.Dialer(origins...))
	if err != nil {
		return err
	}
	err = serve(ctx, cfg, material, users, documents)
	end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return errors.Join(err, users.Close(end))
}

// serve loads the fake data, builds the server and the handlers, and serves on the service's address until the context
// ends. An error before the listener opens ends the service.
func serve(ctx context.Context, cfg *labconfig.Config, material *labtls.Material, users *store.Store, documents string) error {
	if _, err := seed.Put(ctx, users, documents); err != nil {
		return err
	}
	handlers, err := api.New(api.Options{Store: users, Secret: cfg.JWTSecret, Documents: documents})
	if err != nil {
		return err
	}
	options := server.Options{
		Material:      material,
		InternalToken: cfg.InternalToken,
		Verifier:      rpcauth.NewVerifier(cfg.JWTSecret, nil),
		Accounts:      handlers,
		Lab:           handlers,
	}
	options = api.WithSafePaths(options, labconfig.Environ()) //switch
	srv := server.New(options)
	port := strconv.Itoa(cfg.Registry[labconfig.Accounts].Port)
	// Where it listens: the port the registry gives it, on the loopback and nowhere else. The constant is on the line
	// that opens the listener, where the repository's measure of the invariant reads it.
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, port))
	if err != nil {
		return fmt.Errorf("listening on %s, port %s: %w", labconfig.Loopback, port, err)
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
	return nil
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
