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
}
