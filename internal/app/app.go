package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"tg_rss_feed/internal/config"
	"tg_rss_feed/internal/db"
	httpapi "tg_rss_feed/internal/http"
	"tg_rss_feed/internal/refresh"
	"tg_rss_feed/internal/repository"
	"tg_rss_feed/internal/rss"
	"tg_rss_feed/internal/telegram"
)

// Dependencies lets tests inject fakes.
type Dependencies struct {
	TGClient telegram.Client
}

// App owns the HTTP server lifecycle and backing database.
type App struct {
	server  *http.Server
	handler http.Handler
	db      *sql.DB
}

func New(cfg config.Config) (*App, error) {
	return NewWithDeps(cfg, Dependencies{})
}

func NewWithDeps(cfg config.Config, deps Dependencies) (*App, error) {
	sqlDB, err := db.Open(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Migrate(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	tgClient := deps.TGClient
	if tgClient == nil {
		mtClient, err := telegram.NewMTProtoClient(telegram.MTProtoConfig{
			APIID:       cfg.APIID,
			APIHash:     cfg.APIHash,
			SessionPath: cfg.SessionPath,
		})
		if err != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("initialize mtproto client: %w", err)
		}
		tgClient = mtClient
	}

	repo := repository.New(sqlDB)
	syncService := telegram.NewSyncService(tgClient, repo)
	refreshService := refresh.NewService(cfg.TTL, cacheStore{repo: repo}, func(ctx context.Context) error {
		return syncService.Sync(ctx, cfg.Channels)
	})

	handlers := httpapi.NewHandlers(httpapi.Config{
		FeedTitle: cfg.FeedTitle,
		Refresher: refreshService,
		Source:    repoSource{repo: repo},
	})
	router := httpapi.NewRouter(handlers)

	return &App{
		server: &http.Server{
			Addr:    cfg.Addr,
			Handler: router,
		},
		handler: router,
		db:      sqlDB,
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.server.Shutdown(shutdownCtx)
		if a.db != nil {
			_ = a.db.Close()
		}
		return nil
	case err := <-errCh:
		if a.db != nil {
			_ = a.db.Close()
		}
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

type cacheStore struct {
	repo *repository.Repo
}

func (c cacheStore) LastRefresh(ctx context.Context) (time.Time, error) {
	state, err := c.repo.GetCacheState(ctx)
	if err != nil {
		return time.Time{}, err
	}
	if state.LastRefreshAt == nil {
		return time.Time{}, nil
	}
	return *state.LastRefreshAt, nil
}

func (c cacheStore) SetLastRefresh(ctx context.Context, ts time.Time) error {
	state, err := c.repo.GetCacheState(ctx)
	if err != nil {
		return err
	}
	state.LastRefreshAt = &ts
	return c.repo.UpdateCacheState(ctx, state)
}

type repoSource struct {
	repo *repository.Repo
}

func (r repoSource) LatestItems(ctx context.Context, limit int) ([]rss.Item, error) {
	return r.repo.LatestItems(ctx, limit)
}

func (r repoSource) LatestItemsSince(ctx context.Context, since time.Time, limit int) ([]rss.Item, error) {
	return r.repo.LatestItemsSince(ctx, since, limit)
}
