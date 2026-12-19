package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/a1i6ek/id/internal/metrics"
)

// Connection timeouts, so a slow client cannot hold a goroutine forever. Bodies
// are small, so header and read limits are short; writes are long because a
// response may wait on an identity provider's endpoints or a mail server.
const (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 2 * time.Minute
	idleTimeout       = 2 * time.Minute
)

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

const shutdownGrace = 15 * time.Second

// newMetricsServer serves /metrics alone, or is nil with no address.
func newMetricsServer(addr string) *http.Server {
	if addr == "" {
		return nil
	}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", metrics.Handler())
	return newServer(addr, mux)
}

// serve runs the servers until ctx ends or one of them fails, then gives the
// requests under way on each shutdownGrace to finish. One API's listener
// failing stops them all: a server half up is harder to notice than one down.
func serve(ctx context.Context, log *slog.Logger, servers ...*http.Server) error {
	failed := make(chan error, len(servers))
	for _, server := range servers {
		log.Info("server listening", "addr", server.Addr)
		go func() {
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				failed <- fmt.Errorf("the server on %s: %w", server.Addr, err)
			}
		}()
	}

	var err error
	select {
	case err = <-failed:
	case <-ctx.Done():
		log.Info("shutting down")
	}

	shutdown, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()

	var stopping sync.WaitGroup
	for _, server := range servers {
		stopping.Go(func() { _ = server.Shutdown(shutdown) })
	}
	stopping.Wait()

	return err
}
