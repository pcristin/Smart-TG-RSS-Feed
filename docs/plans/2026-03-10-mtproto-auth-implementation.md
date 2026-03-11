# MTProto Auth Implementation Plan

> **For agentic workers:** REQUIRED: Use superpowers:subagent-driven-development (if subagents available) or superpowers:executing-plans to implement this plan. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement real MTProto terminal login and runtime session-based auth with fail-fast server startup.

**Architecture:** Keep existing telegram sync/refresh/http architecture and replace no-op Telegram client with a real gotd/td-backed client initialized from a persisted session file. Implement interactive auth in `cmd/bootstrap-login` and keep `--session-b64` import mode. Server startup validates and initializes Telegram auth before binding HTTP.

**Tech Stack:** Go, gotd/td, net/http, SQLite, existing repository/sync layers, go test.

---

### Task 1: Config and env wiring for session path

**Files:**
- Modify: `internal/config/config.go`
- Modify: `internal/config/config_test.go`
- Modify: `.env.example`
- Modify: `docker-compose.yml`

- [ ] **Step 1: Write failing config test for `TG_SESSION_PATH` default/override**

```go
func TestLoadConfig_SessionPathDefaultAndOverride(t *testing.T) {
    t.Setenv("TG_API_ID", "1")
    t.Setenv("TG_API_HASH", "h")

    cfg, _ := Load()
    if cfg.SessionPath != "/data/session.json" { t.Fatal(...) }

    t.Setenv("TG_SESSION_PATH", "/tmp/s.json")
    cfg2, _ := Load()
    if cfg2.SessionPath != "/tmp/s.json" { t.Fatal(...) }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/config -run TestLoadConfig_SessionPathDefaultAndOverride -v`
Expected: FAIL (missing field/wiring).

- [ ] **Step 3: Implement minimal config/env changes**

- Add `SessionPath string` to `Config`.
- Load from `TG_SESSION_PATH` with default `/data/session.json`.
- Add var to `.env.example` and `docker-compose.yml` env mapping.

- [ ] **Step 4: Run test to verify it passes**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/config -run TestLoadConfig_SessionPathDefaultAndOverride -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/config/config.go internal/config/config_test.go .env.example docker-compose.yml
git commit -m "feat: add session path config wiring"
```

### Task 2: MTProto client constructor contract and fail-fast wiring

**Files:**
- Create: `internal/telegram/mtproto_client.go`
- Create: `internal/telegram/mtproto_client_test.go`
- Modify: `internal/app/app.go`

- [ ] **Step 1: Write failing test for constructor validation**

```go
func TestNewMTProtoClient_RequiresSessionPath(t *testing.T) {
    _, err := NewMTProtoClient(Config{APIID:1, APIHash:"h", SessionPath:""})
    if err == nil { t.Fatal("expected error") }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/telegram -run TestNewMTProtoClient_RequiresSessionPath -v`
Expected: FAIL.

- [ ] **Step 3: Implement minimal constructor + app wiring**

- Add lightweight `MTProtoConfig` and `NewMTProtoClient(...)`.
- Constructor validates API creds/session path and returns concrete client.
- Update `app.New` to call constructor and remove no-op fallback from runtime path.
- Return error from app startup on invalid/missing session config.

- [ ] **Step 4: Run test to verify it passes**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/telegram -run TestNewMTProtoClient_RequiresSessionPath -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/telegram/mtproto_client.go internal/telegram/mtproto_client_test.go internal/app/app.go
git commit -m "feat: wire fail-fast mtproto client initialization"
```

### Task 3: Implement interactive bootstrap login flow + keep import mode

**Files:**
- Modify: `cmd/bootstrap-login/main.go`
- Modify: `internal/telegram/auth_bootstrap.go`
- Create: `internal/telegram/auth_flow.go`
- Create: `internal/telegram/auth_flow_test.go`

- [ ] **Step 1: Write failing test for interactive auth runner abstraction**

```go
func TestInteractiveAuth_UsesPromptsAndSavesSession(t *testing.T) {
    // fake io + fake auth backend returning session bytes
    // expect Save called with bytes
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/telegram -run TestInteractiveAuth_UsesPromptsAndSavesSession -v`
Expected: FAIL.

- [ ] **Step 3: Implement minimal flow**

- Add interactive auth flow abstraction in `internal/telegram`:
  - Prompt phone/code/password via stdin/stdout.
  - Delegate auth exchange to gotd-backed authenticator.
  - Save resulting session bytes with `SessionStore`.
- Update `cmd/bootstrap-login`:
  - keep `--session-b64` path.
  - if absent, run interactive flow.

- [ ] **Step 4: Run tests to verify pass**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/telegram -run TestInteractiveAuth_UsesPromptsAndSavesSession -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cmd/bootstrap-login/main.go internal/telegram/auth_bootstrap.go internal/telegram/auth_flow.go internal/telegram/auth_flow_test.go
git commit -m "feat: add interactive mtproto bootstrap login flow"
```

### Task 4: Implement real MTProto fetch for public channel messages

**Files:**
- Modify: `internal/telegram/mtproto_client.go`
- Modify: `internal/telegram/sync.go` (only if needed for mapping)
- Modify: `internal/telegram/sync_test.go`

- [ ] **Step 1: Write failing test for fetch mapping contract (with fakes/mocks where necessary)**

```go
func TestMTProtoClient_FetchRecentMapsMessages(t *testing.T) {
    // use test seam around decode/mapping path
    // assert TGMessageID/TextHTML/ContentHash mapped
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/telegram -run TestMTProtoClient_FetchRecentMapsMessages -v`
Expected: FAIL.

- [ ] **Step 3: Implement minimal MTProto fetch path**

- Resolve username to channel/input peer.
- Fetch recent messages with limit.
- Map to existing `telegram.Message` model.

- [ ] **Step 4: Run focused tests**

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./internal/telegram -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/telegram/mtproto_client.go internal/telegram/sync.go internal/telegram/sync_test.go
git commit -m "feat: implement mtproto public channel fetch client"
```

### Task 5: Documentation + verification for local testing

**Files:**
- Modify: `README.md`
- Modify: `.env.example`

- [ ] **Step 1: Write/adjust doc assertions with simple check**

Run: `rg -n "TG_SESSION_PATH|bootstrap-login|phone|code|2FA|fail-fast" README.md .env.example`
Expected: currently incomplete.

- [ ] **Step 2: Update docs**

- Add exact local flow:
  - run bootstrap login interactively
  - verify session file path
  - run server with `TG_SESSION_PATH`
  - show expected fail-fast behavior for bad session.

- [ ] **Step 3: Verify docs and full tests**

Run: `rg -n "TG_SESSION_PATH|bootstrap-login|phone|code|2FA|fail-fast" README.md .env.example`
Expected: matches added guidance.

Run: `env GOTOOLCHAIN=local GOCACHE=/tmp/go-build go test ./... -v`
Expected: PASS.

- [ ] **Step 4: Manual smoke checks**

Run:
- `TG_API_ID=... TG_API_HASH=... go run ./cmd/bootstrap-login --session-path /tmp/session.json`
- `TG_API_ID=... TG_API_HASH=... TG_SESSION_PATH=/tmp/session.json CHANNELS=markettwits go run ./cmd/server`
- `curl -i http://localhost:8080/healthz`
- `curl -i http://localhost:8080/rss.xml`

Expected:
- interactive login succeeds
- server starts with valid session
- fail-fast on missing/invalid session

- [ ] **Step 5: Commit**

```bash
git add README.md .env.example
git commit -m "docs: add mtproto auth bootstrap and fail-fast local test flow"
```
