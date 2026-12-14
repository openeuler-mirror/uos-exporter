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

func createTestCollector(t *testing.T, files []string) *OSReleaseCollector {
	t.Helper()
	c := &OSReleaseCollector{
		osReleaseFiles:  files,
		refreshInterval: 1 * time.Millisecond,
		logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	c.initializeDescriptors()
	return c
}

func mockTimeParse(layout, value string) (time.Time, error) {
	if value == "invalid" {
		return time.Time{}, errors.New("invalid date")
	}
	return time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC), nil
}

func TestOSReleaseCollector_LoadOSData(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		fileType    string
		expected    OSRelease
		expectError bool
	}{
		{
			name:     "env file basic",
			fileType: "env",
			content: `NAME="TestOS"
ID=testos
VERSION="1.2.3"
VERSION_ID="1.2.3"`,
			expected: OSRelease{
				Name:      "TestOS",
				ID:        "testos",
				Version:   "1.2.3",
				VersionID: "1.2.3",
			},
		},
		{
			name:     "env file with quotes",
			fileType: "env",
			content: `NAME="Pretty OS"
PRETTY_NAME="Pretty OS"
VERSION="Version 1.0"
HOME_URL="https://example.com"`,
			expected: OSRelease{
				Name:       "Pretty OS",
				PrettyName: "Pretty OS",
				Version:    "Version 1.0",
				HomeURL:    "https://example.com",
			},
		},
		{
			name:     "plist file",
			fileType: "plist",
			content: `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>ProductName</key>
	<string>MacOS</string>
	<key>ProductVersion</key>
	<string>14.0</string>
	<key>ProductBuildVersion</key>
	<string>23A344</string>
</dict>
</plist>`,
			expected: OSRelease{
				Name:      "MacOS",
				Version:   "14.0",
				VersionID: "14.0",
				BuildID:   "23A344",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suffix := ""
			switch tt.fileType {
			case "env":
				suffix = "os-release"
			case "plist":
				suffix = "SystemVersion.plist"
			}
			
			filename := createTempFile(t, tt.content, suffix)
			defer os.Remove(filename)

			c := createTestCollector(t, []string{filename})
			err := c.loadOSData()
			
			if tt.expectError {
				require.Error(t, err)
				return
			}
			
			require.NoError(t, err)
			require.NotNil(t, c.osData, "osData should not be nil")

			c.dataMutex.RLock()
			defer c.dataMutex.RUnlock()

			assert.Equal(t, tt.expected.Name, c.osData.Name)
			assert.Equal(t, tt.expected.Version, c.osData.Version)
		})
	}
	t.Run("file not found", func(t *testing.T) {
		c := createTestCollector(t, []string{"/non/existent/file"})
		err := c.loadOSData()
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNoDataFound) || strings.Contains(err.Error(), "all attempts"))
	})
	t.Run("unsupported file type", func(t *testing.T) {
		filename := createTempFile(t, "not valid plist xml", "SystemVersion.plist")
		defer os.Remove(filename)

		c := createTestCollector(t, []string{filename})
		err := c.loadOSData()
		require.Error(t, err)
	})
}
