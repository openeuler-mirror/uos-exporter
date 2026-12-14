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
