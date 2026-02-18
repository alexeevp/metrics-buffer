package metricsbuffer

import (
	"sync"
	"testing"
	"time"
)

func TestNewCollector(t *testing.T) {
	c := NewCollector()
	if c == nil {
		t.Fatal("NewCollector() returned nil")
	}
	if c.buffer == nil {
		t.Fatal("NewCollector() created collector with nil buffer")
	}
}

func TestCollector_Record(t *testing.T) {
	c := NewCollector()

	c.Record("test_metric", 100*time.Millisecond)

	if len(c.buffer) != 1 {
		t.Errorf("Expected 1 metric, got %d", len(c.buffer))
	}

	if c.buffer[0].MetricType != "test_metric" {
		t.Errorf("Expected metric type 'test_metric', got '%s'", c.buffer[0].MetricType)
	}

	if c.buffer[0].Duration != 100*time.Millisecond {
		t.Errorf("Expected duration 100ms, got %v", c.buffer[0].Duration)
	}
}

func TestCollector_Flush(t *testing.T) {
	c := NewCollector()

	c.Record("metric1", 100*time.Millisecond)
	c.Record("metric2", 200*time.Millisecond)

	metrics := c.Flush()

	if len(metrics) != 2 {
		t.Errorf("Expected 2 metrics, got %d", len(metrics))
	}

	// Buffer should be cleared after flush
	if len(c.buffer) != 0 {
		t.Errorf("Expected buffer to be empty after flush, got %d metrics", len(c.buffer))
	}
}

func TestCollector_Flush_Empty(t *testing.T) {
	c := NewCollector()

	metrics := c.Flush()

	if len(metrics) != 0 {
		t.Errorf("Expected 0 metrics from empty collector, got %d", len(metrics))
	}
}

func TestCollector_Record_Concurrent(t *testing.T) {
	c := NewCollector()

	var wg sync.WaitGroup
	numGoroutines := 10
	metricsPerGoroutine := 100

	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < metricsPerGoroutine; j++ {
				c.Record("concurrent_metric", time.Millisecond)
			}
		}()
	}

	wg.Wait()

	metrics := c.Flush()
	expected := numGoroutines * metricsPerGoroutine
	if len(metrics) != expected {
		t.Errorf("Expected %d metrics, got %d", expected, len(metrics))
	}
}

func TestGroupByType(t *testing.T) {
	metrics := []RawMetric{
		{MetricType: "llm", Duration: 100 * time.Millisecond},
		{MetricType: "db", Duration: 50 * time.Millisecond},
		{MetricType: "llm", Duration: 150 * time.Millisecond},
		{MetricType: "cache", Duration: 10 * time.Millisecond},
		{MetricType: "db", Duration: 75 * time.Millisecond},
	}

	grouped := GroupByType(metrics)

	if len(grouped) != 3 {
		t.Errorf("Expected 3 groups, got %d", len(grouped))
	}

	if len(grouped["llm"]) != 2 {
		t.Errorf("Expected 2 LLM metrics, got %d", len(grouped["llm"]))
	}

	if len(grouped["db"]) != 2 {
		t.Errorf("Expected 2 DB metrics, got %d", len(grouped["db"]))
	}

	if len(grouped["cache"]) != 1 {
		t.Errorf("Expected 1 cache metric, got %d", len(grouped["cache"]))
	}
}

func TestGroupByType_Empty(t *testing.T) {
	metrics := []RawMetric{}

	grouped := GroupByType(metrics)

	if len(grouped) != 0 {
		t.Errorf("Expected empty map, got %d groups", len(grouped))
	}
}

func TestAggregate_Empty(t *testing.T) {
	metrics := []RawMetric{}

	result := Aggregate(metrics)

	if result.Count != 0 {
		t.Errorf("Expected Count=0, got %d", result.Count)
	}
	if result.Avg != 0 {
		t.Errorf("Expected Avg=0, got %f", result.Avg)
	}
}

