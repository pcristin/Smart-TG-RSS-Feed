package telegram

import (
	"context"
	"time"
)

type Message struct {
	ChannelID       int64
	TGMessageID     int64
	Date            time.Time
	EditDate        *time.Time
	AuthorSignature string
	TextRaw         string
	TextHTML        string
	LinkURL         string
	MediaType       string
	ContentHash     string
}

type Client interface {
	FetchRecent(ctx context.Context, username string, limit int) ([]Message, error)
}

// NopClient is a placeholder client used before real MTProto wiring.
type NopClient struct{}

func (NopClient) FetchRecent(context.Context, string, int) ([]Message, error) {
	return nil, nil
}
