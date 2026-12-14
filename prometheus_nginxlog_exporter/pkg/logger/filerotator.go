package logger

import (
	"prometheus_nginxlog_exporter/pkg/utils"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	defaultMaxFiles = 5
)

type FileRotator struct {
	basePath  string
	maxSize   int64
	maxAge    time.Duration
	current   *os.File
	size      int64
	startTime time.Time
	keepFiles int
}

func NewFileRotator(basePath string, maxSize int64, maxAge time.Duration) *FileRotator {
	dir := filepath.Dir(basePath)
	_, err := os.Stat(dir)
	if os.IsNotExist(err) {
		_ = os.MkdirAll(dir, 0750)
	}
	return &FileRotator{
		basePath:  basePath,
		maxSize:   maxSize,
		maxAge:    maxAge,
		keepFiles: defaultMaxFiles,
	}
}

func (fr *FileRotator) Write(p []byte) (n int, err error) {
	err = fr.setupCurrent()
	if err != nil {
		return 0, err
	}
}
