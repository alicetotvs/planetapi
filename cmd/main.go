package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alicetotvs/planetapi/internal/planet"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped with an error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	port := flag.String("port", "8080", "Port for test HTTP server")
	flag.Parse()

	s, err := planet.NewServer("docs/openapi.yaml")
	if err != nil {
		return fmt.Errorf("set up HTTP server: %w", err)
	}
	s.Addr = net.JoinHostPort("0.0.0.0", *port)

	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		if *port != "8080" || !errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("listen HTTP: %w", err)
		}

		listener, err = net.Listen("tcp", net.JoinHostPort("0.0.0.0", "0"))
		if err != nil {
			return fmt.Errorf("listen HTTP on fallback port: %w", err)
		}
		slog.Warn("port 8080 is in use; using an available port", "address", listener.Addr())
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	slog.Info("starting HTTP server", "address", listener.Addr())
	go func() {
		serverErr <- s.Serve(listener)
	}()

	select {
	case err = <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		slog.Info("shutting down HTTP server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err = s.Shutdown(shutdownCtx); err != nil {
			closeErr := s.Close()
			return errors.Join(fmt.Errorf("gracefully shut down HTTP server: %w", err), closeErr)
		}

		if err = <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP during shutdown: %w", err)
		}
		slog.Info("HTTP server shut down")
		return nil
	}
}
