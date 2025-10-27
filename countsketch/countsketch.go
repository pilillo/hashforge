package countsketch

import (
	"errors"
	"hash/fnv"
	"math"
	"sort"
	"sync"
)

// CountSketch is a probabilistic data structure for estimating frequencies.
// Unlike Count-Min Sketch, it uses signed counters and median for better accuracy.
// It supports both positive and negative updates, making it suitable for increments and decrements.
// It is thread-safe and can be used concurrently.
type CountSketch struct {
	counters [][]int64
	width    uint
	depth    uint
	mu       sync.RWMutex
}

// New creates a new Count Sketch with the specified width and depth.
// Width determines the range of hash values, depth determines the number of hash functions.
// Returns an error if width or depth is zero.
func New(width, depth uint) (*CountSketch, error) {
	if width == 0 {
		return nil, errors.New("width must be greater than zero")
	}
	if depth == 0 {
		return nil, errors.New("depth must be greater than zero")
	}

	counters := make([][]int64, depth)
	for i := range counters {
		counters[i] = make([]int64, width)
	}

	return &CountSketch{
		counters: counters,
		width:    width,
		depth:    depth,
	}, nil
}

// NewWithEpsilonDelta creates a new Count Sketch with parameters calculated
// from the desired error rate (epsilon) and confidence (delta).
//
// epsilon: relative error bound (e.g., 0.001 for 0.1% error)
// delta: probability of exceeding error bound (e.g., 0.01 for 99% confidence)
func NewWithEpsilonDelta(epsilon, delta float64) (*CountSketch, error) {
	if epsilon <= 0 || epsilon >= 1 {
		return nil, errors.New("epsilon must be between 0 and 1")
	}
	if delta <= 0 || delta >= 1 {
		return nil, errors.New("delta must be between 0 and 1")
	}

	// width = ceil(e / epsilon^2) - squared for Count Sketch
	width := uint(math.Ceil(math.E / (epsilon * epsilon)))
	// depth = ceil(ln(1/delta))
	depth := uint(math.Ceil(math.Log(1 / delta)))

	return New(width, depth)
}

// Add increments the count for the given item by 1.
func (cs *CountSketch) Add(item []byte) {
	cs.AddN(item, 1)
}

// AddN increments the count for the given item by n.
// n can be negative to decrement the count.
func (cs *CountSketch) AddN(item []byte, n int64) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	for i := uint(0); i < cs.depth; i++ {
		hash := cs.hash(item, i)
		sign := cs.sign(item, i)
		cs.counters[i][hash] += n * sign
	}
}

// Estimate returns the estimated count for the given item.
// Uses the median of all hash function estimates for better accuracy.
func (cs *CountSketch) Estimate(item []byte) int64 {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	estimates := make([]int64, cs.depth)
	for i := uint(0); i < cs.depth; i++ {
		hash := cs.hash(item, i)
		sign := cs.sign(item, i)
		estimates[i] = cs.counters[i][hash] * sign
	}

	return median(estimates)
}

// hash computes the hash for an item with a given row index.
// Uses FNV-1a hash with different seeds to simulate multiple hash functions.
func (cs *CountSketch) hash(item []byte, row uint) uint {
	h := fnv.New64a()
	// Add row index as seed to create different hash functions
	seedBytes := []byte{
		byte(row >> 24),
		byte(row >> 16),
		byte(row >> 8),
		byte(row),
	}
	h.Write(seedBytes)
	h.Write(item)
	hashValue := h.Sum64()
	return uint(hashValue % uint64(cs.width))
}

// sign computes a pseudorandom sign (-1 or +1) for an item and row.
// Uses a different hash function than hash() to ensure independence.
func (cs *CountSketch) sign(item []byte, row uint) int64 {
	h := fnv.New64a()
	// Use a different seed pattern for sign hash
	seedBytes := []byte{
		byte(255 - row>>24),
		byte(255 - row>>16),
		byte(255 - row>>8),
		byte(255 - row),
	}
	h.Write(seedBytes)
	h.Write(item)
	hashValue := h.Sum64()
	if hashValue&1 == 0 {
		return 1
	}
	return -1
}

// median calculates the median of a slice of int64 values.
func median(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}

	// Make a copy to avoid modifying the original slice
	sorted := make([]int64, len(values))
	copy(sorted, values)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		// Even number of elements: average of two middle values
		return (sorted[mid-1] + sorted[mid]) / 2
	}
	// Odd number of elements: middle value
	return sorted[mid]
}
