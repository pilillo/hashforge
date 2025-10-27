# Count Sketch

A probabilistic data structure for estimating the frequency of items with improved accuracy over Count-Min Sketch.

## Overview

Count Sketch is an improvement over Count-Min Sketch that uses signed counters and median estimation. Key properties:

- **Bidirectional updates**: Supports both increments and decrements (positive and negative counts)
- **Better accuracy**: Uses median instead of minimum for more robust estimates
- **Handles negative frequencies**: Can track both increases and decreases
- **Space efficient**: Similar space requirements to Count-Min Sketch
- **Unbiased estimates**: Tends to give more balanced estimates around the true value

## Time & Space Complexity

- **Space**: O(w × d) where w is width and d is depth
- **Add**: O(d) where d is the depth (number of hash functions)
- **Estimate**: O(d log d) where d is the depth (includes sorting for median)

## Thread Safety

This implementation is thread-safe using `sync.RWMutex`, allowing concurrent reads and writes.

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/countsketch"
)

func main() {
    // Create a Count Sketch with width=1000, depth=7
    cs, err := countsketch.New(1000, 7)
    if err != nil {
        panic(err)
    }

    // Add items
    cs.Add([]byte("apple"))
    cs.Add([]byte("banana"))
    cs.Add([]byte("apple"))
    cs.Add([]byte("apple"))

    // Estimate frequencies
    fmt.Println(cs.Estimate([]byte("apple")))   // ~3
    fmt.Println(cs.Estimate([]byte("banana")))  // ~1
    fmt.Println(cs.Estimate([]byte("cherry")))  // ~0
}
```

### Using Error Bounds

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/countsketch"
)

func main() {
    // Create with epsilon=0.001 (0.1% error) and delta=0.01 (99% confidence)
    cs, err := countsketch.NewWithEpsilonDelta(0.001, 0.01)
    if err != nil {
        panic(err)
    }

    for i := 0; i < 10000; i++ {
        cs.Add([]byte(fmt.Sprintf("item-%d", i%100)))
    }

    estimate := cs.Estimate([]byte("item-42"))
    fmt.Printf("Estimated frequency: %d\n", estimate)
}
```

### Positive and Negative Updates

Unlike Count-Min Sketch, Count Sketch supports decrements:

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/countsketch"
)

func main() {
    cs, _ := countsketch.New(1000, 7)

    // Increment
    cs.AddN([]byte("item"), 100)
    fmt.Println(cs.Estimate([]byte("item")))  // ~100

    // Decrement
    cs.AddN([]byte("item"), -30)
    fmt.Println(cs.Estimate([]byte("item")))  // ~70

    // Can go negative
    cs.AddN([]byte("item"), -100)
    fmt.Println(cs.Estimate([]byte("item")))  // ~-30
}
```

## When to Use

Count Sketch is ideal when:

- You need more accurate frequency estimates than Count-Min Sketch
- You need to support both increments and decrements
- Finding heavy hitters with better precision
- You can tolerate slightly higher query cost (median calculation)
- Detecting anomalies or changes in distributions

## When Not to Use

Avoid Count Sketch when:

- You only need over-estimates (Count-Min Sketch is faster)
- Query performance is critical (median calculation has overhead)
- You never need to decrement counts
- Memory is extremely limited (slightly larger constants than CMS)

## Count Sketch vs Count-Min Sketch

| Feature | Count Sketch | Count-Min Sketch |
|---------|--------------|------------------|
| Estimate Type | Median (unbiased) | Minimum (over-estimate) |
| Negative Counts | ✓ Supported | ✗ Not supported |
| Accuracy | Better for specific items | Good for upper bounds |
| Query Time | O(d log d) | O(d) |
| Space | O(w × d) | O(w × d) |
| Use Case | Precise estimates | Upper bounds sufficient |

## Examples

### Tracking Account Balances

```go
// Track changes in account balances
cs, _ := countsketch.New(10000, 7)

func deposit(accountID string, amount int64) {
    cs.AddN([]byte(accountID), amount)
}

func withdraw(accountID string, amount int64) {
    cs.AddN([]byte(accountID), -amount)
}

func getBalance(accountID string) int64 {
    return cs.Estimate([]byte(accountID))
}
```

### Network Traffic Delta Monitoring

```go
// Monitor changes in traffic patterns
cs, _ := countsketch.NewWithEpsilonDelta(0.001, 0.01)

func recordTraffic(source string, delta int64) {
    // Positive for incoming, negative for outgoing
    cs.AddN([]byte(source), delta)
}

func getNetTraffic(source string) int64 {
    return cs.Estimate([]byte(source))
}
```

### Stream Difference Estimation

```go
// Estimate differences between two streams
cs, _ := countsketch.New(10000, 7)

func recordStreamA(item string) {
    cs.Add([]byte(item))
}

func recordStreamB(item string) {
    cs.AddN([]byte(item), -1)
}

func getDifference(item string) int64 {
    // Positive: more in A, Negative: more in B
    return cs.Estimate([]byte(item))
}
```

### Finding Heavy Hitters with Better Precision

```go
// More accurate heavy hitter detection
cs, _ := countsketch.NewWithEpsilonDelta(0.0001, 0.001)

func trackEvent(eventType string) {
    cs.Add([]byte(eventType))
}

func getTopEvents(candidates []string, threshold int64) []string {
    var topEvents []string
    for _, event := range candidates {
        if cs.Estimate([]byte(event)) >= threshold {
            topEvents = append(topEvents, event)
        }
    }
    return topEvents
}
```

## Error Guarantees

With parameters width `w` and depth `d`:

- **Space**: O(w × d)
- **Error bound**: With probability at least 1 - δ, the estimate satisfies:
  ```
  |estimate - true_count| ≤ ε × ||f||₂
  ```
  where ||f||₂ is the L2 norm of the frequency vector

The key advantage over Count-Min Sketch is that Count Sketch provides error bounds in both directions (not just over-estimation), making estimates more centered around the true value.

## Implementation Details

Count Sketch uses:
- **Signed counters**: Each counter can be positive or negative
- **Random signs**: Each item is multiplied by a random ±1 sign for each hash function
- **Median aggregation**: The final estimate is the median of all hash function estimates

This design helps cancel out collisions from other items, providing more accurate estimates especially for high-frequency items.

