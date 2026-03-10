package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

func (r *Repo) GetCacheState(ctx context.Context) (CacheState, error) {
	var state CacheState
	var lastRefresh sqlNullString

	err := r.db.QueryRowContext(ctx, `
		SELECT last_refresh_at, etag, last_modified
		FROM feed_cache_state
		WHERE id = 1
	`).Scan(&lastRefresh, &state.ETag, &state.LastModified)
	if err != nil {
		if isNoRows(err) {
			return CacheState{}, nil
		}
		return CacheState{}, fmt.Errorf("get cache state: %w", err)
	}
	if lastRefresh.Valid {
		t, parseErr := time.Parse(time.RFC3339, lastRefresh.String)
		if parseErr == nil {
			state.LastRefreshAt = &t
		}
	}
	return state, nil
}

func (r *Repo) UpdateCacheState(ctx context.Context, s CacheState) error {
	now := time.Now().UTC().Format(time.RFC3339)
	var lastRefresh any
	if s.LastRefreshAt != nil {
		lastRefresh = s.LastRefreshAt.UTC().Format(time.RFC3339)
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO feed_cache_state (id, last_refresh_at, etag, last_modified, created_at, updated_at)
		VALUES (1, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			last_refresh_at = excluded.last_refresh_at,
			etag = excluded.etag,
			last_modified = excluded.last_modified,
			updated_at = excluded.updated_at
	`, lastRefresh, s.ETag, s.LastModified, now, now)
	if err != nil {
		return fmt.Errorf("update cache state: %w", err)
	}
	return nil
}

type sqlNullString struct {
	String string
	Valid  bool
}

func (s *sqlNullString) Scan(value any) error {
	if value == nil {
		s.String = ""
		s.Valid = false
		return nil
	}
	s.Valid = true
	s.String = fmt.Sprint(value)
	return nil
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
