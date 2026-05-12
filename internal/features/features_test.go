package features

import (
	"testing"

	"anomaly-sentinel/internal/store"
)

func TestBuildFeaturesNormalizesRecentContext(t *testing.T) {
	vector := MessageVector{
		ChannelID:          "c2",
		HasURL:             true,
		URLCount:           2,
		TextLength:         100,
		DomainHash:         HashString("example.com"),
		ContentFingerprint: HashString("example.com"),
	}
	profile := store.FeatureProfile{
		TrustScore:      0.5,
		ImageRate:       0.2,
		UsualChannels:   map[string]int{"c1": 10},
		UsualDomains:    map[string]int{},
		TotalChannelHit: 10,
	}
	recent := store.RecentContext{
		UniqueChannels5m:      8,
		SameContentChannels5m: 6,
		ContentSeen10m:        20,
		ContentUsers10m:       6,
		ContentChannels10m:    8,
	}

	features := BuildFeatures(vector, profile, recent)
	if features.UniqueChannels5m != 1 || features.SameContentChannels5m != 1 {
		t.Fatalf("5m spread not capped: %#v", features)
	}
	if features.ChannelNovelty != 1 {
		t.Fatalf("ChannelNovelty = %v, want 1", features.ChannelNovelty)
	}
	if len(features.Vector()) != len(FeatureNames) {
		t.Fatalf("vector length = %d, want %d", len(features.Vector()), len(FeatureNames))
	}
}
