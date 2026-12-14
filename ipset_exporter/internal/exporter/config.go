package exporter

import (
	"ipset_exporter/pkg/logger"
	"ipset_exporter/pkg/utils"
	"github.com/alecthomas/kingpin"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v2"
	"os"
	"time"
)

var (
	Configfile    *string
	DefaultConfig = Config{
		Logging: logger.Config{
			Level:   "info",
			LogPath: "/var/log/uos-exporter/ipset_exporter.log",
			MaxSize: "10MB",
			MaxAge:  time.Hour * 24 * 7},
		Address:     "0.0.0.0",
		Port:        9115,
		MetricsPath: "/metrics",
		IPSet: IPSetConfig{
			UpdateInterval: 15,
			Names:          []string{"all"},
		},
	}
)

func init() {
	Configfile = kingpin.Flag("config", "Configuration file").
		Short('c').
		Default("/etc/uos-exporter/ipset-exporter.yaml").
		String()
}

type IPSetConfig struct {
	UpdateInterval int      `yaml:"update_interval"`
	Names          []string `yaml:"names"`
}

type Config struct {
	Logging     logger.Config `yaml:"log"`
	Address     string        `yaml:"address"`
	Port        int           `yaml:"port"`
	MetricsPath string        `yaml:"metricsPath"`
	IPSet       IPSetConfig   `yaml:"ipset"`
}
