package server

import (
	"time"

	"github.com/alecthomas/kingpin"
	"github.com/sirupsen/logrus"
	"nginx_rtmp_exporter/pkg/ratelimit"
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
