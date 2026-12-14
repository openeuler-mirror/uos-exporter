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
	labels_pool    = []string{
		"pool",
	}
	subsystem_dataset = "dataset"
	labels_dataset    = []string{
		"name",
		"pool",
		"type",
	}
)

func NewZfsExporter() *ZfsExporter {

	ZfsExist := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "zfs_exist"),
		"check if zfs filesystem  exist in this system",
		nil,
		nil,
	)

	AllocatedBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "allocated_bytes"),
		"Number of allocated bytes in the zpool",
		labels_pool,
		nil,
	)

	SizeBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "size_bytes"),
		"Number of total bytes in the zpool",
		labels_pool,
		nil,
	)

	FreeBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "free_bytes"),
		"Number of free bytes in the zpool",
		labels_pool,
		nil,
	)

	FragmentationPercent := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "fragmentation_percent"),
		"Fragmentation percentage for the zpool",
		labels_pool,
		nil,
	)

	ReadOnly := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "readonly"),
		"Whether or not the zpool is read-only; 1 if it is read-only, 0 otherwise",
		labels_pool,
		nil,
	)

	FreeingBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "freeing_bytes"),
		"Number of bytes currently being freed in the zpool",
		labels_pool,
		nil,
	)

	LeakedBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "leaked_bytes"),
		"Number of bytes of leaked storage in the zpool",
		labels_pool,
		nil,
	)

	DeduplicationRatio := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "deduplication_ratio"),
		"Ratio of deduplicated content in the zpool",
		labels_pool,
		nil,
	)

	Snapshots := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "snapshots"),
		"Total number of snapshots in the zpool",
		labels_pool,
		nil,
	)

	Filesystems := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "filesystems"),
		"Total number of filesystems in the zpool",
		labels_pool,
		nil,
	)

	Volumes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_pool, "volumes"),
		"Total number of volumes in the zpool",
		labels_pool,
		nil,
	)

	UsedBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_dataset, "used_bytes"),
		"Number of used bytes in the dataset",
		labels_dataset,
		nil,
	)

	AvailableBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_dataset, "available_bytes"),
		"Number of bytes available to the dataset",
		labels_dataset,
		nil,
	)

	WrittenBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_dataset, "written_bytes"),
		"Number of bytes written to the dataset",
		labels_dataset,
		nil,
	)

	LogicalUsedBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_dataset, "logical_used_bytes"),
		"Number of logically used bytes in the dataset",
		labels_dataset,
		nil,
	)

	QuotaBytes := prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem_dataset, "quota_bytes"),
		"Number of quota bytes available to the dataset",
		labels_dataset,
		nil,
	)

	return &ZfsExporter{
		ZfsExist:             ZfsExist,
		AllocatedBytes:       AllocatedBytes,
		SizeBytes:            SizeBytes,
		FreeBytes:            FreeBytes,
		FragmentationPercent: FragmentationPercent,
		ReadOnly:             ReadOnly,
		FreeingBytes:         FreeingBytes,
		LeakedBytes:          LeakedBytes,
		DeduplicationRatio:   DeduplicationRatio,
		Snapshots:            Snapshots,
		Filesystems:          Filesystems,
		Volumes:              Volumes,
		UsedBytes:            UsedBytes,
		AvailableBytes:       AvailableBytes,
		WrittenBytes:         WrittenBytes,
		LogicalUsedBytes:     LogicalUsedBytes,
		QuotaBytes:           QuotaBytes,
	}
}

func (e *ZfsExporter) Describe(ch chan<- *prometheus.Desc) {
	ch <- e.ZfsExist
	ch <- e.ZfsExist
	ch <- e.AllocatedBytes
	ch <- e.SizeBytes
	ch <- e.FreeBytes
	ch <- e.FragmentationPercent
	ch <- e.ReadOnly
	ch <- e.FreeingBytes
	ch <- e.LeakedBytes
	ch <- e.DeduplicationRatio
	ch <- e.Snapshots
	ch <- e.Filesystems
	ch <- e.Volumes
	ch <- e.UsedBytes
	ch <- e.AvailableBytes
	ch <- e.WrittenBytes
	ch <- e.LogicalUsedBytes
	ch <- e.QuotaBytes
}

func (e *ZfsExporter) Collect(ch chan<- prometheus.Metric) {
	// log.Println("run here Collect")

	e.ZfsCollect(ch)
}

