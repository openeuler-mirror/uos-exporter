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
}
