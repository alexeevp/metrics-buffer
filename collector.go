// Package metricsbuffer provides a simple in-memory metrics collector with aggregation.
//
// This package allows you to collect timing metrics in a buffer and then aggregate them
// to get statistics like count, average, min, max, and percentiles (P50, P95, P99).
//
// Basic usage:
//
//	collector := metricsbuffer.NewCollector()
//
//	// Record metrics throughout your application
//	collector.Record("llm_request", 250*time.Millisecond)
//	collector.Record("llm_request", 300*time.Millisecond)
//
//	// Periodically flush and aggregate
//	metrics := collector.Flush()
//	result := metricsbuffer.Aggregate(metrics)
//	fmt.Printf("Avg: %.2fms, P95: %.2fms\n", result.Avg, result.P95)
package metricsbuffer

import (
	"sort"
	"sync"
	"time"
)

// RawMetric represents a single metric measurement.
type RawMetric struct {
	// Timestamp is when the metric was recorded
	Timestamp time.Time
	// MetricType is a category name (e.g., "llm_request", "db_query")
	MetricType string
	// Duration is the measured duration
	Duration time.Duration
}

// Collector collects metrics of different types in a buffer for later aggregation.
// It is safe for concurrent use.
//
// Example:
//
//	collector := metricsbuffer.NewCollector()
//
//	// Record metrics
//	start := time.Now()
//	// ... do some work ...
//	collector.Record("operation_name", time.Since(start))
//
//	// Periodically flush and process
//	go func() {
//		for range time.Tick(time.Minute) {
//			metrics := collector.Flush()
//			result := metricsbuffer.Aggregate(metrics)
//			// Send to monitoring system or log
//		}
//	}()
type Collector struct {
	mu     sync.Mutex
	buffer []RawMetric
}

// NewCollector creates a new metrics collector with a pre-allocated buffer.
func NewCollector() *Collector {
	return &Collector{
		buffer: make([]RawMetric, 0, 1000),
	}
}

// Record adds a metric to the buffer.
// This method is safe for concurrent use.
//
// Parameters:
//   - metricType: a category name for the metric (e.g., "llm_request", "db_query")
//   - duration: the measured duration to record
func (c *Collector) Record(metricType string, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.buffer = append(c.buffer, RawMetric{
		Timestamp:  time.Now(),
		MetricType: metricType,
		Duration:   duration,
	})
}

// Flush returns all collected metrics and clears the buffer.
// This method is safe for concurrent use.
//
// Returns:
//
//	A slice of RawMetric containing all metrics collected since the last Flush()
func (c *Collector) Flush() []RawMetric {
	c.mu.Lock()
	defer c.mu.Unlock()

	result := c.buffer
	c.buffer = make([]RawMetric, 0, 1000)
	return result
}

// GroupByType groups metrics by their type.
//
// Example:
//
//	metrics := collector.Flush()
//	grouped := metricsbuffer.GroupByType(metrics)
//	for metricType, metricList := range grouped {
//		result := metricsbuffer.Aggregate(metricList)
//		log.Printf("%s: avg=%.2fms, count=%d", metricType, result.Avg, result.Count)
//	}
func GroupByType(metrics []RawMetric) map[string][]RawMetric {
	result := make(map[string][]RawMetric)
	for _, m := range metrics {
		result[m.MetricType] = append(result[m.MetricType], m)
	}
	return result
}

// AggregateResult contains aggregated statistics for a set of metrics.
// All duration values (Avg, Min, Max, P50, P95, P99) are in milliseconds.
type AggregateResult struct {
	// Count is the number of metrics aggregated
	Count int
	// Avg is the average duration in milliseconds
	Avg float64
	// Min is the minimum duration in milliseconds
	Min float64
	// Max is the maximum duration in milliseconds
	Max float64
	// P50 is the 50th percentile (median) in milliseconds
	P50 float64
	// P95 is the 95th percentile in milliseconds
	P95 float64
	// P99 is the 99th percentile in milliseconds
	P99 float64
}

// Aggregate computes statistics for a set of metrics.
//
// Example:
//
//	metrics := collector.Flush()
//	result := metricsbuffer.Aggregate(metrics)
//
//	if result.Count > 0 {
//		fmt.Printf("Processed %d requests\n", result.Count)
//		fmt.Printf("Average: %.2fms\n", result.Avg)
//		fmt.Printf("P95: %.2fms\n", result.P95)
//		fmt.Printf("P99: %.2fms\n", result.P99)
//	}
func Aggregate(metrics []RawMetric) AggregateResult {
	if len(metrics) == 0 {
		return AggregateResult{}
	}

	durations := make([]float64, len(metrics))
	var sum float64
	for i, m := range metrics {
		ms := float64(m.Duration.Microseconds()) / 1000.0 // Convert to milliseconds
		durations[i] = ms
		sum += ms
	}

	sort.Float64s(durations)

	count := len(durations)
	return AggregateResult{
		Count: count,
		Avg:   sum / float64(count),
		Min:   durations[0],
		Max:   durations[count-1],
		P50:   percentile(durations, 50),
		P95:   percentile(durations, 95),
		P99:   percentile(durations, 99),
	}
}

// percentile returns the p-th percentile from a sorted slice of float64 values.
// p should be between 0 and 100.
func percentile(sorted []float64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := (p * len(sorted)) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
