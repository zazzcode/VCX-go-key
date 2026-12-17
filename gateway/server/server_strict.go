package server

import (
	"net/http"
	"time"
)

// ServerTimeouts is the run's setting of the gateway's listener: the four timeouts of its HTTP server, none of them
// set where the value is zero.
type ServerTimeouts struct {
	ReadHeader time.Duration
	Read       time.Duration
	Write      time.Duration
	Idle       time.Duration
}

// StrictTimeouts is the hardened value of the run's server timeouts: a slow-header connection is closed after
// ReadHeaderTimeout, and no connection outlives its read, its write or its idle time.
var StrictTimeouts = ServerTimeouts{
	ReadHeader: 5 * time.Second,
	Read:       15 * time.Second,
	Write:      30 * time.Second,
	Idle:       60 * time.Second,
}

// strictServer builds the gateway's HTTP server with the run's timeouts, each where it is set.
func strictServer(addr string, handler http.Handler, t ServerTimeouts) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: t.ReadHeader,
		ReadTimeout:       t.Read,
		WriteTimeout:      t.Write,
		IdleTimeout:       t.Idle,
	}
}
