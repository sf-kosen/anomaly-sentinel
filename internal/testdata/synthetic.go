package testdata

import (
	"math/rand"

	"anomaly-sentinel/internal/features"
	"anomaly-sentinel/internal/model"
)

func SyntheticExamples() []model.Example {
	var examples []model.Example
	add := func(name string, label float32, count int, f features.Features) {
		for i := 0; i < count; i++ {
			examples = append(examples, model.Example{
				Name:     name,
				Label:    label,
				Features: f.Vector(),
			})
		}
	}

	add("通常会話", 0, 90, features.Features{
		TextLengthLog: 0.18,
		TrustScore:    0.72,
	})
	add("通常画像投稿", 0, 35, features.Features{
		HasImage:       1,
		TextLengthLog:  0.12,
		MediaNovelty:   0.25,
		ChannelNovelty: 0.12,
		TrustScore:     0.70,
	})
	add("正規告知", 0, 25, features.Features{
		HasURL:           1,
		URLCount:         0.2,
		TextLengthLog:    0.40,
		UniqueChannels5m: 0.20,
		DomainNovelty:    0.10,
		ChannelNovelty:   0.10,
		TrustScore:       0.85,
	})
	add("正規メディア横断投稿", 0, 15, features.Features{
		HasImage:              1,
		MediaNovelty:          0.12,
		UniqueChannels5m:      0.28,
		SameContentChannels5m: 0.18,
		ContentSeen10m:        0.15,
		ContentChannels10m:    0.20,
		ChannelNovelty:        0.16,
		TrustScore:            0.82,
	})
	add("新規メンバーのポートフォリオ投稿", 0, 18, features.Features{
		HasImage:      1,
		HasURL:        1,
		URLCount:      0.2,
		DomainNovelty: 0.65,
		MediaNovelty:  0.75,
		MemberAgeInv:  0.8,
		TrustScore:    0.5,
	})
	add("新規メンバーの複数URL自己紹介", 0, 12, features.Features{
		HasURL:        1,
		URLCount:      0.4,
		TextLengthLog: 0.36,
		DomainNovelty: 0.70,
		MemberAgeInv:  0.82,
		TrustScore:    0.5,
	})
	add("イベント中の正規同一リンク共有", 0, 18, features.Features{
		HasURL:            1,
		URLCount:          0.2,
		DomainNovelty:     0.25,
		DomainSeen10m:     0.55,
		DomainUsers10m:    0.42,
		DomainChannels10m: 0.38,
		GuildPressure:     0.18,
		TrustScore:        0.74,
	})
	add("一般ユーザー乗っ取り画像ばらまき", 1, 55, features.Features{
		HasImage:              1,
		ChannelNovelty:        0.78,
		MediaNovelty:          0.85,
		UniqueChannels5m:      0.82,
		SameContentChannels5m: 0.86,
		MessageRateDeviation:  0.80,
		ContentSeen10m:        0.75,
		ContentUsers10m:       0.55,
		ContentChannels10m:    0.70,
		GuildPressure:         0.45,
		TrustScore:            0.45,
	})
	add("告知担当乗っ取り", 1, 30, features.Features{
		HasURL:                1,
		URLCount:              0.4,
		DomainNovelty:         0.85,
		UniqueChannels5m:      0.70,
		SameContentChannels5m: 0.72,
		MessageRateDeviation:  0.68,
		DomainSeen10m:         0.65,
		DomainUsers10m:        0.45,
		DomainChannels10m:     0.72,
		GuildPressure:         0.42,
		TrustScore:            0.80,
	})
	add("URLレイド", 1, 50, features.Features{
		HasURL:            1,
		URLCount:          0.6,
		DomainNovelty:     0.90,
		DomainSeen10m:     0.90,
		DomainUsers10m:    0.88,
		DomainChannels10m: 0.82,
		GuildPressure:     0.70,
		TrustScore:        0.38,
	})
	add("everyoneメンションスパム", 1, 35, features.Features{
		HasURL:               1,
		HasEveryone:          1,
		MentionCount:         0.9,
		DomainNovelty:        0.75,
		MessageRateDeviation: 0.62,
		GuildPressure:        0.65,
		TrustScore:           0.30,
	})
	add("低速単一チャンネルスパム", 1, 20, features.Features{
		HasURL:               1,
		URLCount:             0.2,
		DomainNovelty:        0.72,
		MessageRateDeviation: 0.45,
		DomainSeen10m:        0.30,
		TrustScore:           0.25,
	})
	add("高信頼ユーザーの低速乗っ取り", 1, 16, features.Features{
		HasURL:               1,
		URLCount:             0.2,
		DomainNovelty:        0.85,
		MessageRateDeviation: 0.52,
		DomainSeen10m:        0.35,
		ChannelNovelty:       0.52,
		TrustScore:           0.78,
	})

	return examples
}

func PerturbedSyntheticExamples(copies int, jitter float32, seed int64) []model.Example {
	base := SyntheticExamples()
	return PerturbedExamples(base, copies, jitter, seed)
}

func PerturbedExamples(base []model.Example, copies int, jitter float32, seed int64) []model.Example {
	rng := rand.New(rand.NewSource(seed))
	result := make([]model.Example, 0, len(base)*copies)
	for _, example := range base {
		for i := 0; i < copies; i++ {
			features := make([]float32, len(example.Features))
			for j, value := range example.Features {
				noise := (rng.Float32()*2 - 1) * jitter
				features[j] = clamp01(value + noise)
			}
			result = append(result, model.Example{
				Name:     example.Name,
				Label:    example.Label,
				Features: features,
			})
		}
	}
	return result
}

