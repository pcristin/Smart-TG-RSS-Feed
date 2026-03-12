package telegram

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"
)

func TestNewMTProtoClient_RequiresSessionPath(t *testing.T) {
	_, err := NewMTProtoClient(MTProtoConfig{
		APIID:       1,
		APIHash:     "hash",
		SessionPath: "",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMTProtoClient_MapHistoryMessages(t *testing.T) {
	input := []tg.MessageClass{
		&tg.Message{
			ID:      7,
			Date:    1_700_000_000,
			Message: "hello",
		},
	}

	got := mapHistoryMessages(1001, input)
	if len(got) != 1 {
		t.Fatalf("expected 1 mapped message, got %d", len(got))
	}
	if got[0].ChannelID != 1001 || got[0].TGMessageID != 7 {
		t.Fatalf("unexpected ids: %+v", got[0])
	}
	if got[0].TextRaw != "hello" || got[0].TextHTML != "hello" {
		t.Fatalf("unexpected text mapping: %+v", got[0])
	}
	if got[0].Date != (time.Unix(1_700_000_000, 0).UTC()) {
		t.Fatalf("unexpected date mapping: %v", got[0].Date)
	}
}
