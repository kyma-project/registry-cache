package httpserver

import (
	"net/http"
	"time"
)

const (
	// ReadHeaderTimeout bounds the time a client may take to send request headers.
	ReadHeaderTimeout = 10 * time.Second
	// ReadTimeout bounds the time a client may take to send the whole request (headers and body).
	// It must stay above the API server webhook timeout (10s by default) so legitimate
	// admission requests are never cut off, while still severing slow-body clients.
	ReadTimeout = 15 * time.Second
	// WriteTimeout bounds the time to write the response. 30s is the maximum
	// timeoutSeconds the API server allows for an admission webhook.
	WriteTimeout = 30 * time.Second
	// IdleTimeout matches http.DefaultTransport keep-alive timeout.
	IdleTimeout = 90 * time.Second
)

// New returns a new server with sane defaults.
// ReadTimeout and WriteTimeout are set so that clients that drip the request
// body (slow-body / slowloris style) cannot hold connections and goroutines indefinitely.
func New(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		MaxHeaderBytes:    1 << 20,
		ReadHeaderTimeout: ReadHeaderTimeout,
		ReadTimeout:       ReadTimeout,
		WriteTimeout:      WriteTimeout,
		IdleTimeout:       IdleTimeout,
	}
}
