package countmin

import (
	"fmt"
	"sync"
	"testing"
)

func TestNewCountMinSketch(t *testing.T) {
	tests := []struct {
		name        string
		width       uint
		depth       uint
		expectError bool
	}{
		{"valid parameters", 1000, 5, false},
		{"zero width", 0, 5, true},
		{"zero depth", 1000, 0, true},
		{"both zero", 0, 0, true},
		{"large parameters", 100000, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cms, err := New(tt.width, tt.depth)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if cms == nil {
					t.Error("expected non-nil count-min sketch")
				}
			}
		})
	}
}

func TestNewCountMinSketchWithEpsilonDelta(t *testing.T) {
	tests := []struct {
		name        string
		epsilon     float64
		delta       float64
		expectError bool
	}{
		{"valid parameters", 0.001, 0.01, false},
		{"zero epsilon", 0, 0.01, true},
		{"zero delta", 0.001, 0, true},
		{"delta >= 1", 0.001, 1.0, true},
		{"epsilon >= 1", 1.0, 0.01, true},
		{"tight bounds", 0.0001, 0.0001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cms, err := NewWithEpsilonDelta(tt.epsilon, tt.delta)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if cms == nil {
					t.Error("expected non-nil count-min sketch")
				}
			}
		})
	}
}

func TestCountMinSketchAddAndEstimate(t *testing.T) {
	cms, err := New(1000, 5)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	// Initially, all counts should be zero
	if count := cms.Estimate([]byte("notadded")); count != 0 {
		t.Errorf("expected count 0 for non-existent item, got %d", count)
	}

	// Add items with known frequencies
	items := map[string]uint64{
		"apple":      5,
		"banana":     10,
		"cherry":     3,
		"date":       1,
		"elderberry": 7,
	}

	for item, count := range items {
		for i := uint64(0); i < count; i++ {
			cms.Add([]byte(item))
		}
	}

	// Verify estimates
	for item, expectedCount := range items {
		estimate := cms.Estimate([]byte(item))
		if estimate < expectedCount {
			t.Errorf("estimate for %s should be >= %d, got %d", item, expectedCount, estimate)
		}
	}
}

func TestCountMinSketchAddN(t *testing.T) {
	cms, err := New(1000, 5)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	// Add 100 occurrences at once
	item := []byte("test-item")
	cms.AddN(item, 100)

	estimate := cms.Estimate(item)
	if estimate < 100 {
		t.Errorf("estimate should be >= 100, got %d", estimate)
	}
}

func TestCountMinSketchAccuracy(t *testing.T) {
	// Create with specific error bounds
	epsilon := 0.001
	delta := 0.01
	cms, err := NewWithEpsilonDelta(epsilon, delta)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	// Add many items
	totalCount := uint64(0)
	numItems := 1000
	for i := 0; i < numItems; i++ {
		count := uint64(i % 100)
		item := []byte(fmt.Sprintf("item-%d", i))
		cms.AddN(item, count)
		totalCount += count
	}

	// Verify some estimates are within error bounds
	errorBound := float64(totalCount) * epsilon
	errorsWithinBound := 0

	for i := 0; i < numItems; i++ {
		trueCount := uint64(i % 100)
		item := []byte(fmt.Sprintf("item-%d", i))
		estimate := cms.Estimate(item)

		if estimate >= trueCount {
			error := float64(estimate - trueCount)
			if error <= errorBound {
				errorsWithinBound++
			}
		}
	}

	// Most estimates should be within error bounds
	successRate := float64(errorsWithinBound) / float64(numItems)
	if successRate < 0.9 {
		t.Errorf("too many estimates outside error bounds: %.2f%% within bounds", successRate*100)
	}
}

func TestCountMinSketchConcurrentAccess(t *testing.T) {
	cms, err := New(10000, 7)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	var wg sync.WaitGroup
	numGoroutines := 10
	additionsPerGoroutine := 100

	// Concurrent additions
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			item := []byte(fmt.Sprintf("item-%d", id))
			for j := 0; j < additionsPerGoroutine; j++ {
				cms.Add(item)
			}
		}(i)
	}
	wg.Wait()

	// Verify counts
	for i := 0; i < numGoroutines; i++ {
		item := []byte(fmt.Sprintf("item-%d", i))
		estimate := cms.Estimate(item)
		if estimate < uint64(additionsPerGoroutine) {
			t.Errorf("estimate for item-%d should be >= %d, got %d", i, additionsPerGoroutine, estimate)
		}
	}

	// Concurrent mixed operations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < additionsPerGoroutine; j++ {
				if j%2 == 0 {
					cms.Add([]byte(fmt.Sprintf("mixed-%d", id)))
				} else {
					cms.Estimate([]byte(fmt.Sprintf("item-%d", id)))
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestCountMinSketchEmptyItem(t *testing.T) {
	cms, err := New(1000, 5)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	// Test empty byte slice
	cms.Add([]byte{})
	estimate := cms.Estimate([]byte{})
	if estimate < 1 {
		t.Error("estimate for empty item should be >= 1 after adding it")
	}
}

func TestCountMinSketchLargeItems(t *testing.T) {
	cms, err := New(1000, 5)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	// Test with large items
	largeItem := make([]byte, 10000)
	for i := range largeItem {
		largeItem[i] = byte(i % 256)
	}

	cms.AddN(largeItem, 42)
	estimate := cms.Estimate(largeItem)
	if estimate < 42 {
		t.Errorf("estimate should be >= 42, got %d", estimate)
	}
}

func TestCountMinSketchMonotonicity(t *testing.T) {
	cms, err := New(1000, 5)
	if err != nil {
		t.Fatalf("failed to create count-min sketch: %v", err)
	}

	item := []byte("test-item")

	// Estimates should never decrease
	previousEstimate := cms.Estimate(item)
	for i := 0; i < 100; i++ {
		cms.Add(item)
		currentEstimate := cms.Estimate(item)
		if currentEstimate < previousEstimate {
			t.Errorf("estimate decreased from %d to %d", previousEstimate, currentEstimate)
		}
		previousEstimate = currentEstimate
	}
}
