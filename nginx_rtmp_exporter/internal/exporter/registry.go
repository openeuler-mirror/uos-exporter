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
}
