package telegram

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestInteractiveAuth_UsesPromptsAndSavesSession(t *testing.T) {
	in := strings.NewReader("+15550001111\n12345\nsecret\n")
	out := &bytes.Buffer{}
	var saved []byte

	runner := InteractiveAuthRunner{
		Input:  in,
		Output: out,
		Backend: fakeAuthBackend{result: []byte("session-bytes")},
		Save: func(data []byte) error {
			saved = append([]byte(nil), data...)
			return nil
		},
	}

	if err := runner.Run(context.Background()); err != nil {
		t.Fatalf("run interactive auth: %v", err)
	}
	if string(saved) != "session-bytes" {
		t.Fatalf("unexpected saved data: %q", string(saved))
	}
	text := out.String()
	if !strings.Contains(text, "Phone number") || !strings.Contains(text, "Code") {
		t.Fatalf("missing prompts in output: %s", text)
	}
}

type fakeAuthBackend struct {
	result []byte
	err    error
}

func (f fakeAuthBackend) Login(context.Context, AuthCredentials) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestInteractiveAuth_PropagatesBackendError(t *testing.T) {
	runner := InteractiveAuthRunner{
		Input:  strings.NewReader("+15550001111\n12345\n\n"),
		Output: &bytes.Buffer{},
		Backend: fakeAuthBackend{err: errors.New("bad code")},
		Save: func([]byte) error {
			return nil
		},
	}

	if err := runner.Run(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}
