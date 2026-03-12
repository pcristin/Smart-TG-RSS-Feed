# JSON Feed API (`/feed.json`)

This endpoint provides a compact, polling-friendly feed for automation/LLM clients.

## Query Parameters

- `since` (optional): Unix timestamp in seconds.
  - Return only items with `ts > since`.
- `limit` (optional): number of items to return.
  - Default: `100`
  - Max: `500`

## Response Shape

```json
{
  "items": [
    {
      "id": "channel:12345",
      "ch": "channel",
      "ts": 1741694400,
      "url": "https://t.me/channel/12345",
      "text": "Normalized plain text"
    }
  ],
  "next_since": 1741694400
}
```

- `id`: `<canonical_channel_username>:<message_id>`
- `ch`: canonical Telegram username (without `@`)
- `ts`: message publish timestamp (Unix seconds, UTC)
- `url`: direct Telegram link to the message
- `text`: HTML-stripped text body
- `next_since`: max `ts` from items in this response

## Cursor Usage

- Initial poll can omit `since`.
- For follow-up polls, pass the last `next_since` as `since`.
- If `items` is empty, keep the previous `since` cursor.

## Channel Normalization

Configured channels are normalized before storage/use:

- `durov`
- `@durov`
- `https://t.me/durov`

All resolve to the same canonical channel key.
