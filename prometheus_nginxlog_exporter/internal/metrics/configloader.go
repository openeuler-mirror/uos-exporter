package metrics

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/hashicorp/hcl"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

type FileFormat int

const (
	TypeHCL FileFormat = iota
	// TypeYAML describes the YAML file format
	TypeYAML
)

// StartupFlags is a struct containing options that can be passed via the
// command line
type StartupFlags struct {
	ConfigFile                 string
	Filenames                  []string
	Parser                     string
	Format                     string
	Namespace                  string
	ListenAddress              string
	ListenPort                 int
	EnableExperimentalFeatures bool
	MetricsEndpoint            string
	VerifyConfig               bool
	Version                    bool
	LogLevel  string
	LogFormat string
	CPUProfile string
	MemProfile string
	MaxWorkers               int
	BufferSize               int
	EnableTLS                bool
	TLSCertFile              string
	TLSKeyFile               string
	EnableAuth               bool
	AuthToken                string
	EnableRateLimiting       bool
	RateLimit                int
	EnableMetricsCache       bool
	MetricsCacheTTL          time.Duration
	EnableHealthCheck        bool
	HealthCheckInterval      time.Duration
	EnablePprof              bool
	PprofPort                int
	EnableFileRotation       bool
	RotationInterval         time.Duration
	EnableSyslog             bool
	SyslogAddress            string
	EnableDebugEndpoints     bool
	DebugPort                int
	EnableRequestLogging     bool
	RequestLoggingLevel      string
	EnableGzip               bool
	GzipLevel                int
	EnablePrometheus         bool
	PrometheusPath           string
	EnableStatsD             bool
	StatsDAddress            string
	StatsDPrefix             string
	EnableTracing            bool
	TracingServiceName       string
	TracingCollectorEndpoint string
	TracingSamplingRate      float64
}

// Config models the application's configuration
type Config struct {
	Listen                     ListenConfig
	Consul                     *ConsulConfig
	Namespaces                 []NamespaceConfig `hcl:"namespace"`
	EnableExperimentalFeatures bool              `hcl:"enable_experimental" yaml:"enable_experimental"`
	// In YAML, the EnableExperimentalFeatures property was originally set by the
	// "enableexperimentalfeatures" property (although documented as "enable_experimental").
	// This property is here for enabling the config to behave as documented, while keeping BC.
	EnableExperimentalFeaturesOld bool `yaml:"enableexperimentalfeatures"`
}

// ListenConfig is a struct describing the built-in webserver configuration
type ListenConfig struct {
	Port            int
	Address         string
	MetricsEndpoint string `hcl:"metrics_endpoint" yaml:"metrics_endpoint"`
}

// ConsulConfig describes the connection to a Consul server that the exporter should
// register itself at
type ConsulConfig struct {
	Enable     bool
	Address    string
	Datacenter string
	Scheme     string
	Token      string
	Service    *ConsulServiceConfig
}

// ConsulServiceConfig describes the Consul service that the exporter should use
type ConsulServiceConfig struct {
	ID      string
	Name    string
	Address string
	Tags    []string
}

// StabilityWarnings tests if the Config or any of its sub-objects uses any
// configuration settings that are not yet declared "stable"
func (c *Config) StabilityWarnings() error {
	if c.EnableExperimentalFeatures || c.EnableExperimentalFeaturesOld {
		return nil
	}
	for i := range c.Namespaces {
		if err := c.Namespaces[i].StabilityWarnings(); err != nil {
			return err
		}
	}
	return nil
}

// MetricsEndpointOrDefault returns the configured metrics endpoint or the
// default value if no configuration was provided.
func (l *ListenConfig) MetricsEndpointOrDefault() string {
	if l.MetricsEndpoint == "" {
		return "/metrics"
	}
	return l.MetricsEndpoint
}

// RelabelConfig is a struct describing a single re-labeling configuration for taking
// over label values from an access log line into a Prometheus metric
type RelabelConfig struct {
	TargetLabel string              `hcl:",key" yaml:"target_label"`
	SourceValue string              `hcl:"from" yaml:"from"`
	Whitelist   []string            `hcl:"whitelist"`
	Matches     []RelabelValueMatch `hcl:"match"`
	Split       int                 `hcl:"split"`
	Separator   string              `hcl:"separator"`
}
