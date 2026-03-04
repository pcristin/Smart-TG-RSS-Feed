# Telegram RSS Wrapper Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a self-hosted Go service that generates one aggregated RSS feed from configured public Telegram channels using MTProto with blocking TTL-based refresh.

**Architecture:** Implement one Go module with clear internal boundaries for config, SQLite repositories, Telegram sync, refresh orchestration, and RSS HTTP handlers. The `/rss.xml` path performs cache freshness check, runs single-flight blocking refresh when stale, and renders feed from SQLite. SQLite is shared persistence with WAL and idempotent upserts.

**Tech Stack:** Go 1.23+, gotd/td (MTProto), mattn/go-sqlite3 or modernc.org/sqlite, gorilla/feeds or custom RSS XML, net/http, testing package, docker/docker-compose.

---

### Task 1: Initialize module and executable skeleton

**Files:**
- Create: `go.mod`
- Create: `cmd/server/main.go`
- Create: `internal/app/app.go`
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

**Step 1: Write the failing test**

```go
func TestLoadConfig_RequiresTelegramCreds(t *testing.T) {
    t.Setenv("TG_API_ID", "")
    t.Setenv("TG_API_HASH", "")
    _, err := Load()
    if err == nil {
        t.Fatal("expected error")
    }
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/config -run TestLoadConfig_RequiresTelegramCreds -v`
Expected: FAIL with undefined `Load`.

**Step 3: Write minimal implementation**

```go
type Config struct { APIID int; APIHash string }
func Load() (Config, error) { /* parse env + validate */ }
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/config -run TestLoadConfig_RequiresTelegramCreds -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add go.mod cmd/server/main.go internal/app/app.go internal/config/config.go internal/config/config_test.go
git commit -m "chore: bootstrap go module and config loader"
```

### Task 2: Add SQLite bootstrap and schema migration

**Files:**
- Create: `internal/db/sqlite.go`
- Create: `internal/db/migrations/0001_init.sql`
- Create: `internal/db/migrate.go`
- Test: `internal/db/migrate_test.go`

**Step 1: Write the failing test**

```go
func TestMigrate_CreatesTables(t *testing.T) {
    db := openTestDB(t)
    require.NoError(t, Migrate(db))
    requireTableExists(t, db, "messages")
    requireTableExists(t, db, "feed_cache_state")
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/db -run TestMigrate_CreatesTables -v`
Expected: FAIL (`Migrate` missing).

**Step 3: Write minimal implementation**

```go
func Open(path string) (*sql.DB, error) { /* pragma busy_timeout + journal_mode=WAL */ }
func Migrate(db *sql.DB) error { /* execute 0001_init.sql */ }
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/db -run TestMigrate_CreatesTables -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/db/sqlite.go internal/db/migrations/0001_init.sql internal/db/migrate.go internal/db/migrate_test.go
git commit -m "feat: add sqlite setup and initial schema"
```

### Task 3: Implement repositories for channels, messages, and cache state

**Files:**
- Create: `internal/repository/models.go`
- Create: `internal/repository/channels.go`
- Create: `internal/repository/messages.go`
- Create: `internal/repository/cache_state.go`
- Test: `internal/repository/messages_test.go`

**Step 1: Write the failing test**

```go
func TestUpsertMessage_IdempotentByChannelAndMessageID(t *testing.T) {
    repo := newRepo(t)
    m := Message{ChannelID: 1, TGMessageID: 42, TextRaw: "a"}
    require.NoError(t, repo.UpsertMessage(ctx, m))
    require.NoError(t, repo.UpsertMessage(ctx, m))
    require.Equal(t, 1, countRows(t, repo.db, "messages"))
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/repository -run TestUpsertMessage_IdempotentByChannelAndMessageID -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
func (r *Repo) UpsertMessage(ctx context.Context, m Message) error {
    // INSERT ... ON CONFLICT(channel_id, tg_message_id) DO UPDATE
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/repository -run TestUpsertMessage_IdempotentByChannelAndMessageID -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/repository/models.go internal/repository/channels.go internal/repository/messages.go internal/repository/cache_state.go internal/repository/messages_test.go
git commit -m "feat: add sqlite repositories with idempotent message upsert"
```

