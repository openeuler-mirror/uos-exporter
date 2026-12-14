package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchStatData(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`<rtmp></rtmp>`))
			},
		),
	)
	defer server.Close()

	collector := &NginxRtmpCollector{statURL: server.URL}

	t.Run(
		"Valid URL and Response",
		func(t *testing.T) {
			stat, err := collector.fetchStatData()
			require.NoError(t, err)
			assert.NotNil(t, stat)
		},
	)

	t.Run(
		"Invalid URL Scheme",
		func(t *testing.T) {
			collector.statURL = "http://invalid-url"
			stat, err := collector.fetchStatData()
			assert.Error(t, err)
			assert.Nil(t, stat)
		},
	)

	t.Run(
		"HTTP Request Failure",
		func(t *testing.T) {
			collector.statURL = "https://nonexistent-url"
			stat, err := collector.fetchStatData()
			assert.Error(t, err)
			assert.Nil(t, stat)
		},
	)

	t.Run(
		"Non-200 Status Code",
		func(t *testing.T) {
			server.Config.Handler = http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNotFound)
				},
			)
			stat, err := collector.fetchStatData()
			assert.Error(t, err)
			assert.Nil(t, stat)
		},
	)

	t.Run(
		"XML Parsing Failure",
		func(t *testing.T) {
			server.Config.Handler = http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/xml")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`invalid xml`))
				},
			)
			stat, err := collector.fetchStatData()
			assert.Error(t, err)
			assert.Nil(t, stat)
		},
	)
}
