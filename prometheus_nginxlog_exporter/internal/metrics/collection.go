package metrics

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nxadm/tail"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/satyrius/gonx"
	"gopkg.in/mcuadros/go-syslog.v2"
)

// Parser parses a line of log to a map[string]string.
type Parser interface {
	ParseString(line string) (map[string]string, error)
}

// JsonParser parse a JSON string.
type JsonParser struct{}

// TextParser parses variables patterns using config.NamespaceConfig.Format.
type TextParser struct {
	parser *gonx.Parser
}

// Relabeling contains a relabeling configuration and is responsible for
// executing the rules specified in the original configuration
type Relabeling struct {
	RelabelConfig
}

// DefaultRelabelings are hardcoded relabeling configs that are always there
// and do not need to be explicitly configured
var DefaultRelabelings = []*Relabeling{
	{
		RelabelConfig{
			TargetLabel: "method",
			SourceValue: "request",
			Split:       1,

			WhitelistExists: true,
			WhitelistMap: map[string]interface{}{
				"GET":     nil,
				"HEAD":    nil,
				"POST":    nil,
				"PUT":     nil,
				"DELETE":  nil,
				"CONNECT": nil,
				"OPTIONS": nil,
				"TRACE":   nil,
				"PATCH":   nil,
			},
		},
	},
	{
		RelabelConfig{
			TargetLabel: "status",
			SourceValue: "status",
		},
	},
}

type Follower interface {
	Lines() chan string
	OnError(func(error))
}

type followerImpl struct {
	logger *Logger
	filename string
	t        *tail.Tail
	line     chan string
}

type syslogFollower struct {
	tag  string
	line chan string
	channel syslog.LogPartsChannel
	server  *syslog.Server
}

// Collection is a struct containing pointers to all metrics that should be
// exposed to Prometheus
type Collection struct {
	CountTotal                 *prometheus.CounterVec
	ResponseBytesTotal         *prometheus.CounterVec
	RequestBytesTotal          *prometheus.CounterVec
	UpstreamSeconds            *prometheus.SummaryVec
	UpstreamSecondsHist        *prometheus.HistogramVec
	UpstreamConnectSeconds     *prometheus.SummaryVec
	UpstreamConnectSecondsHist *prometheus.HistogramVec
	ResponseSeconds            *prometheus.SummaryVec
	ResponseSecondsHist        *prometheus.HistogramVec
	ParseErrorsTotal           prometheus.Counter
	Metrics                    struct {
		ProcessedCount uint64
	}
	LastError error
}

type NamespaceMetrics struct {
	cfg      *NamespaceConfig
	registry *prometheus.Registry
	Collection
}

const (
	dedupStrategyFirstWin = "first_occurrence"
)

type DeduplicationConfig struct {
	Strategy      string
	CaseSensitive bool
}

var defaultDeduplicationConfig = &DeduplicationConfig{
	Strategy:      dedupStrategyFirstWin,
	CaseSensitive: true,
}

type processContext struct {
	config     *DeduplicationConfig
	seenLabels labelRegistry
	result     []*Relabeling
}

type labelRegistry map[string]struct{}

func (m *NamespaceMetrics) Describe(ch chan<- *prometheus.Desc) {
	m.CountTotal.Describe(ch)
	m.ResponseBytesTotal.Describe(ch)
	m.RequestBytesTotal.Describe(ch)
	m.UpstreamSeconds.Describe(ch)
	m.UpstreamSecondsHist.Describe(ch)
	m.UpstreamConnectSeconds.Describe(ch)
	m.UpstreamConnectSecondsHist.Describe(ch)
	m.ResponseSeconds.Describe(ch)
	m.ResponseSecondsHist.Describe(ch)
}

func (m *NamespaceMetrics) Collect(ch chan<- prometheus.Metric) {
	m.CountTotal.Collect(ch)
	m.ResponseBytesTotal.Collect(ch)
	m.RequestBytesTotal.Collect(ch)
	m.UpstreamSeconds.Collect(ch)
	m.UpstreamSecondsHist.Collect(ch)
	m.UpstreamConnectSeconds.Collect(ch)
	m.UpstreamConnectSecondsHist.Collect(ch)
	m.ResponseSeconds.Collect(ch)
	m.ResponseSecondsHist.Collect(ch)
	m.ParseErrorsTotal.Collect(ch)
}

func NewForNamespace(cfg *NamespaceConfig) *NamespaceMetrics {
	m := &NamespaceMetrics{
		cfg:      cfg,
		registry: prometheus.NewRegistry(),
	}
	m.Init(cfg)
	m.MustRegister(m.registry)
	return m
}

func (m *NamespaceMetrics) Gatherer() prometheus.Gatherer {
	return m.registry
}
