package converter

import (
	"testing"
)

func TestConvertSQLToInfluxQL_CountDistinct(t *testing.T) {
	converter := NewQueryConverter()

	tests := []struct {
		name     string
		sql      string
		tenantID string
		expected string
	}{
		{
			name:     "count distinct with group by time",
			sql:      `SELECT count(distinct("user_id")) FROM "cpu_usage" WHERE time > now() - 1h GROUP BY time(1m)`,
			tenantID: "tenant123",
			expected: `SELECT COUNT(DISTINCT("user_id")) FROM "cpu_usage" WHERE time > now() - 1h AND "tenant_id" = 'tenant123' GROUP BY time(1m)`,
		},
		{
			name:     "count distinct without space variation",
			sql:      `SELECT COUNT( DISTINCT ( "user_id" ) ) FROM "cpu_usage" GROUP BY time(5m)`,
			tenantID: "tenant456",
			expected: `SELECT COUNT(DISTINCT("user_id")) FROM "cpu_usage" WHERE "tenant_id" = 'tenant456' GROUP BY time(5m)`,
		},
		{
			name:     "simple mean query",
			sql:      `SELECT mean("value") FROM "cpu_usage" WHERE time > now() - 1h`,
			tenantID: "tenant123",
			expected: `SELECT mean("value") FROM "cpu_usage" WHERE time > now() - 1h AND "tenant_id" = 'tenant123'`,
		},
		{
			name:     "lowercase distinct",
			sql:      `SELECT count(distinct("host")) FROM "mem_usage" GROUP BY time(1h), "host`,
			tenantID: "tenant789",
			expected: `SELECT COUNT(DISTINCT("host")) FROM "mem_usage" WHERE "tenant_id" = 'tenant789' GROUP BY time(1h), "host"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.ConvertSQLToInfluxQL(tt.sql, tt.tenantID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("expected:\n%s\n\nGot:\n%s", tt.expected, result)
			}
		})
	}
}

func TestFixNestedAggregateFunctions(t *testing.T) {
	converter := NewQueryConverter()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "count distinct lowercase",
			input:    `count(distinct("user_id"))`,
			expected: `COUNT(DISTINCT("user_id"))`,
		},
		{
			name:     "count distinct mixed case",
			input:    `COUNT(distinct("value"))`,
			expected: `COUNT(DISTINCT("value"))`,
		},
		{
			name:     "count distinct with spaces",
			input:    `count( distinct( "id" ) )`,
			expected: `COUNT(DISTINCT( "id" ) )`,
		},
		{
			name:     "sum distinct",
			input:    `sum(distinct("value"))`,
			expected: `SUM(DISTINCT("value"))`,
		},
		{
			name:     "avg distinct",
			input:    `avg(distinct("value"))`,
			expected: `AVG(DISTINCT("value"))`,
		},
		{
			name:     "multiple functions",
			input:    `count(distinct("user_id")), mean("value")`,
			expected: `COUNT(DISTINCT("user_id")), mean("value")`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.fixNestedAggregateFunctions(tt.input)
			if result != tt.expected {
				t.Errorf("expected:\n%s\n\nGot:\n%s", tt.expected, result)
			}
		})
	}
}

func TestFixGroupByTimeWindow(t *testing.T) {
	converter := NewQueryConverter()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "time 1m",
			input:    `time(1m)`,
			expected: `time(1m)`,
		},
		{
			name:     "time with spaces",
			input:    `time ( 5m )`,
			expected: `time(5m)`,
		},
		{
			name:     "time 1h with tag",
			input:    `time( 1h ), "host"`,
			expected: `time(1h), "host"`,
		},
		{
			name:     "time 1d",
			input:    `time( 1d )`,
			expected: `time(1d)`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.fixGroupByTimeWindow(tt.input)
			if result != tt.expected {
				t.Errorf("expected:\n%s\n\nGot:\n%s", tt.expected, result)
			}
		})
	}
}
