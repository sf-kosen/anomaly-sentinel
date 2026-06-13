package store

import (
	"context"
	"testing"
)

func TestCleanupRecentEventsDeletesOnlyExpiredRows(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	oldEvent := RecentEvent{
		GuildID:            "g1",
		UserID:             "u1",
		ChannelID:          "c1",
		MessageID:          "m1",
		ContentFingerprint: "old",
		CreatedAt:          100,
	}
	freshEvent := RecentEvent{
		GuildID:            "g1",
		UserID:             "u1",
		ChannelID:          "c1",
		MessageID:          "m2",
		ContentFingerprint: "fresh",
		CreatedAt:          200,
	}
	if err := db.SaveRecentEvent(ctx, oldEvent); err != nil {
		t.Fatalf("SaveRecentEvent(old) error = %v", err)
	}
	if err := db.SaveRecentEvent(ctx, freshEvent); err != nil {
		t.Fatalf("SaveRecentEvent(fresh) error = %v", err)
	}

	deleted, err := db.CleanupRecentEvents(ctx, 150)
	if err != nil {
		t.Fatalf("CleanupRecentEvents() error = %v", err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, want 1", deleted)
	}

	recent, err := db.BuildRecentContext(ctx, RecentQuery{
		GuildID:            "g1",
		UserID:             "u1",
		ContentFingerprint: "fresh",
		CreatedAt:          250,
	})
	if err != nil {
		t.Fatalf("BuildRecentContext() error = %v", err)
	}
	if recent.UserMessages5m != 1 || recent.ContentSeen10m != 1 {
		t.Fatalf("recent context = %#v, want one fresh event", recent)
	}
}
