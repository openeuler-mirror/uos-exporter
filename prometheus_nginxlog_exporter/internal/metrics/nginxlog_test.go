package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/consul/api"
)

func TestGetDefault(t *testing.T) {
    tests := []struct {
        name         string
        value        string
        defaultValue string
        expected     string
    }{
        {"non-empty value", "actual", "default", "actual"},
        {"empty value", "", "default", "default"},
        {"both empty", "", "", ""},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := GetDefaultValue(tt.value, tt.defaultValue); got != tt.expected {
                t.Errorf("getDefault() = %v, want %v", got, tt.expected)
            }
        })
    }
}

func TestCreateConsulClient(t *testing.T) {
	consulSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/status/leader" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`"127.0.0.1:8300"`))
			return
		}
		http.NotFound(w, r)
	}))
	defer consulSrv.Close()
	validConfig := &api.Config{
		Address: strings.TrimPrefix(consulSrv.URL, "http://"),
		Scheme:  "http",
	}
	tests := []struct {
		name        string
		config      *api.Config
		wantErr     bool
		errContains string
	}{
		{
			name:        "nil config",
			config:      nil,
			wantErr:     true,
			errContains: "cannot be nil",
		},
		{
			name:    "valid config",
			config:  validConfig,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
            got, err := createConsulClient(tt.config)
            if (err != nil) != tt.wantErr {
                t.Errorf("createConsulClient() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if tt.wantErr && !strings.Contains(err.Error(), tt.errContains) {
                t.Errorf("createConsulClient() error = %v, should contain %v", err, tt.errContains)
            }
            if !tt.wantErr && got == nil {
                t.Error("createConsulClient() returned nil client on success")
            }
        })
    }
}

func TestInitConsulConfig(t *testing.T) {
    // Test cases
}
