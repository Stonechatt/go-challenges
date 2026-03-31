package main

import (
	"fmt"
	"go-challenges/internal/cache"
	"go-challenges/internal/concurrency/workerpool"
	"os"
)

func main() {
	for {
		fmt.Println("\n\n--------------------------------------")
		fmt.Println("------ Go Challenges Playground ------")
		fmt.Println("--------------------------------------")
		fmt.Println("1: Worker Pool Demo - Hashing a Poem")
		fmt.Println("2: LRU Cache Slow Eviction Demo")
		fmt.Println("3: LRU Cache O(1) Demo")
		fmt.Print("\nSelect an option: ")

		var input string
		fmt.Scanln(&input)
		fmt.Printf("--------------------------------------\n\n\n")

		switch input {
		case "1":
			fmt.Println(">>> Starting Worker Pool Demo...")
			workerpool.RunWorkerPool()
			os.Exit(0)
		case "2":
			fmt.Println(">>> Starting LRU Cache With Slow Eviction Demo...")
			cache.RunLRUSlowEvictionDemo()
			os.Exit(0)
		case "3":
			fmt.Println(">>> Starting O(1) LRU Cache Demo...")
			cache.RunLRUDemo()
			os.Exit(0)
		default:
			fmt.Println("Invalid selection")
			os.Exit(0)
		}
	}
}
