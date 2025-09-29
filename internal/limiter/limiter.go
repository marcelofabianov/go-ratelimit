package limiter

import (
	"fmt"
	"time"

	"github.com/marcelofabianov/ratelimit/internal/config"
	"github.com/marcelofabianov/ratelimit/internal/limiter/storage"
)

type RateLimiter struct {
	storage storage.Storage
}

func NewRateLimiter(storage storage.Storage) *RateLimiter {
	return &RateLimiter{storage: storage}
}

func (rl *RateLimiter) Allow(identifier string, limit config.LimitConfig, window time.Duration) (bool, time.Duration, error) {
	blockKey := fmt.Sprintf("block:%s", identifier)

	isBlocked, ttl, err := rl.storage.IsBlocked(blockKey)
	if err != nil {
		return false, 0, fmt.Errorf("failed to check if identifier is blocked: %w", err)
	}
	if isBlocked {
		return false, ttl, nil
	}

	requestKey := fmt.Sprintf("requests:%s", identifier)

	count, err := rl.storage.Increment(requestKey, window)
	if err != nil {
		return false, 0, fmt.Errorf("failed to increment request count: %w", err)
	}

	if count > limit.MaxRequests {
		if err := rl.storage.Block(blockKey, limit.BlockDuration); err != nil {
			return false, 0, fmt.Errorf("failed to block identifier: %w", err)
		}
		return false, limit.BlockDuration, nil
	}

	return true, 0, nil
}
