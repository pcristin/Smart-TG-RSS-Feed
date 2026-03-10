package telegram

import "testing"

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
