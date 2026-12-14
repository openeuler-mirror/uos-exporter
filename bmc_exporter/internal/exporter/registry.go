package exporter

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

var defaultReg *Registry

func init() {
	defaultReg = NewRegistry()
}

type Registry struct {
	metrics []Metric
	mu      sync.RWMutex
}

func Register(metrics ...Metric) {
	for _, metric := range metrics {
		defaultReg.Register(metric)
	}
}

func RegisterPrometheus(reg *prometheus.Registry) {
}
