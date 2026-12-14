package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"nginx_rtmp_exporter/pkg/utils"
)

var defaultMaxFiles = 5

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
		if err := os.MkdirAll(dir, 0o750); err != nil {
			fmt.Printf("Warning: failed to create directory %s: %v\n", dir, err)
		}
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
