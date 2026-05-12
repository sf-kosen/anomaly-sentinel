package discord

import (
	"context"
	"errors"
	"log/slog"

	"anomaly-sentinel/internal/config"
	"anomaly-sentinel/internal/features"
	"anomaly-sentinel/internal/profile"
	"anomaly-sentinel/internal/store"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	cfg       config.Config
	db        *store.DB
	session   *discordgo.Session
	extractor *features.Extractor
	logger    *slog.Logger
}

func NewBot(cfg config.Config, db *store.DB, logger *slog.Logger) (*Bot, error) {
	if cfg.DiscordToken == "" {
		return nil, errors.New("DISCORD_TOKEN is required")
	}

	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, err
	}

	session.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsMessageContent |
		discordgo.IntentsGuildMembers

	bot := &Bot{
		cfg:       cfg,
		db:        db,
		session:   session,
		extractor: features.NewExtractor(),
		logger:    logger,
	}

	session.AddHandler(bot.onMessageCreate)

	return bot, nil
}

func (b *Bot) Run(ctx context.Context) error {
	if err := b.session.Open(); err != nil {
		return err
	}
	defer b.session.Close()

	b.logger.Info("sentinel bot started")
	<-ctx.Done()
	b.logger.Info("sentinel bot stopping")
	return nil
}

func classifyBehavior(p store.UserProfile) profile.BehaviorProfile {
	return profile.Classify(profile.Stats{
		MessageCount:      p.MessageCount,
		ImageRate:         p.ImageRate,
		URLRate:           p.URLRate,
		CrossChannelRate:  p.CrossChannelRate,
		UsualChannelCount: p.UsualChannelCount(),
	})
}
