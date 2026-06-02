package domain

import (
	"context"
	"io"
	"time"
)

type StorageObject struct {
	Key      string
	Size     int64
	MimeType string
}

type Storage interface {
	Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	PresignedDownloadURL(ctx context.Context, key string, expires time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
	Stat(ctx context.Context, key string) (*StorageObject, error)
}