func WithLabelNoise(examples []model.Example, probability float64, seed int64) []model.Example {
	rng := rand.New(rand.NewSource(seed))
	result := make([]model.Example, len(examples))
	for i, example := range examples {
		result[i] = example
		if rng.Float64() < probability {
			if result[i].Label >= 0.5 {
				result[i].Label = 0
			} else {
				result[i].Label = 1
			}
		}
	}
	return result
}

func AmbiguousExamples() []model.Example {
	var examples []model.Example
	add := func(name string, label float32, f features.Features) {
		examples = append(examples, model.Example{
			Name:     name,
			Label:    label,
			Features: f.Vector(),
		})
	}

	add("normal_new_member_many_links", 0, features.Features{
		HasURL:               1,
		URLCount:             0.65,
		TextLengthLog:        0.45,
		DomainNovelty:        0.82,
		ChannelNovelty:       0.62,
		MessageRateDeviation: 0.28,
		MemberAgeInv:         0.9,
		TrustScore:           0.5,
	})
	add("normal_event_link_wave", 0, features.Features{
		HasURL:            1,
		URLCount:          0.2,
		DomainNovelty:     0.35,
		DomainSeen10m:     0.70,
		DomainUsers10m:    0.62,
		DomainChannels10m: 0.48,
		GuildPressure:     0.25,
		TrustScore:        0.78,
	})
	add("normal_creator_crosspost", 0, features.Features{
		HasImage:              1,
		MediaNovelty:          0.22,
		UniqueChannels5m:      0.48,
		SameContentChannels5m: 0.38,
		ContentSeen10m:        0.35,
		ContentChannels10m:    0.42,
		TrustScore:            0.86,
	})
	add("spam_single_channel_slow", 1, features.Features{
		HasURL:               1,
		URLCount:             0.2,
		DomainNovelty:        0.82,
		ChannelNovelty:       0.35,
		MessageRateDeviation: 0.38,
		DomainSeen10m:        0.28,
		TrustScore:           0.45,
	})
	add("spam_compromised_trusted_user", 1, features.Features{
		HasURL:               1,
		URLCount:             0.2,
		DomainNovelty:        0.88,
		ChannelNovelty:       0.70,
		MessageRateDeviation: 0.56,
		DomainSeen10m:        0.40,
		TrustScore:           0.88,
	})
	add("spam_image_before_spread", 1, features.Features{
		HasImage:              1,
		ChannelNovelty:        0.72,
		MediaNovelty:          0.86,
		UniqueChannels5m:      0.48,
		SameContentChannels5m: 0.34,
		ContentSeen10m:        0.22,
		ContentChannels10m:    0.28,
		TrustScore:            0.52,
	})

	return examples
}

func NormalStressExamples() []model.Example {
	var examples []model.Example
	add := func(name string, count int, f features.Features) {
		for i := 0; i < count; i++ {
			examples = append(examples, model.Example{
				Name:     name,
				Label:    0,
				Features: f.Vector(),
			})
		}
	}

	add("normal_emergency_announcement_everyone", 20, features.Features{
		HasURL:               1,
		HasEveryone:          1,
		MentionCount:         0.55,
		TextLengthLog:        0.42,
		DomainNovelty:        0.28,
		ChannelNovelty:       0.10,
		MessageRateDeviation: 0.22,
		TrustScore:           0.92,
	})
	add("normal_new_member_portfolio_many_links", 25, features.Features{
		HasImage:       1,
		HasURL:         1,
		URLCount:       0.75,
		TextLengthLog:  0.50,
		DomainNovelty:  0.86,
		MediaNovelty:   0.80,
		ChannelNovelty: 0.42,
		MemberAgeInv:   0.92,
		TrustScore:     0.50,
	})
	add("normal_incident_resource_link_wave", 25, features.Features{
		HasURL:            1,
		URLCount:          0.3,
		DomainNovelty:     0.42,
		DomainSeen10m:     0.82,
		DomainUsers10m:    0.72,
		DomainChannels10m: 0.62,
		GuildPressure:     0.35,
		TrustScore:        0.82,
	})
	add("normal_live_event_crosspost", 20, features.Features{
		HasURL:                1,
		URLCount:              0.2,
		UniqueChannels5m:      0.62,
		SameContentChannels5m: 0.48,
		DomainSeen10m:         0.50,
		DomainChannels10m:     0.55,
		ChannelNovelty:        0.22,
		TrustScore:            0.88,
	})
	add("normal_creator_album_drop", 25, features.Features{
		HasImage:              1,
		MediaNovelty:          0.25,
		UniqueChannels5m:      0.55,
		SameContentChannels5m: 0.46,
		ContentSeen10m:        0.48,
		ContentChannels10m:    0.52,
		ChannelNovelty:        0.20,
		TrustScore:            0.86,
	})
	add("normal_tech_support_many_urls", 30, features.Features{
		HasURL:               1,
		URLCount:             0.90,
		TextLengthLog:        0.48,
		DomainNovelty:        0.62,
		MessageRateDeviation: 0.25,
		TrustScore:           0.72,
	})
	add("normal_moderator_cleanup_notice", 15, features.Features{
		HasURL:               1,
		HasEveryone:          1,
		MentionCount:         0.72,
		TextLengthLog:        0.36,
		DomainNovelty:        0.20,
		MessageRateDeviation: 0.30,
		GuildPressure:        0.55,
		TrustScore:           0.94,
	})
	add("normal_first_time_invite_question", 20, features.Features{
		HasURL:         1,
		HasInvite:      1,
		URLCount:       0.2,
		DomainNovelty:  0.72,
		ChannelNovelty: 0.48,
		MemberAgeInv:   0.82,
		TrustScore:     0.50,
	})

	return examples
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
