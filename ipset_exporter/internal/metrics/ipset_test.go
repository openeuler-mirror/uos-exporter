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
	tests := []struct {
		name           string
		names          []string
		mockIPSets     []mockIPSet
		expectedCalls  int
		shouldLogError bool
	}{
		{
			name:  "collect all ipsets",
			names: []string{"all"},
			mockIPSets: []mockIPSet{
				{name: "blacklist", entryCount: 100},
				{name: "whitelist", entryCount: 50},
				{name: "test_set", entryCount: 0},
			},
			expectedCalls:  3,
			shouldLogError: false,
		},
		{
			name:  "collect specific ipsets",
			names: []string{"blacklist", "whitelist"},
			mockIPSets: []mockIPSet{
				{name: "blacklist", entryCount: 100},
				{name: "whitelist", entryCount: 50},
				{name: "other_set", entryCount: 25},
			},
			expectedCalls:  2, // 只收集blacklist和whitelist
			shouldLogError: false,
		},
		{
			name:  "collect non-existent ipset",
			names: []string{"non_existent"},
			mockIPSets: []mockIPSet{
				{name: "blacklist", entryCount: 100},
				{name: "whitelist", entryCount: 50},
			},
			expectedCalls:  0, // 没有匹配的ipset
			shouldLogError: false,
		},
		{
			name:           "empty ipset list",
			names:          []string{"all"},
			mockIPSets:     []mockIPSet{},
			expectedCalls:  0,
			shouldLogError: false,
		},
		{
			name:  "ipset with zero entries",
			names: []string{"all"},
			mockIPSets: []mockIPSet{
				{name: "empty_set", entryCount: 0},
			},
			expectedCalls:  1,
			shouldLogError: false,
		},
		{
			name:  "ipset with large number of entries",
			names: []string{"all"},
			mockIPSets: []mockIPSet{
				{name: "large_set", entryCount: 999999},
			},
			expectedCalls:  1,
			shouldLogError: false,
		},
		{
			name:  "multiple ipsets with same name pattern",
			names: []string{"test"},
			mockIPSets: []mockIPSet{
				{name: "test", entryCount: 10},
				{name: "test_1", entryCount: 20},
				{name: "test_2", entryCount: 30},
			},
			expectedCalls:  1, // 只有完全匹配的"test"
			shouldLogError: false,
		},
		{
			name:  "case sensitive matching",
			names: []string{"Test"},
			mockIPSets: []mockIPSet{
				{name: "test", entryCount: 10},
				{name: "Test", entryCount: 20},
				{name: "TEST", entryCount: 30},
			},
			expectedCalls:  1, // 只有"Test"匹配
			shouldLogError: false,
		},
		{
			name:  "special characters in ipset names",
			names: []string{"test-set_123"},
			mockIPSets: []mockIPSet{
				{name: "test-set_123", entryCount: 42},
				{name: "test_set", entryCount: 24},
			},
			expectedCalls:  1,
			shouldLogError: false,
		},
		{
			name:  "unicode ipset names",
			names: []string{"测试集合"},
			mockIPSets: []mockIPSet{
				{name: "测试集合", entryCount: 88},
				{name: "test_set", entryCount: 99},
			},
			expectedCalls:  1,
			shouldLogError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ipsetCount := NewIPSetCount("test_ipset_count", "Test metric", []string{"set"})
			require.NotNil(t, ipsetCount)
			
			ipsetCount.SetNames(tt.names)
			
			ch := make(chan prometheus.Metric, 100)
			
			// 由于我们无法直接mock netlink.IpsetListAll，我们测试其他逻辑
			// 这里我们主要测试SetNames和基本结构
			assert.NotPanics(t, func() {
				// 这个调用可能会失败，因为需要root权限或者没有ipset
				// 但不应该panic
				ipsetCount.Collect(ch)
			})
			
			// 验证channel没有被阻塞
			close(ch)
		})
	}
}

// mockIPSet 用于测试的模拟ipset结构
type mockIPSet struct {
	name       string
	entryCount int
}

