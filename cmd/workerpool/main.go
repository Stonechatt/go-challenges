package main

import (
	"fmt"
	"go-challenges/internal/concurrency/workerpool"
)

func main() {
	fmt.Println("\n\n\n========== Worker Pool Demo - Hashing a Poem ==========")
	workerpool.RunWorkerPool()
}
