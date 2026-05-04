package utils

import "LlamaTrader/logic"

// NewHashMap creates a new hash map with given size
func NewHashMap(size int) *HashMap {
	return &HashMap{
		buckets: make([]*Node, size),
		size:    size,
	}
}

// hash generates a simple hash code for a string key
func (h *HashMap) hash(key string) int {
	hash := 0
	for i := 0; i < len(key); i++ {
		hash = 31*hash + int(key[i])
	}
	return hash % h.size
}

// Put adds or updates a key-value pair in the hash map
func (h *HashMap) Put(key string, value *logic.StockInfo) {
	index := h.hash(key)

	// If bucket is empty
	if h.buckets[index] == nil {
		h.buckets[index] = &Node{key: key, value: value}
		return
	}

	// Handle collision by traversing the linked list
	current := h.buckets[index]
	for current != nil {
		if current.key == key {
			current.value = value // Update existing key
			return
		}
		if current.next == nil {
			break
		}
		current = current.next
	}
	current.next = &Node{key: key, value: value}
}

// Get retrieves a value by key from the hash map
func (h *HashMap) Get(key string) (*logic.StockInfo, bool) {
	index := h.hash(key)

	current := h.buckets[index]
	for current != nil {
		if current.key == key {
			return current.value, true
		}
		current = current.next
	}
	return nil, false
}

// Delete removes a key-value pair from the hash map
func (h *HashMap) Delete(key string) bool {
	index := h.hash(key)

	if h.buckets[index] == nil {
		return false
	}

	// If it's the first node
	if h.buckets[index].key == key {
		h.buckets[index] = h.buckets[index].next
		return true
	}

	// Check rest of the chain
	current := h.buckets[index]
	for current.next != nil {
		if current.next.key == key {
			current.next = current.next.next
			return true
		}
		current = current.next
	}
	return false
}

// GetKeys returns all keys in the hash map
func (h *HashMap) GetKeys() []string {
	keys := make([]string, 0)

	// Iterate through all buckets
	for _, bucket := range h.buckets {
		// Traverse the linked list in each bucket
		current := bucket
		for current != nil {
			keys = append(keys, current.key)
			current = current.next
		}
	}
	return keys
}
