package domain

import (
	"context"
	"time"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	ID                string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Email             string    `gorm:"uniqueIndex;not null"`
	PasswordHash      string    `gorm:"not null"`
	DisplayName       string    `gorm:"not null"`
	Role              Role      `gorm:"type:varchar(20);default:'user'"`
	StorageQuotaBytes int64     `gorm:"not null;default:5368709120"`
	StorageUsedBytes  int64     `gorm:"not null;default:0"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, u *User) error
	IncrementStorageUsed(ctx context.Context, userID string, delta int64) error
}
