package features

import (
	"fmt"
	"hash/fnv"
	"mime"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var invitePattern = regexp.MustCompile(`(?i)(discord\.gg|discord(?:app)?\.com/invite)/[a-z0-9-]+`)

func ExtractURLs(input string) []string {
	return urlPattern.FindAllString(input, -1)
}

func ExtractDomains(urls []string) []string {
	domains := make([]string, 0, len(urls))
	seen := map[string]struct{}{}
	for _, raw := range urls {
		parsed, err := url.Parse(raw)
		if err != nil {
			continue
		}
		host := strings.ToLower(parsed.Hostname())
		host = strings.TrimPrefix(host, "www.")
		if host == "" {
			continue
		}
		if _, ok := seen[host]; ok {
			continue
		}
		seen[host] = struct{}{}
		domains = append(domains, host)
	}
	return domains
}

func DomainFingerprint(domains []string) uint64 {
	if len(domains) == 0 {
		return 0
	}
	unique := make([]string, 0, len(domains))
	seen := map[string]struct{}{}
	for _, domain := range domains {
		if domain == "" {
			continue
		}
		if _, ok := seen[domain]; ok {
			continue
		}
		seen[domain] = struct{}{}
		unique = append(unique, domain)
	}
	if len(unique) == 0 {
		return 0
	}
	sort.Strings(unique)
	return HashString(strings.Join(unique, "|"))
}

func HasDiscordInvite(input string) bool {
	return invitePattern.MatchString(input)
}

func AttachmentFingerprint(attachments []*discordgo.MessageAttachment) (uint64, bool, bool) {
	if len(attachments) == 0 {
		return 0, false, false
	}

	parts := make([]string, 0, len(attachments))
	hasImage := false
	hasFile := false
	for _, attachment := range attachments {
		if attachment == nil {
			continue
		}
		contentType := strings.ToLower(attachment.ContentType)
		if contentType == "" {
			contentType = mime.TypeByExtension(strings.ToLower(extension(attachment.Filename)))
		}
		if strings.HasPrefix(contentType, "image/") {
			hasImage = true
		} else {
			hasFile = true
		}
		parts = append(parts, fmt.Sprintf("%s:%s:%d:%d:%d",
			strings.ToLower(attachment.Filename),
			contentType,
			attachment.Size,
			attachment.Width,
			attachment.Height,
		))
	}

	if len(parts) == 0 {
		return 0, hasImage, hasFile
	}
	return HashString(strings.Join(parts, "|")), hasImage, hasFile
}

func HashString(input string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(input))
	return h.Sum64()
}

func extension(filename string) string {
	index := strings.LastIndex(filename, ".")
	if index < 0 {
		return ""
	}
	return filename[index:]
}
