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

	"github.com/alicetotvs/planetapi/cmd/app"
	"github.com/alicetotvs/planetapi/internal/planet"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped with an error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	port := flag.String("port", "8080", "HTTP server port")
	flag.Parse()

	rootCtx := context.Background()
	signalCtx, stop := signal.NotifyContext(rootCtx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL must be configured")
	}
	pool, err := pgxpool.New(rootCtx, databaseURL)
	if err != nil {
		return fmt.Errorf("starting database connection: %w", err)
	}
	requestCtx, cancelRequests := context.WithCancel(rootCtx)
	defer func() {
		cancelRequests()
		pool.Close()
	}()
	pingCtx, cancelPing := context.WithTimeout(signalCtx, 5*time.Second)
	err = pool.Ping(pingCtx)
	cancelPing()
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}

	repo := planet.NewRepository(pool)
	service := planet.NewService(repo)
	handler := planet.NewHandler(service)
	s, err := app.NewServer(signalCtx, handler)
	if err != nil {
		return fmt.Errorf("set up HTTP server: %w", err)
	}
	s.BaseContext = func(net.Listener) context.Context {
		return requestCtx
	}

	listenAddr := net.JoinHostPort("0.0.0.0", *port)
	listener, err := net.Listen("tcp", listenAddr)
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
	case <-signalCtx.Done():
		slog.Info("shutting down HTTP server")
		shutdownCtx, cancel := context.WithTimeout(rootCtx, 10*time.Second)
		err = s.Shutdown(shutdownCtx)
		cancel()
		if err != nil {
			closeErr := s.Close()
			serveErr := <-serverErr
			if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				serveErr = fmt.Errorf("serve HTTP during forced shutdown: %w", serveErr)
			}
			return errors.Join(fmt.Errorf("gracefully shut down HTTP server: %w", err), closeErr, serveErr)
		}

		if err = <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP during shutdown: %w", err)
		}
		slog.Info("HTTP server shut down")
		return nil
	}
}
