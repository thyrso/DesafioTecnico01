package storage

import (
	"context"
	"time"
)

// Storage defines the interface for rate limiter storage
// This allows easy switching between different storage implementations (Redis, In-Memory, etc.)
type Storage interface {
	// Increment increments the counter for a given key
	// Returns the new value and error if any
	Increment(ctx context.Context, key string, expiration time.Duration) (int64, error)

	// Get retrieves the current value for a given key
	// Returns the value and error if any
	Get(ctx context.Context, key string) (int64, error)

	// IsBlocked checks if a key is currently blocked
	// Returns true if blocked, false otherwise
	IsBlocked(ctx context.Context, key string) (bool, error)

	// Block blocks a key for a specified duration
	// Returns error if any
	Block(ctx context.Context, key string, duration time.Duration) error

	// Reset resets the counter for a given key
	// Returns error if any
	Reset(ctx context.Context, key string) error

	// Close closes the storage connection
	Close() error
}
