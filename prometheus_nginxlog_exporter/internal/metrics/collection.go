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

func (c *Collection) MustRegister(r *prometheus.Registry) {
	r.MustRegister(c.CountTotal)
	r.MustRegister(c.RequestBytesTotal)
	r.MustRegister(c.ResponseBytesTotal)
	r.MustRegister(c.UpstreamSeconds)
	r.MustRegister(c.UpstreamSecondsHist)
	r.MustRegister(c.UpstreamConnectSeconds)
	r.MustRegister(c.UpstreamConnectSecondsHist)
	r.MustRegister(c.ResponseSeconds)
	r.MustRegister(c.ResponseSecondsHist)
	r.MustRegister(c.ParseErrorsTotal)
}

// Init initializes a metrics struct
func (m *Collection) Init(cfg *NamespaceConfig) {
	cfg.MustCompile()
	labels := cfg.OrderedLabelNames
	counterLabels := labels
	relabelings := NewRelabelings(cfg.RelabelConfigs)
	relabelings = append(relabelings, DefaultRelabelings...)
	relabelings = UniqueRelabelings(relabelings)
	for _, r := range relabelings {
		if !r.OnlyCounter {
			labels = append(labels, r.TargetLabel)
		}
		counterLabels = append(counterLabels, r.TargetLabel)
	}
	m.CountTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_response_count_total",
		Help:        "Amount of processed HTTP requests",
	}, counterLabels)
	m.ResponseBytesTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_response_size_bytes",
		Help:        "Total amount of transferred bytes",
	}, labels)
	m.RequestBytesTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_request_size_bytes",
		Help:        "Total amount of received bytes",
	}, labels)
	m.UpstreamSeconds = prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_upstream_time_seconds",
		Help:        "Time needed by upstream servers to handle requests",
		Objectives:  map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	}, labels)
	m.UpstreamSecondsHist = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_upstream_time_seconds_hist",
		Help:        "Time needed by upstream servers to handle requests",
		Buckets:     cfg.HistogramBuckets,
	}, labels)
	m.UpstreamConnectSeconds = prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_upstream_connect_time_seconds",
		Help:        "Time needed to connect to upstream servers",
		Objectives:  map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	}, labels)
	m.UpstreamConnectSecondsHist = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_upstream_connect_time_seconds_hist",
		Help:        "Time needed to connect to upstream servers",
		Buckets:     cfg.HistogramBuckets,
	}, labels)
	m.ResponseSeconds = prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_response_time_seconds",
		Help:        "Time needed by NGINX to handle requests",
		Objectives:  map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	}, labels)
	m.ResponseSecondsHist = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "http_response_time_seconds_hist",
		Help:        "Time needed by NGINX to handle requests",
		Buckets:     cfg.HistogramBuckets,
	}, labels)
	m.ParseErrorsTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace:   cfg.NamespacePrefix,
		ConstLabels: cfg.NamespaceLabels,
		Name:        "parse_errors_total",
		Help:        "Total number of log file lines that could not be parsed",
	})
}

// // SetupCPUProfiling starts CPU profiling if an outputFile is specified
// func SetupCPUProfiling(outputFile string, stopChan <-chan bool, stopHandlers *sync.WaitGroup) {
// 	if outputFile == "" {
// 		return
// 	}

// 	f, err := os.Create(outputFile)
// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Printf("writing CPU profile to file %s\n", outputFile)

// 	if err := pprof.StartCPUProfile(f); err != nil {
// 		panic(err)
// 	}

// 	stopHandlers.Add(1)

// 	go func() {
// 		<-stopChan

// 		fmt.Printf("stopping CPU profiling...\n")
// 		pprof.StopCPUProfile()

// 		stopHandlers.Done()
// 	}()
// }

// SetupMemoryProfiling starts memory profiling if an outputFile is specified
// func SetupMemoryProfiling(outputFile string, stopChan <-chan bool, stopHandlers *sync.WaitGroup) {
// 	if outputFile == "" {
// 		return
// 	}

// 	runtime.MemProfileRate = 1
// 	stopHandlers.Add(1)

// 	go func() {
// 		<-stopChan

// 		f, err := os.Create(outputFile)
// 		if err != nil {
// 			panic(err)
// 		}

// 		fmt.Printf("writing memory profile to file %s\n", outputFile)

// 		runtime.GC()
// 		if err := pprof.WriteHeapProfile(f); err != nil {
// 			panic(err)
// 		}

// 		f.Close()
// 		stopHandlers.Done()
// 	}()
// }

// NewTextParser returns a new text parser.
func NewTextParser(format string) *TextParser {
	return &TextParser{
		parser: gonx.NewParser(format),
	}
}

// ParseString implements the Parser interface.
func (t *TextParser) ParseString(line string) (map[string]string, error) {
	entry, err := t.parser.ParseString(line)
	if err != nil {
		return nil, fmt.Errorf("text log parsing err: %w", err)
	}
	return entry.Fields(), nil
}

// NewJsonParser returns a new json parser.
func NewJsonParser() *JsonParser {
	return &JsonParser{}
}
