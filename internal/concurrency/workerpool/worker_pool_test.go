package workerpool

import (
	"fmt"
	"os"
	"testing"
)

func BenchmarkHashingByron(b *testing.B) {

	// save original stdout, point stdout to nothing and restore after benchmark completion
	// in order to dismiss prints
	oldStdout := os.Stdout
	os.Stdout, _ = os.Open(os.DevNull)
	defer func() { os.Stdout = oldStdout }()

	// testing worker count
	workerCounts := []int{1, 4, 8, 16}
	for _, wc := range workerCounts {
		b.Run(fmt.Sprintf("Workers-%d", wc), func(b *testing.B) {
			for b.Loop() {
				wpHashingByron(600, wc, 1000000, 10000)
			}
		})
	}

	// testing context check frequency
	freqs := []int{1, 1000, 100000, 1000000}
	for _, f := range freqs {
		b.Run(fmt.Sprintf("CtxFreq-%d", f), func(b *testing.B) {
			for b.Loop() {
				wpHashingByron(600, 8, 1000000, f)
			}
		})
	}

	// testing rounds (total workload)
	roundCounts := []int{100000, 500000, 1000000}
	for _, r := range roundCounts {
		b.Run(fmt.Sprintf("Rounds-%d", r), func(b *testing.B) {
			for b.Loop() {
				wpHashingByron(600, 8, r, 10000)
			}
		})
	}
}

/*
BenchmarkHashingByron/Rounds-500000	-10		1		2024026458 ns/op
								   	-10									GOMAXPROCS = Number of logical CPUs available.
											1	 						Number of runs the benchmark executed.
													2024026458 ns/op 	Execution time.
*/
