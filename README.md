# tg_rss_feed

MTProto-based Telegram public-channel aggregator that exposes an RSS feed.

## What it does

- Uses Telegram MTProto user auth (session file).
- Pulls recent messages from configured public channels.
- Stores data in SQLite.
- Serves RSS at `/rss.xml`.

## Environment

Copy and edit `.env`:

```bash
cp .env.example .env
```

Required values:

- `TG_API_ID`
- `TG_API_HASH`
- `TG_SESSION_PATH`
- `CHANNELS` (comma-separated; username, `@username`, or `https://t.me/<username>`)
  - Aliases are normalized internally (`durov`, `@durov`, and `https://t.me/durov` map to the same channel).

## Local test flow (recommended)

### 1. Bootstrap MTProto session

```bash
TG_API_ID=... TG_API_HASH=... go run ./cmd/bootstrap-login --session-path ./data/session.json
```

If `--login-method` is omitted, chooser is shown:

- `1` Code (phone + code)
- `2` QR

Code login prompts:

- phone number
- 2FA password (press Enter if none)
- login code (requested after Telegram sends it)

QR login example:

```bash
TG_API_ID=... TG_API_HASH=... go run ./cmd/bootstrap-login --session-path ./data/session.json --login-method qr
```

The command prints an ASCII QR in terminal plus a `tg://login?...` fallback URL.
Scan the QR from Telegram app and approve login.
If your account has 2FA enabled, it will then ask for the password to finalize auth.

### 2. Start server using the same session file

```bash
TG_API_ID=... TG_API_HASH=... TG_SESSION_PATH=./data/session.json CHANNELS=markettwits go run ./cmd/server
```

### 3. Validate endpoints

```bash
curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/rss.xml
curl -i "http://localhost:8080/feed.json?limit=50"
curl -i "http://localhost:8080/feed.json?since=1741694400&limit=50"
```

`/feed.json` is a compact LLM-friendly feed:

- Query params:
  - `since` Unix timestamp (seconds), optional; return only newer items.
  - `limit` optional (`1..500`, default `100`).
- Response:
  - `items`: array of `{id, ch, ts, url, text}`
  - `next_since`: max `ts` in current response (use as next `since`)
  - If `items` is empty, keep your previous `since` cursor instead of resetting it.

Detailed JSON feed contract: [`docs/feed-json.md`](docs/feed-json.md).

### LLM usage notes

Why this format works well for LLM pipelines:

- Compact keys reduce payload size and token usage.
- `text` is already normalized (HTML stripped + entities decoded).
- `id` is stable per Telegram message (`<channel>:<message_id>`), so dedup is easy.
- `next_since` supports incremental polling without re-fetching old content.

Suggested polling loop:

1. Start with no `since` (or your stored cursor).
2. Process returned `items`.
3. If `items` is non-empty, store `next_since` and use it on next request.
4. If `items` is empty, keep the existing cursor unchanged.

Minimal example response:

```json
{
  "items": [
    {
      "id": "durov:123",
      "ch": "durov",
      "ts": 1741694400,
      "url": "https://t.me/durov/123",
      "text": "Message text without HTML tags"
    }
  ],
  "next_since": 1741694400
}
```

Staleness behavior:

- If refresh fails but cached items exist, endpoint still returns `200` with header `X-Feed-Stale: 1`.

## Docker flow

### 1. Prepare env + data directory

```bash
cp .env.example .env
mkdir -p data
```

### 2. Run interactive session bootstrap in container

```bash
docker compose run --rm --entrypoint /app/bootstrap-login app --session-path /data/session.json
```

QR in Docker:

```bash
docker compose run --rm --entrypoint /app/bootstrap-login app --session-path /data/session.json --login-method qr
```

### 3. Start server

```bash
docker compose up --build -d
```

### 4. Check feed

```bash
curl -i http://localhost:8080/rss.xml
```

## Fail-fast behavior

Server startup fails immediately if auth/session prerequisites are invalid, for example:

- `TG_API_ID` / `TG_API_HASH` missing
- `TG_SESSION_PATH` missing
- session file does not exist
- session is not authorized
