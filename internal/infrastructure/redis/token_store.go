package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenStore struct{ rdb *redis.Client }

func NewTokenStore(rdb *redis.Client) *TokenStore {
	return &TokenStore{rdb: rdb}
}

func (s *TokenStore) StoreRefreshToken(ctx context.Context, userID, jti string, ttl time.Duration) error {
	key := fmt.Sprintf("refresh:%s:%s", userID, jti)
	return s.rdb.Set(ctx, key, "1", ttl).Err()
}

func (s *TokenStore) RevokeRefreshToken(ctx context.Context, userID, jti string) error {
	key := fmt.Sprintf("refresh:%s:%s", userID, jti)
	return s.rdb.Del(ctx, key).Err()
}

func (s *TokenStore) IsRefreshTokenValid(ctx context.Context, userID, jti string) (bool, error) {
	key := fmt.Sprintf("refresh:%s:%s", userID, jti)
	n, err := s.rdb.Exists(ctx, key).Result()
	return n > 0, err
}

func (s *TokenStore) BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	key := fmt.Sprintf("blacklist:%s", jti)
	return s.rdb.Set(ctx, key, "1", ttl).Err()
}

func (s *TokenStore) IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("blacklist:%s", jti)
	n, err := s.rdb.Exists(ctx, key).Result()
	return n > 0, err
}

// SlidingWindowRateLimit returns (allowed, err). limit is max requests per window.
func (s *TokenStore) SlidingWindowRateLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	rKey := fmt.Sprintf("ratelimit:%s", key)
	pipe := s.rdb.Pipeline()
	incr := pipe.Incr(ctx, rKey)
	pipe.Expire(ctx, rKey, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}
	return incr.Val() <= int64(limit), nil
}
