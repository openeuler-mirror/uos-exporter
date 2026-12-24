package server

import (
	"ipset_exporter/pkg/ratelimit"
	"github.com/alecthomas/kingpin"
	"time"
)

var (
	rateLimitInterval *time.Duration
	rateLimitSize     *int
	UseRatelimit      *bool
)
