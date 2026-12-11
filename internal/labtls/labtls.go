// Package labtls makes the run's authority and the certificates of the lab's processes, and builds the TLS settings a
// listener or a client of the lab uses: TLS 1.3, mutual, the run's authority on both sides, and a name read from each
// verified certificate.
//
// The launcher makes the authority at every start, in memory, and a certificate for each process; nothing is written
// but what a person's client needs (service-communication, sections 3 and 4). A process gets its material from the
// launcher and from nowhere else: FromLauncher refuses what it is not given.
package labtls

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"strings"
	"time"
)

// Lifetime is how long the run's authority and the certificates it signs are valid, from the start.
const Lifetime = 24 * time.Hour

// A Name is the name of a process of the lab, as its certificate carries it.
type Name string

// The processes of the lab, by name.
const (
	Gateway       Name = "gateway"
	Launcher      Name = "launcher"
	Tool          Name = "tool"
	Accounts      Name = "accounts"
	Trading       Name = "trading"
	Notifications Name = "notifications"
)

// Domain ends a process's name in its certificate: gateway.vcx.internal.
const Domain = ".vcx.internal"

// DNS is the name as a certificate's SAN carries it.
func (n Name) DNS() string {
	return string(n) + Domain
}

// IsServer says whether the process listens inside the lab: the three services do, over gRPC. The gateway serves HTTP
// at the edge and only calls inside; the launcher and a person's tool only call.
func (n Name) IsServer() bool {
	return n == Accounts || n == Trading || n == Notifications
}

// An Authority is the run's certificate authority: it signs every certificate of the run.
type Authority struct {
	certificate *x509.Certificate
	key         crypto.PrivateKey
}

// A Material is what a process needs to take part in the run: its certificate and key, and the authority's certificate.
type Material struct {
	Name        Name
	Certificate *x509.Certificate
	PrivateKey  crypto.PrivateKey
	Authority   *x509.Certificate
}

// NewAuthority makes the run's authority: a P-256 key and its certificate, valid for Lifetime.
func NewAuthority() (*Authority, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("labtls: the authority's key: %w", err)
	}
	serial, err := newSerial()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cert := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "VCX run authority"},
		NotBefore:             now.Add(-time.Minute),
		NotAfter:              now.Add(Lifetime),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, key.Public(), key)
	if err != nil {
		return nil, fmt.Errorf("labtls: the authority's certificate: %w", err)
	}
	signed, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("labtls: the authority's certificate: %w", err)
	}
	return &Authority{certificate: signed, key: key}, nil
}

// Issue makes a process's certificate and key, signed by the authority: a server's, which carries its name and the
// loopback address, or a caller's, which carries its name.
func (a *Authority) Issue(name Name) (*Material, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("labtls: %s's key: %w", name, err)
	}
	serial, err := newSerial()
	if err != nil {
		return nil, err
	}
	cert := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: string(name)},
		NotBefore:    a.certificate.NotBefore,
		NotAfter:     a.certificate.NotAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		DNSNames:     []string{name.DNS()},
	}
	if name.IsServer() {
		cert.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
		cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	} else {
		cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, a.certificate, key.Public(), a.key)
	if err != nil {
		return nil, fmt.Errorf("labtls: %s's certificate: %w", name, err)
	}
	signed, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("labtls: %s's certificate: %w", name, err)
	}
	return &Material{Name: name, Certificate: signed, PrivateKey: key, Authority: a.certificate}, nil
}

// Caller reads the name a verified certificate carries, when it is one of the run's: its DNS name without the domain.
// A certificate that names no process of the lab is refused.
func Caller(cert *x509.Certificate) (Name, error) {
	for _, dns := range cert.DNSNames {
		if name, ok := strings.CutSuffix(dns, Domain); ok && name != "" {
			return Name(name), nil
		}
	}
	return "", fmt.Errorf("labtls: the certificate names no process of the lab")
}

// pool is the run's authority as the only root a listener or a client trusts.
func pool(authority *x509.Certificate) *x509.CertPool {
	roots := x509.NewCertPool()
	roots.AddCert(authority)
	return roots
}

// certificate is the material as crypto/tls presents a peer's certificate and key.
func (m *Material) certificate() tls.Certificate {
	return tls.Certificate{Certificate: [][]byte{m.Certificate.Raw}, PrivateKey: m.PrivateKey, Leaf: m.Certificate}
}

// newSerial is a certificate's serial number: 128 random bits.
func newSerial() (*big.Int, error) {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return nil, fmt.Errorf("labtls: a serial number: %w", err)
	}
	return serial, nil
}
