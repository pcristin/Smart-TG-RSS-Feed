package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"tg_rss_feed/internal/feedjson"
	"tg_rss_feed/internal/refresh"
	"tg_rss_feed/internal/rss"
)

type Refresher interface {
	EnsureFresh(ctx context.Context) (refresh.Result, error)
}

type Source interface {
	LatestItems(ctx context.Context, limit int) ([]rss.Item, error)
	LatestItemsSince(ctx context.Context, since time.Time, limit int) ([]rss.Item, error)
}

type Config struct {
	FeedTitle string
	Refresher Refresher
	Source    Source
}

type Handlers struct {
	feedTitle string
	refresher Refresher
	source    Source
}

func NewHandlers(cfg Config) *Handlers {
	return &Handlers{
		feedTitle: cfg.FeedTitle,
		refresher: cfg.Refresher,
		source:    cfg.Source,
	}
}

func (h *Handlers) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.Health)
	mux.HandleFunc("/rss.xml", h.RSS)
	mux.HandleFunc("/feed.json", h.JSONFeed)
	return mux
}

func (h *Handlers) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handlers) RSS(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()

	refreshErr := error(nil)
	if h.refresher != nil {
		_, refreshErr = h.refresher.EnsureFresh(ctx)
	}

	items, sourceErr := h.loadItems(ctx)
	if refreshErr != nil {
		if sourceErr == nil && len(items) > 0 {
			w.Header().Set("X-Feed-Stale", "1")
			h.writeFeed(w, items)
			return
		}
		http.Error(w, "refresh failed", http.StatusServiceUnavailable)
		return
	}
	if sourceErr != nil {
		http.Error(w, "load feed items failed", http.StatusInternalServerError)
		return
	}

	h.writeFeed(w, items)
}

func (h *Handlers) JSONFeed(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()

	since, limit, err := parseFeedJSONQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	refreshErr := error(nil)
	if h.refresher != nil {
		_, refreshErr = h.refresher.EnsureFresh(ctx)
	}

	items, sourceErr := h.loadItemsSince(ctx, since, limit)
	if refreshErr != nil {
		if sourceErr == nil && len(items) > 0 {
			w.Header().Set("X-Feed-Stale", "1")
			h.writeJSONFeed(w, items)
			return
		}
		http.Error(w, "refresh failed", http.StatusServiceUnavailable)
		return
	}
	if sourceErr != nil {
		http.Error(w, "load feed items failed", http.StatusInternalServerError)
		return
	}

	h.writeJSONFeed(w, items)
}

func (h *Handlers) loadItems(ctx context.Context) ([]rss.Item, error) {
	if h.source == nil {
		return nil, errors.New("source is not configured")
	}
	return h.source.LatestItems(ctx, 100)
}

func (h *Handlers) loadItemsSince(ctx context.Context, since time.Time, limit int) ([]rss.Item, error) {
	if h.source == nil {
		return nil, errors.New("source is not configured")
	}
	if since.IsZero() {
		return h.source.LatestItems(ctx, limit)
	}
	return h.source.LatestItemsSince(ctx, since, limit)
}

func (h *Handlers) writeFeed(w http.ResponseWriter, items []rss.Item) {
	xml, err := rss.Render(h.feedTitle, items)
	if err != nil {
		http.Error(w, "render feed failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(xml)
}

func (h *Handlers) writeJSONFeed(w http.ResponseWriter, items []rss.Item) {
	payload, err := feedjson.Render(items)
	if err != nil {
		http.Error(w, "render json feed failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func parseFeedJSONQuery(r *http.Request) (time.Time, int, error) {
	query := r.URL.Query()

	limit := 100
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return time.Time{}, 0, fmt.Errorf("invalid limit")
		}
		if parsed > 500 {
			parsed = 500
		}
		limit = parsed
	}

	rawSince := query.Get("since")
	if rawSince == "" {
		return time.Time{}, limit, nil
	}
	parsed, err := strconv.ParseInt(rawSince, 10, 64)
	if err != nil || parsed < 0 {
		return time.Time{}, 0, fmt.Errorf("invalid since")
	}
	return time.Unix(parsed, 0).UTC(), limit, nil
}
