package e2e

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tg_rss_feed/internal/app"
	"tg_rss_feed/internal/config"
	"tg_rss_feed/internal/telegram"
)

func TestE2E_StaleRequestTriggersRefreshAndReturnsFeed(t *testing.T) {
	cfg := config.Config{
		APIID:          1,
		APIHash:        "hash",
		SessionPath:    "/unused/in-test",
		Addr:           "127.0.0.1:0",
		DBPath:         t.TempDir() + "/feed.db",
		TTL:            3 * time.Hour,
		RefreshTimeout: 45 * time.Second,
		FeedTitle:      "Telegram Aggregate",
		Channels:       []string{"channelx"},
	}

	a, err := app.NewWithDeps(cfg, app.Dependencies{TGClient: fakeClient{}})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}

	ts := httptest.NewServer(a.Handler())
	t.Cleanup(ts.Close)

	resp, err := http.Get(ts.URL + "/rss.xml")
	if err != nil {
		t.Fatalf("get rss: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.Contains(string(body), "<rss") {
		t.Fatalf("expected rss xml, got: %s", string(body))
	}
}

type fakeClient struct{}

func (fakeClient) FetchRecent(context.Context, string, int) ([]telegram.Message, error) {
	now := time.Now().UTC()
	return []telegram.Message{{
		ChannelID:   42,
		TGMessageID: 1,
		Date:        now,
		TextRaw:     "hello",
		TextHTML:    "hello",
		ContentHash: "h1",
	}}, nil
}
