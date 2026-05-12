package profile

import "testing"

func TestClassifyProfiles(t *testing.T) {
	cases := []struct {
		name  string
		stats Stats
		want  BehaviorProfile
	}{
		{name: "newcomer", stats: Stats{MessageCount: 5}, want: ProfileNewcomer},
		{name: "announcer", stats: Stats{MessageCount: 100, CrossChannelRate: 0.4}, want: ProfileAnnouncer},
		{name: "media", stats: Stats{MessageCount: 100, ImageRate: 0.5}, want: ProfileMediaCreator},
		{name: "url", stats: Stats{MessageCount: 100, URLRate: 0.5}, want: ProfileTechURL},
		{name: "regular", stats: Stats{MessageCount: 100}, want: ProfileRegular},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Classify(tc.stats); got != tc.want {
				t.Fatalf("Classify() = %s, want %s", got, tc.want)
			}
		})
	}
}
