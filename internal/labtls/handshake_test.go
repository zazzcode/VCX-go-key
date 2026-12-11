package labtls_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labtls"
)

// what each side of one dial saw: the listener, then the caller.
type dial struct {
	listener             error             // nil when the listener accepted the handshake
	caller               error             // nil when the caller's handshake completed
	after                error             // what the caller's first read returned; io.EOF when the listener closed after accepting
	version              uint16            // the version the caller negotiated
	toListener, toCaller *x509.Certificate // the certificate each side was shown
}

// handshakes dials a listener of the lab once, on the loopback, and returns what each side saw. The listener closes the
// connection once its handshake is over, accepted or refused.
func handshakes(t *testing.T, listener, caller *tls.Config) dial {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("a listener on the loopback: %v", err)
	}
	defer ln.Close()
	listened := make(chan dial, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			listened <- dial{listener: err}
			return
		}
		defer conn.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv := tls.Server(conn, listener)
		d := dial{listener: srv.HandshakeContext(ctx)}
		if d.listener == nil {
			d.toListener = first(srv.ConnectionState().PeerCertificates)
		}
		listened <- d
	}()

	conn, err := net.DialTimeout("tcp", ln.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatalf("a connection to the listener: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cli := tls.Client(conn, caller)
	d := dial{}
	if err := cli.HandshakeContext(ctx); err != nil {
		d.caller = err
	} else {
		state := cli.ConnectionState()
		d.version, d.toCaller = state.Version, first(state.PeerCertificates)
		if n, err := cli.Read(make([]byte, 1)); n > 0 || !errors.Is(err, io.EOF) {
			d.after = errors.New("the listener neither closed nor refused")
			if err != nil {
				d.after = err
			}
		}
	}
	_ = conn.Close() // the caller is done; a listener still waiting for it ends now
	other := <-listened
	d.listener, d.toListener = other.listener, other.toListener
	return d
}

// first is the certificate a side was shown at the front of the chain, or none.
func first(chain []*x509.Certificate) *x509.Certificate {
	if len(chain) == 0 {
		return nil
	}
	return chain[0]
}

func TestHandshakeAccepted(t *testing.T) {
	// Mutual TLS 1.3 between processes of one run: each side reads the other's name from the verified certificate.
	l := start(t)
	accounts := labtls.ServerConfig(l.material[labtls.Accounts])
	caller := func(name labtls.Name) *tls.Config { return labtls.ClientConfig(l.material[name], labtls.Accounts) }

	byAddress := caller(labtls.Gateway)
	byAddress.ServerName = "127.0.0.1"

	cases := []struct {
		what             string
		listener, caller *tls.Config
		as               labtls.Name
	}{
		{"the gateway to accounts", accounts, caller(labtls.Gateway), labtls.Gateway},
		{"the launcher", accounts, caller(labtls.Launcher), labtls.Launcher},
		{"a person's tool", accounts, caller(labtls.Tool), labtls.Tool},
		{"the loopback address standing for the service's name", accounts, byAddress, labtls.Gateway},
	}
	for _, c := range cases {
		d := handshakes(t, c.listener, c.caller)
		var shown labtls.Name
		if d.toCaller != nil {
			shown, _ = labtls.Caller(d.toCaller)
		}
		if d.listener != nil || d.caller != nil || d.after != nil || d.version != tls.VersionTLS13 || shown != labtls.Accounts {
			t.Errorf("%s: not completed as it must be: %+v; the caller was shown %s", c.what, d, shown)
			continue
		}
		if got, err := labtls.Caller(d.toListener); err != nil || got != c.as {
			t.Errorf("%s: the listener reads the caller as %q, %v; %s was expected", c.what, got, err, c.as)
		}
	}
}
