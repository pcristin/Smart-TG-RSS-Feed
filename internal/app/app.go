package app

import (
	"context"
	"errors"
	"net/http"

	"tg_rss_feed/internal/config"
)

// App owns the HTTP server lifecycle.
type App struct {
	server *http.Server
}

func New(cfg config.Config) *App {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return &App{
		server: &http.Server{Addr: cfg.Addr, Handler: mux},
	}
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		_ = a.server.Shutdown(context.Background())
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
