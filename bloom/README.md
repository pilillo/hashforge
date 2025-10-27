# Bloom Filter

A space-efficient probabilistic data structure for testing set membership.

## Overview

A Bloom filter is a probabilistic data structure that can test whether an element is a member of a set. It provides:

- **No false negatives**: If the filter says an item is not present, it's definitely not present
- **Possible false positives**: If the filter says an item is present, it might be present (or might not be)
- **Space efficiency**: Uses much less space than storing all items
- **Fast operations**: Both insertions and queries are O(k) where k is the number of hash functions

## Time & Space Complexity

- **Space**: O(m) where m is the size of the bit array
- **Add**: O(k) where k is the number of hash functions
- **Contains**: O(k) where k is the number of hash functions

## Thread Safety

This implementation is thread-safe using `sync.RWMutex`, allowing concurrent reads and writes.

## Usage

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/bloom"
)

func main() {
    // Create a Bloom filter with 1000 bits and 3 hash functions
    bf, err := bloom.New(1000, 3)
    if err != nil {
        panic(err)
    }

    // Add items
    bf.Add([]byte("apple"))
    bf.Add([]byte("banana"))
    bf.Add([]byte("cherry"))

    // Check membership
    fmt.Println(bf.Contains([]byte("apple")))   // true
    fmt.Println(bf.Contains([]byte("banana")))  // true
    fmt.Println(bf.Contains([]byte("grape")))   // false (probably)
}
```

### Optimal Configuration

For best results, create a Bloom filter with optimal parameters based on your expected number of items and desired false positive rate:

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/bloom"
)

func main() {
    // Create a Bloom filter for 10,000 items with 1% false positive rate
    bf, err := bloom.NewOptimal(10000, 0.01)
    if err != nil {
        panic(err)
    }

    // Add items
    for i := 0; i < 10000; i++ {
        bf.Add([]byte(fmt.Sprintf("item-%d", i)))
    }

    // Check membership
    fmt.Println(bf.Contains([]byte("item-42")))     // true
    fmt.Println(bf.Contains([]byte("not-added")))   // false (probably)
}
```

## When to Use

Bloom filters are ideal when:

- You need to test set membership with minimal memory
- False positives are acceptable (e.g., cache checking, spell checking)
- The dataset is large and storing all items is impractical
- You need fast lookups with guaranteed no false negatives

## When Not to Use

Avoid Bloom filters when:

- You need exact membership information (no false positives allowed)
- You need to remove items (standard Bloom filters don't support deletion)
- The dataset is small enough to store completely
- You need to retrieve items, not just test membership

## Examples

### URL Deduplication

```go
// Check if URLs have been crawled
bf, _ := bloom.NewOptimal(1000000, 0.001)

func crawl(url string) {
    if bf.Contains([]byte(url)) {
        return // Already crawled (or false positive)
    }
    bf.Add([]byte(url))
    // Crawl the URL...
}
```

### Cache Pre-check

```go
// Quickly check if an item might be in cache
bf, _ := bloom.NewOptimal(100000, 0.01)

func getFromCache(key string) (value string, found bool) {
    if !bf.Contains([]byte(key)) {
        return "", false // Definitely not in cache
    }
    // Item might be in cache, check actual cache
    return actualCache.Get(key)
}
```

