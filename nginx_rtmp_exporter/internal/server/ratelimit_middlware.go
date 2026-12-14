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
}
