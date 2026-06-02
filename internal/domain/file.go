package domain

import (
	"context"
	"time"
)

type File struct {
	ID         string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OwnerID    string    `gorm:"type:uuid;not null;index"`
	FolderID   *string   `gorm:"type:uuid;index"`
	Name       string    `gorm:"not null"`
	SizeBytes  int64     `gorm:"not null;default:0"`
	MimeType   string    `gorm:"not null;default:'application/octet-stream'"`
	StorageKey string    `gorm:"not null"` // object key in MinIO
	IsDeleted  bool      `gorm:"default:false"`
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Owner  *User   `gorm:"foreignKey:OwnerID"`
	Folder *Folder `gorm:"foreignKey:FolderID"`
}

type FileRepository interface {
	Create(ctx context.Context, f *File) error
	FindByID(ctx context.Context, id string) (*File, error)
	ListByOwnerAndFolder(ctx context.Context, ownerID string, folderID *string) ([]*File, error)
	Update(ctx context.Context, f *File) error
	SoftDelete(ctx context.Context, id, ownerID string) error
	Search(ctx context.Context, ownerID, query string) ([]*File, error)
}
