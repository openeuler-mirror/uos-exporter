package metrics

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/prometheus/client_golang/prometheus"
)

// Exporter collects clickhouse stats from the given URI and exports them using
// the prometheus metrics package.
type PartsURIExporter struct {
	table_parts_bytes *prometheus.Desc
	table_parts_count *prometheus.Desc
	table_parts_rows  *prometheus.Desc
}

func NewPartsURIExporter() *PartsURIExporter {
	table_parts_bytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "", "table_parts_bytes"),
		"Table size in bytes",
		[]string{"database", "table"},
		nil,
	)
	table_parts_count := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "", "table_parts_count"),
		"Number of parts of the table",
		[]string{"database", "table"},
		nil,
	)
	table_parts_rows := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "", "table_parts_rows"),
		"Number of rows in the table",
		[]string{"database", "table"},
		nil,
	)
	return &PartsURIExporter{
		table_parts_bytes: table_parts_bytes,
		table_parts_count: table_parts_count,
		table_parts_rows:  table_parts_rows,
	}
}
