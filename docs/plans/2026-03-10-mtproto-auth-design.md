# MTProto Auth Design

Date: 2026-03-10
Status: Approved

## 1. Goal

Implement real Telegram MTProto authentication flow for this project:
- interactive terminal login in `cmd/bootstrap-login` (phone/code/optional 2FA password)
- persistent session file reuse by `cmd/server`
- fail-fast server startup when auth/session is missing or invalid

## 2. Scope

### In scope

- Integrate a real MTProto library (gotd/td) via `internal/telegram` client.
- Keep and extend `SessionStore` for file persistence.
- Add dual mode in bootstrap command:
  - interactive login
  - `--session-b64` import mode
- Add `TG_SESSION_PATH` config and wire to app/server startup.
- Enforce fail-fast startup behavior on auth/session errors.
- Update docs/env examples for local testing.

### Out of scope

- Background session refresh logic
- multi-account auth
- UI/web-based auth

## 3. Architecture

### 3.1 Bootstrap auth tool

`cmd/bootstrap-login` will:
1. Load `TG_API_ID` and `TG_API_HASH`.
2. Accept `--session-path` (default `/data/session.json`).
3. If `--session-b64` is passed: decode and persist session bytes.
4. Else run interactive MTProto auth:
   - prompt phone
   - request login code
   - prompt code
   - prompt password only if 2FA is required
5. Persist serialized session bytes via `SessionStore` (0600).

### 3.2 Runtime server auth

`app.New` / `cmd/server` will:
1. Load config including `TG_SESSION_PATH`.
2. Construct real MTProto telegram client using session path + API creds.
3. Perform startup auth check.
4. On any auth/session failure: return error, app fails to start.

No fallback to no-op client in server runtime path.

### 3.3 Telegram message fetch integration

Implement MTProto-backed `FetchRecent(ctx, username, limit)` under existing `telegram.Client` interface and preserve current sync service API.

## 4. Config and Docs Changes

Add config field:
- `TG_SESSION_PATH` (default `/data/session.json`)

Update:
- `.env.example`
- `README.md` local auth steps
- `docker-compose.yml` (if explicit env mapping needed)

## 5. Error Handling

### bootstrap-login

- Missing env vars -> exit 1 with clear message
- invalid code / wrong 2FA -> exit 1 with clear message
- decode/save errors -> exit 1

### server startup

- missing/invalid/unreadable session -> startup error
- unauthorized auth state -> startup error
- no degraded/no-auth mode

## 6. Security

- session file permission 0600
- no logging of code/password/session payload
- keep credentials/session in env/files outside image when possible

## 7. Testing

### Automated

- unit test config loading for `TG_SESSION_PATH` default/override
- keep session store tests green
- `go test ./...`

### Manual local flow

1. Interactive login:
   - `TG_API_ID=... TG_API_HASH=... go run ./cmd/bootstrap-login --session-path /tmp/session.json`
2. Confirm session file exists and mode 0600
3. Server run with session:
   - `TG_SESSION_PATH=/tmp/session.json ... go run ./cmd/server`
4. Negative case:
   - set bad path and verify fail-fast startup

## 8. Acceptance Criteria

1. User can create session interactively and save it.
2. User can import session via `--session-b64`.
3. Server starts only with valid auth/session.
4. Server fails fast with clear error if auth/session invalid.
5. Existing tests pass; auth path is documented for local run.
