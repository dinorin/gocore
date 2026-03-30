package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gocore/internal/domain"
)

type RedisProvider struct {
	client *redis.Client
}

func NewRedisProvider(url string) (domain.CacheProvider, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opts)
	return &RedisProvider{client: client}, nil
}

func (r *RedisProvider) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

func (r *RedisProvider) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *RedisProvider) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *RedisProvider) Close() error {
	return r.client.Close()
}
