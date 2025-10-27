package hyperloglog

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"testing"
)

func TestNewHyperLogLog(t *testing.T) {
	tests := []struct {
		name        string
		precision   uint8
		expectError bool
	}{
		{"valid precision 14", 14, false},
		{"valid precision 4", 4, false},
		{"valid precision 16", 16, false},
		{"precision too low", 3, true},
		{"precision too high", 17, true},
		{"default precision", 14, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hll, err := New(tt.precision)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if hll == nil {
					t.Error("expected non-nil HyperLogLog")
				}
			}
		})
	}
}

func TestHyperLogLogAddAndCount(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Initially should estimate 0
	if count := hll.Count(); count != 0 {
		t.Errorf("empty HyperLogLog should estimate 0, got %d", count)
	}

	// Add some items
	items := []string{"apple", "banana", "cherry", "date", "elderberry"}
	for _, item := range items {
		hll.Add([]byte(item))
	}

	count := hll.Count()
	// Should be approximately 5, allow some error
	if count < 3 || count > 7 {
		t.Errorf("expected count around 5, got %d", count)
	}
}

func TestHyperLogLogAccuracy(t *testing.T) {
	tests := []struct {
		name      string
		precision uint8
		numItems  int
		errorRate float64
	}{
		{"small dataset p=14", 14, 1000, 0.05},
		{"medium dataset p=14", 14, 10000, 0.03},
		{"large dataset p=14", 14, 100000, 0.02},
		{"high precision p=16", 16, 10000, 0.02},
		{"low precision p=10", 10, 10000, 0.10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hll, err := New(tt.precision)
			if err != nil {
				t.Fatalf("failed to create HyperLogLog: %v", err)
			}

			// Add unique items
			for i := 0; i < tt.numItems; i++ {
				hll.Add([]byte(fmt.Sprintf("item-%d", i)))
			}

			estimate := hll.Count()
			actual := uint64(tt.numItems)

			// Calculate relative error
			var relativeError float64
			if estimate > actual {
				relativeError = float64(estimate-actual) / float64(actual)
			} else {
				relativeError = float64(actual-estimate) / float64(actual)
			}

			if relativeError > tt.errorRate {
				t.Errorf("relative error %.4f exceeds expected %.4f (estimate: %d, actual: %d)",
					relativeError, tt.errorRate, estimate, actual)
			}
		})
	}
}

func TestHyperLogLogDuplicates(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Add the same item multiple times
	item := []byte("test-item")
	for i := 0; i < 100; i++ {
		hll.Add(item)
	}

	// Should still estimate ~1
	count := hll.Count()
	if count > 3 {
		t.Errorf("expected count close to 1 for duplicates, got %d", count)
	}
}

func TestHyperLogLogMerge(t *testing.T) {
	hll1, _ := New(14)
	hll2, _ := New(14)

	// Add different items to each
	for i := 0; i < 1000; i++ {
		hll1.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	for i := 500; i < 1500; i++ {
		hll2.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	// Merge hll2 into hll1
	err := hll1.Merge(hll2)
	if err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	// Should estimate ~1500 unique items (0-1499)
	count := hll1.Count()
	expected := uint64(1500)
	relativeError := math.Abs(float64(count)-float64(expected)) / float64(expected)

	if relativeError > 0.05 {
		t.Errorf("merged count too far from expected: got %d, expected ~%d", count, expected)
	}
}

func TestHyperLogLogMergeDifferentPrecision(t *testing.T) {
	hll1, _ := New(14)
	hll2, _ := New(12)

	// Should error when merging different precisions
	err := hll1.Merge(hll2)
	if err == nil {
		t.Error("expected error when merging HyperLogLogs with different precisions")
	}
}

func TestHyperLogLogClear(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Add items
	for i := 0; i < 100; i++ {
		hll.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	// Clear
	hll.Clear()

	// Should estimate 0
	count := hll.Count()
	if count != 0 {
		t.Errorf("cleared HyperLogLog should estimate 0, got %d", count)
	}
}

func TestHyperLogLogConcurrentAdd(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	var wg sync.WaitGroup
	numGoroutines := 10
	itemsPerGoroutine := 1000

	// Concurrent additions of unique items
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := id * itemsPerGoroutine
			for j := 0; j < itemsPerGoroutine; j++ {
				hll.Add([]byte(fmt.Sprintf("item-%d", start+j)))
			}
		}(i)
	}
	wg.Wait()

	// Should estimate ~10000
	count := hll.Count()
	expected := uint64(numGoroutines * itemsPerGoroutine)
	relativeError := math.Abs(float64(count)-float64(expected)) / float64(expected)

	if relativeError > 0.05 {
		t.Errorf("concurrent count too far from expected: got %d, expected ~%d", count, expected)
	}
}

func TestHyperLogLogConcurrentMixed(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	var wg sync.WaitGroup
	numGoroutines := 10

	// Concurrent mixed operations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if rand.Intn(2) == 0 {
					hll.Add([]byte(fmt.Sprintf("item-%d", id*100+j)))
				} else {
					hll.Count()
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestHyperLogLogEmptyItem(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Add empty byte slice
	hll.Add([]byte{})
	count := hll.Count()

	// Should estimate ~1
	if count > 3 {
		t.Errorf("expected count close to 1 for empty item, got %d", count)
	}
}

func TestHyperLogLogLargeItems(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Add large items
	for i := 0; i < 100; i++ {
		largeItem := make([]byte, 10000)
		for j := range largeItem {
			largeItem[j] = byte((i + j) % 256)
		}
		hll.Add(largeItem)
	}

	count := hll.Count()
	// Should estimate ~100
	if count < 80 || count > 120 {
		t.Errorf("expected count around 100, got %d", count)
	}
}

func TestHyperLogLogSmallCardinality(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Add very few items
	for i := 0; i < 5; i++ {
		hll.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	count := hll.Count()
	// Should be close to 5
	if count < 3 || count > 8 {
		t.Errorf("expected count around 5, got %d", count)
	}
}

func TestHyperLogLogLargeCardinality(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large cardinality test in short mode")
	}

	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HyperLogLog: %v", err)
	}

	// Add many unique items
	n := 1000000
	for i := 0; i < n; i++ {
		hll.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	count := hll.Count()
	expected := uint64(n)
	relativeError := math.Abs(float64(count)-float64(expected)) / float64(expected)

	if relativeError > 0.02 {
		t.Errorf("relative error %.4f too high for large cardinality (estimate: %d, actual: %d)",
			relativeError, count, expected)
	}
}

func TestHyperLogLogMergeMultiple(t *testing.T) {
	// Create multiple HyperLogLogs
	hlls := make([]*HyperLogLog, 5)
	for i := range hlls {
		hlls[i], _ = New(14)
		// Each adds 200 unique items with some overlap
		for j := 0; j < 200; j++ {
			hlls[i].Add([]byte(fmt.Sprintf("item-%d", i*150+j)))
		}
	}

	// Merge all into the first one
	for i := 1; i < len(hlls); i++ {
		if err := hlls[0].Merge(hlls[i]); err != nil {
			t.Fatalf("merge failed: %v", err)
		}
	}

	// Total unique items: HLL0: 0-199, HLL1: 150-349, HLL2: 300-499, HLL3: 450-649, HLL4: 600-799
	// Union: 0-799 = 800 unique items
	count := hlls[0].Count()
	expected := uint64(800)
	relativeError := math.Abs(float64(count)-float64(expected)) / float64(expected)

	if relativeError > 0.1 {
		t.Errorf("merged count too far from expected: got %d, expected ~%d", count, expected)
	}
}