### Task 4: Implement RSS rendering from stored messages

**Files:**
- Create: `internal/rss/render.go`
- Test: `internal/rss/render_test.go`

**Step 1: Write the failing test**

```go
func TestRenderFeed_IncludesStableGuidAndLink(t *testing.T) {
    xml, err := Render("Telegram Aggregate", []Item{{
        Username: "channelx", TGMessageID: 100, TextHTML: "<b>hi</b>",
    }})
    require.NoError(t, err)
    require.Contains(t, xml, "tg://channel/channelx/message/100")
    require.Contains(t, xml, "https://t.me/channelx/100")
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/rss -run TestRenderFeed_IncludesStableGuidAndLink -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
func Render(title string, items []Item) ([]byte, error) {
    // emit valid RSS 2.0 with item guid/link/pubDate/description
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/rss -run TestRenderFeed_IncludesStableGuidAndLink -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/rss/render.go internal/rss/render_test.go
git commit -m "feat: add rss renderer with stable guid mapping"
```

### Task 5: Implement refresh policy (TTL + single-flight blocking)

**Files:**
- Create: `internal/refresh/service.go`
- Create: `internal/refresh/singleflight.go`
- Test: `internal/refresh/service_test.go`

**Step 1: Write the failing test**

```go
func TestRefresh_OnlyOneWorkerRunsForConcurrentRequests(t *testing.T) {
    svc := newServiceWithFakeSync(100 * time.Millisecond)
    runConcurrent(t, 10, func() { _ = svc.EnsureFresh(ctx) })
    require.Equal(t, 1, svc.syncCalls.Load())
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/refresh -run TestRefresh_OnlyOneWorkerRunsForConcurrentRequests -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
func (s *Service) EnsureFresh(ctx context.Context) (Result, error) {
    // check TTL; if stale, enter single-flight refresh path
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/refresh -run TestRefresh_OnlyOneWorkerRunsForConcurrentRequests -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/refresh/service.go internal/refresh/singleflight.go internal/refresh/service_test.go
git commit -m "feat: add blocking ttl refresh with singleflight"
```

### Task 6: Add Telegram MTProto client abstraction and sync service

**Files:**
- Create: `internal/telegram/client.go`
- Create: `internal/telegram/sync.go`
- Test: `internal/telegram/sync_test.go`

**Step 1: Write the failing test**

```go
func TestSync_UpsertsFetchedMessages(t *testing.T) {
    tg := fakeTGClientReturningMessages()
    repo := newRepo(t)
    svc := NewSyncService(tg, repo)
    require.NoError(t, svc.Sync(ctx, []string{"channelx"}))
    require.Equal(t, 2, countMessages(t, repo.db))
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/telegram -run TestSync_UpsertsFetchedMessages -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
type Client interface { FetchRecent(ctx context.Context, username string, limit int) ([]Message, error) }
func (s *SyncService) Sync(ctx context.Context, channels []string) error { /* fetch + normalize + upsert */ }
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/telegram -run TestSync_UpsertsFetchedMessages -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/telegram/client.go internal/telegram/sync.go internal/telegram/sync_test.go
git commit -m "feat: add telegram sync service with repository integration"
```

### Task 7: Build HTTP handlers (`/healthz`, `/rss.xml`) and stale fallback behavior

**Files:**
- Create: `internal/http/handlers.go`
- Create: `internal/http/router.go`
- Test: `internal/http/handlers_test.go`

**Step 1: Write the failing test**

```go
func TestRSSHandler_StaleRefreshFailureReturnsCachedWithHeader(t *testing.T) {
    srv := newServerWithFailingRefreshAndCachedItems(t)
    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/rss.xml", nil)
    srv.ServeHTTP(rr, req)
    require.Equal(t, http.StatusOK, rr.Code)
    require.Equal(t, "1", rr.Header().Get("X-Feed-Stale"))
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/http -run TestRSSHandler_StaleRefreshFailureReturnsCachedWithHeader -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
func (h *Handlers) RSS(w http.ResponseWriter, r *http.Request) {
    // EnsureFresh; on failure serve stale if possible, else 503
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/http -run TestRSSHandler_StaleRefreshFailureReturnsCachedWithHeader -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/http/handlers.go internal/http/router.go internal/http/handlers_test.go
git commit -m "feat: add rss and health handlers with stale fallback contract"
```

