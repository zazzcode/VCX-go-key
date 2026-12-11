package labtls

import "crypto/tls"

// ClientConfig is a caller's settings for a service of the lab: TLS 1.3 at the least; the run's authority as the only
// root; the service's name, checked against its certificate; and the caller's own certificate.
func ClientConfig(material *Material, service Name) *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		RootCAs:      pool(material.Authority),
		ServerName:   service.DNS(),
		Certificates: []tls.Certificate{material.certificate()},
	}
}
