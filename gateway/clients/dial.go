// Package clients holds the gateway's gRPC connections to the three services and its GraphQL and REST call helpers.
package clients

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"google.golang.org/grpc"
)

// Clients holds one gRPC client connection to each of the three backend services and the run's internal token for
// system calls.
type Clients struct {
	Accounts      *grpc.ClientConn
	Trading       *grpc.ClientConn
	Notifications *grpc.ClientConn
	InternalToken []byte
}

// Dial opens one mutual-TLS client connection to each service in the registry, dialing solely through dialer.
func Dial(cfg *labconfig.Config, material *labtls.Material, dialer *labnet.Dialer) (*Clients, error) {
	c := &Clients{InternalToken: append([]byte(nil), cfg.InternalToken...)}
	targets := []struct {
		service labconfig.Service
		name    labtls.Name
		dest    **grpc.ClientConn
	}{
		{labconfig.Accounts, labtls.Accounts, &c.Accounts},
		{labconfig.Trading, labtls.Trading, &c.Trading},
		{labconfig.Notifications, labtls.Notifications, &c.Notifications},
	}
	for _, t := range targets {
		addr := cfg.Registry.Addr(t.service)
		conn, err := dialOne(addr, t.name, material, dialer)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("clients: dialing %s at %s: %w", t.service, addr, err), c.Close())
		}
		*t.dest = conn
	}
	return c, nil
}

// dialOne builds one client connection to a service at addr using dialVerified credentials and the lab's dialer, with
// retries disabled.
func dialOne(addr string, service labtls.Name, material *labtls.Material, dialer *labnet.Dialer) (*grpc.ClientConn, error) {
	return grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(dialVerified(material, service)),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp", addr)
		}),
		grpc.WithDisableRetry(),
	)
}

// Close closes all open service connections.
func (c *Clients) Close() error {
	var errs []error
	for _, conn := range []*grpc.ClientConn{c.Accounts, c.Trading, c.Notifications} {
		if conn != nil {
			errs = append(errs, conn.Close())
		}
	}
	c.Accounts, c.Trading, c.Notifications = nil, nil, nil
	return errors.Join(errs...)
}
