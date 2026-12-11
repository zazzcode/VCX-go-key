package clients

import (
	"github.com/zazzcode/VCX-go/internal/labtls"
	"google.golang.org/grpc/credentials"
)

// dialVerified builds mutual TLS client credentials for calling service: the run's authority in RootCAs, ServerName
// set to the service's name, TLS 1.3 at the least, and the gateway's own certificate.
func dialVerified(material *labtls.Material, service labtls.Name) credentials.TransportCredentials {
	return credentials.NewTLS(labtls.ClientConfig(material, service))
}
