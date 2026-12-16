package labstart

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// probe asks a service, by the name on its certificate, whether it serves, over mutual TLS with the launcher's
// certificate and through the lab's dialer, and waits until it answers SERVING, or its process ends, or ctx is done.
// Every service's probe reaches the same line to make its connection: the service's address from the registry, the
// launcher's certificate from the run, and the lab's dialer. A service that ends first is named with the last of what
// it wrote.
func (l *Lab) probe(ctx context.Context, name labtls.Name) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	material, err := l.Run.Material(labtls.Launcher)
	if err != nil {
		return err
	}
	conn, err := grpc.NewClient(l.Ports.Addr(labconfig.Service(name)), grpc.WithTransportCredentials(credentials.NewTLS(labtls.ClientConfig(material, name))), grpc.WithContextDialer(l.dial))
	if err != nil {
		return err
	}
	defer conn.Close()
	health := grpc_health_v1.NewHealthClient(conn)
	for {
		answer, err := health.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
		if err == nil && answer.Status == grpc_health_v1.HealthCheckResponse_SERVING {
			return nil
		}
		last := "no answer"
		if err == nil {
			last = answer.Status.String()
		}
		if ended, how := l.procs[name].Exited(); ended {
			return fmt.Errorf("%s ended before it served on %s: %v; its last output:\n%s", name, l.Ports.Addr(labconfig.Service(name)), how, l.procs[name].Tail())
		}
		if ctx.Err() != nil {
			return fmt.Errorf("%s does not answer that it serves on %s, and says %s: %v; its last output:\n%s", name, l.Ports.Addr(labconfig.Service(name)), last, ctx.Err(), l.procs[name].Tail())
		}
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// dial connects to the address it is given and to no other: through the lab's dialer, which reaches the lab's addresses
// alone and writes each dial to the probe's record. It is what a client connection of the probe is made with.
func (l *Lab) dial(ctx context.Context, address string) (net.Conn, error) {
	return l.dialer.DialContext(ctx, "tcp", address)
}

// serving waits until the gateway answers GET /api/v1/health with 200, through the lab's dialer, or ends, or ctx is done.
// Another status is not the lab up: a 503 says that the gateway cannot reach a service, and the wait goes on and names
// the status at the end. Nor is a 200 the gateway's once the gateway has ended, whoever answers on its port: the gateway
// is looked at before its answer is believed.
func (l *Lab) serving(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	client := labnet.Guarded(l.record, l.origins...)
	defer client.CloseIdleConnections()
	health := l.URL() + "/api/v1/health"
	last := "no answer"
	for {
		answer, err := http.NewRequestWithContext(ctx, http.MethodGet, health, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(answer)
		if err == nil {
			body, _ := io.ReadAll(response.Body)
			_ = response.Body.Close()
			if response.StatusCode != http.StatusOK {
				last = response.Status + " " + string(body)
			}
		}
		if ended, how := l.procs[Gateway().Name].Exited(); ended {
			return fmt.Errorf("%s ended before it answered %s: %v; its last output:\n%s", Gateway().Name, health, how, l.procs[Gateway().Name].Tail())
		}
		if err == nil && response.StatusCode == http.StatusOK {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("%s does not answer 200 to %s, and answered last %s: %v; its last output:\n%s", Gateway().Name, health, last, ctx.Err(), l.procs[Gateway().Name].Tail())
		}
		select {
		case <-ctx.Done():
		case <-time.After(50 * time.Millisecond):
		}
	}
}
