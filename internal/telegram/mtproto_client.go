package telegram

import (
	"context"
	"errors"
	"fmt"
	"os"
)

type MTProtoConfig struct {
	APIID       int
	APIHash     string
	SessionPath string
}

type MTProtoClient struct {
	cfg MTProtoConfig
}

func NewMTProtoClient(cfg MTProtoConfig) (*MTProtoClient, error) {
	if cfg.APIID <= 0 {
		return nil, errors.New("APIID is required")
	}
	if cfg.APIHash == "" {
		return nil, errors.New("APIHash is required")
	}
	if cfg.SessionPath == "" {
		return nil, errors.New("SessionPath is required")
	}
	if _, err := os.Stat(cfg.SessionPath); err != nil {
		return nil, fmt.Errorf("session file check: %w", err)
	}

	return &MTProtoClient{cfg: cfg}, nil
}

func (c *MTProtoClient) FetchRecent(context.Context, string, int) ([]Message, error) {
	// Real MTProto fetching is implemented in a dedicated task.
	return nil, nil
}
