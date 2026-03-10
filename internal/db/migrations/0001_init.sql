CREATE TABLE IF NOT EXISTS channels (
  id INTEGER PRIMARY KEY,
  tg_channel_id INTEGER NOT NULL UNIQUE,
  username TEXT NOT NULL UNIQUE,
  title TEXT,
  is_active INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS messages (
  id INTEGER PRIMARY KEY,
  channel_id INTEGER NOT NULL REFERENCES channels(id),
  tg_message_id INTEGER NOT NULL,
  tg_date TEXT NOT NULL,
  tg_edit_date TEXT,
  author_signature TEXT,
  text_raw TEXT,
  text_html TEXT,
  link_url TEXT,
  media_type TEXT,
  content_hash TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE(channel_id, tg_message_id)
);

CREATE TABLE IF NOT EXISTS feed_cache_state (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  last_refresh_at TEXT,
  etag TEXT,
  last_modified TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_messages_tg_date_desc ON messages(tg_date DESC);
CREATE INDEX IF NOT EXISTS idx_messages_channel_date ON messages(channel_id, tg_date DESC);
CREATE INDEX IF NOT EXISTS idx_channels_active ON channels(is_active);
