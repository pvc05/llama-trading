package utils

import "LlamaTrader/logic"

// Node represents a key-value pair in the hash map
type Node struct {
	key   string
	value *logic.StockInfo
	next  *Node
}

// HashMap represents the hash map structure
type HashMap struct {
	buckets []*Node
	size    int
}