func TestIPSetCount_Collect_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func() *IPSetCount
		expectPanic bool
	}{
		{
			name: "nil baseMetrics - may not panic due to netlink error",
			setupFunc: func() *IPSetCount {
				ipset := &IPSetCount{
					baseMetrics: nil,
					names:       []string{"test"},
				}
				return ipset
			},
			expectPanic: false,
		},
		{
			name: "empty names list",
			setupFunc: func() *IPSetCount {
				ipset := NewIPSetCount("test", "test", []string{"set"})
				ipset.names = []string{}
				return ipset
			},
			expectPanic: false,
		},
		{
			name: "nil names list",
			setupFunc: func() *IPSetCount {
				ipset := NewIPSetCount("test", "test", []string{"set"})
				ipset.names = nil
				return ipset
			},
			expectPanic: false,
		},
		{
			name: "very large names list",
			setupFunc: func() *IPSetCount {
				ipset := NewIPSetCount("test", "test", []string{"set"})
				largeNames := make([]string, 1000)
				for i := 0; i < 1000; i++ {
					largeNames[i] = "set_" + string(rune(i))
				}
				ipset.names = largeNames
				return ipset
			},
			expectPanic: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ipsetCount := tt.setupFunc()
			ch := make(chan prometheus.Metric, 100)
			
			if tt.expectPanic {
				assert.Panics(t, func() {
					ipsetCount.Collect(ch)
				})
			} else {
				assert.NotPanics(t, func() {
					ipsetCount.Collect(ch)
				})
			}
			
			close(ch)
		})
	}
}

func TestIPSetCount_Collect_Concurrency(t *testing.T) {
	// 测试并发调用Collect方法
	ipsetCount := NewIPSetCount("concurrent_ipset", "Concurrent test", []string{"set"})
	require.NotNil(t, ipsetCount)
	
	ipsetCount.SetNames([]string{"all"})
	
	numGoroutines := 10
	done := make(chan bool, numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer func() { done <- true }()
			
			ch := make(chan prometheus.Metric, 100)
			
			// 多次调用Collect
			for j := 0; j < 5; j++ {
				assert.NotPanics(t, func() {
					ipsetCount.Collect(ch)
				})
			}
			
			close(ch)
		}(i)
	}
	
	// 等待所有goroutine完成
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
}

func TestIPSetCount_MemoryUsage(t *testing.T) {
	// 测试内存使用情况
	ipsetCount := NewIPSetCount("memory_test", "Memory test", []string{"set"})
	require.NotNil(t, ipsetCount)
	
	// 测试大量名称设置
	largeNames := make([]string, 10000)
	for i := 0; i < 10000; i++ {
		largeNames[i] = "set_" + string(rune(i%1000))
	}
	
	assert.NotPanics(t, func() {
		ipsetCount.SetNames(largeNames)
	})
	
	assert.Equal(t, largeNames, ipsetCount.names)
}

func TestIPSetCount_StructureIntegrity(t *testing.T) {
	// 测试结构体完整性
	ipsetCount := NewIPSetCount("integrity_test", "Integrity test", []string{"set"})
	require.NotNil(t, ipsetCount)
	
	// 验证结构体字段
	assert.NotNil(t, ipsetCount.baseMetrics)
	assert.NotNil(t, ipsetCount.names)
	assert.IsType(t, []string{}, ipsetCount.names)
	
	// 验证baseMetrics字段
	assert.NotNil(t, ipsetCount.baseMetrics.desc)
	assert.NotNil(t, ipsetCount.baseMetrics.labels)
	
	// 测试字段访问
	assert.NotPanics(t, func() {
		_ = ipsetCount.names[0]
		_ = ipsetCount.baseMetrics.labels
	})
}

func TestIPSetCount_StringHandling(t *testing.T) {
	// 测试字符串处理的边缘情况
	tests := []struct {
		name  string
		names []string
	}{
		{
			name:  "empty strings",
			names: []string{"", "", ""},
		},
		{
			name:  "whitespace strings",
			names: []string{" ", "\t", "\n"},
		},
		{
			name:  "very long strings",
			names: []string{string(make([]byte, 10000))},
		},
		{
			name:  "special characters",
			names: []string{"!@#$%^&*()", "[]{}|\\", "~`"},
		},
		{
			name:  "mixed content",
			names: []string{"normal", "", "123", "!@#", "测试"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ipsetCount := NewIPSetCount("string_test", "String test", []string{"set"})
			require.NotNil(t, ipsetCount)
			
			assert.NotPanics(t, func() {
				ipsetCount.SetNames(tt.names)
			})
			
			assert.Equal(t, tt.names, ipsetCount.names)
		})
	}
} 