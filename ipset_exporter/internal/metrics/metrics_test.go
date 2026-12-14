package metrics

import (
	"testing"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestName(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{
			name:     "default name",
			expected: "ipset_exporter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, Name)
		})
	}
}

func TestVersion(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{
			name:     "default version",
			expected: "1.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, Version)
		})
	}
}

func TestNewMetrics(t *testing.T) {
	tests := []struct {
		name     string
		fqname   string
		help     string
		labels   []string
		wantNil  bool
	}{
		{
			name:    "valid metrics creation",
			fqname:  "test_metric",
			help:    "Test metric help",
			labels:  []string{"label1", "label2"},
			wantNil: false,
		},
		{
			name:    "empty fqname",
			fqname:  "",
			help:    "Test metric help",
			labels:  []string{"label1"},
			wantNil: false,
		},
		{
			name:    "empty help",
			fqname:  "test_metric",
			help:    "",
			labels:  []string{"label1"},
			wantNil: false,
		},
		{
			name:    "nil labels",
			fqname:  "test_metric",
			help:    "Test metric help",
			labels:  nil,
			wantNil: false,
		},
		{
			name:    "empty labels",
			fqname:  "test_metric",
			help:    "Test metric help",
			labels:  []string{},
			wantNil: false,
		},
		{
			name:    "single label",
			fqname:  "single_label_metric",
			help:    "Single label metric",
			labels:  []string{"single"},
			wantNil: false,
		},
		{
			name:    "multiple labels",
			fqname:  "multi_label_metric",
			help:    "Multi label metric",
			labels:  []string{"label1", "label2", "label3", "label4"},
			wantNil: false,
		},
		{
			name:    "special characters in fqname",
			fqname:  "test_metric_with_underscores",
			help:    "Test metric with special chars",
			labels:  []string{"label_with_underscore"},
			wantNil: false,
		},
		{
			name:    "long fqname",
			fqname:  "very_long_metric_name_that_exceeds_normal_length_expectations",
			help:    "Very long metric name test",
			labels:  []string{"long_label_name"},
			wantNil: false,
		},
		{
			name:    "long help text",
			fqname:  "test_metric",
			help:    "This is a very long help text that describes the metric in great detail and provides comprehensive information about what this metric measures and how it should be interpreted by users",
			labels:  []string{"label1"},
			wantNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewMetrics(tt.fqname, tt.help, tt.labels)
			
			if tt.wantNil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.NotNil(t, result.desc)
				assert.Equal(t, tt.labels, result.labels)
			}
		})
	}
}

func TestBaseMetrics_Collect(t *testing.T) {
	tests := []struct {
		name        string
		fqname      string
		help        string
		labels      []string
		value       float64
		labelValues []string
		expectPanic bool
	}{
		{
			name:        "valid collect with single label",
			fqname:      "test_metric",
			help:        "Test metric",
			labels:      []string{"label1"},
			value:       42.0,
			labelValues: []string{"value1"},
			expectPanic: false,
		},
		{
			name:        "valid collect with multiple labels",
			fqname:      "test_metric_multi",
			help:        "Test metric with multiple labels",
			labels:      []string{"label1", "label2", "label3"},
			value:       123.456,
			labelValues: []string{"value1", "value2", "value3"},
			expectPanic: false,
		},
		{
			name:        "zero value",
			fqname:      "zero_metric",
			help:        "Zero value metric",
			labels:      []string{"label1"},
			value:       0.0,
			labelValues: []string{"zero"},
			expectPanic: false,
		},
		{
			name:        "negative value",
			fqname:      "negative_metric",
			help:        "Negative value metric",
			labels:      []string{"label1"},
			value:       -42.5,
			labelValues: []string{"negative"},
			expectPanic: false,
		},
		{
			name:        "large value",
			fqname:      "large_metric",
			help:        "Large value metric",
			labels:      []string{"label1"},
			value:       999999999.999,
			labelValues: []string{"large"},
			expectPanic: false,
		},
		{
			name:        "small decimal value",
			fqname:      "small_metric",
			help:        "Small decimal metric",
			labels:      []string{"label1"},
			value:       0.000001,
			labelValues: []string{"small"},
			expectPanic: false,
		},
		{
			name:        "no labels",
			fqname:      "no_label_metric",
			help:        "No label metric",
			labels:      []string{},
			value:       100.0,
			labelValues: []string{},
			expectPanic: false,
		},
		{
			name:        "empty label values",
			fqname:      "empty_label_metric",
			help:        "Empty label values metric",
			labels:      []string{"label1", "label2"},
			value:       50.0,
			labelValues: []string{"", ""},
			expectPanic: false,
		},
		{
			name:        "special characters in label values",
			fqname:      "special_char_metric",
			help:        "Special characters in label values",
			labels:      []string{"label1"},
			value:       75.0,
			labelValues: []string{"value_with_underscore"},
			expectPanic: false,
		},
		{
			name:        "unicode in label values",
			fqname:      "unicode_metric",
			help:        "Unicode in label values",
			labels:      []string{"label1"},
			value:       88.0,
			labelValues: []string{"测试值"},
			expectPanic: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseMetrics := NewMetrics(tt.fqname, tt.help, tt.labels)
			require.NotNil(t, baseMetrics)

			ch := make(chan prometheus.Metric, 1)

			if tt.expectPanic {
				assert.Panics(t, func() {
					baseMetrics.collect(ch, tt.value, tt.labelValues)
				})
			} else {
				assert.NotPanics(t, func() {
					baseMetrics.collect(ch, tt.value, tt.labelValues)
				})

				// 验证是否有metric被发送到channel
				select {
				case metric := <-ch:
					assert.NotNil(t, metric)
				default:
					t.Error("Expected metric to be sent to channel")
				}
			}
		})
	}
}

