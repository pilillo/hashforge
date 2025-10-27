# HyperLogLog

A probabilistic data structure for estimating cardinality (counting distinct elements) with minimal memory.

## Overview

HyperLogLog is a probabilistic algorithm for estimating the number of distinct elements in a dataset (cardinality estimation). Key properties:

- **Space efficient**: Uses only 2^precision bytes (e.g., 16KB for precision 14)
- **Accurate**: Typical error rate of 1.04 / sqrt(2^precision)
- **Mergeable**: Multiple HyperLogLogs can be merged to estimate union cardinality
- **Fast**: Constant time O(1) for add operations
- **No false negatives**: Accurately tracks distinct count trends

## Time & Space Complexity

- **Space**: O(2^p) where p is precision (e.g., 16,384 bytes for p=14)
- **Add**: O(1) constant time
- **Count**: O(2^p) proportional to number of registers
- **Merge**: O(2^p) proportional to number of registers

## Accuracy

With precision p, the standard error is approximately:
```
Standard Error ≈ 1.04 / sqrt(2^p)
```

Examples:
- p=10 (1KB): ~3.2% error
- p=14 (16KB): ~0.8% error
- p=16 (64KB): ~0.4% error

## Thread Safety

This implementation is thread-safe using `sync.RWMutex`, allowing concurrent reads and writes.

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/hyperloglog"
)

func main() {
    // Create a HyperLogLog with precision 14 (standard error ~0.8%)
    hll, err := hyperloglog.New(14)
    if err != nil {
        panic(err)
    }

    // Add items (including duplicates)
    hll.Add([]byte("user-1"))
    hll.Add([]byte("user-2"))
    hll.Add([]byte("user-1")) // duplicate
    hll.Add([]byte("user-3"))

    // Get estimated count of distinct items
    count := hll.Count()
    fmt.Printf("Estimated distinct count: %d\n", count) // ~3
}
```

### Counting Unique Visitors

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/hyperloglog"
)

func main() {
    hll, _ := hyperloglog.New(14)

    // Track unique visitors
    for _, userID := range []string{
        "user-123", "user-456", "user-123", // duplicate
        "user-789", "user-456", // duplicate
    } {
        hll.Add([]byte(userID))
    }

    uniqueVisitors := hll.Count()
    fmt.Printf("Unique visitors: %d\n", uniqueVisitors) // ~3
}
```

### Merging Multiple HyperLogLogs

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/hyperloglog"
)

func main() {
    // Track users from different data sources
    webHLL, _ := hyperloglog.New(14)
    mobileHLL, _ := hyperloglog.New(14)

    // Web users
    webHLL.Add([]byte("user-1"))
    webHLL.Add([]byte("user-2"))

    // Mobile users
    mobileHLL.Add([]byte("user-2")) // also uses web
    mobileHLL.Add([]byte("user-3"))

    // Merge to get total unique users across both platforms
    webHLL.Merge(mobileHLL)
    
    totalUnique := webHLL.Count()
    fmt.Printf("Total unique users: %d\n", totalUnique) // ~3
}
```

### Large Scale Counting

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/hyperloglog"
)

func main() {
    // High precision for large datasets
    hll, _ := hyperloglog.New(16) // ~0.4% error, 64KB memory

    // Process millions of events
    for i := 0; i < 10000000; i++ {
        hll.Add([]byte(fmt.Sprintf("event-%d", i%1000000)))
    }

    uniqueEvents := hll.Count()
    fmt.Printf("Unique events: %d\n", uniqueEvents) // ~1,000,000 with high accuracy
}
```

### Clearing and Reusing

```go
package main

import (
    "github.com/pilillo/hashforge/hyperloglog"
)

func main() {
    hll, _ := hyperloglog.New(14)

    // Add items
    for i := 0; i < 1000; i++ {
        hll.Add([]byte(fmt.Sprintf("item-%d", i)))
    }

    // Clear and reuse
    hll.Clear()
    
    // Now it's empty again
    count := hll.Count() // 0
}
```

## When to Use

HyperLogLog is ideal when:

