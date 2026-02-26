package server

import (
	"log"
	"net/http"
)

// Server wraps the stdlib HTTP server with a minimal API.
type Server struct {
	httpServer *http.Server
}

// New constructs a Server bound to the provided address and handler.
func New(addr string, handler http.Handler) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:    addr,
			Handler: handler,
		},
	}
}

// Start begins serving HTTP traffic.
func (s *Server) Start() error {
	log.Printf("server listening on %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}
