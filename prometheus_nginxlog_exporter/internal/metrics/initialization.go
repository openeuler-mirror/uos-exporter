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
}
