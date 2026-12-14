package ratelimit

import (
	"errors"
	"time"
)

var (
	ErrRateLimited        = errors.New("rate limited")
	ErrRateLimitSize      = errors.New("limit must be greater than zero")
	ErrRateLimitTime      = errors.New("invalid limit")
	ErrRateLimitSizeLarge = errors.New("limit must not exceed 10000")
	ErrRateLimitInterval  = errors.New("limit interval must not be less than 100ms")
)

type RateLimiter struct {
	tokens chan struct{}
	limit  time.Duration
	ticker *time.Ticker
}

func NewRateLimiter(limit time.Duration, chanSize int) (*RateLimiter, error) {
	if chanSize <= 0 {
		return nil, ErrRateLimitSize
	}
}
