package features

import (
	"math"

	"anomaly-sentinel/internal/store"
)

var FeatureNames = []string{
	"has_image",
	"has_file",
	"has_url",
	"has_invite",
	"has_everyone",
	"mention_count",
	"url_count",
	"text_length_log",
	"channel_novelty",
	"domain_novelty",
	"media_novelty",
	"hour_novelty",
	"unique_channels_5m",
	"same_content_channels_5m",
	"message_rate_deviation",
	"content_seen_10m",
	"content_users_10m",
	"content_channels_10m",
	"domain_seen_10m",
	"domain_users_10m",
	"domain_channels_10m",
	"member_age_inv",
	"guild_pressure",
	"trust_score",
}

type Features struct {
	HasImage      float32
	HasFile       float32
	HasURL        float32
	HasInvite     float32
	HasEveryone   float32
	MentionCount  float32
	URLCount      float32
	TextLengthLog float32

	ChannelNovelty float32
	DomainNovelty  float32
	MediaNovelty   float32
	HourNovelty    float32

	UniqueChannels5m      float32
	SameContentChannels5m float32
	MessageRateDeviation  float32

	ContentSeen10m     float32
	ContentUsers10m    float32
	ContentChannels10m float32

	DomainSeen10m     float32
	DomainUsers10m    float32
	DomainChannels10m float32

	MemberAgeInv  float32
	GuildPressure float32
	TrustScore    float32
}

func BuildFeatures(v MessageVector, p store.FeatureProfile, recent store.RecentContext) Features {
	return Features{
		HasImage:      boolFloat(v.HasImage),
		HasFile:       boolFloat(v.HasFile),
		HasURL:        boolFloat(v.HasURL),
		HasInvite:     boolFloat(v.HasInvite),
		HasEveryone:   boolFloat(v.HasEveryone),
		MentionCount:  clamp01(float32(v.MentionCount) / 10),
		URLCount:      clamp01(float32(v.URLCount) / 5),
		TextLengthLog: clamp01(float32(math.Log1p(float64(v.TextLength))) / float32(math.Log1p(2000))),

		ChannelNovelty: 1 - p.ChannelFrequency(v.ChannelID),
		DomainNovelty:  domainNovelty(v, p),
		MediaNovelty:   mediaNovelty(v, p),
		HourNovelty:    0.5,

		UniqueChannels5m:      clamp01(float32(recent.UniqueChannels5m) / 8),
		SameContentChannels5m: clamp01(float32(recent.SameContentChannels5m) / 6),
		MessageRateDeviation:  clamp01(float32(recent.UserMessages5m) / 20),

		ContentSeen10m:     clamp01(float32(recent.ContentSeen10m) / 20),
		ContentUsers10m:    clamp01(float32(recent.ContentUsers10m) / 6),
		ContentChannels10m: clamp01(float32(recent.ContentChannels10m) / 8),

		DomainSeen10m:     clamp01(float32(recent.DomainSeen10m) / 20),
		DomainUsers10m:    clamp01(float32(recent.DomainUsers10m) / 6),
		DomainChannels10m: clamp01(float32(recent.DomainChannels10m) / 8),

		MemberAgeInv:  0.5,
		GuildPressure: clamp01(float32(recent.SuspiciousEvents10m) / 30),
		TrustScore:    clamp01(float32(p.TrustScore)),
	}
}

func (f Features) Vector() []float32 {
	return []float32{
		f.HasImage,
		f.HasFile,
		f.HasURL,
		f.HasInvite,
		f.HasEveryone,
		f.MentionCount,
		f.URLCount,
		f.TextLengthLog,
		f.ChannelNovelty,
		f.DomainNovelty,
		f.MediaNovelty,
		f.HourNovelty,
		f.UniqueChannels5m,
		f.SameContentChannels5m,
		f.MessageRateDeviation,
		f.ContentSeen10m,
		f.ContentUsers10m,
		f.ContentChannels10m,
		f.DomainSeen10m,
		f.DomainUsers10m,
		f.DomainChannels10m,
		f.MemberAgeInv,
		f.GuildPressure,
		f.TrustScore,
	}
}

func (f Features) NamedValues() map[string]float32 {
	vector := f.Vector()
	result := make(map[string]float32, len(FeatureNames))
	for i, name := range FeatureNames {
		result[name] = vector[i]
	}
	return result
}

func boolFloat(value bool) float32 {
	if value {
		return 1
	}
	return 0
}

func clamp01(value float32) float32 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func domainNovelty(v MessageVector, p store.FeatureProfile) float32 {
	if v.DomainHash == 0 {
		return 0
	}
	return 1 - p.DomainFrequency(v.DomainHashString())
}

func mediaNovelty(v MessageVector, p store.FeatureProfile) float32 {
	if !v.HasImage && !v.HasFile {
		return 0
	}
	expected := p.ImageRate
	if !v.HasImage && v.HasFile {
		expected = 0.1
	}
	return clamp01(1 - float32(expected))
}
