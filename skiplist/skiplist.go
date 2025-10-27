package skiplist

import (
	"math/rand"
	"sync"
	"time"
)

const (
	// maxLevel is the maximum level a skip list can have
	maxLevel = 32
	// probability is the probability of a node having a pointer to the next level
	probability = 0.5
)

// Ordered is a constraint for types that support ordering operations.
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

// node represents a node in the skip list.
type node[T Ordered] struct {
	value   T
	forward []*node[T]
}

// SkipList is a probabilistic data structure that maintains an ordered collection.
// It provides O(log n) average time complexity for search, insert, and delete operations.
// It is thread-safe and can be used concurrently.
type SkipList[T Ordered] struct {
	header *node[T]
	level  int
	mu     sync.RWMutex
	rng    *rand.Rand
}

// New creates a new empty skip list.
func New[T Ordered]() *SkipList[T] {
	return &SkipList[T]{
		header: &node[T]{forward: make([]*node[T], maxLevel)},
		level:  0,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Insert adds an item to the skip list.
func (sl *SkipList[T]) Insert(value T) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*node[T], maxLevel)
	current := sl.header

	// Find the position to insert
	for i := sl.level; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].value < value {
			current = current.forward[i]
		}
		update[i] = current
	}

	// Generate random level for new node
	newLevel := sl.randomLevel()
	if newLevel > sl.level {
		for i := sl.level + 1; i <= newLevel; i++ {
			update[i] = sl.header
		}
		sl.level = newLevel
	}

	// Create new node
	newNode := &node[T]{
		value:   value,
		forward: make([]*node[T], newLevel+1),
	}

	// Insert node by updating pointers
	for i := 0; i <= newLevel; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}
}

// Search checks if an item exists in the skip list.
func (sl *SkipList[T]) Search(value T) bool {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	current := sl.header

	// Traverse from top level to bottom
	for i := sl.level; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].value < value {
			current = current.forward[i]
		}
	}

	// Move to the actual node
	current = current.forward[0]

	// Check if we found the value
	return current != nil && current.value == value
}

// Delete removes an item from the skip list.
// Returns true if the item was found and deleted, false otherwise.
func (sl *SkipList[T]) Delete(value T) bool {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*node[T], maxLevel)
	current := sl.header

	// Find the node to delete
	for i := sl.level; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].value < value {
			current = current.forward[i]
		}
		update[i] = current
	}

	current = current.forward[0]

	// Check if the node exists
	if current == nil || current.value != value {
		return false
	}

	// Remove the node by updating pointers
	for i := 0; i <= sl.level; i++ {
		if update[i].forward[i] != current {
			break
		}
		update[i].forward[i] = current.forward[i]
	}

	// Update level if necessary
	for sl.level > 0 && sl.header.forward[sl.level] == nil {
		sl.level--
	}

	return true
}

// randomLevel generates a random level for a new node.
func (sl *SkipList[T]) randomLevel() int {
	level := 0
	for level < maxLevel-1 && sl.rng.Float64() < probability {
		level++
	}
	return level
}
