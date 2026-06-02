package postgres

import (
	"context"
	"errors"

	"github.com/zhak0nty/gocloud/internal/domain"
	"github.com/zhak0nty/gocloud/pkg/apierr"
	"gorm.io/gorm"
)

type shareRepo struct{ db *gorm.DB }

func NewShareRepo(db *gorm.DB) domain.ShareRepository {
	return &shareRepo{db: db}
}

func (r *shareRepo) Create(ctx context.Context, s *domain.Share) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *shareRepo) FindByToken(ctx context.Context, token string) (*domain.Share, error) {
	var s domain.Share
	err := r.db.WithContext(ctx).Where("token = ?", token).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierr.ErrNotFound
	}
	return &s, err
}

func (r *shareRepo) ListByOwner(ctx context.Context, ownerID string) ([]*domain.Share, error) {
	var shares []*domain.Share
	err := r.db.WithContext(ctx).
		Where("owner_id = ?", ownerID).
		Order("created_at DESC").
		Find(&shares).Error
	return shares, err
}

func (r *shareRepo) Delete(ctx context.Context, id, ownerID string) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND owner_id = ?", id, ownerID).
		Delete(&domain.Share{})
	if res.RowsAffected == 0 {
		return apierr.ErrNotFound
	}
	return res.Error
}