func TestAggregate_SingleMetric(t *testing.T) {
	metrics := []RawMetric{
		{Duration: 100 * time.Millisecond},
	}

	result := Aggregate(metrics)

	if result.Count != 1 {
		t.Errorf("Expected Count=1, got %d", result.Count)
	}
	if result.Avg != 100.0 {
		t.Errorf("Expected Avg=100.0, got %f", result.Avg)
	}
	if result.Min != 100.0 {
		t.Errorf("Expected Min=100.0, got %f", result.Min)
	}
	if result.Max != 100.0 {
		t.Errorf("Expected Max=100.0, got %f", result.Max)
	}
}

func TestAggregate_MultipleMetrics(t *testing.T) {
	metrics := []RawMetric{
		{Duration: 100 * time.Millisecond},
		{Duration: 200 * time.Millisecond},
		{Duration: 300 * time.Millisecond},
		{Duration: 400 * time.Millisecond},
		{Duration: 500 * time.Millisecond},
	}

	result := Aggregate(metrics)

	if result.Count != 5 {
		t.Errorf("Expected Count=5, got %d", result.Count)
	}

	// Average: (100+200+300+400+500)/5 = 300
	if result.Avg != 300.0 {
		t.Errorf("Expected Avg=300.0, got %f", result.Avg)
	}

	if result.Min != 100.0 {
		t.Errorf("Expected Min=100.0, got %f", result.Min)
	}

	if result.Max != 500.0 {
		t.Errorf("Expected Max=500.0, got %f", result.Max)
	}

	// P50 (median): 300
	if result.P50 != 300.0 {
		t.Errorf("Expected P50=300.0, got %f", result.P50)
	}

	// P95: 500 (95th percentile of 5 items rounds to last item)
	if result.P95 != 500.0 {
		t.Errorf("Expected P95=500.0, got %f", result.P95)
	}

	// P99: 500 (99th percentile of 5 items rounds to last item)
	if result.P99 != 500.0 {
		t.Errorf("Expected P99=500.0, got %f", result.P99)
	}
}

func TestAggregate_WithDurationConversion(t *testing.T) {
	// Test that microseconds are correctly converted to milliseconds
	metrics := []RawMetric{
		{Duration: 1500 * time.Microsecond}, // 1.5ms
		{Duration: 2500 * time.Microsecond}, // 2.5ms
	}

	result := Aggregate(metrics)

	if result.Avg != 2.0 {
		t.Errorf("Expected Avg=2.0ms, got %f", result.Avg)
	}
}

func TestAggregate_LargeDataset(t *testing.T) {
	// Create 1000 metrics to test percentile calculations
	metrics := make([]RawMetric, 1000)
	for i := 0; i < 1000; i++ {
		metrics[i] = RawMetric{Duration: time.Duration(i+1) * time.Millisecond}
	}

	result := Aggregate(metrics)

	if result.Count != 1000 {
		t.Errorf("Expected Count=1000, got %d", result.Count)
	}

	// Average of 1..1000 = (1+1000)/2 = 500.5
	if result.Avg < 500.0 || result.Avg > 501.0 {
		t.Errorf("Expected Avg≈500.5, got %f", result.Avg)
	}

	if result.Min != 1.0 {
		t.Errorf("Expected Min=1.0, got %f", result.Min)
	}

	if result.Max != 1000.0 {
		t.Errorf("Expected Max=1000.0, got %f", result.Max)
	}
}

func TestAggregateResult_Struct(t *testing.T) {
	result := AggregateResult{
		Count: 10,
		Avg:   150.5,
		Min:   50.0,
		Max:   300.0,
		P50:   140.0,
		P95:   250.0,
		P99:   290.0,
	}

	if result.Count != 10 {
		t.Errorf("Expected Count=10, got %d", result.Count)
	}
	if result.Avg != 150.5 {
		t.Errorf("Expected Avg=150.5, got %f", result.Avg)
	}
}
