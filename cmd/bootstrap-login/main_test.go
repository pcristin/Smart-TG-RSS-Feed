package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestResolveLoginMethod_FlagOverridesPrompt(t *testing.T) {
	got, err := resolveLoginMethod("qr", strings.NewReader("1\n"), &bytes.Buffer{})
	if err != nil {
		t.Fatalf("resolve login method: %v", err)
	}
	if got != loginMethodQR {
		t.Fatalf("expected %q, got %q", loginMethodQR, got)
	}
}

func TestResolveLoginMethod_InteractiveChoice(t *testing.T) {
	out := &bytes.Buffer{}
	got, err := resolveLoginMethod("", strings.NewReader("2\n"), out)
	if err != nil {
		t.Fatalf("resolve login method: %v", err)
	}
	if got != loginMethodQR {
		t.Fatalf("expected %q, got %q", loginMethodQR, got)
	}
	if !strings.Contains(out.String(), "Choose login method") {
		t.Fatalf("expected prompt, got %q", out.String())
	}
}

func TestResolveLoginMethod_InvalidValue(t *testing.T) {
	_, err := resolveLoginMethod("bad", strings.NewReader(""), &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
}
