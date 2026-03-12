package telegram

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestInteractiveAuth_UsesPromptsAndSavesSession(t *testing.T) {
	in := strings.NewReader("+15550001111\nsecret\n12345\n")
	out := &bytes.Buffer{}
	var saved []byte

	runner := InteractiveAuthRunner{
		Input:  in,
		Output: out,
		Backend: fakeAuthBackend{
			result:        []byte("session-bytes"),
			requestCode:   true,
			expectedCode:  "12345",
			expectedPhone: "+15550001111",
		},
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
	result        []byte
	err           error
	requestCode   bool
	expectedCode  string
	expectedPhone string
}

func (f fakeAuthBackend) Login(_ context.Context, creds AuthCredentials) ([]byte, error) {
	if f.expectedPhone != "" && creds.Phone != f.expectedPhone {
		return nil, errors.New("unexpected phone")
	}
	if f.requestCode {
		if creds.RequestCode == nil {
			return nil, errors.New("request code callback is nil")
		}
		code, err := creds.RequestCode()
		if err != nil {
			return nil, err
		}
		if f.expectedCode != "" && code != f.expectedCode {
			return nil, errors.New("unexpected code")
		}
	}
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestInteractiveAuth_PropagatesBackendError(t *testing.T) {
	runner := InteractiveAuthRunner{
		Input:   strings.NewReader("+15550001111\n\n"),
		Output:  &bytes.Buffer{},
		Backend: fakeAuthBackend{err: errors.New("bad code")},
		Save: func([]byte) error {
			return nil
		},
	}

	if err := runner.Run(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestInteractiveAuth_DoesNotPromptCodeBeforeBackendNeedsIt(t *testing.T) {
	out := &bytes.Buffer{}
	runner := InteractiveAuthRunner{
		Input:   strings.NewReader("+15550001111\nsecret\n"),
		Output:  out,
		Backend: fakeAuthBackend{err: errors.New("backend failed before code send")},
		Save: func([]byte) error {
			return nil
		},
	}

	if err := runner.Run(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(out.String(), "Code:") {
		t.Fatalf("unexpected code prompt before backend requested it: %q", out.String())
	}
}
