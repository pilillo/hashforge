# Count-Min Sketch

A probabilistic data structure for estimating the frequency of items in a stream.

## Overview

Count-Min Sketch is a space-efficient probabilistic data structure that estimates the frequency of elements in a data stream. Key properties:

- **Over-estimation only**: Estimates are always >= true count (never under-estimates)
- **Space efficient**: Uses much less memory than exact counting
- **Fast operations**: Both updates and queries are O(d) where d is the depth
- **Configurable accuracy**: Trade-off between memory usage and accuracy

## Time & Space Complexity

- **Space**: O(w × d) where w is width and d is depth
- **Add**: O(d) where d is the depth (number of hash functions)
- **Estimate**: O(d) where d is the depth

## Thread Safety

This implementation is thread-safe using `sync.RWMutex`, allowing concurrent reads and writes.

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/countmin"
)

func main() {
    // Create a Count-Min Sketch with width=1000, depth=5
    cms, err := countmin.New(1000, 5)
    if err != nil {
        panic(err)
    }

    // Add items
    cms.Add([]byte("apple"))
    cms.Add([]byte("banana"))
    cms.Add([]byte("apple"))
    cms.Add([]byte("apple"))

    // Estimate frequencies
    fmt.Println(cms.Estimate([]byte("apple")))   // >= 3
    fmt.Println(cms.Estimate([]byte("banana")))  // >= 1
    fmt.Println(cms.Estimate([]byte("cherry")))  // 0
}
```

### Using Error Bounds

For better control over accuracy, create a sketch with specific error parameters:

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/countmin"
)

func main() {
    // Create with epsilon=0.001 (0.1% error) and delta=0.01 (99% confidence)
    cms, err := countmin.NewWithEpsilonDelta(0.001, 0.01)
    if err != nil {
        panic(err)
    }

    // With probability 99%, the estimate will be within 0.1% of total count
    // estimate(item) <= true_count(item) + 0.001 * total_count
    
    for i := 0; i < 10000; i++ {
        cms.Add([]byte(fmt.Sprintf("item-%d", i%100)))
    }

    estimate := cms.Estimate([]byte("item-42"))
    fmt.Printf("Estimated frequency: %d\n", estimate)
}
```

### Batch Updates

```go
package main

import (
    "github.com/pilillo/hashforge/countmin"
)

func main() {
    cms, _ := countmin.New(1000, 5)

    // Add multiple occurrences at once
    cms.AddN([]byte("popular-item"), 100)
    
    estimate := cms.Estimate([]byte("popular-item"))
    // estimate >= 100
}
```

## When to Use

Count-Min Sketch is ideal when:

- You need to track frequencies of items in a large stream
- Exact counts are not required (over-estimation is acceptable)
- Memory is limited and exact counting is too expensive
- Finding heavy hitters (most frequent items)
- Network monitoring, log analysis, or streaming analytics

## When Not to Use

Avoid Count-Min Sketch when:

- You need exact counts
- The number of unique items is small (use a hash map instead)
- Under-estimation is not acceptable
- You need to decrement counts (standard CMS only supports increments)

## Examples

### Finding Heavy Hitters

```go
// Track top URLs in a web server
cms, _ := countmin.NewWithEpsilonDelta(0.001, 0.01)

func handleRequest(url string) {
    cms.Add([]byte(url))
    // Process request...
}

func getTopURLs(urls []string) []string {
    var topURLs []string
    threshold := uint64(1000)
    
    for _, url := range urls {
        if cms.Estimate([]byte(url)) >= threshold {
            topURLs = append(topURLs, url)
        }
    }
    return topURLs
}
```

### Stream Analytics

```go
// Count word frequencies in a stream
cms, _ := countmin.NewWithEpsilonDelta(0.0001, 0.001)

func processStream(words <-chan string) {
    for word := range words {
        cms.Add([]byte(word))
    }
}

func getWordFrequency(word string) uint64 {
    return cms.Estimate([]byte(word))
}
```

### Network Traffic Monitoring

```go
// Monitor packet counts by IP address
cms, _ := countmin.New(10000, 7)

func recordPacket(sourceIP string) {
    cms.Add([]byte(sourceIP))
}

func detectAnomalies(ips []string, threshold uint64) []string {
    var suspicious []string
    for _, ip := range ips {
        if cms.Estimate([]byte(ip)) > threshold {
            suspicious = append(suspicious, ip)
        }
    }
    return suspicious
}
```

## Error Guarantees

With parameters width `w` and depth `d`:

- **Space**: O(w × d)
- **Probability of error exceeding ε × N**: at most δ
  - where ε = e/w and δ = (1/2)^d
  - N is the total count of all items

The estimate for any item is guaranteed to satisfy:
```
true_count <= estimate <= true_count + ε × N
```
with probability at least 1 - δ.

