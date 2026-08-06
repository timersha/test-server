package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	c "stackbridge/internal/config"
	"stackbridge/internal/logger"
	"time"
)

func run(
	ctx context.Context, handler http.Handler, cfg *c.Config,
) *http.Server {
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		BaseContext:  func(l net.Listener) context.Context { return ctx },
		Handler:      handler,
		ReadTimeout:  time.Duration(cfg.Server.TimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.TimeoutSeconds) * time.Second,
	}
	go func() {
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error(ctx, fmt.Sprintf("Server crash: %s", err.Error()))
		}
	}()
	return srv
}

func Serve(
	ctx context.Context, cancel context.CancelFunc, handler http.Handler, cfg *c.Config,
) {
	defer cancel()
	srv := run(ctx, handler, cfg)
	<-ctx.Done()

	logger.Infof(ctx, "Shutdown signal intercepted. Initiating safe server teardown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error(ctx, fmt.Sprintf("Server forced closure during graceful shutdown: %s", err.Error()))
	} else {
		logger.Infof(ctx, "Server stopped cleanly. All connections drained successfully.")
	}
}
