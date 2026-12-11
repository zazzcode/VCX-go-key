package labtest

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

// Gateway is a client connection to the service holding the gateway's certificate: what a test calls with, to act as
// the gateway. A method a service's table keeps to the gateway asks also for the run's token, which AsGateway puts on
// the call. The connection is the same until the service is restarted or the harness closed.
func (h *Harness) Gateway() *grpc.ClientConn {
	return h.gateway
}

// Tool is a client connection to the service holding the tool's certificate: a stranger with a valid certificate, whom
// the handshake admits and a service's caller table refuses.
func (h *Harness) Tool() *grpc.ClientConn {
	return h.tool
}

// Launcher is a client connection to the service holding the launcher's certificate, as the probe that waited for the
// service at its start is. A service's table answers it health alone. The connection is the caller's to close.
func (h *Harness) Launcher() (*grpc.ClientConn, error) {
	return h.connect(labtls.Launcher)
}

// AsGateway marks a call as the gateway's from inside: the run's token in its metadata, as the gateway sends it on a
// method its row keeps to the gateway. The token is this run's alone and is held in memory.
func (h *Harness) AsGateway(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, rpcauth.InternalTokenHeader, string(h.run.InternalToken()))
}

// tokenLifetime is how long a token AsUser signs is good for: as long as the run's certificates, which no token outlives.
const tokenLifetime = labtls.Lifetime

// AsUser marks a call as a user's: a session token for the subject and the role, signed with the run's secret, in the
// authorization metadata, as a client's token reaches a service through the gateway. The session is the token's own and no
// service holds a record of it, which the services allow, as the first lab does. The token names no person: the subject is
// one of the fake users.
func (h *Harness) AsUser(ctx context.Context, subject, role string) (context.Context, error) {
	session := make([]byte, 16)
	if _, err := rand.Read(session); err != nil {
		return ctx, fmt.Errorf("labtest: a session for %s's token: %w", subject, err)
	}
	now := time.Now()
	token, err := rpcauth.Issue(h.run.JWTSecret(), &rpcauth.Claims{
		Subject: subject, Session: hex.EncodeToString(session), Role: role, ExpiresAt: now.Add(tokenLifetime),
	}, now)
	if err != nil {
		return ctx, err
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token), nil
}

// bare is a client's settings for the service without any certificate: TLS 1.3 at the least, the run's authority as
// the only root, and the service's name checked against its certificate.
func (h *Harness) bare() (*tls.Config, error) {
	material, err := h.run.Material(labtls.Tool)
	if err != nil {
		return nil, err
	}
	config := labtls.ClientConfig(material, h.service.Name)
	config.Certificates = nil
	return config, nil
}

// Dial connects to the service without any certificate, over TLS through the lab's dialer: a caller the lab does not
// know. In TLS 1.3 the server's refusal follows the client's last message, so the handshake ends from here; the
// refusal is met by the first read.
func (h *Harness) Dial(ctx context.Context) (net.Conn, error) {
	config, err := h.bare()
	if err != nil {
		return nil, err
	}
	conn, err := h.dial(ctx, h.addr)
	if err != nil {
		return nil, err
	}
	secure := tls.Client(conn, config)
	if err := secure.HandshakeContext(ctx); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return secure, nil
}

// Anonymous is a client connection to the service without any certificate, as Dial's connection is: a call on it
// fails, since the service refuses a caller that holds none. The connection is the caller's to close.
func (h *Harness) Anonymous() (*grpc.ClientConn, error) {
	config, err := h.bare()
	if err != nil {
		return nil, err
	}
	return grpc.NewClient(h.addr,
		grpc.WithTransportCredentials(credentials.NewTLS(config)),
		grpc.WithContextDialer(h.dial),
	)
}

// ExpectStop declares that the test expects the service to stop, by a request of the lab's own or by the test's hand:
// the close then does not name the end, and Restart may be called once.
func (h *Harness) ExpectStop() {
	h.expected = true
}

// Restart starts the service again after a stop the test declared: it is stopped if it still runs, and its end is
// taken as it is if it has ended. Then it is started as at the first time, on the same port and with the same engine,
// waited for until it serves, and the test's clients are made again. The declaration is spent: a second restart asks
// for another.
func (h *Harness) Restart(ctx context.Context) error {
	if !h.expected {
		return fmt.Errorf("labtest: Restart is called and the test declared no stop: ExpectStop says it expects one")
	}
	h.expected = false
	first := h.proc.Pid()
	errs := h.closeClients()
	if err := h.proc.Stop(ctx); err != nil {
		errs = append(errs, err)
	}
	if err := h.launch(ctx, h.bin, h.port); err != nil {
		errs = append(errs, err)
		return errors.Join(errs...)
	}
	if h.proc.Pid() == first {
		errs = append(errs, fmt.Errorf("labtest: the service is the same process after the restart, pid %d", first))
	}
	return errors.Join(errs...)
}

// makeClients makes the test's two connections, once the service serves.
func (h *Harness) makeClients() error {
	var err error
	if h.gateway, err = h.connect(labtls.Gateway); err != nil {
		return err
	}
	if h.tool, err = h.connect(labtls.Tool); err != nil {
		return errors.Join(append([]error{err}, h.closeClients()...)...)
	}
	return nil
}

// closeClients closes the test's two connections, which are made again after a restart, or not at all.
func (h *Harness) closeClients() []error {
	var errs []error
	for _, conn := range []*grpc.ClientConn{h.gateway, h.tool} {
		if conn != nil {
			if err := conn.Close(); err != nil {
				errs = append(errs, err)
			}
		}
	}
	h.gateway, h.tool = nil, nil
	return errs
}
