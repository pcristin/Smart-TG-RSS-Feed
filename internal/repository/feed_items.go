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

	type rowItem struct {
		dbID       int64
		tgDateRaw  string
		mappedItem rss.Item
	}

	loadRows := func(query string, args ...any) ([]rowItem, error) {
		rows, err := r.db.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		items := make([]rowItem, 0, limit)
		for rows.Next() {
			var (
				dbID        int64
				username    string
				tgMessageID int64
				textHTML    string
				tgDateRaw   string
			)
			if err := rows.Scan(&dbID, &username, &tgMessageID, &textHTML, &tgDateRaw); err != nil {
				return nil, err
			}

			publishedAt, err := time.Parse(time.RFC3339, tgDateRaw)
			if err != nil {
				publishedAt = time.Time{}
			}

			items = append(items, rowItem{
				dbID:      dbID,
				tgDateRaw: tgDateRaw,
				mappedItem: rss.Item{
					Username:    username,
					TGMessageID: tgMessageID,
					TextHTML:    textHTML,
					PublishedAt: publishedAt,
				},
			})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}

		return items, nil
	}

	baseRows, err := loadRows(`
		SELECT m.id, c.username, m.tg_message_id, m.text_html, m.tg_date
		FROM messages m
		JOIN channels c ON c.id = m.channel_id
		WHERE m.tg_date > ?
		ORDER BY m.tg_date ASC, m.id ASC
		LIMIT ?
	`, since.UTC().Format(time.RFC3339), limit)
	if since.IsZero() {
		baseRows, err = loadRows(`
			SELECT m.id, c.username, m.tg_message_id, m.text_html, m.tg_date
			FROM messages m
			JOIN channels c ON c.id = m.channel_id
			ORDER BY m.tg_date DESC, m.id DESC
			LIMIT ?
		`, limit)
		if err != nil {
			return nil, fmt.Errorf("list latest messages: %w", err)
		}
		if len(baseRows) == limit {
			first := baseRows[0]
			last := baseRows[len(baseRows)-1]
			if last.tgDateRaw == first.tgDateRaw {
				extraRows, err := loadRows(`
					SELECT m.id, c.username, m.tg_message_id, m.text_html, m.tg_date
					FROM messages m
					JOIN channels c ON c.id = m.channel_id
					WHERE m.tg_date = ? AND m.id < ?
					ORDER BY m.id DESC
				`, first.tgDateRaw, last.dbID)
				if err != nil {
					return nil, fmt.Errorf("list latest messages boundary second: %w", err)
				}
				baseRows = append(baseRows, extraRows...)
			}
		}
	} else {
		if err != nil {
			return nil, fmt.Errorf("list latest messages since: %w", err)
		}
		if len(baseRows) == limit {
			last := baseRows[len(baseRows)-1]
			extraRows, err := loadRows(`
			SELECT m.id, c.username, m.tg_message_id, m.text_html, m.tg_date
			FROM messages m
			JOIN channels c ON c.id = m.channel_id
			WHERE m.tg_date = ? AND m.id > ?
			ORDER BY m.id ASC
		`, last.tgDateRaw, last.dbID)
			if err != nil {
				return nil, fmt.Errorf("list latest messages boundary second: %w", err)
			}
			baseRows = append(baseRows, extraRows...)
		}
	}

	items := make([]rss.Item, 0, len(baseRows))
	for _, row := range baseRows {
		items = append(items, row.mappedItem)
	}
	return items, nil
}
