package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config carries runtime settings loaded from environment variables.
type Config struct {
	APIID          int
	APIHash        string
	SessionPath    string
	Addr           string
	DBPath         string
	TTL            time.Duration
	RefreshTimeout time.Duration
	FeedTitle      string
	Channels       []string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:           envOrDefault("HTTP_ADDR", ":8080"),
		DBPath:         envOrDefault("DB_PATH", "/data/feed.db"),
		SessionPath:    envOrDefault("TG_SESSION_PATH", "/data/session.json"),
		TTL:            durationOrDefault("REFRESH_TTL", 3*time.Hour),
		RefreshTimeout: durationOrDefault("REFRESH_TIMEOUT", 45*time.Second),
		FeedTitle:      envOrDefault("FEED_TITLE", "Telegram Aggregate"),
		Channels:       splitCSV(os.Getenv("CHANNELS")),
	}

	apiIDRaw := os.Getenv("TG_API_ID")
	if apiIDRaw == "" {
		return Config{}, errors.New("TG_API_ID is required")
	}
	apiID, err := strconv.Atoi(apiIDRaw)
	if err != nil {
		return Config{}, fmt.Errorf("invalid TG_API_ID: %w", err)
	}
	cfg.APIID = apiID

	cfg.APIHash = os.Getenv("TG_API_HASH")
	if cfg.APIHash == "" {
		return Config{}, errors.New("TG_API_HASH is required")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationOrDefault(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func splitCSV(v string) []string {
	if v == "" {
		return nil
	}
	out := make([]string, 0, 8)
	part := ""
	for _, ch := range v {
		if ch == ',' {
			if part != "" {
				out = append(out, part)
			}
			part = ""
			continue
		}
		if ch == ' ' || ch == '\t' || ch == '\n' {
			continue
		}
		part += string(ch)
	}
	if part != "" {
		out = append(out, part)
	}
	return out
}
