package logger

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestFileRotator(t *testing.T) {
	basePath := "test.log"
	maxSize := int64(100) // 100 bytes
	maxAge := time.Second * 10
	fr := NewFileRotator(basePath, maxSize, maxAge)
}
