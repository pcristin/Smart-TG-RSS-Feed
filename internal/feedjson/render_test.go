package feedjson

import (
	"encoding/json"
	"testing"
	"time"

	"tg_rss_feed/internal/rss"
)

func TestRender_CompactAndNormalized(t *testing.T) {
	raw, err := Render([]rss.Item{{
		Username:    "channelx",
		TGMessageID: 42,
		TextHTML:    "<b>Hello</b> &amp; <i>world</i>",
		PublishedAt: time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC),
	}})
	if err != nil {
		t.Fatalf("render: %v", err)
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
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(payload.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(payload.Items))
	}
	item := payload.Items[0]
	if item.ID != "channelx:42" {
		t.Fatalf("unexpected id: %q", item.ID)
	}
	if item.Text != "Hello & world" {
		t.Fatalf("unexpected normalized text: %q", item.Text)
	}
	if payload.NextSince != 1773230400 {
		t.Fatalf("unexpected next_since: %d", payload.NextSince)
	}
}

func TestRender_PreservesPlaintextAngleBrackets(t *testing.T) {
	raw, err := Render([]rss.Item{{
		Username:    "channelx",
		TGMessageID: 43,
		TextHTML:    "math: a < b > c",
		PublishedAt: time.Date(2026, 3, 11, 12, 0, 1, 0, time.UTC),
	}})
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	var payload struct {
		Items []struct {
			Text string `json:"text"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(payload.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(payload.Items))
	}
	if payload.Items[0].Text != "math: a < b > c" {
		t.Fatalf("unexpected normalized text: %q", payload.Items[0].Text)
	}
}
