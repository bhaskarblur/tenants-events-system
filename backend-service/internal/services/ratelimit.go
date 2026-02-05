package services

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimitService handles rate limiting logic
type RateLimitService struct {
	client *redis.Client
	limit  int           // requests allowed
	window time.Duration // time window
}

// NewRateLimitService creates a new rate limiting service
func NewRateLimitService(client *redis.Client, limit int, windowSeconds int) *RateLimitService {
	return &RateLimitService{
		client: client,
		limit:  limit,
		window: time.Duration(windowSeconds) * time.Second,
	}
}

// CheckLimit checks if the tenant has exceeded their rate limit
// Returns remaining requests and error if limit exceeded
func (s *RateLimitService) CheckLimit(ctx context.Context, tenantID string) (int, error) {
	key := fmt.Sprintf("ratelimit:%s", tenantID)

	// Increment counter
	count, err := s.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to increment counter: %w", err)
	}

	// Set expiry on first request
	if count == 1 {
		s.client.Expire(ctx, key, s.window)
	}

	remaining := s.limit - int(count)
	if remaining < 0 {
		remaining = 0
	}

	if count > int64(s.limit) {
		return remaining, fmt.Errorf("rate limit exceeded")
	}

	return remaining, nil
}

// GetRemaining returns the number of remaining requests for a tenant
func (s *RateLimitService) GetRemaining(ctx context.Context, tenantID string) int {
	key := fmt.Sprintf("ratelimit:%s", tenantID)
	count, err := s.client.Get(ctx, key).Int()
	if err != nil {
		return s.limit
	}

	remaining := s.limit - count
	if remaining < 0 {
		return 0
	}
	return remaining
}
