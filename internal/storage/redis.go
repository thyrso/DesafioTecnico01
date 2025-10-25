package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const (
	blockedPrefix = "blocked:"
	counterPrefix = "counter:"
)

// RedisStorage implements the Storage interface using Redis
type RedisStorage struct {
	client *redis.Client
}

// NewRedisStorage creates a new Redis storage instance
func NewRedisStorage(host, port, password string, db int) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStorage{
		client: client,
	}, nil
}

// Increment increments the counter for a given key with expiration
func (r *RedisStorage) Increment(ctx context.Context, key string, expiration time.Duration) (int64, error) {
	counterKey := counterPrefix + key

	pipe := r.client.Pipeline()
	incr := pipe.Incr(ctx, counterKey)
	pipe.Expire(ctx, counterKey, expiration)

	if _, err := pipe.Exec(ctx); err != nil {
		return 0, fmt.Errorf("failed to increment counter: %w", err)
	}

	return incr.Val(), nil
}

// Get retrieves the current value for a given key
func (r *RedisStorage) Get(ctx context.Context, key string) (int64, error) {
	counterKey := counterPrefix + key

	val, err := r.client.Get(ctx, counterKey).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get counter: %w", err)
	}

	return val, nil
}

// IsBlocked checks if a key is currently blocked
func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	blockedKey := blockedPrefix + key

	exists, err := r.client.Exists(ctx, blockedKey).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check if blocked: %w", err)
	}

	return exists > 0, nil
}

// Block blocks a key for a specified duration
func (r *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	blockedKey := blockedPrefix + key

	if err := r.client.Set(ctx, blockedKey, "1", duration).Err(); err != nil {
		return fmt.Errorf("failed to block key: %w", err)
	}

	return nil
}

// Reset resets the counter for a given key
func (r *RedisStorage) Reset(ctx context.Context, key string) error {
	counterKey := counterPrefix + key

	if err := r.client.Del(ctx, counterKey).Err(); err != nil {
		return fmt.Errorf("failed to reset counter: %w", err)
	}

	return nil
}

// Close closes the Redis connection
func (r *RedisStorage) Close() error {
	return r.client.Close()
}
