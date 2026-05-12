package store

import (
	"encoding/json"
	"fmt"
	"time"
)

type GuildSettings struct {
	GuildID                    string
	Mode                       string
	ModLogChannelID            string
	QuarantineChannelID        string
	RestrictedAttachmentRoleID string
	RestrictedLinkRoleID       string
	TimeoutEnabled             bool
	CreatedAt                  int64
	UpdatedAt                  int64
}

type UserProfile struct {
	GuildID           string
	UserID            string
	Profile           string
	TrustScore        float64
	MessageCount      int
	ImageRate         float64
	URLRate           float64
	MentionRate       float64
	CrossChannelRate  float64
	UsualChannelsJSON string
	UsualDomainsJSON  string
	UpdatedAt         int64
}

type FeatureProfile struct {
	TrustScore      float64
	ImageRate       float64
	UsualChannels   map[string]int
	UsualDomains    map[string]int
	TotalChannelHit int
	TotalDomainHit  int
}

type RecentEvent struct {
	GuildID            string
	UserID             string
	ChannelID          string
	MessageID          string
	ContentFingerprint string
	DomainHash         string
	HasImage           bool
	HasURL             bool
	HasEveryone        bool
	MentionCount       int
	CreatedAt          int64
}

type RecentQuery struct {
	GuildID            string
	UserID             string
	ContentFingerprint string
	DomainHash         string
	CreatedAt          int64
}

type RecentContext struct {
	UniqueChannels5m      int
	SameContentChannels5m int
	UserMessages5m        int
	ContentSeen10m        int
	ContentUsers10m       int
	ContentChannels10m    int
	DomainSeen10m         int
	DomainUsers10m        int
	DomainChannels10m     int
	SuspiciousEvents10m   int
}

func NewUserProfile(guildID, userID string, now int64) UserProfile {
	return UserProfile{
		GuildID:           guildID,
		UserID:            userID,
		Profile:           "newcomer",
		TrustScore:        0.5,
		UsualChannelsJSON: "{}",
		UsualDomainsJSON:  "{}",
		UpdatedAt:         now,
	}
}

func (p UserProfile) ToFeatureProfile() FeatureProfile {
	channels := decodeCounts(p.UsualChannelsJSON)
	domains := decodeCounts(p.UsualDomainsJSON)
	return FeatureProfile{
		TrustScore:      p.TrustScore,
		ImageRate:       p.ImageRate,
		UsualChannels:   channels,
		UsualDomains:    domains,
		TotalChannelHit: sumCounts(channels),
		TotalDomainHit:  sumCounts(domains),
	}
}

func (p *UserProfile) IncrementUsualChannel(channelID string) {
	counts := decodeCounts(p.UsualChannelsJSON)
	counts[channelID]++
	p.UsualChannelsJSON = encodeCounts(pruneCounts(counts, 12))
	p.UpdatedAt = time.Now().Unix()
}

func (p *UserProfile) IncrementUsualDomain(domain string) {
	counts := decodeCounts(p.UsualDomainsJSON)
	counts[domain]++
	p.UsualDomainsJSON = encodeCounts(pruneCounts(counts, 20))
	p.UpdatedAt = time.Now().Unix()
}

func (p UserProfile) UsualChannelCount() int {
	return len(decodeCounts(p.UsualChannelsJSON))
}

func (p FeatureProfile) ChannelFrequency(channelID string) float32 {
	if p.TotalChannelHit == 0 {
		return 0
	}
	return float32(p.UsualChannels[channelID]) / float32(p.TotalChannelHit)
}

func (p FeatureProfile) DomainFrequency(domainHash string) float32 {
	if p.TotalDomainHit == 0 {
		return 0
	}
	return float32(p.UsualDomains[domainHash]) / float32(p.TotalDomainHit)
}

func decodeCounts(raw string) map[string]int {
	if raw == "" {
		return map[string]int{}
	}
	var counts map[string]int
	if err := json.Unmarshal([]byte(raw), &counts); err != nil {
		return map[string]int{}
	}
	return counts
}

func encodeCounts(counts map[string]int) string {
	data, err := json.Marshal(counts)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func sumCounts(counts map[string]int) int {
	total := 0
	for _, count := range counts {
		total += count
	}
	return total
}

func pruneCounts(counts map[string]int, k int) map[string]int {
	for len(counts) > k {
		var minKey string
		minCount := int(^uint(0) >> 1)
		for key, count := range counts {
			if count < minCount || minKey == "" {
				minKey = key
				minCount = count
			}
		}
		delete(counts, minKey)
	}
	return counts
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func scanBoolInt(value int) bool {
	return value != 0
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func requireFingerprint(value string) any {
	if value == "" {
		return nil
	}
	return fmt.Sprintf("%s", value)
}
