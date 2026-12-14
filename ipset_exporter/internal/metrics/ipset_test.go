package metrics

import (
	"testing"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIPSetCount(t *testing.T) {
	tests := []struct {
		name     string
		fqname   string
		help     string
		labels   []string
		wantNil  bool
	}{
		{
			name:    "valid ipset count creation",
			fqname:  "ipset_count",
			help:    "The total number of ipset entries",
			labels:  []string{"set"},
			wantNil: false,
		},
		{
			name:    "empty fqname",
			fqname:  "",
			help:    "Test help",
			labels:  []string{"set"},
			wantNil: false,
		},
		{
			name:    "empty help",
			fqname:  "test_ipset",
			help:    "",
			labels:  []string{"set"},
			wantNil: false,
		},
		{
			name:    "nil labels",
			fqname:  "test_ipset",
			help:    "Test help",
			labels:  nil,
			wantNil: false,
		},
		{
			name:    "empty labels",
			fqname:  "test_ipset",
			help:    "Test help",
			labels:  []string{},
			wantNil: false,
		},
		{
			name:    "multiple labels",
			fqname:  "multi_label_ipset",
			help:    "Multi label ipset metric",
			labels:  []string{"set", "type", "family"},
			wantNil: false,
		},
		{
			name:    "long metric name",
			fqname:  "very_long_ipset_metric_name_that_exceeds_normal_expectations",
			help:    "Long metric name test",
			labels:  []string{"set"},
			wantNil: false,
		},
		{
			name:    "special characters in metric name",
			fqname:  "ipset_count_with_underscores_and_numbers_123",
			help:    "Special chars test",
			labels:  []string{"set_name"},
			wantNil: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewIPSetCount(tt.fqname, tt.help, tt.labels)
			
			if tt.wantNil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.NotNil(t, result.baseMetrics)
				assert.Equal(t, []string{"all"}, result.names) // 默认值
			}
		})
	}
}

func TestIPSetCount_SetNames(t *testing.T) {
	tests := []struct {
		name          string
		initialNames  []string
		newNames      []string
		expectedNames []string
	}{
		{
			name:          "set valid names",
			initialNames:  []string{"all"},
			newNames:      []string{"blacklist", "whitelist"},
			expectedNames: []string{"blacklist", "whitelist"},
		},
		{
			name:          "set empty names",
			initialNames:  []string{"all"},
			newNames:      []string{},
			expectedNames: []string{"all"}, // 应该保持原值
		},
		{
			name:          "set nil names",
			initialNames:  []string{"all"},
			newNames:      nil,
			expectedNames: []string{"all"}, // 应该保持原值
		},
		{
			name:          "set single name",
			initialNames:  []string{"all"},
			newNames:      []string{"my_blacklist"},
			expectedNames: []string{"my_blacklist"},
		},
		{
			name:          "set multiple names",
			initialNames:  []string{"all"},
			newNames:      []string{"list1", "list2", "list3", "list4"},
			expectedNames: []string{"list1", "list2", "list3", "list4"},
		},
		{
			name:          "set names with special characters",
			initialNames:  []string{"all"},
			newNames:      []string{"black_list", "white-list", "test123"},
			expectedNames: []string{"black_list", "white-list", "test123"},
		},
		{
			name:          "set names with unicode",
			initialNames:  []string{"all"},
			newNames:      []string{"黑名单", "白名单"},
			expectedNames: []string{"黑名单", "白名单"},
		},
		{
			name:          "set very long names",
			initialNames:  []string{"all"},
			newNames:      []string{"very_long_ipset_name_that_exceeds_normal_length_expectations_for_testing_purposes"},
			expectedNames: []string{"very_long_ipset_name_that_exceeds_normal_length_expectations_for_testing_purposes"},
		},
		{
			name:          "replace existing names",
			initialNames:  []string{"old1", "old2"},
			newNames:      []string{"new1", "new2", "new3"},
			expectedNames: []string{"new1", "new2", "new3"},
		},
		{
			name:          "set duplicate names",
			initialNames:  []string{"all"},
			newNames:      []string{"test", "test", "test"},
			expectedNames: []string{"test", "test", "test"}, // 允许重复
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ipsetCount := NewIPSetCount("test_metric", "Test help", []string{"set"})
			require.NotNil(t, ipsetCount)
			
			// 设置初始名称
			ipsetCount.names = tt.initialNames
			
			// 调用SetNames
			ipsetCount.SetNames(tt.newNames)
			
			// 验证结果
			assert.Equal(t, tt.expectedNames, ipsetCount.names)
		})
	}
}

func TestGetIPSetCollector(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "get global collector",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			collector := GetIPSetCollector()
			assert.NotNil(t, collector)
			assert.IsType(t, &IPSetCount{}, collector)
		})
	}
}

func TestIPSetCount_Collect_MockNetlink(t *testing.T) {
	// 这些测试模拟不同的netlink响应场景
}
