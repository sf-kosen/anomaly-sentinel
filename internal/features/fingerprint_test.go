package features

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestAttachmentFingerprintUsesMetadata(t *testing.T) {
	fp, hasImage, hasFile := AttachmentFingerprint([]*discordgo.MessageAttachment{{
		Filename:    "Spam.PNG",
		ContentType: "image/png",
		Size:        381204,
		Width:       1200,
		Height:      675,
	}})
	if fp == 0 {
		t.Fatal("fingerprint should not be zero")
	}
	if !hasImage || hasFile {
		t.Fatalf("hasImage=%v hasFile=%v, want true false", hasImage, hasFile)
	}
}
