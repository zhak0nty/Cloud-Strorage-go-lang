package domain

import (
	"context"
	"time"
)

type Folder struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OwnerID   string    `gorm:"type:uuid;not null;index"`
	ParentID  *string   `gorm:"type:uuid;index"`
	Name      string    `gorm:"not null"`
	IsDeleted bool      `gorm:"default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Owner    *User     `gorm:"foreignKey:OwnerID"`
	Parent   *Folder   `gorm:"foreignKey:ParentID"`
	Children []*Folder `gorm:"foreignKey:ParentID"`
	Files    []*File   `gorm:"foreignKey:FolderID"`
}

type FolderRepository interface {
	Create(ctx context.Context, f *Folder) error
	FindByID(ctx context.Context, id string) (*Folder, error)
	ListByOwnerAndParent(ctx context.Context, ownerID string, parentID *string) ([]*Folder, error)
	Update(ctx context.Context, f *Folder) error
	SoftDelete(ctx context.Context, id, ownerID string) error
}
