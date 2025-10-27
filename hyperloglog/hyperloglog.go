package hyperloglog

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"sync"
)

// HyperLogLog is a probabilistic data structure for estimating cardinality (distinct count).
// It provides approximate counts of unique elements with minimal memory usage.
// It is thread-safe and can be used concurrently.
type HyperLogLog struct {
	registers []uint8
	precision uint8
	m         uint32 // number of registers (2^precision)
	alpha     float64
	mu        sync.RWMutex
}

// New creates a new HyperLogLog with the specified precision.
// Precision must be between 4 and 16 (inclusive).
// Higher precision provides better accuracy but uses more memory.
// Memory usage: 2^precision bytes.
// Standard error: 1.04 / sqrt(2^precision)
func New(precision uint8) (*HyperLogLog, error) {
	if precision < 4 || precision > 16 {
		return nil, errors.New("precision must be between 4 and 16")
	}

	m := uint32(1 << precision)

	// Calculate alpha constant for bias correction
	var alpha float64
	switch m {
	case 16:
		alpha = 0.673
	case 32:
		alpha = 0.697
	case 64:
		alpha = 0.709
	default:
		alpha = 0.7213 / (1 + 1.079/float64(m))
	}

	return &HyperLogLog{
		registers: make([]uint8, m),
		precision: precision,
		m:         m,
		alpha:     alpha,
	}, nil
}

// Add adds an item to the HyperLogLog.
func (hll *HyperLogLog) Add(item []byte) {
	hll.mu.Lock()
	defer hll.mu.Unlock()

	// Hash the item
	hash := hll.hash(item)

	// Use first precision bits to determine register index
	idx := hash >> (64 - hll.precision)

	// For the remaining bits, count leading zeros + 1
	// Shift left to remove the index bits, then count leading zeros
	w := hash << hll.precision

	var rho uint8
	if w == 0 {
		// If all remaining bits are 0, rho is (64 - precision) + 1
		rho = uint8(64 - hll.precision + 1)
	} else {
		// Count leading zeros in remaining bits, + 1
		rho = uint8(bits.LeadingZeros64(w)) + 1
	}

	// Update register with maximum value
	if rho > hll.registers[idx] {
		hll.registers[idx] = rho
	}
}

// Count returns the estimated cardinality (number of distinct elements).
func (hll *HyperLogLog) Count() uint64 {
	hll.mu.RLock()
	defer hll.mu.RUnlock()

	// Calculate raw estimate using harmonic mean
	sum := 0.0
	zeros := 0
	for _, val := range hll.registers {
		sum += 1.0 / math.Pow(2.0, float64(val))
		if val == 0 {
			zeros++
		}
	}

	m := float64(hll.m)
	rawEstimate := hll.alpha * m * m / sum

	// Apply corrections based on the range
	var estimate float64

	if rawEstimate <= 2.5*m {
		// Small range correction
		if zeros > 0 {
			estimate = m * math.Log(m/float64(zeros))
		} else {
			estimate = rawEstimate
		}
	} else if rawEstimate <= (1.0/30.0)*math.Pow(2.0, 32) {
		// Intermediate range - no correction
		estimate = rawEstimate
	} else {
		// Large range correction
		estimate = -math.Pow(2.0, 32) * math.Log(1.0-rawEstimate/math.Pow(2.0, 32))
	}

	if estimate < 0 {
		return 0
	}
	return uint64(estimate)
}

// Merge merges another HyperLogLog into this one.
// Both HyperLogLogs must have the same precision.
// After merging, this HyperLogLog will estimate the cardinality of the union.
func (hll *HyperLogLog) Merge(other *HyperLogLog) error {
	if hll.precision != other.precision {
		return fmt.Errorf("cannot merge HyperLogLogs with different precisions: %d vs %d",
			hll.precision, other.precision)
	}

	hll.mu.Lock()
	defer hll.mu.Unlock()

	other.mu.RLock()
	defer other.mu.RUnlock()

	// Take maximum of each register
	for i := range hll.registers {
		if other.registers[i] > hll.registers[i] {
			hll.registers[i] = other.registers[i]
		}
	}

	return nil
}

// Clear resets the HyperLogLog to its initial state.
func (hll *HyperLogLog) Clear() {
	hll.mu.Lock()
	defer hll.mu.Unlock()

	for i := range hll.registers {
		hll.registers[i] = 0
	}
}

// hash computes a 64-bit hash of the item.
func (hll *HyperLogLog) hash(item []byte) uint64 {
	h := sha256.Sum256(item)
	return binary.BigEndian.Uint64(h[:8])
}
