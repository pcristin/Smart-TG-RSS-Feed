package rss

import (
	"encoding/xml"
	"fmt"
	"time"
)

type Item struct {
	Username    string
	TGMessageID int64
	TextHTML    string
	PublishedAt time.Time
}

type rssDoc struct {
	XMLName xml.Name    `xml:"rss"`
	Version string      `xml:"version,attr"`
	Channel rssChannel  `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	Items         []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate,omitempty"`
}

func Render(title string, items []Item) ([]byte, error) {
	if title == "" {
		title = "Telegram Aggregate"
	}

	rssItems := make([]rssItem, 0, len(items))
	lastBuild := ""
	for _, it := range items {
		link := fmt.Sprintf("https://t.me/%s/%d", it.Username, it.TGMessageID)
		guid := fmt.Sprintf("tg://channel/%s/message/%d", it.Username, it.TGMessageID)
		pub := ""
		if !it.PublishedAt.IsZero() {
			pub = it.PublishedAt.UTC().Format(time.RFC1123Z)
			if lastBuild == "" {
				lastBuild = pub
			}
		}
		rssItems = append(rssItems, rssItem{
			Title:       fmt.Sprintf("%s #%d", it.Username, it.TGMessageID),
			Link:        link,
			GUID:        guid,
			Description: it.TextHTML,
			PubDate:     pub,
		})
	}

	doc := rssDoc{
		Version: "2.0",
		Channel: rssChannel{
			Title:         title,
			Link:          "https://t.me",
			Description:   title,
			LastBuildDate: lastBuild,
			Items:         rssItems,
		},
	}

	payload, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), payload...), nil
}
