package labtls

import "crypto/tls"

// ServerConfig is a listener's settings, as service-communication section 3 gives them: TLS 1.3 at the least, so a
// caller at an older version is refused; every caller gives a certificate the run's authority signed, and one without,
// or with a certificate of another authority, is refused too; no cipher or curve is chosen by hand. Which names a
// caller's certificate may carry is not the listener's to say: rpcauth.CallerName reads the verified name against the
// method's callers.
func ServerConfig(material *Material) *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{material.certificate()},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool(material.Authority),
	}
}
