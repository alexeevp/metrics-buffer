# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2024-01-01

### Added

- Initial release
- `Collector` type for collecting metrics in a buffer
- `Record()` method to add metrics
- `Flush()` method to retrieve and clear metrics
- `Aggregate()` function for computing statistics (Count, Avg, Min, Max, P50, P95, P99)
- `GroupByType()` function for grouping metrics by type
- Thread-safe implementation with mutex protection
- Comprehensive test suite
- Documentation and examples
