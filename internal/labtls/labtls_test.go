package labtls_test

import (
	"bytes"
	"crypto"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labtls"
)

// The processes of the lab, by name.
var names = []labtls.Name{labtls.Gateway, labtls.Launcher, labtls.Tool, labtls.Accounts, labtls.Trading, labtls.Notifications}

// A lab is one run in a test: an authority, a certificate for each of its processes, and each process's material as the
// launcher hands it on.
type lab struct {
	material map[labtls.Name]*labtls.Material
	handed   map[labtls.Name][3][]byte // the certificate, the key, the authority
}

// start is a lab whose authority was just made.
func start(t *testing.T) *lab {
	t.Helper()
	authority, err := labtls.NewAuthority()
	if err != nil {
		t.Fatalf("the authority: %v", err)
	}
	l := &lab{material: map[labtls.Name]*labtls.Material{}, handed: map[labtls.Name][3][]byte{}}
	for _, name := range names {
		m, err := authority.Issue(name)
		if err != nil {
			t.Fatalf("%s's certificate: %v", name, err)
		}
		certificate, key, ca, err := m.PEM()
		if err != nil {
			t.Fatalf("%s's material as PEM: %v", name, err)
		}
		l.material[name], l.handed[name] = m, [3][]byte{certificate, key, ca}
	}
	return l
}

func TestTheAuthority(t *testing.T) {
	// The authority of a run, as service-communication section 4 names it: a P-256 key, a certificate that signs
	// certificates, "VCX run authority", valid for a day from the start.
	ca := start(t).material[labtls.Gateway].Authority
	if got := ca.Subject.CommonName; got != "VCX run authority" {
		t.Errorf("the authority is %q", got)
	}
	if !ca.IsCA || ca.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Errorf("the authority signs no certificate: IsCA %t, KeyUsage %d", ca.IsCA, ca.KeyUsage)
	}
	if span := ca.NotAfter.Sub(ca.NotBefore); span != labtls.Lifetime+time.Minute {
		t.Errorf("the authority is valid for %s; %s was expected, a minute of leeway aside", span, labtls.Lifetime)
	}
	// Made a moment ago: it began no further back than two minutes, and it ends a day after it began.
	if time.Since(ca.NotBefore) > 2*time.Minute || time.Until(ca.NotAfter) < labtls.Lifetime-2*time.Minute {
		t.Errorf("the authority runs from %s to %s", ca.NotBefore, ca.NotAfter)
	}
	if key, ok := ca.PublicKey.(*ecdsa.PublicKey); !ok || key.Curve != elliptic.P256() {
		t.Errorf("the authority's key is %T", ca.PublicKey)
	}
}

func TestCertificates(t *testing.T) {
	// Each process's certificate carries its name, the three services' also the loopback address; a service's is for
	// servers, the others' for callers; the authority signed each, and Caller reads each name back.
	l := start(t)
	serials := map[string]bool{}
	for _, name := range names {
		m := l.material[name]
		cert := m.Certificate
		if len(cert.DNSNames) != 1 || cert.DNSNames[0] != name.DNS() {
			t.Errorf("%s is named %v in its certificate", name, cert.DNSNames)
		}
		if got, err := labtls.Caller(cert); err != nil || got != name {
			t.Errorf("Caller of %s's certificate is %q, %v", name, got, err)
		}
		want, wantAddresses := x509.ExtKeyUsageClientAuth, 0
		if name.IsServer() {
			want, wantAddresses = x509.ExtKeyUsageServerAuth, 1
		}
		if len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != want {
			t.Errorf("%s's certificate is for %v; %v was expected", name, cert.ExtKeyUsage, want)
		}
		if len(cert.IPAddresses) != wantAddresses || (wantAddresses == 1 && !cert.IPAddresses[0].Equal(net.ParseIP("127.0.0.1"))) {
			t.Errorf("%s's certificate names the addresses %v; %d were expected", name, cert.IPAddresses, wantAddresses)
		}
		if err := cert.CheckSignatureFrom(m.Authority); err != nil {
			t.Errorf("%s's certificate was not signed by the authority: %v", name, err)
		}
		if !cert.NotBefore.Equal(m.Authority.NotBefore) || !cert.NotAfter.Equal(m.Authority.NotAfter) {
			t.Errorf("%s's certificate runs from %s to %s; the authority's times were expected", name, cert.NotBefore, cert.NotAfter)
		}
		if key, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok || key.Curve != elliptic.P256() {
			t.Errorf("%s's key is %T", name, cert.PublicKey)
		}
		if serials[cert.SerialNumber.String()] {
			t.Errorf("%s's serial number is another certificate's", name)
		}
		serials[cert.SerialNumber.String()] = true
	}
}

func TestCallerRefusesWhatNamesNoProcess(t *testing.T) {
	for _, dns := range [][]string{nil, {"vcx.internal"}, {"accounts.vcx.internal.example.org"}} {
		if name, err := labtls.Caller(&x509.Certificate{DNSNames: dns}); err == nil || name != "" {
			t.Errorf("Caller of a certificate named %v: %q, %v; a refusal was expected", dns, name, err)
		}
	}
	if name, err := labtls.Caller(&x509.Certificate{DNSNames: []string{"localhost", "trading.vcx.internal"}}); err != nil || name != labtls.Trading {
		t.Errorf("Caller of a certificate that names the process second: %q, %v", name, err)
	}
}

func TestMaterialTravelsAsTheLauncherHandsIt(t *testing.T) {
	// A process receives three PEM documents and has what the launcher made for it: the same certificate, the same key,
	// the same authority, and its name read from the certificate.
	l := start(t)
	for _, name := range names {
		h := l.handed[name]
		m, err := labtls.FromLauncher(h[0], h[1], h[2])
		if err != nil {
			t.Fatalf("%s's material as handed: %v", name, err)
		}
		want := l.material[name]
		if m.Name != name || !bytes.Equal(m.Certificate.Raw, want.Certificate.Raw) || !bytes.Equal(m.Authority.Raw, want.Authority.Raw) {
			t.Errorf("%s received %s; its certificate equal to the one made %t, its authority equal %t", name, m.Name,
				bytes.Equal(m.Certificate.Raw, want.Certificate.Raw), bytes.Equal(m.Authority.Raw, want.Authority.Raw))
		}
		public, ok := m.PrivateKey.(crypto.Signer)
		if !ok || !public.Public().(interface{ Equal(crypto.PublicKey) bool }).Equal(want.Certificate.PublicKey) {
			t.Errorf("%s received a key that is not its certificate's", name)
		}
	}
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
