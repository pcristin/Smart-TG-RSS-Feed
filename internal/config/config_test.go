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
