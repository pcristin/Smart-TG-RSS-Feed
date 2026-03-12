package telegram

import (
	"context"
	"fmt"
	"hash/fnv"
	"time"

	"tg_rss_feed/internal/repository"
)

type Repo interface {
	UpsertChannel(ctx context.Context, c repository.Channel) (int64, error)
	UpsertMessage(ctx context.Context, m repository.Message) error
}

type SyncService struct {
	client Client
	repo   Repo
	limit  int
}

func NewSyncService(client Client, repo Repo) *SyncService {
	return &SyncService{client: client, repo: repo, limit: 100}
}

func (s *SyncService) Sync(ctx context.Context, channels []string) error {
	for _, rawUsername := range channels {
		username := normalizeUsername(rawUsername)
		if username == "" {
			username = rawUsername
		}
		if username == "" {
			continue
		}

		msgs, err := s.client.FetchRecent(ctx, rawUsername, s.limit)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", rawUsername, err)
		}

		tgChannelID := hashedChannelID(username)
		if len(msgs) > 0 && msgs[0].ChannelID != 0 {
			tgChannelID = msgs[0].ChannelID
		}

		channelID, err := s.repo.UpsertChannel(ctx, repository.Channel{
			TGChannelID: tgChannelID,
			Username:    username,
			Title:       username,
		})
		if err != nil {
			return fmt.Errorf("upsert channel %s: %w", rawUsername, err)
		}

		for _, msg := range msgs {
			now := time.Now().UTC()
			contentHash := msg.ContentHash
			if contentHash == "" {
				contentHash = fmt.Sprintf("%d-%s", msg.TGMessageID, msg.TextRaw)
			}
			if err := s.repo.UpsertMessage(ctx, repository.Message{
				ChannelID:       channelID,
				ChannelName:     username,
				TGMessageID:     msg.TGMessageID,
				TGDate:          msg.Date,
				TGEditDate:      msg.EditDate,
				AuthorSignature: msg.AuthorSignature,
				TextRaw:         msg.TextRaw,
				TextHTML:        msg.TextHTML,
				LinkURL:         msg.LinkURL,
				MediaType:       msg.MediaType,
				ContentHash:     contentHash,
				CreatedAt:       now,
				UpdatedAt:       now,
			}); err != nil {
				return fmt.Errorf("upsert message %s/%d: %w", rawUsername, msg.TGMessageID, err)
			}
		}
	}

	return nil
}

func hashedChannelID(username string) int64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(username))
	return int64(h.Sum32())
}
