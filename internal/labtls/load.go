package labtls

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"fmt"
)

// FromLauncher reads the key material the launcher hands a process at start, each piece PEM: the process's certificate,
// its key, and the authority's certificate. It is the only way a process gets its material: what is missing, what does
// not parse, what the authority did not sign, what is not the process's own or what has expired is refused, and nothing
// committed is fallen back on. A process started without the run's material does not start.
func FromLauncher(certificate, key, authority []byte) (*Material, error) {
	ca, err := readCertificate("the authority's certificate", authority)
	if err != nil {
		return nil, err
	}
	if !ca.IsCA || ca.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, fmt.Errorf("labtls: the authority's certificate signs nothing")
	}
	leaf, err := readCertificate("the process's certificate", certificate)
	if err != nil {
		return nil, err
	}
	private, err := readKey(key)
	if err != nil {
		return nil, err
	}
	if public, ok := private.Public().(interface{ Equal(crypto.PublicKey) bool }); !ok || !public.Equal(leaf.PublicKey) {
		return nil, fmt.Errorf("labtls: the process's key is not the one its certificate names")
	}
	name, err := Caller(leaf)
	if err != nil {
		return nil, err
	}
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:         pool(ca),
		Intermediates: x509.NewCertPool(),
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}); err != nil {
		return nil, fmt.Errorf("labtls: the process's certificate is refused: %w", err)
	}
	return &Material{Name: name, Certificate: leaf, PrivateKey: private, Authority: ca}, nil
}

// PEM is the material as the launcher hands it to a process, and as it is written for a person's client: the process's
// certificate, its key, and the authority's certificate.
func (m *Material) PEM() (certificate, key, authority []byte, err error) {
	keyDER, err := x509.MarshalPKCS8PrivateKey(m.PrivateKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("labtls: %s's key: %w", m.Name, err)
	}
	certificate = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: m.Certificate.Raw})
	key = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	authority = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: m.Authority.Raw})
	return certificate, key, authority, nil
}

// readCertificate is the first certificate of a PEM document.
func readCertificate(which string, document []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(document)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("labtls: %s is missing, or is not PEM", which)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("labtls: %s does not parse: %w", which, err)
	}
	return cert, nil
}

// readKey is a PEM document's private key.
func readKey(document []byte) (crypto.Signer, error) {
	block, _ := pem.Decode(document)
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("labtls: the process's key is missing, or is not PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("labtls: the process's key does not parse: %w", err)
	}
	private, ok := parsed.(crypto.Signer)
	if !ok {
		return nil, fmt.Errorf("labtls: the process's key is a %T, which signs nothing", parsed)
	}
	return private, nil
}
