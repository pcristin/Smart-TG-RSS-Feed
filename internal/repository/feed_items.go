package repository

import (
	"context"
	"fmt"
	"time"

	"tg_rss_feed/internal/rss"
)

func (r *Repo) LatestItems(ctx context.Context, limit int) ([]rss.Item, error) {
	if limit <= 0 {
		limit = 100
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT c.username, m.tg_message_id, m.text_html, m.tg_date
		FROM messages m
		JOIN channels c ON c.id = m.channel_id
		ORDER BY m.tg_date DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list latest messages: %w", err)
	}
	defer rows.Close()

	items := make([]rss.Item, 0, limit)
	for rows.Next() {
		var username string
		var tgMessageID int64
		var textHTML string
		var tgDateRaw string
		if err := rows.Scan(&username, &tgMessageID, &textHTML, &tgDateRaw); err != nil {
			return nil, fmt.Errorf("scan latest message: %w", err)
		}

		publishedAt, err := time.Parse(time.RFC3339, tgDateRaw)
		if err != nil {
			publishedAt = time.Time{}
		}

		items = append(items, rss.Item{
			Username:    username,
			TGMessageID: tgMessageID,
			TextHTML:    textHTML,
			PublishedAt: publishedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate latest messages: %w", err)
	}

	return items, nil
}

func (r *Repo) LatestItemsSince(ctx context.Context, since time.Time, limit int) ([]rss.Item, error) {
	if limit <= 0 {
		limit = 100
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT c.username, m.tg_message_id, m.text_html, m.tg_date
		FROM messages m
		JOIN channels c ON c.id = m.channel_id
		WHERE m.tg_date > ?
		ORDER BY m.tg_date ASC
		LIMIT ?
	`, since.UTC().Format(time.RFC3339), limit)
	if err != nil {
		return nil, fmt.Errorf("list latest messages since: %w", err)
	}
	defer rows.Close()

	items := make([]rss.Item, 0, limit)
	for rows.Next() {
		var username string
		var tgMessageID int64
		var textHTML string
		var tgDateRaw string
		if err := rows.Scan(&username, &tgMessageID, &textHTML, &tgDateRaw); err != nil {
			return nil, fmt.Errorf("scan latest message since: %w", err)
		}

		publishedAt, err := time.Parse(time.RFC3339, tgDateRaw)
		if err != nil {
			publishedAt = time.Time{}
		}

		items = append(items, rss.Item{
			Username:    username,
			TGMessageID: tgMessageID,
			TextHTML:    textHTML,
			PublishedAt: publishedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate latest messages since: %w", err)
	}

	return items, nil
}
