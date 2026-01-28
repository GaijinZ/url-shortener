package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

type Server struct {
	Host       string
	Port       string
	Listener   net.Listener
	Router     http.Handler
	httpServer *http.Server
}

type Option func(*Server)

func WithHost(host string) Option {
	return func(s *Server) {
		s.Host = host
	}
}

func WithPort(port string) Option {
	return func(s *Server) {
		s.Port = port
	}
}

func WithRouter(router http.Handler) Option {
	return func(s *Server) {
		s.Router = router
	}
}

func NewServer(opts ...Option) (*Server, error) {
	var err error

	s := &Server{
		Host: "",
		Port: "",
	}

	for _, opt := range opts {
		opt(s)
	}

	s.Listener, err = net.Listen("tcp", s.Host+":"+s.Port)
	if err != nil {
		return nil, fmt.Errorf("failed to create listener: %w", err)
	}

	// Configure HTTP server with security timeouts
	s.httpServer = &http.Server{
		Handler:           s.Router,
		ReadTimeout:       15 * time.Second, // Max time to read request
		WriteTimeout:      15 * time.Second, // Max time to write response
		IdleTimeout:       60 * time.Second, // Max time for idle connections
		ReadHeaderTimeout: 5 * time.Second,  // Max time to read headers
		MaxHeaderBytes:    1 << 20,          // Max header size (1MB)
	}

	return s, nil
}

func (s *Server) Run() error {
	fmt.Printf("Server starting on %s:%s\n", s.Host, s.Port)

	err := s.httpServer.Serve(s.Listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	fmt.Println("Shutting down server...")
	return s.httpServer.Shutdown(ctx)
}
