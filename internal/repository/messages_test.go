package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"tg_rss_feed/internal/db"
)

func TestUpsertMessage_IdempotentByChannelAndMessageID(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)

	channelID, err := repo.UpsertChannel(ctx, Channel{
		TGChannelID: 1,
		Username:    "channelx",
		Title:       "Channel X",
	})
	if err != nil {
		t.Fatalf("upsert channel: %v", err)
	}

	now := time.Now().UTC()
	m := Message{
		ChannelID:    channelID,
		TGMessageID:  42,
		TGDate:       now,
		TextRaw:      "a",
		TextHTML:     "a",
		ContentHash:  "hash",
		CreatedAt:    now,
		UpdatedAt:    now,
		ChannelName:  "channelx",
	}

	if err := repo.UpsertMessage(ctx, m); err != nil {
		t.Fatalf("upsert message #1: %v", err)
	}
	if err := repo.UpsertMessage(ctx, m); err != nil {
		t.Fatalf("upsert message #2: %v", err)
	}

	if got := countRows(t, repo.db, "messages"); got != 1 {
		t.Fatalf("expected 1 row, got %d", got)
	}
}

func newRepo(t *testing.T) *Repo {
	t.Helper()

	sqlDB, err := db.Open(t.TempDir() + "/repo.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return New(sqlDB)
}

func countRows(t *testing.T, sqlDB *sql.DB, table string) int {
	t.Helper()

	var c int
	err := sqlDB.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&c)
	if err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return c
}
