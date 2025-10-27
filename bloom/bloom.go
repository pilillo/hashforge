package bloom

import (
	"errors"
	"hash/fnv"
	"math"
	"sync"
)

// BloomFilter is a space-efficient probabilistic data structure for membership testing.
// It is thread-safe and can be used concurrently.
type BloomFilter struct {
	bits      []bool
	size      uint
	numHashes uint
	mu        sync.RWMutex
}

// New creates a new Bloom filter with the specified size (in bits) and number of hash functions.
// Returns an error if size or numHashes is zero.
func New(size, numHashes uint) (*BloomFilter, error) {
	if size == 0 {
		return nil, errors.New("size must be greater than zero")
	}
	if numHashes == 0 {
		return nil, errors.New("numHashes must be greater than zero")
	}

	return &BloomFilter{
		bits:      make([]bool, size),
		size:      size,
		numHashes: numHashes,
	}, nil
}

// NewOptimal creates a new Bloom filter with optimal parameters based on the expected
// number of items and desired false positive rate.
// Returns an error if expectedItems is zero or falsePositiveRate is not in (0, 1).
func NewOptimal(expectedItems uint, falsePositiveRate float64) (*BloomFilter, error) {
	if expectedItems == 0 {
		return nil, errors.New("expectedItems must be greater than zero")
	}
	if falsePositiveRate <= 0 || falsePositiveRate >= 1 {
		return nil, errors.New("falsePositiveRate must be between 0 and 1")
	}

	// Optimal size: m = -n * ln(p) / (ln(2)^2)
	n := float64(expectedItems)
	p := falsePositiveRate
	size := uint(math.Ceil(-n * math.Log(p) / (math.Ln2 * math.Ln2)))

	// Optimal number of hash functions: k = (m/n) * ln(2)
	numHashes := uint(math.Ceil((float64(size) / n) * math.Ln2))
	if numHashes == 0 {
		numHashes = 1
	}

	return New(size, numHashes)
}

// Add adds an item to the Bloom filter.
func (bf *BloomFilter) Add(item []byte) {
	bf.mu.Lock()
	defer bf.mu.Unlock()

	for i := uint(0); i < bf.numHashes; i++ {
		hash := bf.hash(item, i)
		bf.bits[hash] = true
	}
}

// Contains checks if an item might be in the set.
// Returns true if the item might be present (with possible false positives).
// Returns false if the item is definitely not present (no false negatives).
func (bf *BloomFilter) Contains(item []byte) bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	for i := uint(0); i < bf.numHashes; i++ {
		hash := bf.hash(item, i)
		if !bf.bits[hash] {
			return false
		}
	}
	return true
}

// hash computes the hash for an item with a given seed.
// Uses FNV-1a hash with different seeds to simulate multiple hash functions.
func (bf *BloomFilter) hash(item []byte, seed uint) uint {
	h := fnv.New64a()
	// Add seed to create different hash functions
	seedBytes := []byte{
		byte(seed >> 24),
		byte(seed >> 16),
		byte(seed >> 8),
		byte(seed),
	}
	h.Write(seedBytes)
	h.Write(item)
	hashValue := h.Sum64()
	return uint(hashValue % uint64(bf.size))
}
