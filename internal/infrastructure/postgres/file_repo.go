package postgres

import (
	"context"
	"errors"

	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/pkg/apierr"
	"gorm.io/gorm"
)

type fileRepo struct{ db *gorm.DB }

func NewFileRepo(db *gorm.DB) domain.FileRepository {
	return &fileRepo{db: db}
}

func (r *fileRepo) Create(ctx context.Context, f *domain.File) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *fileRepo) FindByID(ctx context.Context, id string) (*domain.File, error) {
	var f domain.File
	err := r.db.WithContext(ctx).Where("id = ? AND NOT is_deleted", id).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierr.ErrNotFound
	}
	return &f, err
}

func (r *fileRepo) ListByOwnerAndFolder(ctx context.Context, ownerID string, folderID *string) ([]*domain.File, error) {
	var files []*domain.File
	q := r.db.WithContext(ctx).Where("owner_id = ? AND NOT is_deleted", ownerID)
	if folderID == nil {
		q = q.Where("folder_id IS NULL")
	} else {
		q = q.Where("folder_id = ?", *folderID)
	}
	err := q.Order("name ASC").Find(&files).Error
	return files, err
}

func (r *fileRepo) Update(ctx context.Context, f *domain.File) error {
	return r.db.WithContext(ctx).Save(f).Error
}

func (r *fileRepo) SoftDelete(ctx context.Context, id, ownerID string) error {
	res := r.db.WithContext(ctx).
		Model(&domain.File{}).
		Where("id = ? AND owner_id = ?", id, ownerID).
		Update("is_deleted", true)
	if res.RowsAffected == 0 {
		return apierr.ErrNotFound
	}
	return res.Error
}

func (r *fileRepo) Search(ctx context.Context, ownerID, query string) ([]*domain.File, error) {
	var files []*domain.File
	err := r.db.WithContext(ctx).
		Where("owner_id = ? AND NOT is_deleted AND name ILIKE ?", ownerID, "%"+query+"%").
		Order("name ASC").
		Limit(50).
		Find(&files).Error
	return files, err
}
