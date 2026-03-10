package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type SessionStore struct {
	path string
}

func NewSessionStore(path string) *SessionStore {
	return &SessionStore{path: path}
}

func (s *SessionStore) Save(data []byte) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}
	if err := os.WriteFile(s.path, data, 0o600); err != nil {
		return fmt.Errorf("write session file: %w", err)
	}
	return nil
}

func (s *SessionStore) Load() ([]byte, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read session file: %w", err)
	}
	return data, nil
}

type bootstrapBackend struct{}

func NewBootstrapAuthBackend() AuthBackend {
	return bootstrapBackend{}
}

func (bootstrapBackend) Login(context.Context, AuthCredentials) ([]byte, error) {
	return nil, fmt.Errorf("interactive mtproto auth backend is not wired yet")
}
