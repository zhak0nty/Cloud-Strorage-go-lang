package postgres

import (
	"context"
	"errors"

	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/pkg/apierr"
	"gorm.io/gorm"
)

type folderRepo struct{ db *gorm.DB }

func NewFolderRepo(db *gorm.DB) domain.FolderRepository {
	return &folderRepo{db: db}
}

func (r *folderRepo) Create(ctx context.Context, f *domain.Folder) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *folderRepo) FindByID(ctx context.Context, id string) (*domain.Folder, error) {
	var f domain.Folder
	err := r.db.WithContext(ctx).Where("id = ? AND NOT is_deleted", id).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierr.ErrNotFound
	}
	return &f, err
}

func (r *folderRepo) ListByOwnerAndParent(ctx context.Context, ownerID string, parentID *string) ([]*domain.Folder, error) {
	var folders []*domain.Folder
	q := r.db.WithContext(ctx).Where("owner_id = ? AND NOT is_deleted", ownerID)
	if parentID == nil {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", *parentID)
	}
	err := q.Order("name ASC").Find(&folders).Error
	return folders, err
}

func (r *folderRepo) Update(ctx context.Context, f *domain.Folder) error {
	return r.db.WithContext(ctx).Save(f).Error
}

func (r *folderRepo) SoftDelete(ctx context.Context, id, ownerID string) error {
	res := r.db.WithContext(ctx).
		Model(&domain.Folder{}).
		Where("id = ? AND owner_id = ?", id, ownerID).
		Update("is_deleted", true)
	if res.RowsAffected == 0 {
		return apierr.ErrNotFound
	}
	return res.Error
}
