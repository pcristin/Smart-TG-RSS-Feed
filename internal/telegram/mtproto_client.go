package telegram

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/session"
	tdtelegram "github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

type MTProtoConfig struct {
	APIID       int
	APIHash     string
	SessionPath string
}

type MTProtoClient struct {
	cfg       MTProtoConfig
	newClient func() *tdtelegram.Client
}

func NewMTProtoClient(cfg MTProtoConfig) (*MTProtoClient, error) {
	if cfg.APIID <= 0 {
		return nil, errors.New("APIID is required")
	}
	if cfg.APIHash == "" {
		return nil, errors.New("APIHash is required")
	}
	if cfg.SessionPath == "" {
		return nil, errors.New("SessionPath is required")
	}
	if _, err := os.Stat(cfg.SessionPath); err != nil {
		return nil, fmt.Errorf("session file check: %w", err)
	}

	client := &MTProtoClient{
		cfg: cfg,
		newClient: func() *tdtelegram.Client {
			return tdtelegram.NewClient(cfg.APIID, cfg.APIHash, tdtelegram.Options{
				SessionStorage: &session.FileStorage{Path: cfg.SessionPath},
			})
		},
	}
	if err := client.validateAuthorized(); err != nil {
		return nil, fmt.Errorf("validate session authorization: %w", err)
	}
	return client, nil
}

func (c *MTProtoClient) validateAuthorized() error {
	tdClient := c.newClient()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	return tdClient.Run(ctx, func(ctx context.Context) error {
		status, err := tdClient.Auth().Status(ctx)
		if err != nil {
			return fmt.Errorf("check auth status: %w", err)
		}
		if !status.Authorized {
			return errors.New("session is not authorized")
		}
		return nil
	})
}

func (c *MTProtoClient) FetchRecent(ctx context.Context, username string, limit int) ([]Message, error) {
	normalizedUsername := normalizeUsername(username)
	if normalizedUsername == "" {
		return nil, errors.New("username is required")
	}
	if limit <= 0 {
		limit = 100
	}

	newTDClient := c.newClient
	if newTDClient == nil {
		return nil, errors.New("mtproto client factory is not configured")
	}

	tdClient := newTDClient()
	var out []Message
	err := tdClient.Run(ctx, func(ctx context.Context) error {
		status, err := tdClient.Auth().Status(ctx)
		if err != nil {
			return fmt.Errorf("check auth status: %w", err)
		}
		if !status.Authorized {
			return errors.New("session is not authorized")
		}

		api := tdClient.API()
		resolved, err := api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{
			Username: normalizedUsername,
		})
		if err != nil {
			return fmt.Errorf("resolve username %q: %w", normalizedUsername, err)
		}

		peer, channelID, err := resolveChannelPeer(resolved)
		if err != nil {
			return fmt.Errorf("resolve channel peer %q: %w", normalizedUsername, err)
		}

		history, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:  peer,
			Limit: limit,
		})
		if err != nil {
			return fmt.Errorf("fetch history %q: %w", normalizedUsername, err)
		}

		modified, ok := history.AsModified()
		if !ok {
			return fmt.Errorf("unexpected messages history type: %T", history)
		}
		out = mapHistoryMessages(channelID, modified.GetMessages())
		return nil
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func normalizeUsername(input string) string {
	username := strings.TrimSpace(input)
	if username == "" {
		return ""
	}
	username = strings.TrimPrefix(username, "@")

	if u, err := url.Parse(username); err == nil && u.Host != "" {
		username = strings.Trim(u.Path, "/")
	}

	username = strings.TrimPrefix(username, "t.me/")
	username = strings.TrimPrefix(username, "telegram.me/")
	if idx := strings.Index(username, "/"); idx >= 0 {
		username = username[:idx]
	}
	if idx := strings.IndexAny(username, "?#"); idx >= 0 {
		username = username[:idx]
	}
	return strings.TrimPrefix(username, "@")
}

func resolveChannelPeer(resolved *tg.ContactsResolvedPeer) (*tg.InputPeerChannel, int64, error) {
	if resolved == nil || resolved.Peer == nil {
		return nil, 0, errors.New("empty resolve response")
	}

	peer, ok := resolved.Peer.(*tg.PeerChannel)
	if !ok {
		return nil, 0, fmt.Errorf("resolved peer is not a channel: %T", resolved.Peer)
	}

	for _, chat := range resolved.Chats {
		switch ch := chat.(type) {
		case *tg.Channel:
			if ch.ID != peer.ChannelID {
				continue
			}
			accessHash, ok := ch.GetAccessHash()
			if !ok {
				return nil, 0, fmt.Errorf("channel %d has no access hash", ch.ID)
			}
			return &tg.InputPeerChannel{
				ChannelID:  ch.ID,
				AccessHash: accessHash,
			}, ch.ID, nil
		case *tg.ChannelForbidden:
			if ch.ID != peer.ChannelID {
				continue
			}
			return &tg.InputPeerChannel{
				ChannelID:  ch.ID,
				AccessHash: ch.AccessHash,
			}, ch.ID, nil
		}
	}

	return nil, 0, fmt.Errorf("channel %d not found in chats", peer.ChannelID)
}

func mapHistoryMessages(channelID int64, input []tg.MessageClass) []Message {
	out := make([]Message, 0, len(input))
	for _, item := range input {
		msg, ok := item.(*tg.Message)
		if !ok {
			continue
		}

		var editDate *time.Time
		if unix, ok := msg.GetEditDate(); ok {
			ts := time.Unix(int64(unix), 0).UTC()
			editDate = &ts
		}

		postAuthor, _ := msg.GetPostAuthor()
		text := msg.GetMessage()
		mapped := Message{
			ChannelID:       channelID,
			TGMessageID:     int64(msg.GetID()),
			Date:            time.Unix(int64(msg.GetDate()), 0).UTC(),
			EditDate:        editDate,
			AuthorSignature: postAuthor,
			TextRaw:         text,
			TextHTML:        text,
			ContentHash:     messageContentHash(msg.GetID(), text),
		}
		out = append(out, mapped)
	}
	return out
}

func messageContentHash(messageID int, text string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strconv.Itoa(messageID)))
	_, _ = h.Write([]byte{'\n'})
	_, _ = h.Write([]byte(text))
	return strconv.FormatUint(h.Sum64(), 16)
}
