package labnet

import (
	"net/http"
	"time"
)

// Timeout is how long a guarded request may take, connection and answer together.
const Timeout = 5 * time.Second

// Guarded is the guarded HTTP client, the baseline of service-communication section 10: http or https; every connection
// made by a dialer of the recorder's, which reaches only the origins given, decided on the address actually dialed, and
// refuses every other address; no redirect followed; Timeout at the most for a request.
func Guarded(record *Recorder, origins ...Origin) *http.Client {
	return guarded(record.Dialer(origins...))
}

// guarded is the client over one dialer.
func guarded(dialer *Dialer) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil // a proxy would be reached, and would be the one to dial
	transport.DialContext = dialer.DialContext
	transport.TLSHandshakeTimeout = Timeout
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: Timeout,
	}
}
