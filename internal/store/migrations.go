package store

import "context"

func (db *DB) Migrate(ctx context.Context) error {
	_, err := db.conn.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS guild_settings (
    guild_id TEXT PRIMARY KEY,
    mode TEXT NOT NULL DEFAULT 'shadow',
    mod_log_channel_id TEXT,
    quarantine_channel_id TEXT,
    restricted_attachment_role_id TEXT,
    restricted_link_role_id TEXT,
    timeout_enabled INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS models (
    guild_id TEXT PRIMARY KEY,
    weights BLOB NOT NULL,
    bias REAL NOT NULL,
    version INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS user_profiles (
    guild_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    profile TEXT NOT NULL,
    trust_score REAL NOT NULL DEFAULT 0.5,
    message_count INTEGER NOT NULL DEFAULT 0,
    image_rate REAL NOT NULL DEFAULT 0,
    url_rate REAL NOT NULL DEFAULT 0,
    mention_rate REAL NOT NULL DEFAULT 0,
    cross_channel_rate REAL NOT NULL DEFAULT 0,
    usual_channels_json TEXT NOT NULL DEFAULT '{}',
    usual_domains_json TEXT NOT NULL DEFAULT '{}',
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (guild_id, user_id)
);

CREATE TABLE IF NOT EXISTS recent_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    guild_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    message_id TEXT NOT NULL,
    content_fingerprint TEXT,
    domain_hash TEXT,
    has_image INTEGER NOT NULL,
    has_url INTEGER NOT NULL,
    has_everyone INTEGER NOT NULL,
    mention_count INTEGER NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_recent_events_guild_time
ON recent_events (guild_id, created_at);

CREATE INDEX IF NOT EXISTS idx_recent_events_user_time
ON recent_events (guild_id, user_id, created_at);

CREATE INDEX IF NOT EXISTS idx_recent_events_content_time
ON recent_events (guild_id, content_fingerprint, created_at);

CREATE INDEX IF NOT EXISTS idx_recent_events_domain_time
ON recent_events (guild_id, domain_hash, created_at);

CREATE TABLE IF NOT EXISTS incidents (
    incident_id TEXT PRIMARY KEY,
    guild_id TEXT NOT NULL,
    status TEXT NOT NULL,
    severity TEXT NOT NULL,
    opened_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    closed_at INTEGER,
    summary TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS quarantined_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    incident_id TEXT,
    guild_id TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    message_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    content_preview TEXT,
    attachment_fingerprint TEXT,
    domain_hash TEXT,
    ai_score REAL NOT NULL,
    action TEXT NOT NULL,
    restored INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS feedback (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    guild_id TEXT NOT NULL,
    message_id TEXT NOT NULL,
    moderator_id TEXT NOT NULL,
    label INTEGER NOT NULL,
    features_json TEXT NOT NULL,
    ai_score REAL NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS restrictions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    guild_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    restriction_type TEXT NOT NULL,
    reason TEXT NOT NULL,
    expires_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL
);
`)
	return err
}
