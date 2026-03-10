package rss

import (
	"strings"
	"testing"
	"time"
)

func TestRenderFeed_IncludesStableGuidAndLink(t *testing.T) {
	xml, err := Render("Telegram Aggregate", []Item{{
		Username:    "channelx",
		TGMessageID: 100,
		TextHTML:    "<b>hi</b>",
		PublishedAt: time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
	}})
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	body := string(xml)
	if !strings.Contains(body, "tg://channel/channelx/message/100") {
		t.Fatalf("missing stable guid: %s", body)
	}
	if !strings.Contains(body, "https://t.me/channelx/100") {
		t.Fatalf("missing message link: %s", body)
	}
	if !strings.Contains(body, "<rss") {
		t.Fatalf("missing rss root: %s", body)
	}
}
