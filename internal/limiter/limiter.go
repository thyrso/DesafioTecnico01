package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/fullcycle/ratelimiter/internal/storage"
)

// RateLimiter handles rate limiting logic
type RateLimiter struct {
	storage storage.Storage
}

// Config holds the configuration for rate limiting
type Config struct {
	IPLimit            int
	IPBlockDuration    time.Duration
	TokenDefaultLimit  int
	TokenBlockDuration time.Duration
	CustomTokenLimits  map[string]int
}

// NewRateLimiter creates a new RateLimiter instance
func NewRateLimiter(storage storage.Storage) *RateLimiter {
	return &RateLimiter{
		storage: storage,
	}
}

// AllowIP checks if a request from an IP should be allowed
// Returns true if allowed, false if rate limit exceeded
func (rl *RateLimiter) AllowIP(ctx context.Context, ip string, limit int, blockDuration time.Duration) (bool, error) {
	key := fmt.Sprintf("ip:%s", ip)

	// Check if IP is currently blocked
	blocked, err := rl.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, fmt.Errorf("failed to check if IP is blocked: %w", err)
	}

	if blocked {
		return false, nil
	}

	// Increment counter with 1 second expiration (per second rate limit)
	count, err := rl.storage.Increment(ctx, key, time.Second)
	if err != nil {
		return false, fmt.Errorf("failed to increment IP counter: %w", err)
	}

	// Check if limit exceeded
	if count > int64(limit) {
		// Block the IP for the specified duration
		if err := rl.storage.Block(ctx, key, blockDuration); err != nil {
			return false, fmt.Errorf("failed to block IP: %w", err)
		}
		return false, nil
	}

	return true, nil
}

// AllowToken checks if a request with a token should be allowed
// Returns true if allowed, false if rate limit exceeded
func (rl *RateLimiter) AllowToken(ctx context.Context, token string, limit int, blockDuration time.Duration) (bool, error) {
	key := fmt.Sprintf("token:%s", token)

	// Check if token is currently blocked
	blocked, err := rl.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, fmt.Errorf("failed to check if token is blocked: %w", err)
	}

	if blocked {
		return false, nil
	}

	// Increment counter with 1 second expiration (per second rate limit)
	count, err := rl.storage.Increment(ctx, key, time.Second)
	if err != nil {
		return false, fmt.Errorf("failed to increment token counter: %w", err)
	}

	// Check if limit exceeded
	if count > int64(limit) {
		// Block the token for the specified duration
		if err := rl.storage.Block(ctx, key, blockDuration); err != nil {
			return false, fmt.Errorf("failed to block token: %w", err)
		}
		return false, nil
	}

	return true, nil
}

// GetTokenLimit returns the rate limit for a specific token
func (c *Config) GetTokenLimit(token string) int {
	if limit, exists := c.CustomTokenLimits[token]; exists {
		return limit
	}
	return c.TokenDefaultLimit
}
