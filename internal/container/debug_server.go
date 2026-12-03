package container

import (
	"context"
	"errors"
	"fmt"
	stdlog "log"
	"log/slog"
	"net/http"

	"github.com/sknv/protomock/pkg/option"
)

type debugServer struct {
	mux    *http.ServeMux
	server *http.Server
}

func (a *Application) RegisterDebugServer(address string) *http.ServeMux {
	mux := http.NewServeMux()
	debugServer := &debugServer{
		mux:    mux,
		server: newHTTPServer(address, mux),
	}

	a.debugServer = option.Some(debugServer)

	return mux
}

// ----------------------------------------------------------------------------

func (a *Application) runDebugServer(ctx context.Context) error {
	if a.debugServer.IsNone() {
		return nil // No debug server registered.
	}

	logger := a.logger.UnwrapOrElse(slog.Default)
	server := a.debugServer.Unwrap().server

	logger.InfoContext(ctx, "Starting debug server...", slog.String("address", server.Addr))
	defer logger.InfoContext(ctx, "Debug server started")

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			stdlog.Fatalf("Can't start debug server: %v", err)
		}
	}()

	// Remember to stop the server.
	a.closers.Add(func(closeCtx context.Context) error {
		logger.InfoContext(closeCtx, "Stopping debug server...")

		if err := server.Shutdown(closeCtx); err != nil {
			return fmt.Errorf("shutdown debug server: %w", err)
		}

		logger.InfoContext(closeCtx, "Debug server stopped")

		return nil
	})

	return nil
}
