package metrics

import (
	"ipset_exporter/internal/exporter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/vishvananda/netlink"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
)

var ipsetCollector *IPSetCount

func init() {
	ipsetCollector = NewIPSetCount("ipset_count",
		"The total number of ipset entries",
		[]string{"set"})
	exporter.Register(ipsetCollector)
}

type IPSetCount struct {
	*baseMetrics
	names []string
}

func NewIPSetCount(fqname, help string, labels []string) *IPSetCount {
	return &IPSetCount{
		baseMetrics: NewMetrics(fqname, help, labels),
		names:       []string{"all"}, // 默认收集所有ipset
	}
}

// SetNames 设置要收集的ipset名称列表
func (isc *IPSetCount) SetNames(names []string) {
	if len(names) > 0 {
		isc.names = names
	}
}

// GetCollector 获取全局的ipset收集器实例
func GetIPSetCollector() *IPSetCount {
	return ipsetCollector
}

func (isc *IPSetCount) Collect(ch chan<- prometheus.Metric) {
	ipsetList, err := netlink.IpsetListAll()
	if err != nil {
		log.WithError(err).Error("Failed to list ipsets")
		return
	}

	for _, ipset := range ipsetList {
		// 如果ipset名称在配置的名称列表中，或者列表包含"all"
		if lo.Contains(isc.names, ipset.SetName) || lo.Contains(isc.names, "all") {
			log.WithFields(log.Fields{
				"set":     ipset.SetName,
				"entries": len(ipset.Entries),
			}).Debug("Collecting ipset metrics")
			
			isc.baseMetrics.collect(ch, float64(len(ipset.Entries)), []string{ipset.SetName})
		}
	}
} 