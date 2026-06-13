package features

import "testing"

func TestNormalizeTextRedactsURLsAndMentions(t *testing.T) {
	got := NormalizeText("HELLO   https://Example.com/a <@123>!!!!!")
	want := "hello <url> <mention>!!"
	if got != want {
		t.Fatalf("NormalizeText() = %q, want %q", got, want)
	}
}

func TestExtractDomains(t *testing.T) {
	got := ExtractDomains([]string{"https://www.Example.com/a", "https://example.com/b", "https://sub.example.net"})
	if len(got) != 2 {
		t.Fatalf("len(domains) = %d, want 2: %#v", len(got), got)
	}
	if got[0] != "example.com" || got[1] != "sub.example.net" {
		t.Fatalf("domains = %#v", got)
	}
}

func TestDomainFingerprintIsOrderIndependent(t *testing.T) {
	first := DomainFingerprint(ExtractDomains([]string{"https://b.example/a", "https://a.example/b"}))
	second := DomainFingerprint(ExtractDomains([]string{"https://a.example/b", "https://b.example/a"}))
	if first == 0 || second == 0 {
		t.Fatal("domain fingerprint should not be zero")
	}
	if first != second {
		t.Fatalf("DomainFingerprint differs by order: %x != %x", first, second)
	}
}

func TestSimHashStable(t *testing.T) {
	first := SimHash(NormalizeText("hello world https://example.com"))
	second := SimHash(NormalizeText("HELLO  world https://x.test"))
	if first == 0 || second == 0 {
		t.Fatal("simhash should not be zero for non-empty text")
	}
	if first != second {
		t.Fatalf("normalized simhash differs: %x != %x", first, second)
	}
}
