package server

import (
	"net/http"
	"time"
)

// strictServer constructs the gateway's HTTP server with explicit read, write, header, and idle timeouts.
func strictServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