- You need to count distinct elements in a large dataset
- Exact counts are not required (approximate is fine)
- Memory is constrained (can't store all unique items)
- Counting unique visitors, IPs, URLs, etc.
- Real-time analytics and monitoring
- Merging counts from distributed systems

## When Not to Use

Avoid HyperLogLog when:

- You need exact counts (use a hash set instead)
- The dataset is small enough to fit in memory
- You need to enumerate the actual unique items (HyperLogLog only counts)
- You need to remove items (HyperLogLog doesn't support deletions)

## Precision Selection

Choose precision based on your requirements:

| Precision | Memory | Standard Error | Use Case |
|-----------|--------|----------------|----------|
| 10 | 1 KB | ~3.2% | Quick estimates, memory-constrained |
| 12 | 4 KB | ~1.6% | General purpose, good balance |
| 14 | 16 KB | ~0.8% | **Recommended default** |
| 16 | 64 KB | ~0.4% | High accuracy requirements |

## Examples

### Real-Time Analytics Dashboard

```go
// Track unique visitors per hour
type AnalyticsDashboard struct {
    hourlyVisitors map[string]*hyperloglog.HyperLogLog
}

func (d *AnalyticsDashboard) recordVisit(hour string, userID string) {
    if _, exists := d.hourlyVisitors[hour]; !exists {
        d.hourlyVisitors[hour], _ = hyperloglog.New(14)
    }
    d.hourlyVisitors[hour].Add([]byte(userID))
}

func (d *AnalyticsDashboard) getUniqueVisitors(hour string) uint64 {
    if hll, exists := d.hourlyVisitors[hour]; exists {
        return hll.Count()
    }
    return 0
}
```

### Distributed System Cardinality

```go
// Merge counts from multiple servers
func getTotalUniqueUsers(servers []string) uint64 {
    mainHLL, _ := hyperloglog.New(14)
    
    for _, server := range servers {
        serverHLL := fetchHLLFromServer(server)
        mainHLL.Merge(serverHLL)
    }
    
    return mainHLL.Count()
}
```

### Database Query Optimization

```go
// Estimate distinct values before running expensive queries
func estimateDistinctValues(table string, column string) uint64 {
    hll, _ := hyperloglog.New(12)
    
    // Sample rows
    rows := sampleRows(table, column, 100000)
    for _, value := range rows {
        hll.Add([]byte(value))
    }
    
    // Extrapolate to full table
    sampleRatio := float64(getTotalRows(table)) / 100000.0
    return uint64(float64(hll.Count()) * sampleRatio)
}
```

### IP Address Tracking

```go
// Track unique IP addresses
type IPTracker struct {
    hll *hyperloglog.HyperLogLog
}

func NewIPTracker() *IPTracker {
    hll, _ := hyperloglog.New(14)
    return &IPTracker{hll: hll}
}

func (t *IPTracker) RecordIP(ip string) {
    t.hll.Add([]byte(ip))
}

func (t *IPTracker) UniqueIPCount() uint64 {
    return t.hll.Count()
}
```

## Algorithm Details

HyperLogLog works by:

1. **Hashing**: Hash each element to get a uniform random bit string
2. **Bucketing**: Use first p bits to select one of 2^p buckets
3. **Counting zeros**: Count leading zeros in remaining bits (indicator of rarity)
4. **Storing maximum**: Keep the maximum zero count seen for each bucket
5. **Estimation**: Use harmonic mean of bucket values to estimate cardinality

The algorithm exploits the fact that if you hash n random values, you expect to see values with about log₂(n) leading zeros.

## Error Bounds

With 68% confidence (1 standard deviation), the error is:
```
|estimated - actual| ≤ 1.04 / sqrt(2^p) × actual
```

With 95% confidence (2 standard deviations), the error is:
```
|estimated - actual| ≤ 2.08 / sqrt(2^p) × actual
```

## Comparison with Other Approaches

| Approach | Memory | Accuracy | Operations |
|----------|--------|----------|------------|
| Exact (Hash Set) | O(n × size) | 100% | Add, Delete, Count |
| HyperLogLog | O(2^p) | ~99% | Add, Count, Merge |
| Linear Counting | O(m) | Good for small n | Add, Count |
| MinHash | O(k × size) | Varies | Add, Jaccard similarity |

HyperLogLog provides the best space efficiency for large cardinalities.

