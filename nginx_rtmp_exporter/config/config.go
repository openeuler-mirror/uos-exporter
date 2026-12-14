package config

import (
	"github.com/alecthomas/kingpin"
	"github.com/sirupsen/logrus"
	"nginx_rtmp_exporter/pkg/utils"
)

var (
	ScrapeUrl       *string
)
