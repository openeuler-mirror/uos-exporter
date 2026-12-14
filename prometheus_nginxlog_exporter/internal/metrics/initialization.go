package metrics

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"prometheus_nginxlog_exporter/internal/exporter"

	"github.com/prometheus/client_golang/prometheus"
)

type extendedWaitGroup struct {
	sync.WaitGroup
}

type NginxlogCollector struct {
	mu           sync.RWMutex
	namespaces   []*NamespaceMetrics
	stopChan     chan struct{}
	stopHandlers *sync.WaitGroup
	logger       *Logger
}

func NewNginxlogCollector() *NginxlogCollector {
	collector := &NginxlogCollector{
		stopChan:     make(chan struct{}),
		stopHandlers: &sync.WaitGroup{},
	}
	collector.initConfig()
	collector.SignalHandleSet()
	collector.NamespaceStart()
	return collector
}

// 实现prometheus.Collector接口
func (c *NginxlogCollector) Describe(ch chan<- *prometheus.Desc) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, ns := range c.namespaces {
		ns.Describe(ch)
	}
}

func (c *NginxlogCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, ns := range c.namespaces {
		ns.Collect(ch)
	}
}

func (c *NginxlogCollector) initConfig() {
	var opts StartupFlags
	var cfg = Config{
		Listen: ListenConfig{
			Port:            9100,
			Address:         "0.0.0.0",
			MetricsEndpoint: "/metrics",
		},
	}
	flag.IntVar(&opts.ListenPort,
		"listen-port",
		9100,
		"HTTP port to listen on")
	flag.StringVar(&opts.ListenAddress,
		"listen-address",
		"0.0.0.0",
		"IP-address to bind")
	flag.StringVar(&opts.Parser,
		"parser",
		"text",
		"NGINX access log format parser. One of: [text, json]")
	flag.StringVar(&opts.Format,
		"format",
		`$remote_addr - $remote_user [$time_local] "$request" $status $body_bytes_sent "$http_referer" "$http_user_agent" "$http_x_forwarded_for"`,
		"NGINX access log format")
	flag.StringVar(&opts.Namespace,
		"namespace",
		"nginx",
		"namespace to use for metric names")
	flag.StringVar(&opts.ConfigFile,
		"config-file",
		"",
		"Configuration file to read from")
	flag.BoolVar(&opts.EnableExperimentalFeatures,
		"enable-experimental",
		false,
		"Set this flag to enable experimental features")
	flag.StringVar(&opts.CPUProfile,
		"cpuprofile",
		"",
		"write cpu profile to `file`")
	flag.StringVar(&opts.MemProfile,
		"memprofile",
		"",
		"write memory profile to `file`")
	flag.StringVar(&opts.MetricsEndpoint,
		"metrics-endpoint",
		cfg.Listen.MetricsEndpoint,
		"URL path at which to serve metrics")
	flag.StringVar(&opts.LogLevel,
		"log-level",
		"info",
		"level of logs. Allowed values: error, warning, info, debug")
	flag.StringVar(&opts.LogFormat,
		"log-format",
		"console",
		"Define log format. Allowed values: console, json")
	flag.BoolVar(&opts.VerifyConfig,
		"verify-config",
		false,
		"Enable this flag to check config file loads, then exit")
	flag.BoolVar(&opts.Version,
		"version",
		false,
		"set to print version information")
	if !runningGoTest() {
		flag.Parse()
	}
}
