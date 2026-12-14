package metrics

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var timeParse = time.Parse

type errorReader struct {
	err error
}

func createTempFile(t *testing.T, content string, suffix string) string {
	t.Helper()
	pattern := "test-*"
	if suffix != "" {
		pattern += suffix
	}
	file, err := os.CreateTemp("", pattern)
	require.NoError(t, err)
	defer file.Close()
	_, err = file.WriteString(content)
	require.NoError(t, err)
	return file.Name()
}
