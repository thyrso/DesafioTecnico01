package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Redis     RedisConfig
	RateLimit RateLimitConfig
	Server    ServerConfig
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type RateLimitConfig struct {
	IPLimit            int
	IPBlockDuration    int
	TokenDefaultLimit  int
	TokenBlockDuration int
	CustomTokenLimits  map[string]int
}

type ServerConfig struct {
	Port string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Try to load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
	}

	ipLimit, err := strconv.Atoi(getEnv("RATE_LIMIT_IP", "5"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_IP: %w", err)
	}

	ipBlockDuration, err := strconv.Atoi(getEnv("RATE_LIMIT_IP_BLOCK_DURATION", "300"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_IP_BLOCK_DURATION: %w", err)
	}

	tokenDefaultLimit, err := strconv.Atoi(getEnv("RATE_LIMIT_TOKEN_DEFAULT", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_TOKEN_DEFAULT: %w", err)
	}

	tokenBlockDuration, err := strconv.Atoi(getEnv("RATE_LIMIT_TOKEN_BLOCK_DURATION", "300"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_TOKEN_BLOCK_DURATION: %w", err)
	}

	config := &Config{
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		RateLimit: RateLimitConfig{
			IPLimit:            ipLimit,
			IPBlockDuration:    ipBlockDuration,
			TokenDefaultLimit:  tokenDefaultLimit,
			TokenBlockDuration: tokenBlockDuration,
			CustomTokenLimits:  loadCustomTokenLimits(),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
	}

	return config, nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// loadCustomTokenLimits loads custom token limits from environment variables
// Format: TOKEN_<token>=<limit>
func loadCustomTokenLimits() map[string]int {
	customLimits := make(map[string]int)

	for _, env := range os.Environ() {
		pair := strings.SplitN(env, "=", 2)
		if len(pair) != 2 {
			continue
		}

		key := pair[0]
		value := pair[1]

		// Check if it's a custom token limit
		if strings.HasPrefix(key, "TOKEN_") {
			token := strings.TrimPrefix(key, "TOKEN_")
			if limit, err := strconv.Atoi(value); err == nil {
				customLimits[token] = limit
			}
		}
	}

	return customLimits
}

// GetTokenLimit returns the rate limit for a specific token
func (c *Config) GetTokenLimit(token string) int {
	if limit, exists := c.RateLimit.CustomTokenLimits[token]; exists {
		return limit
	}
	return c.RateLimit.TokenDefaultLimit
}
