package telegram

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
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

func TestSentCodeDeliveryHint(t *testing.T) {
	sent := &tg.AuthSentCode{
		Type: &tg.AuthSentCodeTypeApp{Length: 5},
	}
	sent.SetTimeout(60)
	sent.SetNextType(&tg.AuthCodeTypeSMS{})

	got := sentCodeDeliveryHint(sent)
	if !strings.Contains(got, "Telegram app") {
		t.Fatalf("expected app delivery hint, got %q", got)
	}
	if !strings.Contains(got, "60s") {
		t.Fatalf("expected timeout hint, got %q", got)
	}
	if !strings.Contains(got, "SMS") {
		t.Fatalf("expected next-type hint, got %q", got)
	}
}

func TestRenderQRASCII(t *testing.T) {
	rendered, err := renderQRASCII("tg://login?token=AQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	if err != nil {
		t.Fatalf("render qr: %v", err)
	}
	if !strings.Contains(rendered, "\n") {
		t.Fatalf("expected multiline output, got %q", rendered)
	}
	if strings.Contains(rendered, "##") {
		t.Fatalf("expected ansi-rendered output, got legacy format %q", rendered)
	}

	if !strings.Contains(rendered, qrANSIBlackCell) {
		t.Fatalf("expected black ansi cell, got %q", rendered)
	}
	if !strings.Contains(rendered, qrANSIWhiteCell) {
		t.Fatalf("expected white ansi cell, got %q", rendered)
	}

	lines := strings.Split(rendered, "\n")
	if len(lines) < 4 {
		t.Fatalf("expected enough rows for quiet zone, got %d", len(lines))
	}
	for i := 0; i < 4; i++ {
		if strings.Contains(lines[i], qrANSIBlackCell) {
			t.Fatalf("expected top quiet-zone row %d to be white-only", i)
		}
	}

	plain := ansiEscapePattern.ReplaceAllString(rendered, "")
	plainLines := strings.Split(plain, "\n")
	if len(plainLines) == 0 {
		t.Fatal("expected non-empty output")
	}
	width := len(plainLines[0])
	height := len(plainLines)
	if width != 2*height {
		t.Fatalf("expected square-ish terminal ratio (2:1 chars), got width=%d height=%d", width, height)
	}
}

func TestQRLoginDisplayMessage(t *testing.T) {
	token := qrlogin.NewToken([]byte("demo-token"), 0)

	msg, err := qrLoginDisplayMessage(token)
	if err != nil {
		t.Fatalf("qr message: %v", err)
	}
	if !strings.Contains(msg, "tg://login?token=") {
		t.Fatalf("expected tg login URL, got %q", msg)
	}
	if !strings.Contains(msg, "Scan this QR in Telegram app:") {
		t.Fatalf("expected scan hint, got %q", msg)
	}
}

func TestHandleQRAuthError_NonPasswordError(t *testing.T) {
	original := errors.New("boom")
	err := handleQRAuthError(
		context.Background(),
		original,
		nil,
		func(context.Context, string) error { return nil },
		nil,
	)
	if err == nil {
		t.Fatal("expected wrapped error")
	}
	if !strings.Contains(err.Error(), "run qr auth flow") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleQRAuthError_PasswordNeeded_UsesPasswordFlow(t *testing.T) {
	var (
		requested int
		gotPass   string
		notes     []string
	)
	err := handleQRAuthError(
		context.Background(),
		tgerr.New(401, "SESSION_PASSWORD_NEEDED"),
		func() (string, error) {
			requested++
			return "secret-pass", nil
		},
		func(_ context.Context, password string) error {
			gotPass = password
			return nil
		},
		func(msg string) {
			notes = append(notes, msg)
		},
	)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if requested != 1 {
		t.Fatalf("expected single password prompt, got %d", requested)
	}
	if gotPass != "secret-pass" {
		t.Fatalf("unexpected password passed to login: %q", gotPass)
	}
	if len(notes) == 0 || !strings.Contains(notes[0], "2FA") {
		t.Fatalf("expected 2FA notify hint, got %#v", notes)
	}
}

func TestHandleQRAuthError_PasswordNeeded_NoCallback(t *testing.T) {
	err := handleQRAuthError(
		context.Background(),
		tgerr.New(401, "SESSION_PASSWORD_NEEDED"),
		nil,
		func(context.Context, string) error { return nil },
		nil,
	)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "password callback") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleQRAuthError_PasswordNeeded_EmptyPassword(t *testing.T) {
	err := handleQRAuthError(
		context.Background(),
		tgerr.New(401, "SESSION_PASSWORD_NEEDED"),
		func() (string, error) { return "   ", nil },
		func(context.Context, string) error { return nil },
		nil,
	)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "2FA password is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)
