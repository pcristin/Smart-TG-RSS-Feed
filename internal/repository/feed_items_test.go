package repository

import (
	"context"
	"testing"
	"time"
)

func TestLatestItemsSince_IncludesFullSecondBucketAtPageBoundary(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)

	channelID, err := repo.UpsertChannel(ctx, Channel{
		TGChannelID: 101,
		Username:    "channelx",
		Title:       "Channel X",
	})
	if err != nil {
		t.Fatalf("upsert channel: %v", err)
	}

	base := time.Date(2026, 3, 12, 10, 0, 0, 0, time.UTC)
	seed := []Message{
		{ChannelID: channelID, TGMessageID: 1, TGDate: base, TextHTML: "a", TextRaw: "a", ContentHash: "h1"},
		{ChannelID: channelID, TGMessageID: 2, TGDate: base, TextHTML: "b", TextRaw: "b", ContentHash: "h2"},
		{ChannelID: channelID, TGMessageID: 3, TGDate: base, TextHTML: "c", TextRaw: "c", ContentHash: "h3"},
		{ChannelID: channelID, TGMessageID: 4, TGDate: base.Add(time.Second), TextHTML: "d", TextRaw: "d", ContentHash: "h4"},
	}
	for _, msg := range seed {
		if err := repo.UpsertMessage(ctx, msg); err != nil {
			t.Fatalf("upsert message %d: %v", msg.TGMessageID, err)
		}
	}

	got, err := repo.LatestItemsSince(ctx, base.Add(-time.Second), 2)
	if err != nil {
		t.Fatalf("latest items since: %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("expected all messages from first second (3 items), got %d", len(got))
	}
	if got[0].TGMessageID != 1 || got[1].TGMessageID != 2 || got[2].TGMessageID != 3 {
		t.Fatalf("unexpected message order/ids: %#v", got)
	}
}

func TestLatestItemsSince_WithoutCursorReturnsLatestBucketCompletely(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)

	channelID, err := repo.UpsertChannel(ctx, Channel{
		TGChannelID: 102,
		Username:    "channely",
		Title:       "Channel Y",
	})
	if err != nil {
		t.Fatalf("upsert channel: %v", err)
	}

	base := time.Date(2026, 3, 12, 11, 0, 0, 0, time.UTC)
	seed := []Message{
		{ChannelID: channelID, TGMessageID: 1, TGDate: base.Add(-time.Second), TextHTML: "older", TextRaw: "older", ContentHash: "h1"},
		{ChannelID: channelID, TGMessageID: 2, TGDate: base, TextHTML: "a", TextRaw: "a", ContentHash: "h2"},
		{ChannelID: channelID, TGMessageID: 3, TGDate: base, TextHTML: "b", TextRaw: "b", ContentHash: "h3"},
		{ChannelID: channelID, TGMessageID: 4, TGDate: base, TextHTML: "c", TextRaw: "c", ContentHash: "h4"},
	}
	for _, msg := range seed {
		if err := repo.UpsertMessage(ctx, msg); err != nil {
			t.Fatalf("upsert message %d: %v", msg.TGMessageID, err)
		}
	}

	got, err := repo.LatestItemsSince(ctx, time.Time{}, 2)
	if err != nil {
		t.Fatalf("latest items since: %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("expected complete latest timestamp bucket (3 items), got %d", len(got))
	}
	if got[0].TGMessageID != 4 || got[1].TGMessageID != 3 || got[2].TGMessageID != 2 {
		t.Fatalf("expected latest items in descending order, got %#v", got)
	}
}
