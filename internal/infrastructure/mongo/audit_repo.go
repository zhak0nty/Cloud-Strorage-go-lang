package mongo

import (
	"context"

	"github.com/zhak0nty/gocloud/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type auditRepo struct{ col *mongo.Collection }

func NewAuditRepo(db *mongo.Database) domain.AuditRepository {
	col := db.Collection("audit_events")
	return &auditRepo{col: col}
}

func (r *auditRepo) Log(ctx context.Context, e *domain.AuditEvent) error {
	_, err := r.col.InsertOne(ctx, e)
	return err
}

func (r *auditRepo) List(ctx context.Context, filter domain.AuditFilter) ([]*domain.AuditEvent, int64, error) {
	q := bson.M{}
	if filter.UserID != "" {
		q["user_id"] = filter.UserID
	}
	if filter.Action != "" {
		q["action"] = filter.Action
	}

	total, err := r.col.CountDocuments(ctx, q)
	if err != nil {
		return nil, 0, err
	}

	if filter.PageSize == 0 {
		filter.PageSize = 20
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	skip := int64((filter.Page - 1) * filter.PageSize)

	opts := options.Find().
		SetSort(bson.D{{Key: "ts", Value: -1}}).
		SetSkip(skip).
		SetLimit(int64(filter.PageSize))

	cur, err := r.col.Find(ctx, q, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	var events []*domain.AuditEvent
	if err := cur.All(ctx, &events); err != nil {
		return nil, 0, err
	}
	return events, total, nil
}
