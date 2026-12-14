package metrics

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"nginx_rtmp_exporter/internal/exporter"

	"github.com/alecthomas/kingpin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

var statURL = kingpin.Flag("stat_url", "STAT URL to fetch NGINX-RTMP status").
		
func init() {
	// 注册 Prometheus 采集器
	exporter.Register(
		NewNginxRtmpCollector(),
	)
	// prometheus.MustRegister(NewNginxRtmpCollector("http://localhost:1935/stat"))
}

type MyInt int

func (i *MyInt) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	if s == "" || s == "\n\n" {
		*i = 0
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	*i = MyInt(n)
	return nil
}

// RtmpStat 定义用于解析 XML 的结构体
type RtmpStat struct {
	NginxVersion string       `xml:"nginx_version"`
	Uptime       MyInt        `xml:"uptime"`
	Naccepted    MyInt        `xml:"naccepted"`
	BwIn         MyInt        `xml:"bw_in"`
	BytesIn      MyInt        `xml:"bytes_in"`
	BwOut        MyInt        `xml:"bw_out"`
	BytesOut     MyInt        `xml:"bytes_out"`
	Server       []ServerStat `xml:"server"`
}

type ServerStat struct {
	Application []ApplicationStat `xml:"application"`
}

type ApplicationStat struct {
	Name       string       `xml:"name"`
	Live       MyInt        `xml:"live"`
	Nclients   MyInt        `xml:"nclients"`
	Publishing MyInt        `xml:"publishing"`
	Active     []StreamStat `xml:"active>stream"`
}

type StreamStat struct {
	Name     string       `xml:"name"`
	Time     MyInt        `xml:"time"`
	BwIn     MyInt        `xml:"bw_in"`
	BytesIn  MyInt        `xml:"bytes_in"`
	BwOut    MyInt        `xml:"bw_out"`
	BytesOut MyInt        `xml:"bytes_out"`
	BwAudio  MyInt        `xml:"bw_audio"`
	BwVideo  MyInt        `xml:"bw_video"`
	Clients  []ClientStat `xml:"client"`
}

type ClientStat struct {
	ID      MyInt  `xml:"id"`
	Address string `xml:"address"`
	Time    MyInt  `xml:"time"`
	Dropped MyInt  `xml:"dropped"`
}

// NginxRtmpCollector 定义用于收集 NGINX-RTMP 指标的结构体
type NginxRtmpCollector struct {
	metrics map[string]*baseMetrics
	statURL string
}

// NewNginxRtmpCollector 创建一个新的 NginxRtmpCollector
func NewNginxRtmpCollector() *NginxRtmpCollector {
	collector := &NginxRtmpCollector{
		statURL: *statURL,
		metrics: make(map[string]*baseMetrics),
	}
	// 初始化所有指标
	collector.metrics["uptime"] = NewMetrics(
		"nginx_rtmp_uptime_seconds",
		"Uptime of the NGINX-RTMP server in seconds",
		nil,
	)
	collector.metrics["naccepted"] = NewMetrics(
		"nginx_rtmp_accepted_connections_total",
		"Total number of accepted connections",
		nil,
	)
	collector.metrics["bw_in"] = NewMetrics(
		"nginx_rtmp_bandwidth_in_bytes_per_second",
		"Incoming bandwidth in bytes per second",
		nil,
	)
	collector.metrics["bytes_in"] = NewMetrics(
		"nginx_rtmp_bytes_in_total",
		"Total incoming bytes",
		nil,
	)
	collector.metrics["bw_out"] = NewMetrics(
		"nginx_rtmp_bandwidth_out_bytes_per_second",
		"Outgoing bandwidth in bytes per second",
		nil,
	)
	collector.metrics["bytes_out"] = NewMetrics(
		"nginx_rtmp_bytes_out_total",
		"Total outgoing bytes",
		nil,
	)
	collector.metrics["clients"] = NewMetrics(
		"nginx_rtmp_clients",
		"Number of clients connected to each stream",
		[]string{"application", "stream"},
	)
	collector.metrics["stream_bandwidth"] = NewMetrics(
		"nginx_rtmp_stream_bandwidth_bytes_per_second",
		"Bandwidth usage for each stream",
		[]string{"application", "stream", "type"},
	)
	return collector
}

// Collect 实现 prometheus.Collector 接口
func (c *NginxRtmpCollector) Collect(ch chan<- prometheus.Metric) {
	// supported, err := checkNginxRTMPModule()
	// if err != nil {
	// 	logrus.Errorf(
	// 		"Failed to check NGINX-RTMP module: %v",
	// 		err,
	// 	)
	// 	return
	// }
	// if !supported {
	// 	logrus.Warn("NGINX-RTMP module is not enabled")
	// 	return
	// }
	// 读取 rtmp_stat 数据
	data, err := c.fetchStatData()
}
