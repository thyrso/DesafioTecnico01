package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fullcycle/ratelimiter/config"
	"github.com/fullcycle/ratelimiter/internal/limiter"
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

func TestRateLimitMiddleware_AllowedRequest_IP(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := limiter.NewRateLimiter(mockStorage)

	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			IPLimit:            5,
			IPBlockDuration:    300,
			TokenDefaultLimit:  10,
			TokenBlockDuration: 300,
			CustomTokenLimits:  map[string]int{},
		},
	}

	// Mock storage calls
	mockStorage.On("IsBlocked", mock.Anything, mock.Anything).Return(false, nil)
	mockStorage.On("Increment", mock.Anything, mock.Anything, time.Second).Return(int64(3), nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	middleware := RateLimitMiddleware(cfg, rl)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	rr := httptest.NewRecorder()

	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "OK", rr.Body.String())
}

func TestRateLimitMiddleware_BlockedRequest_IP(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := limiter.NewRateLimiter(mockStorage)

	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			IPLimit:            5,
			IPBlockDuration:    300,
			TokenDefaultLimit:  10,
			TokenBlockDuration: 300,
			CustomTokenLimits:  map[string]int{},
		},
	}

	// Mock storage calls - simulate rate limit exceeded
	mockStorage.On("IsBlocked", mock.Anything, mock.Anything).Return(false, nil)
	mockStorage.On("Increment", mock.Anything, mock.Anything, time.Second).Return(int64(6), nil)
	mockStorage.On("Block", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	middleware := RateLimitMiddleware(cfg, rl)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	rr := httptest.NewRecorder()

	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	assert.Contains(t, rr.Body.String(), "you have reached the maximum number of requests")
}

func TestRateLimitMiddleware_AllowedRequest_Token(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := limiter.NewRateLimiter(mockStorage)

	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			IPLimit:            5,
			IPBlockDuration:    300,
			TokenDefaultLimit:  10,
			TokenBlockDuration: 300,
			CustomTokenLimits: map[string]int{
				"abc123": 100,
			},
		},
	}

	// Mock storage calls
	mockStorage.On("IsBlocked", mock.Anything, mock.Anything).Return(false, nil)
	mockStorage.On("Increment", mock.Anything, mock.Anything, time.Second).Return(int64(50), nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	middleware := RateLimitMiddleware(cfg, rl)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API_KEY", "abc123")
	req.RemoteAddr = "192.168.1.1:12345"
	rr := httptest.NewRecorder()

	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "OK", rr.Body.String())
}

func TestRateLimitMiddleware_BlockedRequest_Token(t *testing.T) {
	mockStorage := new(MockStorage)
	rl := limiter.NewRateLimiter(mockStorage)

	cfg := &config.Config{
		RateLimit: config.RateLimitConfig{
			IPLimit:            5,
			IPBlockDuration:    300,
			TokenDefaultLimit:  10,
			TokenBlockDuration: 300,
			CustomTokenLimits: map[string]int{
				"abc123": 100,
			},
		},
	}

	// Mock storage calls - simulate rate limit exceeded
	mockStorage.On("IsBlocked", mock.Anything, mock.Anything).Return(false, nil)
	mockStorage.On("Increment", mock.Anything, mock.Anything, time.Second).Return(int64(101), nil)
	mockStorage.On("Block", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	middleware := RateLimitMiddleware(cfg, rl)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API_KEY", "abc123")
	req.RemoteAddr = "192.168.1.1:12345"
	rr := httptest.NewRecorder()

	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	assert.Contains(t, rr.Body.String(), "you have reached the maximum number of requests")
}

var _ storage.Storage = (*MockStorage)(nil)
