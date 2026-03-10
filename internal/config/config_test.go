package config

import "testing"

func TestLoadConfig_RequiresTelegramCreds(t *testing.T) {
	t.Setenv("TG_API_ID", "")
	t.Setenv("TG_API_HASH", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadConfig_SessionPathDefaultAndOverride(t *testing.T) {
	t.Setenv("TG_API_ID", "1")
	t.Setenv("TG_API_HASH", "hash")
	t.Setenv("TG_SESSION_PATH", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config with default session path: %v", err)
	}
	if cfg.SessionPath != "/data/session.json" {
		t.Fatalf("unexpected default session path: %q", cfg.SessionPath)
	}

	t.Setenv("TG_SESSION_PATH", "/tmp/s.json")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load config with overridden session path: %v", err)
	}
	if cfg.SessionPath != "/tmp/s.json" {
		t.Fatalf("unexpected overridden session path: %q", cfg.SessionPath)
	}
}
