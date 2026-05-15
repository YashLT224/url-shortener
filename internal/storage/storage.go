package storage

import "time"

type URL struct {
	ID          int64
	ShortCode   string
	OriginalURL string
	ClickCount  int
	CreatedAt   time.Time
}

type Storage interface {
	CreateShortURL(originalURL, shortCode string) (int64, error)
	GetByCode(shortCode string) (URL, error)
	IncrementClick(shortCode string) error
	GetStats(shortCode string) (URL, error)
}
