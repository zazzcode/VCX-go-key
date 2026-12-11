// key-only: internal/labtls/refused_test.go

package labtls_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labtls"
)

// certificate is a process's certificate and key of another lab, as crypto/tls holds them.
func certificate(t *testing.T, l *lab, name labtls.Name) tls.Certificate {
	t.Helper()
	h := l.handed[name]
	pair, err := tls.X509KeyPair(h[0], h[1])
	if err != nil {
		t.Fatalf("%s's certificate and key as PEM: %v", name, err)
	}
	return pair
}

func TestFromLauncherRefusesWhatIsNotTheRuns(t *testing.T) {
	// FromLauncher: a process takes the material the launcher
	// hands it, or it does not start. No missing piece, no certificate of another authority, no key of another's and
	// nothing that does not parse is replaced by a file.
	l, other := start(t), start(t)
	own, foreign := l.handed[labtls.Gateway], other.handed[labtls.Gateway]
	notACertificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("not a certificate")})
	notAKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("not a key")})
	exchange, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("a key for a key exchange: %v", err)
	}
	exchangeDER, err := x509.MarshalPKCS8PrivateKey(exchange)
	if err != nil {
		t.Fatalf("a key for a key exchange as PKCS 8: %v", err)
	}
	anExchangeKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: exchangeDER})
	cases := []struct {
		what                        string
		certificate, key, authority []byte
		refused                     string
	}{
		{"no authority", own[0], own[1], nil, "the authority's certificate"},
		{"no certificate", nil, own[1], own[2], "the process's certificate"},
		{"no key", own[0], nil, own[2], "the process's key"},
		{"blank documents", []byte("\n"), []byte(" "), []byte(""), ""},
		{"a certificate another authority signed", foreign[0], foreign[1], own[2], "is refused"},
		{"another process's key", own[0], l.handed[labtls.Launcher][1], own[2], "not the one its certificate names"},
		{"a certificate that does not parse", notACertificate, own[1], own[2], "the process's certificate does not parse"},
		{"a key that does not parse", own[0], notAKey, own[2], "does not parse"},
		{"a key that signs nothing", own[0], anExchangeKey, own[2], "signs nothing"},
		{"a process's certificate as the authority", own[0], own[1], l.handed[labtls.Accounts][0], "signs nothing"},
	}
	for _, c := range cases {
		m, err := labtls.FromLauncher(c.certificate, c.key, c.authority)
		if err == nil || m != nil {
			t.Errorf("%s: received %v, %v; a refusal was expected", c.what, m, err)
			continue
		}
		if !strings.HasPrefix(err.Error(), "labtls: ") || (c.refused != "" && !strings.Contains(err.Error(), c.refused)) {
			t.Errorf("%s: refused as %q; %q was expected in it", c.what, err, c.refused)
		}
	}
}

func TestHandshake(t *testing.T) {
	// The values of service-communication section 3, each once: TLS 1.3 on both sides, the run's authority on
	// both, a certificate asked of every caller, the service's name checked by the caller. The launcher and a person's
	// tool complete a handshake like the gateway: which RPCs a name may call is rpcauth's to say.
	l, other := start(t), start(t)
	accounts := labtls.ServerConfig(l.material[labtls.Accounts])
	caller := func(name labtls.Name) *tls.Config { return labtls.ClientConfig(l.material[name], labtls.Accounts) }

	bare, old, misnamed, byAddress, foreign := caller(labtls.Gateway), caller(labtls.Gateway), caller(labtls.Gateway), caller(labtls.Gateway), caller(labtls.Gateway)
	bare.Certificates = nil
	old.MinVersion, old.MaxVersion = tls.VersionTLS12, tls.VersionTLS12 // a client of the first lab's day
	misnamed.ServerName = labtls.Trading.DNS()
	byAddress.ServerName = "127.0.0.1"
	foreign.Certificates = []tls.Certificate{certificate(t, other, labtls.Gateway)}

	cases := []struct {
		what             string
		listener, caller *tls.Config
		refused          string // empty when the handshake is accepted; else the side that refuses and what it says
		says             string
		as               labtls.Name // the name the listener reads
	}{
		{"the gateway to accounts", accounts, caller(labtls.Gateway), "", "", labtls.Gateway},
		{"the launcher", accounts, caller(labtls.Launcher), "", "", labtls.Launcher},
		{"a person's tool", accounts, caller(labtls.Tool), "", "", labtls.Tool},
		{"the loopback address standing for the service's name", accounts, byAddress, "", "", labtls.Gateway},
		{"a caller at TLS 1.2", accounts, old, "caller", "protocol version", ""},
		{"a caller without a certificate", accounts, bare, "listener", "", ""},
		{"a caller from another authority", accounts, foreign, "listener", "", ""},
		{"a service from another authority", labtls.ServerConfig(other.material[labtls.Accounts]), caller(labtls.Gateway), "caller", "unknown authority", ""},
		{"a service called by another service's name", accounts, misnamed, "caller", "not trading.vcx.internal", ""},
	}
	for _, c := range cases {
		d := handshakes(t, c.listener, c.caller)
		var shown labtls.Name
		if d.toCaller != nil {
			shown, _ = labtls.Caller(d.toCaller)
		}
		if c.refused == "" {
			if d.listener != nil || d.caller != nil || d.after != nil || d.version != tls.VersionTLS13 || shown != labtls.Accounts {
				t.Errorf("%s: not completed as it must be: %+v; the caller was shown %s", c.what, d, shown)
				continue
			}
			if got, err := labtls.Caller(d.toListener); err != nil || got != c.as {
				t.Errorf("%s: the listener reads the caller as %q, %v; %s was expected", c.what, got, err, c.as)
			}
			continue
		}
		if d.listener == nil && d.caller == nil && d.after == nil {
			t.Errorf("%s: accepted; a refusal was expected", c.what)
			continue
		}
		if c.refused == "listener" && d.listener == nil {
			t.Errorf("%s: the listener accepted; it was to refuse", c.what)
		}
		if c.refused == "listener" && d.after == nil {
			t.Errorf("%s: the caller was not told of the refusal: %+v", c.what, d)
		}
		if c.refused == "caller" && (d.caller == nil || !strings.Contains(d.caller.Error(), c.says)) {
			t.Errorf("%s: the caller's refusal is %v; one saying %q was expected", c.what, d.caller, c.says)
		}
	}
}
