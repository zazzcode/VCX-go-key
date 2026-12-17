// Command notifications is the notifications service of the lab: the announcements. The launcher starts it and gives it
// its certificate and the run's secrets on its standard input. It opens its store, a database in its own memory, makes
// its tables, loads the fake data, and serves over mutual TLS until it is told to end; then it stops and closes the store.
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

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/api"
	"github.com/zazzcode/VCX-go/notifications/internal/seed"
	"github.com/zazzcode/VCX-go/notifications/internal/server"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("notifications ends", "error", err)
		os.Exit(1)
	}
}

// run is the start of the service, in the lab's order: the pipe, the settings, the material, the store, the server and
// its listener. The service has no setting of its own: its store is in its memory, and no engine is started for it.
// However the service ends, the store is closed, within ten seconds; and it keeps the record of what it asks for outside
// itself and hands it back to the launcher when it ends, after the store is closed.
func run() (err error) {
	values, err := labconfig.Pipe()
	if err != nil {
		return err
	}
	cfg, err := labconfig.Load(values)
	if err != nil {
		return err
	}
	receiver, err := receiverOf(values)
	if err != nil {
		return err
	}
	material, err := labtls.FromLauncher([]byte(values[labconfig.CertificateVar]), []byte(values[labconfig.KeyVar]),
		[]byte(values[labconfig.AuthorityVar]))
	if err != nil {
		return err
	}
	record := labnet.NewRecorder()
	defer func() { err = errors.Join(err, labconfig.HandBack(record.Dialed(), record.LookedUp())) }()
	// Told to end by a signal, the service stops: the context ends and the stop below follows.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	announcements, err := store.Open(ctx)
	if err != nil {
		return err
	}
	err = serve(ctx, cfg, material, record, receiver, announcements)
	// The store is closed after the service has stopped, and the close is waited for no longer than ten seconds.
	end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return errors.Join(err, announcements.Close(end))
}

// receiverVar names where the lab's webhook receiver listens in a process's settings: an http origin, the loopback
// and a port. The fake data's webhook URLs name it, and a delivery is made to no other origin.
const receiverVar = "NOTIFICATIONS_RECEIVER"

// receiverOf is the receiver a process is given, the default when it is given none. An origin that is not one the
// lab can name ends the service before it listens.
func receiverOf(values labconfig.Values) (string, error) {
	receiver := values[receiverVar]
	if receiver == "" {
		receiver = seed.Receiver
	}
	if _, err := labnet.ParseOrigins([]string{receiver}); err != nil {
		return "", fmt.Errorf("the webhook receiver %q: %w", receiver, err)
	}
	return receiver, nil
}

// serve loads the fake data, builds the server and the handlers, opens the listener and serves on it until the context
// ends. An error before the listener opens ends the service.
func serve(ctx context.Context, cfg *labconfig.Config, material *labtls.Material, record *labnet.Recorder, receiver string, announcements *store.Store) error {
	if _, err := seed.Put(ctx, announcements, receiver); err != nil {
		return err
	}
	handlers, err := api.New(announcements, record, receiver)
	if err != nil {
		return err
	}
	options := server.Options{
		Material:      material,
		InternalToken: cfg.InternalToken,
		Verifier:      rpcauth.NewVerifier(cfg.JWTSecret, nil),
		Notifications: handlers,
		Lab:           handlers,
	}
	options = api.WithSafePaths(options, labconfig.Environ()) //switch
	srv := server.New(options)
	port := strconv.Itoa(cfg.Registry[labconfig.Notifications].Port)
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
