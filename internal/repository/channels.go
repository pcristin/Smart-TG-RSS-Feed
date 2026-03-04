package repository

import (
	"context"
	"fmt"
	"time"
)

func (r *Repo) UpsertChannel(ctx context.Context, c Channel) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO channels (tg_channel_id, username, title, is_active, created_at, updated_at)
		VALUES (?, ?, ?, 1, ?, ?)
		ON CONFLICT(username) DO UPDATE SET
			tg_channel_id = excluded.tg_channel_id,
			title = excluded.title,
			updated_at = excluded.updated_at
	`, c.TGChannelID, c.Username, c.Title, now, now)
	if err != nil {
		return 0, fmt.Errorf("upsert channel: %w", err)
	}

	var id int64
	if err := r.db.QueryRowContext(ctx, `SELECT id FROM channels WHERE username = ?`, c.Username).Scan(&id); err != nil {
		return 0, fmt.Errorf("load channel id: %w", err)
	}
	return id, nil
}
