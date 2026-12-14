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
}
