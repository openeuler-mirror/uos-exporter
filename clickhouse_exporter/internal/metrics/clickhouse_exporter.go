package metrics

import (
	"clickhouse_exporter/internal/exporter"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v2"

	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	exporter.Register(
		NewClickhouseExporter())
}

var (
	namespace = "clickhouse" // For Prometheus metrics.
	URI       = "http://0.0.0.0:8123"
	insecure  = true
	user      = os.Getenv("CLICKHOUSE_USER")
	password  = os.Getenv("CLICKHOUSE_PASSWORD")
	client    = &http.Client{
		// #nosec G402
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecure},
		},
		Timeout: 30 * time.Second,
	}
)

// Exporter collects clickhouse stats from the given URI and exports them using
// the prometheus metrics package.
type ClickhouseExporter struct {
	disk_metrics_exporter  *DiskMetricsExporter
	parts_uri_exporter     *PartsURIExporter
	metrics_uri_exporer    *MetricsURIExporter
	async_metrics_exporter *AsyncMetricsExporter
	events_uri_exporter    *EventsURIExporter
}

type ClickhouseConfig struct {
	Uri string `yaml:"clickhouse_uri"`
}

func LoadClickhouseConfig(path string) (*ClickhouseConfig, error) {
}
