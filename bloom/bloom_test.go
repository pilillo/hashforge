package bloom

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
)

func TestNewBloomFilter(t *testing.T) {
	tests := []struct {
		name        string
		size        uint
		numHashes   uint
		expectError bool
	}{
		{"valid parameters", 1000, 3, false},
		{"zero size", 0, 3, true},
		{"zero hashes", 1000, 0, true},
		{"large parameters", 1000000, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bf, err := New(tt.size, tt.numHashes)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if bf == nil {
					t.Error("expected non-nil bloom filter")
				}
			}
		})
	}
}

func TestNewBloomFilterOptimal(t *testing.T) {
	tests := []struct {
		name              string
		expectedItems     uint
		falsePositiveRate float64
		expectError       bool
	}{
		{"valid parameters", 1000, 0.01, false},
		{"zero items", 0, 0.01, true},
		{"invalid FP rate low", 1000, 0, true},
		{"invalid FP rate high", 1000, 1.0, true},
		{"low FP rate", 1000, 0.001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bf, err := NewOptimal(tt.expectedItems, tt.falsePositiveRate)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if bf == nil {
					t.Error("expected non-nil bloom filter")
				}
			}
		})
	}
}

func TestBloomFilterAddAndContains(t *testing.T) {
	bf, err := New(1000, 3)
	if err != nil {
		t.Fatalf("failed to create bloom filter: %v", err)
	}

	// Test that items not added return false
	if bf.Contains([]byte("notadded")) {
		t.Error("empty bloom filter should not contain any items")
	}

	// Add items and test they are found
	items := []string{"apple", "banana", "cherry", "date", "elderberry"}
	for _, item := range items {
		bf.Add([]byte(item))
	}

	for _, item := range items {
		if !bf.Contains([]byte(item)) {
			t.Errorf("bloom filter should contain %s", item)
		}
	}
}

func TestBloomFilterFalsePositiveRate(t *testing.T) {
	expectedItems := uint(10000)
	targetFPR := 0.01
	bf, err := NewOptimal(expectedItems, targetFPR)
	if err != nil {
		t.Fatalf("failed to create bloom filter: %v", err)
	}

	// Add expected number of items
	for i := uint(0); i < expectedItems; i++ {
		item := []byte(fmt.Sprintf("item-%d", i))
		bf.Add(item)
	}

	// Test with items not added
	falsePositives := 0
	testSize := 10000
	for i := 0; i < testSize; i++ {
		item := []byte(fmt.Sprintf("notadded-%d", i))
		if bf.Contains(item) {
			falsePositives++
		}
	}

	actualFPR := float64(falsePositives) / float64(testSize)
	// Allow some margin (2x) since it's probabilistic
	if actualFPR > targetFPR*2 {
		t.Errorf("false positive rate too high: got %.4f, expected around %.4f", actualFPR, targetFPR)
	}
}

func TestBloomFilterConcurrentAccess(t *testing.T) {
	bf, err := New(10000, 5)
	if err != nil {
		t.Fatalf("failed to create bloom filter: %v", err)
	}

	var wg sync.WaitGroup
	numGoroutines := 10
	itemsPerGoroutine := 100

	// Concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < itemsPerGoroutine; j++ {
				item := []byte(fmt.Sprintf("goroutine-%d-item-%d", id, j))
				bf.Add(item)
			}
		}(i)
	}
	wg.Wait()

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < itemsPerGoroutine; j++ {
				item := []byte(fmt.Sprintf("goroutine-%d-item-%d", id, j))
				if !bf.Contains(item) {
					t.Errorf("item should be present: %s", item)
				}
			}
		}(i)
	}
	wg.Wait()

	// Concurrent mixed reads and writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < itemsPerGoroutine; j++ {
				if rand.Intn(2) == 0 {
					item := []byte(fmt.Sprintf("mixed-%d-item-%d", id, j))
					bf.Add(item)
				} else {
					item := []byte(fmt.Sprintf("goroutine-%d-item-%d", id, j%10))
					bf.Contains(item)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestBloomFilterEmptyItem(t *testing.T) {
	bf, err := New(1000, 3)
	if err != nil {
		t.Fatalf("failed to create bloom filter: %v", err)
	}

	// Test empty byte slice
	bf.Add([]byte{})
	if !bf.Contains([]byte{}) {
		t.Error("bloom filter should contain empty item after adding it")
	}
}

func TestBloomFilterLargeItems(t *testing.T) {
	bf, err := New(1000, 3)
	if err != nil {
		t.Fatalf("failed to create bloom filter: %v", err)
	}

	// Test with large items
	largeItem := make([]byte, 10000)
	for i := range largeItem {
		largeItem[i] = byte(i % 256)
	}

	bf.Add(largeItem)
	if !bf.Contains(largeItem) {
		t.Error("bloom filter should contain large item")
	}
}
