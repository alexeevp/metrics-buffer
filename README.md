# metrics-buffer

[![Go Reference](https://pkg.go.dev/badge/github.com/alexeevp/metrics-buffer.svg)](https://pkg.go.dev/github.com/alexeevp/metrics-buffer)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexeevp/metrics-buffer)](https://goreportcard.com/report/github.com/alexeevp/metrics-buffer)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A simple, lightweight, in-memory metrics collector for Go applications. 
Collect timing metrics and aggregate them to get statistics like count, average, min, max, 
and percentiles (P50, P95, P99).

## Features

- 🚀 **Zero dependencies** - Only uses Go standard library
- 🔒 **Concurrent-safe** - Thread-safe collector with mutex protection
- 📊 **Rich statistics** - Count, Avg, Min, Max, P50, P95, P99
- 🔄 **Buffer & flush** - Efficient batch processing with flush capability
- 📦 **Group by type** - Easy categorization and aggregation by metric type
- 📝 **Well documented** - Comprehensive godoc comments

## Installation

```bash
go get github.com/alexeevp/metrics-buffer
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/alexeevp/metrics-buffer"
)

func main() {
    // Create a new collector
    collector := metricsbuffer.NewCollector()

    // Record metrics throughout your application
    start := time.Now()
    // ... do some work ...
    collector.Record("operation_name", time.Since(start))

    // Periodically flush and aggregate (e.g., every minute)
    go func() {
        for range time.Tick(time.Minute) {
            metrics := collector.Flush()
            
            // Group by type and aggregate
            grouped := metricsbuffer.GroupByType(metrics)
            for metricType, metricList := range grouped {
                result := metricsbuffer.Aggregate(metricList)
                log.Printf("%s: count=%d, avg=%.2fms, p95=%.2fms",
                    metricType, result.Count, result.Avg, result.P95)
            }
        }
    }()

    // Keep the program running
    select {}
}
```

## Usage Examples

### Basic Recording

```go
collector := metricsbuffer.NewCollector()

// Record a single metric
collector.Record("llm_request", 250*time.Millisecond)

// Record multiple metrics
collector.Record("db_query", 15*time.Millisecond)
collector.Record("db_query", 22*time.Millisecond)
collector.Record("db_query", 18*time.Millisecond)
```

### Aggregating Metrics

```go
// Flush to get all collected metrics
metrics := collector.Flush()

// Aggregate all metrics together
result := metricsbuffer.Aggregate(metrics)

fmt.Printf("Count: %d\n", result.Count)
fmt.Printf("Average: %.2f ms\n", result.Avg)
fmt.Printf("Min: %.2f ms\n", result.Min)
fmt.Printf("Max: %.2f ms\n", result.Max)
fmt.Printf("P50: %.2f ms\n", result.P50)
fmt.Printf("P95: %.2f ms\n", result.P95)
fmt.Printf("P99: %.2f ms\n", result.P99)
```

### Grouping by Type

```go
metrics := collector.Flush()

// Group metrics by their type
grouped := metricsbuffer.GroupByType(metrics)

// Aggregate each group separately
for metricType, metricList := range grouped {
    result := metricsbuffer.Aggregate(metricList)
    log.Printf("%s: avg=%.2fms, p95=%.2fms (count=%d)",
        metricType, result.Avg, result.P95, result.Count)
}

// Output:
// llm_request: avg=275.50ms, p95=320.00ms (count=10)
// db_query: avg=18.33ms, p95=22.00ms (count=3)
// cache_hit: avg=2.10ms, p95=3.50ms (count=50)
```

### Concurrent Usage

```go
collector := metricsbuffer.NewCollector()

// Safe to use from multiple goroutines
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        start := time.Now()
        // ... do work ...
        collector.Record("worker_operation", time.Since(start))
    }(i)
}
wg.Wait()
```

### Integration with Monitoring Systems

```go
func sendToMonitoring(collector *metricsbuffer.Collector) {
    metrics := collector.Flush()
    grouped := metricsbuffer.GroupByType(metrics)
    
    for metricType, metricList := range grouped {
        result := metricsbuffer.Aggregate(metricList)
        
        // Send to your monitoring system
        // Example: Prometheus, Datadog, Grafana, etc.
        prometheus.GaugeVec.WithLabelValues(metricType, "avg").Set(result.Avg)
        prometheus.GaugeVec.WithLabelValues(metricType, "p95").Set(result.P95)
        prometheus.GaugeVec.WithLabelValues(metricType, "count").Set(float64(result.Count))
    }
}
```

## API Reference

### Types

#### `Collector`

Thread-safe metrics collector that stores metrics in a buffer.

```go
func NewCollector() *Collector
func (c *Collector) Record(metricType string, duration time.Duration)
func (c *Collector) Flush() []RawMetric
```

#### `RawMetric`

Represents a single metric measurement.

```go
type RawMetric struct {
    Timestamp  time.Time
    MetricType string
    Duration   time.Duration
}
```

#### `AggregateResult`

Contains aggregated statistics. All duration values are in milliseconds.

```go
type AggregateResult struct {
    Count int
    Avg   float64  // Average in ms
    Min   float64  // Minimum in ms
    Max   float64  // Maximum in ms
    P50   float64  // 50th percentile in ms
    P95   float64  // 95th percentile in ms
    P99   float64  // 99th percentile in ms
}
```

### Functions

#### `Aggregate`

Computes statistics for a set of metrics.

```go
func Aggregate(metrics []RawMetric) AggregateResult
```

#### `GroupByType`

Groups metrics by their type.

```go
func GroupByType(metrics []RawMetric) map[string][]RawMetric
```

## Use Cases

### 1. LLM Request Timing

```go
start := time.Now()
response, err := llmClient.Generate(prompt)
collector.Record("llm_generate", time.Since(start))
```

### 2. Database Query Performance

```go
start := time.Now()
rows := db.Query("SELECT * FROM users WHERE id = ?", id)
collector.Record("db_query", time.Since(start))
```

### 3. HTTP Client Requests

```go
start := time.Now()
resp, err := http.Get(url)
collector.Record("http_request", time.Since(start))
```

### 4. Cache Operations

```go
start := time.Now()
value := cache.Get(key)
collector.Record("cache_get", time.Since(start))
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request
