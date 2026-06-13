package store

import (
	"context"
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func Open(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)
	conn.SetConnMaxLifetime(time.Hour)

	if _, err := conn.Exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;`); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &DB{conn: conn}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) GetGuildSettings(ctx context.Context, guildID, defaultMode string) (GuildSettings, error) {
	now := time.Now().Unix()
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO guild_settings (guild_id, mode, created_at, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(guild_id) DO NOTHING
	`, guildID, defaultMode, now, now)
	if err != nil {
		return GuildSettings{}, err
	}

	var s GuildSettings
	var timeoutEnabled int
	err = db.conn.QueryRowContext(ctx, `
		SELECT guild_id, mode, COALESCE(mod_log_channel_id, ''), COALESCE(quarantine_channel_id, ''),
		       COALESCE(restricted_attachment_role_id, ''), COALESCE(restricted_link_role_id, ''),
		       timeout_enabled, created_at, updated_at
		FROM guild_settings
		WHERE guild_id = ?
	`, guildID).Scan(
		&s.GuildID,
		&s.Mode,
		&s.ModLogChannelID,
		&s.QuarantineChannelID,
		&s.RestrictedAttachmentRoleID,
		&s.RestrictedLinkRoleID,
		&timeoutEnabled,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	s.TimeoutEnabled = scanBoolInt(timeoutEnabled)
	return s, err
}

func (db *DB) GetOrCreateUserProfile(ctx context.Context, guildID, userID string, now int64) (UserProfile, error) {
	profile := NewUserProfile(guildID, userID, now)
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO user_profiles (
			guild_id, user_id, profile, trust_score, message_count, image_rate,
			url_rate, mention_rate, cross_channel_rate, usual_channels_json,
			usual_domains_json, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(guild_id, user_id) DO NOTHING
	`, profile.GuildID, profile.UserID, profile.Profile, profile.TrustScore, profile.MessageCount,
		profile.ImageRate, profile.URLRate, profile.MentionRate, profile.CrossChannelRate,
		profile.UsualChannelsJSON, profile.UsualDomainsJSON, profile.UpdatedAt)
	if err != nil {
		return UserProfile{}, err
	}

	return db.loadUserProfile(ctx, guildID, userID)
}

func (db *DB) UpdateUserProfile(ctx context.Context, p UserProfile) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE user_profiles
		SET profile = ?, trust_score = ?, message_count = ?, image_rate = ?,
		    url_rate = ?, mention_rate = ?, cross_channel_rate = ?,
		    usual_channels_json = ?, usual_domains_json = ?, updated_at = ?
		WHERE guild_id = ? AND user_id = ?
	`, p.Profile, p.TrustScore, p.MessageCount, p.ImageRate, p.URLRate, p.MentionRate,
		p.CrossChannelRate, p.UsualChannelsJSON, p.UsualDomainsJSON, time.Now().Unix(),
		p.GuildID, p.UserID)
	return err
}

func (db *DB) SaveRecentEvent(ctx context.Context, event RecentEvent) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO recent_events (
			guild_id, user_id, channel_id, message_id, content_fingerprint,
			domain_hash, has_image, has_url, has_everyone, mention_count, created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, event.GuildID, event.UserID, event.ChannelID, event.MessageID,
		requireFingerprint(event.ContentFingerprint), nullableText(event.DomainHash),
		boolInt(event.HasImage), boolInt(event.HasURL), boolInt(event.HasEveryone),
		event.MentionCount, event.CreatedAt)
	return err
}

func (db *DB) CleanupRecentEvents(ctx context.Context, beforeUnix int64) (int64, error) {
	result, err := db.conn.ExecContext(ctx, `
		DELETE FROM recent_events
		WHERE created_at < ?
	`, beforeUnix)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (db *DB) BuildRecentContext(ctx context.Context, q RecentQuery) (RecentContext, error) {
	var result RecentContext
	since5m := q.CreatedAt - 5*60
	since10m := q.CreatedAt - 10*60

	if err := db.conn.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT channel_id), COUNT(*)
		FROM recent_events
		WHERE guild_id = ? AND user_id = ? AND created_at >= ?
	`, q.GuildID, q.UserID, since5m).Scan(&result.UniqueChannels5m, &result.UserMessages5m); err != nil {
		return result, err
	}

	if q.ContentFingerprint != "" {
		if err := db.conn.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT channel_id)
			FROM recent_events
			WHERE guild_id = ? AND user_id = ? AND content_fingerprint = ? AND created_at >= ?
		`, q.GuildID, q.UserID, q.ContentFingerprint, since5m).Scan(&result.SameContentChannels5m); err != nil {
			return result, err
		}

		if err := db.conn.QueryRowContext(ctx, `
			SELECT COUNT(*), COUNT(DISTINCT user_id), COUNT(DISTINCT channel_id)
			FROM recent_events
			WHERE guild_id = ? AND content_fingerprint = ? AND created_at >= ?
		`, q.GuildID, q.ContentFingerprint, since10m).Scan(
			&result.ContentSeen10m,
			&result.ContentUsers10m,
			&result.ContentChannels10m,
		); err != nil {
			return result, err
		}
	}

	if q.DomainHash != "" {
		if err := db.conn.QueryRowContext(ctx, `
			SELECT COUNT(*), COUNT(DISTINCT user_id), COUNT(DISTINCT channel_id)
			FROM recent_events
			WHERE guild_id = ? AND domain_hash = ? AND created_at >= ?
		`, q.GuildID, q.DomainHash, since10m).Scan(
			&result.DomainSeen10m,
			&result.DomainUsers10m,
			&result.DomainChannels10m,
		); err != nil {
			return result, err
		}
	}

	return result, nil
}

func (db *DB) loadUserProfile(ctx context.Context, guildID, userID string) (UserProfile, error) {
	var p UserProfile
	err := db.conn.QueryRowContext(ctx, `
		SELECT guild_id, user_id, profile, trust_score, message_count, image_rate,
		       url_rate, mention_rate, cross_channel_rate, usual_channels_json,
		       usual_domains_json, updated_at
		FROM user_profiles
		WHERE guild_id = ? AND user_id = ?
	`, guildID, userID).Scan(
		&p.GuildID,
		&p.UserID,
		&p.Profile,
		&p.TrustScore,
		&p.MessageCount,
		&p.ImageRate,
		&p.URLRate,
		&p.MentionRate,
		&p.CrossChannelRate,
		&p.UsualChannelsJSON,
		&p.UsualDomainsJSON,
		&p.UpdatedAt,
	)
	return p, err
}
