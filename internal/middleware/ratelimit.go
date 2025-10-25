package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/fullcycle/ratelimiter/config"
	"github.com/fullcycle/ratelimiter/internal/limiter"
)

const (
	// APIKeyHeader is the header name for the API key
	APIKeyHeader = "API_KEY"
)

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(cfg *config.Config, rl *limiter.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()

			// Extract API key from header
			apiKey := r.Header.Get(APIKeyHeader)

			var allowed bool
			var err error

			// If token is provided, use token-based rate limiting
			if apiKey != "" {
				tokenLimit := cfg.GetTokenLimit(apiKey)
				blockDuration := time.Duration(cfg.RateLimit.TokenBlockDuration) * time.Second

				allowed, err = rl.AllowToken(ctx, apiKey, tokenLimit, blockDuration)
				if err != nil {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
					return
				}
			} else {
				// Otherwise, use IP-based rate limiting
				ip := getIP(r)
				blockDuration := time.Duration(cfg.RateLimit.IPBlockDuration) * time.Second

				allowed, err = rl.AllowIP(ctx, ip, cfg.RateLimit.IPLimit, blockDuration)
				if err != nil {
					http.Error(w, "Internal server error", http.StatusInternalServerError)
					return
				}
			}

			if !allowed {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"message": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// getIP extracts the real IP address from the request
func getIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// X-Forwarded-For can contain multiple IPs, get the first one
		ips := strings.Split(forwarded, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return ip
}
