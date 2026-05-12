package features

import "fmt"

type MessageVector struct {
	GuildID   string
	ChannelID string
	UserID    string
	MessageID string
	CreatedAt int64

	HasText     bool
	HasImage    bool
	HasFile     bool
	HasURL      bool
	HasInvite   bool
	HasMention  bool
	HasEveryone bool

	TextLength      int
	AttachmentCount int
	MentionCount    int
	URLCount        int

	TextSimHash           uint64
	AttachmentFingerprint uint64
	DomainHash            uint64
	ContentFingerprint    uint64

	HourBucket int
}

func (v MessageVector) ContentFingerprintString() string {
	if v.ContentFingerprint == 0 {
		return ""
	}
	return fmt.Sprintf("%016x", v.ContentFingerprint)
}

func (v MessageVector) DomainHashString() string {
	if v.DomainHash == 0 {
		return ""
	}
	return fmt.Sprintf("%016x", v.DomainHash)
}
