package model

import (
	"sort"

	"anomaly-sentinel/internal/features"
)

type Contribution struct {
	Name  string
	Value float32
	Text  string
}

func Explain(m TinyModel, x []float32, topN int) []Contribution {
	limit := minInt(len(x), len(m.Weights))
	items := make([]Contribution, 0, limit)
	for i := 0; i < limit; i++ {
		name := featureName(i)
		items = append(items, Contribution{
			Name:  name,
			Value: m.Weights[i] * x[i],
			Text:  humanReason(name),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return abs(items[i].Value) > abs(items[j].Value)
	})
	if topN > len(items) {
		topN = len(items)
	}
	return items[:topN]
}

func featureName(index int) string {
	if index >= 0 && index < len(features.FeatureNames) {
		return features.FeatureNames[index]
	}
	return "unknown"
}

func humanReason(name string) string {
	switch name {
	case "content_channels_10m":
		return "同じ素材が複数チャンネルに広がっています"
	case "content_users_10m":
		return "同じ素材が複数ユーザーから投稿されています"
	case "same_content_channels_5m":
		return "同じ内容を短時間に複数チャンネルへ投稿しています"
	case "domain_users_10m":
		return "同じドメインが複数ユーザーから投稿されています"
	case "domain_channels_10m":
		return "同じドメインが複数チャンネルに広がっています"
	case "has_everyone":
		return "everyone/here メンションを含みます"
	case "mention_count":
		return "メンション数が多い投稿です"
	case "domain_novelty":
		return "このユーザーにとって珍しいドメインです"
	case "channel_novelty":
		return "このユーザーにとって珍しいチャンネルです"
	case "unique_channels_5m":
		return "短時間に複数チャンネルへ投稿しています"
	case "trust_score":
		return "信頼スコアが判定を下げる方向に効いています"
	default:
		return name
	}
}

func abs(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}
