package skiplist

import (
	"math/rand"
	"sync"
	"testing"
)

func TestNewSkipList(t *testing.T) {
	sl := New[int]()
	if sl == nil {
		t.Error("expected non-nil skip list")
	}
}

func TestSkipListInsertAndSearch(t *testing.T) {
	sl := New[int]()

	// Initially empty
	if sl.Search(42) {
		t.Error("empty skip list should not contain any items")
	}

	// Insert items
	items := []int{5, 2, 8, 1, 9, 3}
	for _, item := range items {
		sl.Insert(item)
	}

	// Verify all items are found
	for _, item := range items {
		if !sl.Search(item) {
			t.Errorf("skip list should contain %d", item)
		}
	}

	// Verify non-existent items are not found
	if sl.Search(100) {
		t.Error("skip list should not contain 100")
	}
}

func TestSkipListDelete(t *testing.T) {
	sl := New[int]()

	// Insert items
	items := []int{5, 2, 8, 1, 9, 3}
	for _, item := range items {
		sl.Insert(item)
	}

	// Delete some items
	if !sl.Delete(5) {
		t.Error("delete should return true for existing item")
	}
	if sl.Search(5) {
		t.Error("deleted item should not be found")
	}

	// Delete non-existent item
	if sl.Delete(100) {
		t.Error("delete should return false for non-existent item")
	}

	// Verify remaining items still exist
	remainingItems := []int{2, 8, 1, 9, 3}
	for _, item := range remainingItems {
		if !sl.Search(item) {
			t.Errorf("skip list should still contain %d", item)
		}
	}
}

func TestSkipListOrdering(t *testing.T) {
	sl := New[int]()

	// Insert in random order
	items := []int{7, 2, 9, 1, 5, 3, 8, 4, 6}
	for _, item := range items {
		sl.Insert(item)
	}

	// The skip list should maintain order internally
	// We can't directly verify internal order, but operations should work correctly
	for i := 1; i <= 9; i++ {
		if !sl.Search(i) {
			t.Errorf("skip list should contain %d", i)
		}
	}
}

func TestSkipListDuplicates(t *testing.T) {
	sl := New[int]()

	// Insert duplicate
	sl.Insert(5)
	sl.Insert(5)
	sl.Insert(5)

	// Should still be searchable
	if !sl.Search(5) {
		t.Error("skip list should contain 5")
	}

	// Delete one occurrence
	sl.Delete(5)

	// After deleting, should still be found if duplicates remain
	// (Implementation dependent - some skip lists allow duplicates, some don't)
	// For this implementation, we'll treat each insert as potentially creating a new node
}

func TestSkipListEmpty(t *testing.T) {
	sl := New[int]()

	// Delete from empty list
	if sl.Delete(42) {
		t.Error("delete from empty list should return false")
	}

	// Search in empty list
	if sl.Search(42) {
		t.Error("search in empty list should return false")
	}
}

func TestSkipListSingleElement(t *testing.T) {
	sl := New[int]()

	sl.Insert(42)
	if !sl.Search(42) {
		t.Error("skip list should contain 42")
	}

	sl.Delete(42)
	if sl.Search(42) {
		t.Error("skip list should not contain 42 after deletion")
	}
}

func TestSkipListLargeDataset(t *testing.T) {
	sl := New[int]()

	// Insert many items
	n := 1000
	for i := 0; i < n; i++ {
		sl.Insert(i)
	}

	// Verify all items
	for i := 0; i < n; i++ {
		if !sl.Search(i) {
			t.Errorf("skip list should contain %d", i)
		}
	}

	// Delete half the items
	for i := 0; i < n; i += 2 {
		if !sl.Delete(i) {
			t.Errorf("delete should succeed for %d", i)
		}
	}

	// Verify deletions
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			if sl.Search(i) {
				t.Errorf("skip list should not contain deleted item %d", i)
			}
		} else {
			if !sl.Search(i) {
				t.Errorf("skip list should still contain %d", i)
			}
		}
	}
}

func TestSkipListConcurrentInsert(t *testing.T) {
	sl := New[int]()

	var wg sync.WaitGroup
	numGoroutines := 10
	itemsPerGoroutine := 100

	// Concurrent insertions
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := id * itemsPerGoroutine
			for j := 0; j < itemsPerGoroutine; j++ {
				sl.Insert(start + j)
			}
		}(i)
	}
	wg.Wait()

	// Verify all items were inserted
	for i := 0; i < numGoroutines*itemsPerGoroutine; i++ {
		if !sl.Search(i) {
			t.Errorf("skip list should contain %d", i)
		}
	}
}

func TestSkipListConcurrentMixed(t *testing.T) {
	sl := New[int]()

	// Pre-populate
	for i := 0; i < 1000; i++ {
		sl.Insert(i)
	}

	var wg sync.WaitGroup
	numGoroutines := 10

	// Concurrent mixed operations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				op := rand.Intn(3)
				value := rand.Intn(1000)
				switch op {
				case 0:
					sl.Insert(value)
				case 1:
					sl.Delete(value)
				case 2:
					sl.Search(value)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestSkipListStrings(t *testing.T) {
	sl := New[string]()

	items := []string{"apple", "banana", "cherry", "date", "elderberry"}
	for _, item := range items {
		sl.Insert(item)
	}

	for _, item := range items {
		if !sl.Search(item) {
			t.Errorf("skip list should contain %s", item)
		}
	}

	sl.Delete("cherry")
	if sl.Search("cherry") {
		t.Error("skip list should not contain cherry after deletion")
	}
}

func TestSkipListFloat64(t *testing.T) {
	sl := New[float64]()

	items := []float64{3.14, 2.71, 1.41, 1.73, 0.577}
	for _, item := range items {
		sl.Insert(item)
	}

	for _, item := range items {
		if !sl.Search(item) {
			t.Errorf("skip list should contain %f", item)
		}
	}

	sl.Delete(2.71)
	if sl.Search(2.71) {
		t.Error("skip list should not contain 2.71 after deletion")
	}
}

func TestSkipListDeleteAll(t *testing.T) {
	sl := New[int]()

	items := []int{5, 2, 8, 1, 9, 3}
	for _, item := range items {
		sl.Insert(item)
	}

	// Delete all items
	for _, item := range items {
		sl.Delete(item)
	}

	// Verify all deleted
	for _, item := range items {
		if sl.Search(item) {
			t.Errorf("skip list should not contain %d after deletion", item)
		}
	}
}

func TestSkipListReinsertAfterDelete(t *testing.T) {
	sl := New[int]()

	sl.Insert(42)
	sl.Delete(42)
	sl.Insert(42)

	if !sl.Search(42) {
		t.Error("skip list should contain 42 after reinsertion")
	}
}

func TestSkipListNegativeNumbers(t *testing.T) {
	sl := New[int]()

	items := []int{-5, -2, 0, 3, 7, -10}
	for _, item := range items {
		sl.Insert(item)
	}

	for _, item := range items {
		if !sl.Search(item) {
			t.Errorf("skip list should contain %d", item)
		}
	}
}

func TestSkipListStress(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping stress test in short mode")
	}

	sl := New[int]()
	n := 10000

	// Insert
	for i := 0; i < n; i++ {
		sl.Insert(i)
	}

	// Random operations
	for i := 0; i < n*2; i++ {
		op := rand.Intn(3)
		value := rand.Intn(n)
		switch op {
		case 0:
			sl.Insert(value)
		case 1:
			sl.Delete(value)
		case 2:
			sl.Search(value)
		}
	}
}
