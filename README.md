# tg_rss_feed

MTProto-based Telegram-to-RSS service (work in progress).

## Local run with Docker

### 1. Create `.env`

```bash
cp .env.example .env
# Then edit .env and set real Telegram credentials.
```

### 2. Build and start

```bash
docker compose up --build -d
```

### 3. Check service

```bash
curl -i http://localhost:8080/healthz
```

Expected: `HTTP/1.1 200 OK` and body `ok`.

### 4. Stop

```bash
docker compose down
```

## Notes

- Current server skeleton exposes `/healthz` only.
- RSS endpoint and Telegram sync flow are under active implementation.
- SQLite data is persisted in Docker volume `feed_data` at `/data/feed.db`.
- `docker-compose.yml` loads runtime variables from `.env` via `env_file`.
