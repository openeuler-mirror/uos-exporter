package main

import (
	"github.com/sirupsen/logrus"
	"nginx_rtmp_exporter/internal/server"
	"nginx_rtmp_exporter/pkg/logger"
)

func Run(name string, version string) error {
	logger.InitDefaultLog()
	s := server.NewServer(name, version)
	s.PrintVersion()
	err := s.SetUp()
	if err != nil {
		logrus.Errorf("SetUp error: %v", err)
		return err
	}
}
