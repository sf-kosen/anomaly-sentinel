package features

import (
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type Extractor struct{}

func NewExtractor() *Extractor {
	return &Extractor{}
}

func (e *Extractor) ExtractMessageVector(msg *discordgo.MessageCreate) MessageVector {
	content := msg.Content
	normalized := NormalizeText(content)
	urls := ExtractURLs(content)
	domains := ExtractDomains(urls)

	attachmentFP, hasImage, hasFile := AttachmentFingerprint(msg.Attachments)
	domainHash := uint64(0)
	if len(domains) > 0 {
		domainHash = HashString(domains[0])
	}

	textHash := uint64(0)
	if normalized != "" {
		textHash = SimHash(normalized)
	}

	contentFP := textHash
	if attachmentFP != 0 {
		contentFP = attachmentFP
	} else if domainHash != 0 {
		contentFP = domainHash
	}

	createdAt := time.Now()
	if !msg.Timestamp.IsZero() {
		createdAt = msg.Timestamp
	}

	mentionCount := len(msg.Mentions) + len(msg.MentionRoles) + len(msg.MentionChannels)
	if msg.MentionEveryone {
		mentionCount++
	}

	return MessageVector{
		GuildID:               msg.GuildID,
		ChannelID:             msg.ChannelID,
		UserID:                msg.Author.ID,
		MessageID:             msg.ID,
		CreatedAt:             createdAt.Unix(),
		HasText:               strings.TrimSpace(content) != "",
		HasImage:              hasImage,
		HasFile:               hasFile,
		HasURL:                len(urls) > 0,
		HasInvite:             HasDiscordInvite(content),
		HasMention:            mentionCount > 0,
		HasEveryone:           msg.MentionEveryone,
		TextLength:            len([]rune(content)),
		AttachmentCount:       len(msg.Attachments),
		MentionCount:          mentionCount,
		URLCount:              len(urls),
		TextSimHash:           textHash,
		AttachmentFingerprint: attachmentFP,
		DomainHash:            domainHash,
		ContentFingerprint:    contentFP,
		HourBucket:            createdAt.Hour(),
	}
}
