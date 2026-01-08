package repository

import (
	"approval-system/internal/model"
	"approval-system/pkg/redis"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const idempotencyKeyPrefix = "idempotency:"

type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (*model.IdempotencyKey, error)
	Set(ctx context.Context, idempotencyKey *model.IdempotencyKey, ttl time.Duration) error
	SetNX(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Delete(ctx context.Context, key string) error
}

type idempotencyRepository struct {
	redis *redis.RedisClient
}

func NewIdempotencyRepository(redis *redis.RedisClient) IdempotencyRepository {
	return &idempotencyRepository{redis: redis}
}

func (r *idempotencyRepository) buildKey(key string) string {
	return fmt.Sprintf("%s%s", idempotencyKeyPrefix, key)
}

func (r *idempotencyRepository) Get(ctx context.Context, key string) (*model.IdempotencyKey, error) {
	data, err := r.redis.Get(ctx, r.buildKey(key))
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}

	var idempotencyKey model.IdempotencyKey
	if err := json.Unmarshal(data, &idempotencyKey); err != nil {
		return nil, err
	}

	return &idempotencyKey, nil
}

func (r *idempotencyRepository) Set(ctx context.Context, idempotencyKey *model.IdempotencyKey, ttl time.Duration) error {
	data, err := json.Marshal(idempotencyKey)
	if err != nil {
		return err
	}
	return r.redis.Set(ctx, r.buildKey(idempotencyKey.Key), data, ttl)
}

func (r *idempotencyRepository) SetNX(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return r.redis.SetNX(ctx, r.buildKey(key), []byte("processing"), ttl)
}

func (r *idempotencyRepository) Delete(ctx context.Context, key string) error {
	return r.redis.Delete(ctx, r.buildKey(key))
}
