package domain

import (
	"context"
	"time"
)

type ResourceType string
type Permission string

const (
	ResourceFile   ResourceType = "file"
	ResourceFolder ResourceType = "folder"

	PermissionRead  Permission = "read"
	PermissionWrite Permission = "write"
)

type Share struct {
	ID           string       `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ResourceType ResourceType `gorm:"type:varchar(10);not null"`
	ResourceID   string       `gorm:"type:uuid;not null"`
	OwnerID      string       `gorm:"type:uuid;not null;index"`
	SharedWithID *string      `gorm:"type:uuid;index"`
	Token        string       `gorm:"uniqueIndex;not null"`
	Permission   Permission   `gorm:"type:varchar(10);default:'read'"`
	ExpiresAt    *time.Time
	CreatedAt    time.Time
}

type ShareRepository interface {
	Create(ctx context.Context, s *Share) error
	FindByToken(ctx context.Context, token string) (*Share, error)
	ListByOwner(ctx context.Context, ownerID string) ([]*Share, error)
	Delete(ctx context.Context, id, ownerID string) error
}
