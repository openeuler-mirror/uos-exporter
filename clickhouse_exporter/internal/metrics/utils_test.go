package metrics

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetricName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"metric.name", "metric_name"},
		{"metric_name", "metric_name"},
	}
	for _, tt := range tests {
		result := metricName(tt.input)
		if result != tt.expected {
			t.Errorf("metricName(%s) = %s; expected %s", tt.input, result, tt.expected)
		}
	}
}

func TestParseNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
		err      error
	}{
		{"123.45", 123.45, nil},
		{"invalid", 0, errors.New("invalid number")},
	}
	for _, tt := range tests {
		result, err := parseNumber(tt.input)
		if err != nil && tt.err == nil {
			t.Errorf("parseNumber(%s) returned unexpected error: %v", tt.input, err)
		}
		if result != tt.expected {
			t.Errorf("parseNumber(%s) = %f; expected %f", tt.input, result, tt.expected)
		}
	}
}

func TestHandleResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/success" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("success"))
		} else if r.URL.Path == "/error" {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("error"))
		}
	}))
	defer ts.Close()
	tests := []struct {
		uri      string
		expected []byte
		err      error
	}{
		{ts.URL + "/success", []byte("success"), nil},
		{ts.URL + "/error", nil, errors.New("status 500 Internal Server Error (500): error")},
	}
}
