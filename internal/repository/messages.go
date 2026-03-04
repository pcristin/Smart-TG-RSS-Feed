package repository

import (
	"context"
	"fmt"
	"time"
)

func (r *Repo) UpsertMessage(ctx context.Context, m Message) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = m.CreatedAt
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO messages (
			channel_id, tg_message_id, tg_date, tg_edit_date, author_signature,
			text_raw, text_html, link_url, media_type, content_hash, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(channel_id, tg_message_id) DO UPDATE SET
			tg_edit_date = excluded.tg_edit_date,
			author_signature = excluded.author_signature,
			text_raw = excluded.text_raw,
			text_html = excluded.text_html,
			link_url = excluded.link_url,
			media_type = excluded.media_type,
			content_hash = excluded.content_hash,
			updated_at = excluded.updated_at
	`,
		m.ChannelID,
		m.TGMessageID,
		m.TGDate.UTC().Format(time.RFC3339),
		formatTimePtr(m.TGEditDate),
		m.AuthorSignature,
		m.TextRaw,
		m.TextHTML,
		m.LinkURL,
		m.MediaType,
		m.ContentHash,
		m.CreatedAt.UTC().Format(time.RFC3339),
		m.UpdatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("upsert message: %w", err)
	}
	return nil
}

func formatTimePtr(v *time.Time) any {
	if v == nil {
		return nil
	}
	return v.UTC().Format(time.RFC3339)
}
