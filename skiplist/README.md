# Skip List

A probabilistic alternative to balanced trees for maintaining an ordered collection.

## Overview

A Skip List is a probabilistic data structure that maintains elements in sorted order. It uses multiple levels of linked lists with probabilistic balancing instead of strict tree rotations. Key properties:

- **Ordered collection**: Elements are always maintained in sorted order
- **Logarithmic operations**: O(log n) average time for search, insert, and delete
- **Simpler than trees**: Easier to implement than red-black or AVL trees
- **Probabilistic balancing**: Uses randomization instead of complex rebalancing
- **Generic support**: Works with any ordered type (integers, floats, strings, etc.)

## Time & Space Complexity

- **Space**: O(n) expected
- **Search**: O(log n) average, O(n) worst case
- **Insert**: O(log n) average, O(n) worst case
- **Delete**: O(log n) average, O(n) worst case

The worst-case scenarios are extremely rare due to probabilistic level generation.

## Thread Safety

This implementation is thread-safe using `sync.RWMutex`, allowing concurrent reads and writes.

## Usage

### Basic Usage with Integers

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/skiplist"
)

func main() {
    // Create a skip list for integers
    sl := skiplist.New[int]()

    // Insert items (in any order)
    sl.Insert(5)
    sl.Insert(2)
    sl.Insert(8)
    sl.Insert(1)

    // Search for items
    fmt.Println(sl.Search(5))   // true
    fmt.Println(sl.Search(10))  // false

    // Delete items
    sl.Delete(5)
    fmt.Println(sl.Search(5))   // false
}
```

### Using with Strings

```go
package main

import (
    "fmt"
    "github.com/pilillo/hashforge/skiplist"
)

func main() {
    // Create a skip list for strings
    sl := skiplist.New[string]()

    // Insert items
    sl.Insert("banana")
    sl.Insert("apple")
    sl.Insert("cherry")
    sl.Insert("date")

    // Items are maintained in sorted order
    fmt.Println(sl.Search("apple"))    // true
    fmt.Println(sl.Search("fig"))      // false

    // Delete an item
    sl.Delete("banana")
}
```

### Using with Floats

```go
package main

import (
    "github.com/pilillo/hashforge/skiplist"
)

func main() {
    sl := skiplist.New[float64]()

    sl.Insert(3.14)
    sl.Insert(2.71)
    sl.Insert(1.41)

    if sl.Search(2.71) {
        // Found!
    }

    sl.Delete(2.71)
}
```

## When to Use

Skip Lists are ideal when:

- You need an ordered collection with fast insert/search/delete
- You want simpler code than balanced trees
- You need concurrent access to an ordered structure
- You want predictable performance without complex rebalancing
- Range queries could be useful (with additional methods)

## When Not to Use

Avoid Skip Lists when:

- You don't need ordering (use a hash map instead)
- You need guaranteed worst-case performance (use a balanced tree)
- Memory is extremely constrained (overhead from multiple levels)
- You need additional operations like finding the k-th element

## Skip List vs Other Data Structures

| Feature | Skip List | Balanced Tree | Hash Map |
|---------|-----------|---------------|----------|
| Ordering | ✓ Ordered | ✓ Ordered | ✗ Unordered |
| Search | O(log n) avg | O(log n) | O(1) avg |
| Insert | O(log n) avg | O(log n) | O(1) avg |
| Delete | O(log n) avg | O(log n) | O(1) avg |
| Implementation | Simple | Complex | Simple |
| Balancing | Probabilistic | Deterministic | N/A |
| Range Queries | Easy | Easy | Difficult |

## Examples

### Maintaining a Sorted Set

```go
// Keep track of unique sorted values
sl := skiplist.New[int]()

func addValue(value int) {
    sl.Insert(value)
}

func hasValue(value int) bool {
    return sl.Search(value)
}

func removeValue(value int) {
    sl.Delete(value)
}
```

### Priority Queue Alternative

```go
// Use as an ordered collection
type Task struct {
    priority int
    name     string
}

sl := skiplist.New[int]()

func addTask(task Task) {
    sl.Insert(task.priority)
}

func hasHighPriorityTask(threshold int) bool {
    return sl.Search(threshold)
}
```

### Leaderboard System

```go
// Store scores in sorted order
sl := skiplist.New[int]()

func addScore(score int) {
    sl.Insert(score)
}

func isTopScore(score int) bool {
    return sl.Search(score)
}

func removeScore(score int) {
    sl.Delete(score)
}
```

### Concurrent Sorted Collection

```go
// Thread-safe ordered collection
sl := skiplist.New[string]()

func addUser(username string) {
    go sl.Insert(username) // Safe to call concurrently
}

func findUser(username string) bool {
    return sl.Search(username) // Safe to call concurrently
}

func removeUser(username string) {
    go sl.Delete(username) // Safe to call concurrently
}
```

## Implementation Details

### Probabilistic Levels

Each node in the skip list has a level determined probabilistically:
- Probability of level 0: 100%
- Probability of level 1: 50%
- Probability of level 2: 25%
- And so on...

This creates a hierarchy of "express lanes" that allow skipping over many elements during search.

### How It Works

1. **Insert**: Start from the top level and move forward while the next node's value is less than the insert value. When you can't move forward, drop down a level. Repeat until you reach the bottom level, then insert the new node with a randomly generated level.

2. **Search**: Similar to insert, but just check if the target value exists at the bottom level after traversing.

3. **Delete**: Find the node to delete (like search), then update all the forward pointers that point to it.

### Advantages

- **Simple implementation**: No complex rotation logic like red-black trees
- **Good cache performance**: More cache-friendly than tree structures
- **Lock-free variants possible**: Easier to implement concurrent versions than trees
- **Predictable behavior**: No worst-case rebalancing operations

### Space Overhead

On average, a skip list node with maximum level L uses:
- 1 + 1/2 + 1/4 + ... ≈ 2 forward pointers per node

This is comparable to the overhead of tree structures (which need 2-3 pointers per node).

