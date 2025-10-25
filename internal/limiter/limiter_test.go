package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/fullcycle/ratelimiter/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockStorage is a mock implementation of storage.Storage
type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) Increment(ctx context.Context, key string, expiration time.Duration) (int64, error) {
	args := m.Called(ctx, key, expiration)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockStorage) Get(ctx context.Context, key string) (int64, error) {
	args := m.Called(ctx, key)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	args := m.Called(ctx, key)
	return args.Get(0).(bool), args.Error(1)
}

func (m *MockStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	args := m.Called(ctx, key, duration)
	return args.Error(0)
}

func (m *MockStorage) Reset(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockStorage) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestRateLimiter_AllowIP_WithinLimit(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := NewRateLimiter(mockStorage)

	ctx := context.Background()
	ip := "192.168.1.1"
	limit := 5
	blockDuration := 5 * time.Minute

	mockStorage.On("IsBlocked", ctx, "ip:192.168.1.1").Return(false, nil)
	mockStorage.On("Increment", ctx, "ip:192.168.1.1", time.Second).Return(int64(3), nil)

	allowed, err := rl.AllowIP(ctx, ip, limit, blockDuration)

	assert.NoError(t, err)
	assert.True(t, allowed)
	mockStorage.AssertExpectations(t)
}

func TestRateLimiter_AllowIP_ExceedLimit(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := NewRateLimiter(mockStorage)

	ctx := context.Background()
	ip := "192.168.1.1"
	limit := 5
	blockDuration := 5 * time.Minute

	mockStorage.On("IsBlocked", ctx, "ip:192.168.1.1").Return(false, nil)
	mockStorage.On("Increment", ctx, "ip:192.168.1.1", time.Second).Return(int64(6), nil)
	mockStorage.On("Block", ctx, "ip:192.168.1.1", blockDuration).Return(nil)

	allowed, err := rl.AllowIP(ctx, ip, limit, blockDuration)

	assert.NoError(t, err)
	assert.False(t, allowed)
	mockStorage.AssertExpectations(t)
}

func TestRateLimiter_AllowIP_AlreadyBlocked(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := NewRateLimiter(mockStorage)

	ctx := context.Background()
	ip := "192.168.1.1"
	limit := 5
	blockDuration := 5 * time.Minute

	mockStorage.On("IsBlocked", ctx, "ip:192.168.1.1").Return(true, nil)

	allowed, err := rl.AllowIP(ctx, ip, limit, blockDuration)

	assert.NoError(t, err)
	assert.False(t, allowed)
	mockStorage.AssertExpectations(t)
}

func TestRateLimiter_AllowToken_WithinLimit(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := NewRateLimiter(mockStorage)

	ctx := context.Background()
	token := "abc123"
	limit := 10
	blockDuration := 5 * time.Minute

	mockStorage.On("IsBlocked", ctx, "token:abc123").Return(false, nil)
	mockStorage.On("Increment", ctx, "token:abc123", time.Second).Return(int64(5), nil)

	allowed, err := rl.AllowToken(ctx, token, limit, blockDuration)

	assert.NoError(t, err)
	assert.True(t, allowed)
	mockStorage.AssertExpectations(t)
}

func TestRateLimiter_AllowToken_ExceedLimit(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := NewRateLimiter(mockStorage)

	ctx := context.Background()
	token := "abc123"
	limit := 10
	blockDuration := 5 * time.Minute

	mockStorage.On("IsBlocked", ctx, "token:abc123").Return(false, nil)
	mockStorage.On("Increment", ctx, "token:abc123", time.Second).Return(int64(11), nil)
	mockStorage.On("Block", ctx, "token:abc123", blockDuration).Return(nil)

	allowed, err := rl.AllowToken(ctx, token, limit, blockDuration)

	assert.NoError(t, err)
	assert.False(t, allowed)
	mockStorage.AssertExpectations(t)
}

func TestRateLimiter_AllowToken_AlreadyBlocked(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := NewRateLimiter(mockStorage)

	ctx := context.Background()
	token := "abc123"
	limit := 10
	blockDuration := 5 * time.Minute

	mockStorage.On("IsBlocked", ctx, "token:abc123").Return(true, nil)

	allowed, err := rl.AllowToken(ctx, token, limit, blockDuration)

	assert.NoError(t, err)
	assert.False(t, allowed)
	mockStorage.AssertExpectations(t)
}

var _ storage.Storage = (*MockStorage)(nil)