func (e *ZfsExporter) checkZFSFileSystem(ch chan<- prometheus.Metric) bool {
	isExists, err := CheckZFSFileSystem()
	if err != nil {
		log.Printf("failed to detect zfs filesystem : %v", err)
		ch <- prometheus.MustNewConstMetric(
			e.ZfsExist,
			prometheus.GaugeValue,
			0,
		)
		return false
	}
	if !isExists {
		ch <- prometheus.MustNewConstMetric(
			e.ZfsExist,
			prometheus.GaugeValue,
			0,
		)
		return false
	}
	ch <- prometheus.MustNewConstMetric(
		e.ZfsExist,
		prometheus.GaugeValue,
		1,
	)
	return true
}

func (e *ZfsExporter) collectPoolMetrics(poolName string, zpool *zfs.Zpool, ch chan<- prometheus.Metric) {
	labelsPool := []string{poolName}

	ch <- prometheus.MustNewConstMetric(
		e.AllocatedBytes,
		prometheus.GaugeValue,
		float64(zpool.Allocated),
		labelsPool...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.SizeBytes,
		prometheus.GaugeValue,
		float64(zpool.Size),
		labelsPool...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.FreeBytes,
		prometheus.GaugeValue,
		float64(zpool.Free),
		labelsPool...,
	)

	ds, err := zpool.Datasets()
	if err != nil {
		ch <- prometheus.NewInvalidMetric(
			e.Snapshots,
			err,
		)
		return
	}

	ch <- prometheus.MustNewConstMetric(
		e.Snapshots,
		prometheus.GaugeValue,
		float64(countDatasetsByType(ds, zfs.DatasetSnapshot)),
		labelsPool...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.Filesystems,
		prometheus.GaugeValue,
		float64(countDatasetsByType(ds, zfs.DatasetFilesystem)),
		labelsPool...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.Volumes,
		prometheus.GaugeValue,
		float64(countDatasetsByType(ds, zfs.DatasetVolume)),
		labelsPool...,
	)

	for _, d := range ds {
		e.collectDatasetMetrics(d, poolName, ch)
	}
}

func (e *ZfsExporter) collectDatasetMetrics(d *zfs.Dataset, poolName string, ch chan<- prometheus.Metric) {
	labelsDataset := []string{d.Name, poolName, d.Type}

	ch <- prometheus.MustNewConstMetric(
		e.UsedBytes,
		prometheus.GaugeValue,
		float64(d.Used),
		labelsDataset...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.AvailableBytes,
		prometheus.GaugeValue,
		float64(d.Avail),
		labelsDataset...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.WrittenBytes,
		prometheus.CounterValue,
		float64(d.Written),
		labelsDataset...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.LogicalUsedBytes,
		prometheus.GaugeValue,
		float64(d.Logicalused),
		labelsDataset...,
	)
	ch <- prometheus.MustNewConstMetric(
		e.QuotaBytes,
		prometheus.GaugeValue,
		float64(d.Quota),
		labelsDataset...,
	)
}

func (e *ZfsExporter) ZfsCollect(ch chan<- prometheus.Metric) {
	if !e.checkZFSFileSystem(ch) {
		return
	}

	pools, err := detectAllPoolNames()
	if err != nil {
		log.Printf("failed to retrieve all ZFS pool names: %v", err)
	}

	if len(pools) == 0 {
		log.Print("no ZFS pools detected, exiting")
	}

	for _, p := range pools {
		zpool, err := zfs.GetZpool(p)
		if err != nil {
			ch <- prometheus.NewInvalidMetric(e.SizeBytes, err)
			continue
		}
		e.collectPoolMetrics(p, zpool, ch)
	}
}

// CheckZFSFileSystem 检查当前系统是否存在 ZFS 文件系统类型
func CheckZFSFileSystem() (bool, error) {
	// 执行 mount 命令
	cmd := exec.Command("mount")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return false, err
	}

	// 检查输出中是否包含 "zfs"
	if strings.Contains(out.String(), "zfs") {
		return true, nil
	}
	return false, fmt.Errorf("zfs not found")
}

func detectAllPoolNames() ([]string, error) {
	pools, err := zfs.ListZpools()
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(pools))
	for _, p := range pools {
		names = append(names, p.Name)
	}

	return names, nil
}

func countDatasetsByType(ds []*zfs.Dataset, dsType string) int {
	var count int
	for _, d := range ds {
		if d.Type == dsType {
			count++
		}
	}

	return count
}
