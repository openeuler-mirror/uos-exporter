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
}
