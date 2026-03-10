package repository

import (
	"database/sql"
	"time"
)

// Repo wraps DB persistence primitives used by the service.
type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

type Channel struct {
	ID          int64
	TGChannelID int64
	Username    string
	Title       string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Message struct {
	ID              int64
	ChannelID       int64
	ChannelName     string
	TGMessageID     int64
	TGDate          time.Time
	TGEditDate      *time.Time
	AuthorSignature string
	TextRaw         string
	TextHTML        string
	LinkURL         string
	MediaType       string
	ContentHash     string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type CacheState struct {
	LastRefreshAt *time.Time
	ETag          string
	LastModified  string
}
