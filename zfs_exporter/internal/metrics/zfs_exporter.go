package metrics

import (
	"bytes"
	"log"
	"fmt"
	"os/exec"
	"strings"
	"zfs_exporter/internal/exporter"

	"github.com/mistifyio/go-zfs"
	"github.com/prometheus/client_golang/prometheus"
)

func init() {
	exporter.Register(
		NewZfsExporter())
}

type ZfsExporter struct {
	ZfsExist             *prometheus.Desc
	AllocatedBytes       *prometheus.Desc
	SizeBytes            *prometheus.Desc
	FreeBytes            *prometheus.Desc
	FragmentationPercent *prometheus.Desc
	ReadOnly             *prometheus.Desc
	FreeingBytes         *prometheus.Desc
	LeakedBytes          *prometheus.Desc
	DeduplicationRatio   *prometheus.Desc
	Snapshots            *prometheus.Desc
	Filesystems          *prometheus.Desc
	Volumes              *prometheus.Desc
	UsedBytes            *prometheus.Desc
	AvailableBytes       *prometheus.Desc
	WrittenBytes         *prometheus.Desc
	LogicalUsedBytes     *prometheus.Desc
	QuotaBytes           *prometheus.Desc
}

var (
	namespace      = "zfs"
	subsystem_pool = "zpool"
)
