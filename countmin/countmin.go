package countmin

import (
	"errors"
	"hash/fnv"
	"math"
	"sync"
)

// CountMinSketch is a probabilistic data structure for estimating frequencies.
// It provides approximate counts with guaranteed over-estimation (never under-estimates).
// It is thread-safe and can be used concurrently.
type CountMinSketch struct {
	counters [][]uint64
	width    uint
	depth    uint
	mu       sync.RWMutex
}

// New creates a new Count-Min Sketch with the specified width and depth.
// Width determines the range of hash values, depth determines the number of hash functions.
// Returns an error if width or depth is zero.
func New(width, depth uint) (*CountMinSketch, error) {
	if width == 0 {
		return nil, errors.New("width must be greater than zero")
	}
	if depth == 0 {
		return nil, errors.New("depth must be greater than zero")
	}

	counters := make([][]uint64, depth)
	for i := range counters {
		counters[i] = make([]uint64, width)
	}

	return &CountMinSketch{
		counters: counters,
		width:    width,
		depth:    depth,
	}, nil
}

// NewWithEpsilonDelta creates a new Count-Min Sketch with parameters calculated
// from the desired error rate (epsilon) and confidence (delta).
//
// epsilon: relative error bound (e.g., 0.001 for 0.1% error)
// delta: probability of exceeding error bound (e.g., 0.01 for 99% confidence)
//
// The sketch guarantees that with probability at least (1-delta),
// estimate(item) <= true_count(item) + epsilon * total_count
func NewWithEpsilonDelta(epsilon, delta float64) (*CountMinSketch, error) {
	if epsilon <= 0 || epsilon >= 1 {
		return nil, errors.New("epsilon must be between 0 and 1")
	}
	if delta <= 0 || delta >= 1 {
		return nil, errors.New("delta must be between 0 and 1")
	}

	// width = ceil(e / epsilon)
	width := uint(math.Ceil(math.E / epsilon))
	// depth = ceil(ln(1/delta))
	depth := uint(math.Ceil(math.Log(1 / delta)))

	return New(width, depth)
}

// Add increments the count for the given item by 1.
func (cms *CountMinSketch) Add(item []byte) {
	cms.AddN(item, 1)
}

// AddN increments the count for the given item by n.
func (cms *CountMinSketch) AddN(item []byte, n uint64) {
	cms.mu.Lock()
	defer cms.mu.Unlock()

	for i := uint(0); i < cms.depth; i++ {
		hash := cms.hash(item, i)
		cms.counters[i][hash] += n
	}
}

// Estimate returns the estimated count for the given item.
// The estimate is guaranteed to be >= the true count (never under-estimates).
func (cms *CountMinSketch) Estimate(item []byte) uint64 {
	cms.mu.RLock()
	defer cms.mu.RUnlock()

	minCount := uint64(math.MaxUint64)
	for i := uint(0); i < cms.depth; i++ {
		hash := cms.hash(item, i)
		count := cms.counters[i][hash]
		if count < minCount {
			minCount = count
		}
	}

	if minCount == math.MaxUint64 {
		return 0
	}
	return minCount
}

// hash computes the hash for an item with a given row index.
// Uses FNV-1a hash with different seeds to simulate multiple hash functions.
func (cms *CountMinSketch) hash(item []byte, row uint) uint {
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
	return uint(hashValue % uint64(cms.width))
}