### Task 8: Add bootstrap login command for session generation

**Files:**
- Create: `cmd/bootstrap-login/main.go`
- Create: `internal/telegram/auth_bootstrap.go`
- Test: `internal/telegram/auth_bootstrap_test.go`

**Step 1: Write the failing test**

```go
func TestSessionStore_SaveAndLoad(t *testing.T) {
    store := NewSessionStore(t.TempDir() + "/session.json")
    require.NoError(t, store.Save([]byte("abc")))
    got, err := store.Load()
    require.NoError(t, err)
    require.Equal(t, []byte("abc"), got)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/telegram -run TestSessionStore_SaveAndLoad -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
type SessionStore struct { path string }
func (s *SessionStore) Save(data []byte) error { /* os.WriteFile(0600) */ }
func (s *SessionStore) Load() ([]byte, error) { /* os.ReadFile */ }
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/telegram -run TestSessionStore_SaveAndLoad -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add cmd/bootstrap-login/main.go internal/telegram/auth_bootstrap.go internal/telegram/auth_bootstrap_test.go
git commit -m "feat: add mtproto session bootstrap command"
```

### Task 9: Wire full app and end-to-end integration test

**Files:**
- Modify: `internal/app/app.go`
- Modify: `cmd/server/main.go`
- Test: `tests/e2e/rss_flow_test.go`

**Step 1: Write the failing test**

```go
func TestE2E_StaleRequestTriggersRefreshAndReturnsFeed(t *testing.T) {
    app := startTestApp(t, withFakeTG())
    resp := httpGet(t, app.URL+"/rss.xml")
    require.Equal(t, 200, resp.StatusCode)
    require.Contains(t, resp.Body, "<rss")
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./tests/e2e -run TestE2E_StaleRequestTriggersRefreshAndReturnsFeed -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

```go
func New(cfg config.Config) (*App, error) {
    // open DB, migrate, build repos/services/handlers, return http server
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./tests/e2e -run TestE2E_StaleRequestTriggersRefreshAndReturnsFeed -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/app/app.go cmd/server/main.go tests/e2e/rss_flow_test.go
git commit -m "feat: wire full server pipeline from refresh to rss response"
```

### Task 10: Containerization and operational docs

**Files:**
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `.env.example`
- Create: `README.md`

**Step 1: Write the failing test/check**

Run: `docker compose config`
Expected: command succeeds with valid compose config.

**Step 2: Run check to verify current state fails or is missing**

Run: `docker compose config`
Expected: FAIL before files exist.

**Step 3: Write minimal implementation**

```yaml
services:
  app:
    build: .
    volumes: ["feed_data:/data"]
    env_file: [.env]
    ports: ["8080:8080"]
volumes:
  feed_data: {}
```

**Step 4: Run checks to verify it passes**

Run: `docker compose config`
Expected: PASS.

Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**

```bash
git add Dockerfile docker-compose.yml .env.example README.md
git commit -m "chore: add container deployment and usage documentation"
```

### Task 11: Final verification gate (@verification-before-completion)

**Files:**
- Modify: `README.md` (if verification output reveals doc mismatch)

**Step 1: Execute full test suite**

Run: `go test ./... -v`
Expected: all PASS.

**Step 2: Smoke-run server locally**

Run: `go run ./cmd/server`
Expected: server starts and logs listening address.

**Step 3: Smoke-check endpoints**

Run: `curl -i http://localhost:8080/healthz`
Expected: `HTTP/1.1 200 OK`.

Run: `curl -i http://localhost:8080/rss.xml`
Expected: `200 OK` with RSS XML or `503` if no session configured (documented behavior).

**Step 4: Fix any mismatch found**

Run: `go test ./... -v`
Expected: PASS after fixes.

**Step 5: Final commit**

```bash
git add -A
git commit -m "release: v1 telegram rss wrapper with blocking refresh cache"
```

## Notes

- Apply @test-driven-development for each implementation task.
- Use @systematic-debugging before any non-obvious fix when tests fail unexpectedly.
- Keep commits small and aligned to each task.
- Keep scope to v1 only (YAGNI).
