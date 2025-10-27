package hashforge

// Estimator represents data structures that can estimate frequencies of items.
// Implemented by Count-Min Sketch and Count Sketch.
type Estimator interface {
	// Add increments the count for the given item.
	Add(item []byte)

	// Estimate returns the estimated count for the given item.
	Estimate(item []byte) uint64
}

// Filter represents data structures that can test set membership.
// Implemented by Bloom Filter.
type Filter interface {
	// Add adds an item to the filter.
	Add(item []byte)

	// Contains checks if an item might be in the set.
	// Returns true if the item might be present (with possible false positives).
	// Returns false if the item is definitely not present.
	Contains(item []byte) bool
}

// OrderedSet represents data structures that maintain ordered collections.
// Implemented by Skip List.
type OrderedSet[T any] interface {
	// Insert adds an item to the set.
	Insert(item T)

	// Search checks if an item exists in the set.
	Search(item T) bool

	// Delete removes an item from the set.
	Delete(item T) bool
}
