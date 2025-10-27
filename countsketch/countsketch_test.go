package countsketch

import (
	"fmt"
	"sync"
	"testing"
)

func TestNewCountSketch(t *testing.T) {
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
		{"odd depth", 1000, 7, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, err := New(tt.width, tt.depth)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if cs == nil {
					t.Error("expected non-nil count sketch")
				}
			}
		})
	}
}

func TestNewCountSketchWithEpsilonDelta(t *testing.T) {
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
			cs, err := NewWithEpsilonDelta(tt.epsilon, tt.delta)
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if cs == nil {
					t.Error("expected non-nil count sketch")
				}
			}
		})
	}
}

func TestCountSketchAddAndEstimate(t *testing.T) {
	cs, err := New(1000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	// Initially, all counts should be zero
	if count := cs.Estimate([]byte("notadded")); count != 0 {
		t.Errorf("expected count 0 for non-existent item, got %d", count)
	}

	// Add items with known frequencies
	items := map[string]int64{
		"apple":      5,
		"banana":     10,
		"cherry":     3,
		"date":       1,
		"elderberry": 7,
	}

	for item, count := range items {
		for i := int64(0); i < count; i++ {
			cs.Add([]byte(item))
		}
	}

	// Verify estimates are close to actual counts
	for item, expectedCount := range items {
		estimate := cs.Estimate([]byte(item))
		// Allow some error margin
		diff := abs(estimate - expectedCount)
		if diff > 5 {
			t.Errorf("estimate for %s too far from expected: got %d, expected %d, diff %d",
				item, estimate, expectedCount, diff)
		}
	}
}

func TestCountSketchAddNPositiveAndNegative(t *testing.T) {
	cs, err := New(1000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	item := []byte("test-item")

	// Add positive count
	cs.AddN(item, 100)
	estimate := cs.Estimate(item)
	if abs(estimate-100) > 10 {
		t.Errorf("estimate should be close to 100, got %d", estimate)
	}

	// Add negative count (simulate deletions or decrements)
	cs.AddN(item, -50)
	estimate = cs.Estimate(item)
	if abs(estimate-50) > 10 {
		t.Errorf("estimate should be close to 50 after decrement, got %d", estimate)
	}

	// Negative total
	cs.AddN(item, -100)
	estimate = cs.Estimate(item)
	if abs(estimate-(-50)) > 10 {
		t.Errorf("estimate should be close to -50, got %d", estimate)
	}
}

func TestCountSketchAccuracyVsCountMin(t *testing.T) {
	// Count Sketch should have better accuracy for specific items due to median
	epsilon := 0.01
	delta := 0.01
	cs, err := NewWithEpsilonDelta(epsilon, delta)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	// Add a specific item many times
	targetItem := []byte("target")
	targetCount := int64(1000)
	cs.AddN(targetItem, targetCount)

	// Add noise (many different items)
	for i := 0; i < 10000; i++ {
		cs.Add([]byte(fmt.Sprintf("noise-%d", i)))
	}

	// Estimate should still be reasonably close to actual count
	estimate := cs.Estimate(targetItem)
	diff := abs(estimate - targetCount)
	relativeError := float64(diff) / float64(targetCount)

	if relativeError > 0.2 {
		t.Errorf("relative error too high: %.2f%% (estimate: %d, actual: %d)",
			relativeError*100, estimate, targetCount)
	}
}

func TestCountSketchMedianCalculation(t *testing.T) {
	// Use small depth to verify median behavior
	cs, err := New(100, 5)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	item := []byte("test")
	cs.AddN(item, 100)

	// Add many different items to create noise
	for i := 0; i < 1000; i++ {
		cs.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	// Median should help filter out noise better than minimum
	estimate := cs.Estimate(item)
	// Should be reasonably close despite noise
	if abs(estimate-100) > 50 {
		t.Errorf("median estimate too far from actual: %d vs 100", estimate)
	}
}

func TestCountSketchConcurrentAccess(t *testing.T) {
	cs, err := New(10000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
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
				cs.Add(item)
			}
		}(i)
	}
	wg.Wait()

	// Verify counts are close
	for i := 0; i < numGoroutines; i++ {
		item := []byte(fmt.Sprintf("item-%d", i))
		estimate := cs.Estimate(item)
		if abs(estimate-int64(additionsPerGoroutine)) > 20 {
			t.Errorf("estimate for item-%d should be close to %d, got %d",
				i, additionsPerGoroutine, estimate)
		}
	}

	// Concurrent mixed operations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < additionsPerGoroutine; j++ {
				if j%2 == 0 {
					cs.Add([]byte(fmt.Sprintf("mixed-%d", id)))
				} else {
					cs.Estimate([]byte(fmt.Sprintf("item-%d", id)))
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestCountSketchEmptyItem(t *testing.T) {
	cs, err := New(1000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	// Test empty byte slice
	cs.AddN([]byte{}, 42)
	estimate := cs.Estimate([]byte{})
	if abs(estimate-42) > 10 {
		t.Errorf("estimate for empty item should be close to 42, got %d", estimate)
	}
}

func TestCountSketchLargeItems(t *testing.T) {
	cs, err := New(1000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	// Test with large items
	largeItem := make([]byte, 10000)
	for i := range largeItem {
		largeItem[i] = byte(i % 256)
	}

	cs.AddN(largeItem, 42)
	estimate := cs.Estimate(largeItem)
	if abs(estimate-42) > 10 {
		t.Errorf("estimate should be close to 42, got %d", estimate)
	}
}

func TestCountSketchNegativeFrequencies(t *testing.T) {
	cs, err := New(1000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	item := []byte("test-item")

	// Start with positive count
	cs.AddN(item, 100)

	// Decrement past zero
	cs.AddN(item, -150)

	estimate := cs.Estimate(item)
	if abs(estimate-(-50)) > 20 {
		t.Errorf("estimate should be close to -50, got %d", estimate)
	}
}

// Helper function
func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func TestCountSketchMedianOddDepth(t *testing.T) {
	// Test with odd depth to ensure median works correctly
	cs, err := New(1000, 7)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	cs.AddN([]byte("item"), 100)
	estimate := cs.Estimate([]byte("item"))

	if abs(estimate-100) > 20 {
		t.Errorf("median with odd depth should be close to 100, got %d", estimate)
	}
}

func TestCountSketchMedianEvenDepth(t *testing.T) {
	// Test with even depth to ensure median works correctly
	cs, err := New(1000, 8)
	if err != nil {
		t.Fatalf("failed to create count sketch: %v", err)
	}

	cs.AddN([]byte("item"), 100)
	estimate := cs.Estimate([]byte("item"))

	if abs(estimate-100) > 20 {
		t.Errorf("median with even depth should be close to 100, got %d", estimate)
	}
}