func TestBaseMetrics_CollectConcurrency(t *testing.T) {
	// 测试并发收集指标
	baseMetrics := NewMetrics("concurrent_metric", "Concurrent test metric", []string{"worker"})
	require.NotNil(t, baseMetrics)

	ch := make(chan prometheus.Metric, 100)
	
	// 启动多个goroutine并发收集指标
	numWorkers := 10
	done := make(chan bool, numWorkers)

	for i := 0; i < numWorkers; i++ {
		go func(workerID int) {
			defer func() { done <- true }()
			for j := 0; j < 10; j++ {
				baseMetrics.collect(ch, float64(workerID*10+j), []string{string(rune('A' + workerID))})
			}
		}(i)
	}

	// 等待所有worker完成
	for i := 0; i < numWorkers; i++ {
		<-done
	}

	// 验证收集到的指标数量
	close(ch)
	count := 0
	for range ch {
		count++
	}
	
	expectedCount := numWorkers * 10
	assert.Equal(t, expectedCount, count, "Expected %d metrics, got %d", expectedCount, count)
}

func TestBaseMetrics_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func() *baseMetrics
		value       float64
		labelValues []string
		shouldPanic bool
	}{
		{
			name: "mismatched label count - more values than labels",
			setupFunc: func() *baseMetrics {
				return NewMetrics("mismatch_metric", "Mismatch test", []string{"label1"})
			},
			value:       42.0,
			labelValues: []string{"value1", "value2"},
			shouldPanic: true,
		},
		{
			name: "mismatched label count - fewer values than labels",
			setupFunc: func() *baseMetrics {
				return NewMetrics("mismatch_metric2", "Mismatch test 2", []string{"label1", "label2"})
			},
			value:       42.0,
			labelValues: []string{"value1"},
			shouldPanic: true,
		},
		{
			name: "infinity value",
			setupFunc: func() *baseMetrics {
				return NewMetrics("infinity_metric", "Infinity test", []string{"label1"})
			},
			value:       float64(999999999999999999999.0) * float64(999999999999999999999.0),
			labelValues: []string{"inf"},
			shouldPanic: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseMetrics := tt.setupFunc()
			require.NotNil(t, baseMetrics)

			ch := make(chan prometheus.Metric, 1)

			if tt.shouldPanic {
				assert.Panics(t, func() {
					baseMetrics.collect(ch, tt.value, tt.labelValues)
				})
			} else {
				assert.NotPanics(t, func() {
					baseMetrics.collect(ch, tt.value, tt.labelValues)
				})
			}
		})
	}
} 