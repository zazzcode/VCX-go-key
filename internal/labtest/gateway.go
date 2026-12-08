package labtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
)

// GatewaySpec configures how StartGateway builds and runs the gateway binary against stub or real backend services.
type GatewaySpec struct {
	// Dir is the gateway module directory relative to the repository root (defaults to "gateway").
	Dir string
	// Main is the gateway main package relative to Dir (defaults to "./cmd/gateway").
	Main string
	// Backends is called after the run's authority and secrets are created and before the gateway process starts. It
	// returns the settings passed on the gateway's pipe (typically ACCOUNTS_PORT, TRADING_PORT, NOTIFICATIONS_PORT,
	// and any test-specific settings).
	Backends func(run *launcher.Run) (labconfig.Values, error)
}

// GatewayHarness holds a running gateway process started by the launcher and the recorded HTTP client used to call it.
type GatewayHarness struct {
	dir    string
	addr   string
	url    string
	run    *launcher.Run
	proc   *launcher.Process
	record *labnet.Recorder
	client *http.Client
}

// StartGateway builds the gateway binary with GOWORK=off, creates a run with its own authority and secrets, invokes
// spec.Backends, starts the gateway on a free loopback port, and waits until GET /api/v1/health answers over HTTP.
func StartGateway(ctx context.Context, spec GatewaySpec, o Options) (*GatewayHarness, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if spec.Dir == "" {
		spec.Dir = "gateway"
	}
	if spec.Main == "" {
		spec.Main = "./cmd/gateway"
	}
	dir, err := os.MkdirTemp("", "vcx-")
	if err != nil {
		return nil, err
	}
	h := &GatewayHarness{dir: dir}
	if err := h.begin(ctx, spec, o); err != nil {
		end, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return nil, errors.Join(err, h.Close(end))
	}
	return h, nil
}

func (h *GatewayHarness) begin(ctx context.Context, spec GatewaySpec, o Options) error {
	bin, err := build(ctx, Service{Name: labtls.Gateway, Dir: spec.Dir, Main: spec.Main}, h.dir)
	if err != nil {
		return err
	}
	if h.run, err = launcher.Begin(ctx, launcher.Options{Dir: h.dir, Cache: o.Cache, Out: o.Out}); err != nil {
		return err
	}
	values := labconfig.Values{}
	if spec.Backends != nil {
		extra, err := spec.Backends(h.run)
		if err != nil {
			return err
		}
		for k, v := range extra {
			values[k] = v
		}
	}
	port, err := launcher.FreePort()
	if err != nil {
		return err
	}
	values["GATEWAY_PORT"] = strconv.Itoa(port)
	registry, err := labconfig.NewRegistry(values)
	if err != nil {
		return err
	}
	h.addr = registry.Addr(labconfig.Gateway)
	h.url = "http://" + h.addr
	origins, err := labnet.OriginsOf(h.addr)
	if err != nil {
		return err
	}
	h.record = labnet.NewRecorder()
	h.client = labnet.Guarded(h.record, origins...)
	if h.proc, err = h.run.Start(ctx, labtls.Gateway, []string{bin}, values); err != nil {
		return err
	}
	return h.ready(ctx)
}

func (h *GatewayHarness) ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	healthURL := h.url + "/api/v1/health"
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
		if err == nil {
			resp, err := h.client.Do(req)
			if err == nil {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusServiceUnavailable {
					return nil
				}
			}
		}
		if ended, how := h.proc.Exited(); ended {
			return fmt.Errorf("labtest: gateway ended before serving on %s: %v; its last output:\n%s", h.addr, how, h.proc.Tail())
		}
		if ctx.Err() != nil {
			return fmt.Errorf("labtest: gateway did not answer %s: %v; its last output:\n%s", healthURL, ctx.Err(), h.proc.Tail())
		}
		select {
		case <-ctx.Done():
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Addr is the loopback host:port where the gateway listens.
func (h *GatewayHarness) Addr() string { return h.addr }

// URL is the base HTTP URL of the running gateway ("http://127.0.0.1:<port>").
func (h *GatewayHarness) URL() string { return h.url }

// Pid is the gateway process id.
func (h *GatewayHarness) Pid() int { return h.proc.Pid() }

// Client is the labnet-guarded HTTP client bound to the gateway's address and recording every dial in Record.
func (h *GatewayHarness) Client() *http.Client { return h.client }

// Record is the outbound recorder backing Client.
func (h *GatewayHarness) Record() *labnet.Recorder { return h.record }

// InternalToken returns the run's internal service token in memory.
func (h *GatewayHarness) InternalToken() string { return string(h.run.InternalToken()) }

// Token signs a session JWT for subject and role using the run's JWT secret.
func (h *GatewayHarness) Token(subject, role string) (string, error) {
	session := make([]byte, 16)
	if _, err := rand.Read(session); err != nil {
		return "", fmt.Errorf("labtest: a session for %s's token: %w", subject, err)
	}
	now := time.Now()
	return rpcauth.Issue(h.run.JWTSecret(), &rpcauth.Claims{
		Subject:   subject,
		Session:   hex.EncodeToString(session),
		Role:      role,
		ExpiresAt: now.Add(tokenLifetime),
	}, now)
}

// Close stops the gateway process and removes the temporary directory made for the run.
func (h *GatewayHarness) Close(ctx context.Context) error {
	var errs []error
	if h.run != nil {
		errs = append(errs, h.run.Stop(ctx))
	}
	if h.dir != "" {
		errs = append(errs, os.RemoveAll(h.dir))
	}
	h.dir = ""
	return errors.Join(errs...)
}
