package httpapi

import (
	"context"
	"encoding/json"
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

func TestJSONFeedHandler_SinceAndLimit(t *testing.T) {
	base := time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC)
	h := NewHandlers(Config{
		FeedTitle: "Telegram Aggregate",
		Source: fakeSource{items: []rss.Item{
			{Username: "channelx", TGMessageID: 1, TextHTML: "<b>older</b>", PublishedAt: base.Add(10 * time.Second)},
			{Username: "channelx", TGMessageID: 2, TextHTML: "<i>newer</i>", PublishedAt: base.Add(20 * time.Second)},
		}, sinceItems: []rss.Item{
			{Username: "channelx", TGMessageID: 2, TextHTML: "<i>newer</i>", PublishedAt: base.Add(20 * time.Second)},
		}},
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/feed.json?since=1741694415&limit=10", nil)
	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if got := rr.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("unexpected content type: %q", got)
	}

	var payload struct {
		Items []struct {
			ID   string `json:"id"`
			CH   string `json:"ch"`
			TS   int64  `json:"ts"`
			URL  string `json:"url"`
			Text string `json:"text"`
		} `json:"items"`
		NextSince int64 `json:"next_since"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(payload.Items))
	}
	if payload.Items[0].ID != "channelx:2" {
		t.Fatalf("unexpected id: %q", payload.Items[0].ID)
	}
	if payload.Items[0].Text != "newer" {
		t.Fatalf("expected HTML-stripped text, got %q", payload.Items[0].Text)
	}
	if payload.NextSince != base.Add(20*time.Second).Unix() {
		t.Fatalf("unexpected next_since: %d", payload.NextSince)
	}
}

func TestJSONFeedHandler_WithoutSinceUsesSinceSourcePath(t *testing.T) {
	base := time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC)
	h := NewHandlers(Config{
		Source: fakeSource{
			items: []rss.Item{
				{Username: "channelx", TGMessageID: 1, TextHTML: "from-latest-items", PublishedAt: base},
			},
			sinceItems: []rss.Item{
				{Username: "channelx", TGMessageID: 2, TextHTML: "from-latest-items-since", PublishedAt: base.Add(time.Second)},
			},
		},
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/feed.json?limit=10", nil)
	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var payload struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(payload.Items))
	}
	if payload.Items[0].ID != "channelx:2" {
		t.Fatalf("expected handler to use LatestItemsSince path, got item %q", payload.Items[0].ID)
	}
}

func TestJSONFeedHandler_StaleRefreshFailureReturnsCachedWithHeader(t *testing.T) {
	h := NewHandlers(Config{
		Refresher: fakeRefresher{err: errors.New("refresh failed")},
		Source: fakeSource{items: []rss.Item{{
			Username:    "channelx",
			TGMessageID: 1,
			TextHTML:    "hello",
			PublishedAt: time.Now().UTC(),
		}}},
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/feed.json", nil)
	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if rr.Header().Get("X-Feed-Stale") != "1" {
		t.Fatalf("expected X-Feed-Stale=1, got %q", rr.Header().Get("X-Feed-Stale"))
	}
}

func TestJSONFeedHandler_InvalidSince(t *testing.T) {
	h := NewHandlers(Config{
		Source: fakeSource{},
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/feed.json?since=abc", nil)
	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rr.Code)
	}
}

type fakeRefresher struct {
	err error
}

func (f fakeRefresher) EnsureFresh(context.Context) (refresh.Result, error) {
	return refresh.Result{}, f.err
}

type fakeSource struct {
	items      []rss.Item
	sinceItems []rss.Item
	err        error
}

func (f fakeSource) LatestItems(context.Context, int) ([]rss.Item, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.items, nil
}

func (f fakeSource) LatestItemsSince(context.Context, time.Time, int) ([]rss.Item, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.sinceItems != nil {
		return f.sinceItems, nil
	}
	return f.items, nil
}
