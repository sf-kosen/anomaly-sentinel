package discord

import (
	"context"
	"time"

	"anomaly-sentinel/internal/features"
	"anomaly-sentinel/internal/profile"
	"anomaly-sentinel/internal/store"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) onMessageCreate(s *discordgo.Session, msg *discordgo.MessageCreate) {
	if msg == nil || msg.Author == nil || msg.Author.Bot || msg.WebhookID != "" || msg.GuildID == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	settings, err := b.db.GetGuildSettings(ctx, msg.GuildID, b.cfg.DefaultMode)
	if err != nil {
		b.logger.Error("load guild settings", "error", err, "guild_id", msg.GuildID)
		return
	}

	vector := b.extractor.ExtractMessageVector(msg)
	unlockProfile := b.profileLocks.lock(vector.GuildID + ":" + vector.UserID)
	defer unlockProfile()

	userProfile, err := b.db.GetOrCreateUserProfile(ctx, msg.GuildID, msg.Author.ID, vector.CreatedAt)
	if err != nil {
		b.logger.Error("load user profile", "error", err, "guild_id", msg.GuildID, "user_id", msg.Author.ID)
		return
	}

	recent, err := b.db.BuildRecentContext(ctx, store.RecentQuery{
		GuildID:            vector.GuildID,
		UserID:             vector.UserID,
		ContentFingerprint: vector.ContentFingerprintString(),
		DomainHash:         vector.DomainHashString(),
		CreatedAt:          vector.CreatedAt,
	})
	if err != nil {
		b.logger.Error("build recent context", "error", err, "guild_id", msg.GuildID, "message_id", msg.ID)
		return
	}

	featureSet := features.BuildFeatures(vector, userProfile.ToFeatureProfile(), recent)

	if err := b.db.SaveRecentEvent(ctx, store.RecentEvent{
		GuildID:            vector.GuildID,
		UserID:             vector.UserID,
		ChannelID:          vector.ChannelID,
		MessageID:          vector.MessageID,
		ContentFingerprint: vector.ContentFingerprintString(),
		DomainHash:         vector.DomainHashString(),
		HasImage:           vector.HasImage,
		HasURL:             vector.HasURL,
		HasEveryone:        vector.HasEveryone,
		MentionCount:       vector.MentionCount,
		CreatedAt:          vector.CreatedAt,
	}); err != nil {
		b.logger.Error("save recent event", "error", err, "guild_id", msg.GuildID, "message_id", msg.ID)
	}

	updated := profile.UpdateUserProfile(userProfile, profile.ObservedMessage{
		ChannelID: vector.ChannelID,
		Domain:    vector.DomainHashString(),
		HasImage:  vector.HasImage,
		HasURL:    vector.HasURL,
		Mentions:  vector.MentionCount,
	})
	if err := b.db.UpdateUserProfile(ctx, updated); err != nil {
		b.logger.Error("update user profile", "error", err, "guild_id", msg.GuildID, "user_id", msg.Author.ID)
	}
	behavior := classifyBehavior(updated)

	b.logger.Info("message observed",
		"guild_id", vector.GuildID,
		"channel_id", vector.ChannelID,
		"message_id", vector.MessageID,
		"user_id", vector.UserID,
		"mode", settings.Mode,
		"profile", behavior,
		"has_image", vector.HasImage,
		"has_url", vector.HasURL,
		"has_text", vector.HasText,
		"content_fingerprint", vector.ContentFingerprintString(),
		"domain_hash", vector.DomainHashString(),
		"feature_count", len(featureSet.Vector()),
		"top_signal", topFeatureSignal(featureSet),
	)
}

func topFeatureSignal(f features.Features) string {
	values := f.NamedValues()
	bestName := "none"
	var bestValue float32
	for name, value := range values {
		if value > bestValue {
			bestName = name
			bestValue = value
		}
	}
	return bestName
}
