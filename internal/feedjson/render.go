package feedjson

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"tg_rss_feed/internal/rss"
)

// Match tag-like fragments only when they start with an HTML-ish tag name.
var htmlTagPattern = regexp.MustCompile(`</?[A-Za-z][^>]*>`)

type payload struct {
	Items     []entry `json:"items"`
	NextSince int64   `json:"next_since"`
}

type entry struct {
	ID   string `json:"id"`
	CH   string `json:"ch"`
	TS   int64  `json:"ts"`
	URL  string `json:"url"`
	Text string `json:"text"`
}

func Render(items []rss.Item) ([]byte, error) {
	entries := make([]entry, 0, len(items))
	var nextSince int64
	for _, it := range items {
		username := canonicalUsername(it.Username)
		ts := int64(0)
		if !it.PublishedAt.IsZero() {
			ts = it.PublishedAt.UTC().Unix()
			if ts > nextSince {
				nextSince = ts
			}
		}
		entries = append(entries, entry{
			ID:   fmt.Sprintf("%s:%d", username, it.TGMessageID),
			CH:   username,
			TS:   ts,
			URL:  fmt.Sprintf("https://t.me/%s/%d", username, it.TGMessageID),
			Text: normalizeText(it.TextHTML),
		})
	}

	return json.Marshal(payload{
		Items:     entries,
		NextSince: nextSince,
	})
}

func normalizeText(textHTML string) string {
	withoutTags := htmlTagPattern.ReplaceAllString(textHTML, " ")
	decoded := html.UnescapeString(withoutTags)
	return strings.Join(strings.Fields(decoded), " ")
}

func canonicalUsername(raw string) string {
	username := strings.TrimSpace(raw)
	if username == "" {
		return ""
	}

	username = strings.TrimPrefix(username, "@")

	if parsed, err := url.Parse(username); err == nil && parsed.Host != "" {
		username = strings.Trim(parsed.Path, "/")
	}

	username = strings.TrimPrefix(username, "t.me/")
	username = strings.TrimPrefix(username, "telegram.me/")
	if idx := strings.Index(username, "/"); idx >= 0 {
		username = username[:idx]
	}
	if idx := strings.IndexAny(username, "?#"); idx >= 0 {
		username = username[:idx]
	}

	username = strings.TrimPrefix(username, "@")
	if username != "" {
		return username
	}
	return strings.TrimSpace(raw)
}
