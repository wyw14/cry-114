package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

type HTTPService struct {
	server *http.Server
}

func NewHTTPService(address string, runtime *Runtime) (*HTTPService, error) {
	if address == "" || runtime == nil || runtime.Server == nil {
		return nil, errors.New("http service configuration is incomplete")
	}
	server := &http.Server{
		Addr:              address,
		Handler:           runtime.Server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return &HTTPService{server: server}, nil
}

func (s *HTTPService) ListenAndServe() error {
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return err
	}
	err = s.server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *HTTPService) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *HTTPService) Address() string {
	return s.server.Addr
}
