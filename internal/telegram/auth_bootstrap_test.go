package telegram

import (
	"bytes"
	"testing"
)

func TestSessionStore_SaveAndLoad(t *testing.T) {
	store := NewSessionStore(t.TempDir() + "/session.json")

	if err := store.Save([]byte("abc")); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !bytes.Equal(got, []byte("abc")) {
		t.Fatalf("unexpected data: %q", string(got))
	}
}
