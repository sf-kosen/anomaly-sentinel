package profile

import "anomaly-sentinel/internal/store"

type BehaviorProfile string

const (
	ProfileRegular      BehaviorProfile = "regular"
	ProfileMediaCreator BehaviorProfile = "media_creator"
	ProfileAnnouncer    BehaviorProfile = "announcer"
	ProfileTechURL      BehaviorProfile = "tech_url"
	ProfileNewcomer     BehaviorProfile = "newcomer"
)

type Stats struct {
	MessageCount      int
	ImageRate         float64
	URLRate           float64
	CrossChannelRate  float64
	UsualChannelCount int
}

type ObservedMessage struct {
	ChannelID string
	Domain    string
	HasImage  bool
	HasURL    bool
	Mentions  int
}

func Classify(stats Stats) BehaviorProfile {
	if stats.MessageCount < 20 {
		return ProfileNewcomer
	}
	if stats.CrossChannelRate >= 0.35 || stats.UsualChannelCount >= 6 {
		return ProfileAnnouncer
	}
	if stats.ImageRate >= 0.45 {
		return ProfileMediaCreator
	}
	if stats.URLRate >= 0.45 {
		return ProfileTechURL
	}
	return ProfileRegular
}

func UpdateUserProfile(p store.UserProfile, observed ObservedMessage) store.UserProfile {
	nextCount := p.MessageCount + 1
	p.ImageRate = rollingRate(p.ImageRate, p.MessageCount, boolValue(observed.HasImage))
	p.URLRate = rollingRate(p.URLRate, p.MessageCount, boolValue(observed.HasURL))
	p.MentionRate = rollingRate(p.MentionRate, p.MessageCount, float64(observed.Mentions))
	p.MessageCount = nextCount

	p.IncrementUsualChannel(observed.ChannelID)
	if observed.Domain != "" {
		p.IncrementUsualDomain(observed.Domain)
	}
	if p.UsualChannelCount() > 1 {
		p.CrossChannelRate = minFloat(1, float64(p.UsualChannelCount())/float64(maxInt(8, nextCount)))
	}
	p.Profile = string(Classify(Stats{
		MessageCount:      p.MessageCount,
		ImageRate:         p.ImageRate,
		URLRate:           p.URLRate,
		CrossChannelRate:  p.CrossChannelRate,
		UsualChannelCount: p.UsualChannelCount(),
	}))
	return p
}

func rollingRate(current float64, previousCount int, observed float64) float64 {
	if previousCount <= 0 {
		return observed
	}
	alpha := 0.08
	return current*(1-alpha) + observed*alpha
}

func boolValue(value bool) float64 {
	if value {
		return 1
	}
	return 0
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
