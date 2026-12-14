package server

import (
	"prometheus_nginxlog_exporter/pkg/ratelimit"
	"github.com/alecthomas/kingpin"
	"github.com/sirupsen/logrus"
	"time"
)

var (
	rateLimitInterval *time.Duration
	rateLimitSize     *int
	UseRatelimit      *bool
)

func init() {
	rateLimitInterval = kingpin.Flag("rate_limit_interval",
		"rate limit interval").Default("1s").Duration()
	rateLimitSize = kingpin.Flag("rate_limit_size",
		"rate limit size").Default("100").Int()
}
