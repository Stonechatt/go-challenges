package main

import (
	"fmt"
	"go-challenges/internal/cache"
)

func main() {
	fmt.Println("\n\n\n========== LRU Cache Slow Eviction Demo ==========")
	cache.RunLRUSlowEvictionDemo()

	fmt.Println("\n\n\n========== LRU Cache O(1) Demo ==========")
	cache.RunLRUDemo()
}
