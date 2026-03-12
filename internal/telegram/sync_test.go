package telegram

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"tg_rss_feed/internal/db"
	"tg_rss_feed/internal/repository"
)

func TestSync_UpsertsFetchedMessages(t *testing.T) {
	ctx := context.Background()
	tg := fakeTGClientReturningMessages()
	repo, sqlDB := newRepo(t)
	t.Cleanup(func() { _ = sqlDB.Close() })

	svc := NewSyncService(tg, repo)
	if err := svc.Sync(ctx, []string{"channelx"}); err != nil {
		t.Fatalf("sync: %v", err)
	}

	if got := countMessages(t, sqlDB); got != 2 {
		t.Fatalf("expected 2 messages, got %d", got)
	}
}

func TestSync_NormalizesChannelAliasesBeforeUpsert(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	tg := fakeClient{items: map[string][]Message{
		"durov": {
			{ChannelID: 2001, TGMessageID: 1, Date: now, TextRaw: "a", TextHTML: "a", ContentHash: "h1"},
		},
		"@durov": {
			{ChannelID: 2001, TGMessageID: 2, Date: now.Add(time.Minute), TextRaw: "b", TextHTML: "b", ContentHash: "h2"},
		},
	}}
	repo, sqlDB := newRepo(t)
	t.Cleanup(func() { _ = sqlDB.Close() })

	svc := NewSyncService(tg, repo)
	if err := svc.Sync(ctx, []string{"durov", "@durov"}); err != nil {
		t.Fatalf("sync aliases: %v", err)
	}

	if got := countChannels(t, sqlDB); got != 1 {
		t.Fatalf("expected 1 canonical channel row, got %d", got)
	}
}

func fakeTGClientReturningMessages() Client {
	now := time.Now().UTC()
	return fakeClient{items: map[string][]Message{
		"channelx": {
			{ChannelID: 1001, TGMessageID: 1, Date: now, TextRaw: "a", TextHTML: "a", ContentHash: "h1"},
			{ChannelID: 1001, TGMessageID: 2, Date: now.Add(time.Minute), TextRaw: "b", TextHTML: "b", ContentHash: "h2"},
		},
	}}
}

type fakeClient struct {
	items map[string][]Message
}

func (f fakeClient) FetchRecent(_ context.Context, username string, _ int) ([]Message, error) {
	return f.items[username], nil
}

func newRepo(t *testing.T) (*repository.Repo, *sql.DB) {
	t.Helper()

	sqlDB, err := db.Open(t.TempDir() + "/telegram.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	return repository.New(sqlDB), sqlDB
}

func countMessages(t *testing.T, sqlDB *sql.DB) int {
	t.Helper()

	var c int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&c); err != nil {
		t.Fatalf("count messages: %v", err)
	}
	return c
}

func countChannels(t *testing.T, sqlDB *sql.DB) int {
	t.Helper()

	var c int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM channels`).Scan(&c); err != nil {
		t.Fatalf("count channels: %v", err)
	}
	return c
}
