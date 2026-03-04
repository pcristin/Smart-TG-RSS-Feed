# Telegram MTProto RSS Wrapper Design

Date: 2026-03-04
Status: Approved

## 1. Goal

Build a lightweight self-hosted service that converts selected public Telegram channels into a single aggregated RSS feed.

Primary consumer is an OpenClaw-like agent, but the project should be open-source and reusable by others.

## 2. Scope (v1)

### In scope

- Language/runtime: Go
- Source: Telegram public channels only
- Transport: MTProto client with user session (not Bot API)
- Output: One aggregated RSS feed (`/rss.xml`)
- Refresh model: request-on-demand with cache TTL
- Freshness policy: stale requests block and wait for refresh
- Deployment target: Docker containers on a single DigitalOcean Droplet
- Persistence: SQLite file on mounted volume
- Channel list: static config (env/file)

### Out of scope (v1)

- Private/invite-only channels
- Dynamic channel management API
- Multi-feed/per-channel feed URLs
- Kubernetes/multi-node deployment

## 3. Architecture

Two services sharing one SQLite DB file on a persistent volume:

1. `tg-ingestor` logic (can be embedded in server process in v1 or separate binary):
   - Uses MTProto session to fetch updates/messages from configured channels.
   - Normalizes Telegram messages for RSS.
   - Upserts into SQLite.

2. `rss-api`:
   - Serves `/healthz` and `/rss.xml`.
   - Handles TTL checks and blocking refresh orchestration.
   - Renders aggregated feed from SQLite.

For v1 simplicity, this can be one executable with clearly separated modules. Deployment can still run as one container.

## 4. Data Model (SQLite)

Database file path: `/data/feed.db`

### `channels`

- `id INTEGER PRIMARY KEY`
- `tg_channel_id INTEGER NOT NULL UNIQUE`
- `username TEXT NOT NULL UNIQUE`
- `title TEXT`
- `is_active INTEGER NOT NULL DEFAULT 1`
- `created_at TEXT NOT NULL`
- `updated_at TEXT NOT NULL`

### `messages`

- `id INTEGER PRIMARY KEY`
- `channel_id INTEGER NOT NULL REFERENCES channels(id)`
- `tg_message_id INTEGER NOT NULL`
- `tg_date TEXT NOT NULL`
- `tg_edit_date TEXT`
- `author_signature TEXT`
- `text_raw TEXT`
- `text_html TEXT`
- `link_url TEXT`
- `media_type TEXT`
- `content_hash TEXT NOT NULL`
- `created_at TEXT NOT NULL`
- `updated_at TEXT NOT NULL`
- `UNIQUE(channel_id, tg_message_id)`

### `feed_cache_state`

Singleton metadata row for refresh control:

- `id INTEGER PRIMARY KEY CHECK (id = 1)`
- `last_refresh_at TEXT`
- `etag TEXT`
- `last_modified TEXT`
- `created_at TEXT NOT NULL`
- `updated_at TEXT NOT NULL`

### Indexes

- `idx_messages_tg_date_desc` on `messages(tg_date DESC)`
- `idx_messages_channel_date` on `messages(channel_id, tg_date DESC)`
- `idx_channels_active` on `channels(is_active)`

## 5. Feed Mapping

Per message mapping:

- GUID: `tg://channel/<username>/message/<tg_message_id>` (stable)
- Link: `https://t.me/<username>/<tg_message_id>`
- Content: sanitized HTML from Telegram text/entities
- Publication date: Telegram message date (UTC)

Feed-level:

- RSS 2.0 XML
- `<lastBuildDate>` from latest included item/update
- HTTP caching headers: `ETag`, `Last-Modified`

## 6. Request/Refresh Flow

1. Client requests `GET /rss.xml`.
2. Service reads `feed_cache_state.last_refresh_at`.
3. If fresh (`now - last_refresh_at < TTL`), return feed from DB.
4. If stale, request waits for global refresh lock.
5. Locked refresh fetches latest Telegram messages for configured channels and upserts DB.
6. On success, update cache metadata and return fresh feed.
7. Concurrent requests during refresh wait and reuse same result.

Defaults:

- `TTL=3h` (configurable)
- Refresh timeout: `45s` (configurable)

## 7. Error Handling and Contract

Endpoints:

- `GET /healthz`
  - `200` when process and DB are healthy.
  - Includes degraded indicators (for example Telegram auth invalid).

- `GET /rss.xml`
  - `200` on success.
  - If stale and refresh succeeds: fresh feed `200`.
  - If stale and refresh fails but cache exists: cached feed `200` + `X-Feed-Stale: 1`.
  - If refresh fails and cache absent: `503 Service Unavailable`.
  - If waiting for lock exceeds timeout: stale `200` if present, else `504`.

Telegram-specific failures:

- Flood-wait/rate-limit: backoff, fail refresh attempt, serve stale when possible.
- Network temporary errors: fail refresh attempt, serve stale.
- Invalid session: health degraded, feed behavior unchanged (stale/failure rules above).

## 8. Concurrency and SQLite Settings

- Enable WAL mode.
- Set `busy_timeout`.
- Single refresh writer path.
- Read operations remain concurrent during writes.

## 9. Security and Ops

- Keep API credentials/session out of image; pass via env/secret file.
- Mount persistent volume for:
  - `feed.db`
  - MTProto session data
- Optional reverse proxy for TLS termination.

## 10. Testing Strategy

1. Unit tests:
   - Telegram -> RSS mapping
   - TTL decision logic
   - single-flight lock behavior
   - GUID/link stability

2. Integration tests:
   - SQLite upsert idempotency
   - cache metadata updates
   - concurrent read/write behavior with WAL

3. API tests:
   - fresh cache path
   - stale cache + success refresh
   - stale cache + failed refresh + stale fallback
   - empty cache + failed refresh (`503`)

## 11. Implementation Phases

1. Scaffold Go project, config loading, `/healthz`.
2. Add SQLite migrations/schema and repository layer.
3. Add MTProto bootstrap login command and session loading.
4. Implement refresh orchestrator (TTL + lock + timeout).
5. Implement Telegram fetcher for static channels.
6. Implement RSS renderer and HTTP caching headers.
7. Add Dockerfile, docker-compose, persistent volumes, README.

## 12. Future Extensions

- Per-channel feed endpoints
- Admin API for channel management
- Retention/pruning
- Postgres backend for higher scale
- Background periodic warm refresh (optional)
