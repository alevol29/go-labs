package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client
}

func New(addr string) *Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})
	return &Cache{rdb: rdb}
}

func (c *Cache) Close() error { return c.rdb.Close() }

func (c *Cache) Ping(ctx context.Context) error { return c.rdb.Ping(ctx).Err() }

func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

func (c *Cache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.rdb.TTL(ctx, key).Result()
}

func (c *Cache) Del(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

func (c *Cache) GetOrLoad(ctx context.Context, key string, ttl time.Duration, loader func() (string, error)) (string, bool, error) {
	val, err := c.rdb.Get(ctx, key).Result()
	if err == nil {
		return val, true, nil
	}
	if err != redis.Nil {
		return "", false, err
	}
	val, err = loader()
	if err != nil {
		return "", false, err
	}
	if err := c.rdb.Set(ctx, key, val, ttl).Err(); err != nil {
		return val, false, err
	}
	return val, false, nil
}
