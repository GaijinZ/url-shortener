package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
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

	s.httpServer = &http.Server{
		Handler: s.Router,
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
