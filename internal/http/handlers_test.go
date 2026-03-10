package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tg_rss_feed/internal/refresh"
	"tg_rss_feed/internal/rss"
)

func TestRSSHandler_StaleRefreshFailureReturnsCachedWithHeader(t *testing.T) {
	h := NewHandlers(Config{
		FeedTitle: "Telegram Aggregate",
		Refresher: fakeRefresher{err: errors.New("refresh failed")},
		Source: fakeSource{items: []rss.Item{{
			Username:    "channelx",
			TGMessageID: 1,
			TextHTML:    "hello",
			PublishedAt: time.Now().UTC(),
		}}},
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/rss.xml", nil)
	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if rr.Header().Get("X-Feed-Stale") != "1" {
		t.Fatalf("expected X-Feed-Stale=1, got %q", rr.Header().Get("X-Feed-Stale"))
	}
}

type fakeRefresher struct {
	err error
}

func (f fakeRefresher) EnsureFresh(context.Context) (refresh.Result, error) {
	return refresh.Result{}, f.err
}

type fakeSource struct {
	items []rss.Item
	err   error
}

func (f fakeSource) LatestItems(context.Context, int) ([]rss.Item, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.items, nil
}
