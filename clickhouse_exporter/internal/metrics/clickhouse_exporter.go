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
