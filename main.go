// Command testupsun demonstrates and exercises common goroutine patterns:
// a worker pool, a WaitGroup fan-out, mutex-protected shared state and a
// channel pipeline with context cancellation.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	workers := flag.Int("workers", 4, "number of worker goroutines (must be > 0)")
	jobs := flag.Int("jobs", 20, "number of jobs to process (must be >= 0)")
	flag.Parse()

	if *workers <= 0 {
		fmt.Fprintln(os.Stderr, "error: -workers must be greater than 0")
		os.Exit(2)
	}
	if *jobs < 0 {
		fmt.Fprintln(os.Stderr, "error: -jobs must not be negative")
		os.Exit(2)
	}

	ctx := context.Background()

	input := make([]int, *jobs)
	for i := range input {
		input[i] = i + 1
	}

	start := time.Now()
	squares, err := WorkerPool(ctx, *workers, input, func(n int) int { return n * n })
	if err != nil {
		fmt.Fprintln(os.Stderr, "worker pool:", err)
		os.Exit(1)
	}
	fmt.Printf("Worker pool (%d workers, %d jobs): %v [%s]\n", *workers, *jobs, squares, time.Since(start))

	start = time.Now()
	sum := ParallelSum(input, *workers)
	fmt.Printf("Parallel sum of 1..%d in %d parts: %d [%s]\n", *jobs, *workers, sum, time.Since(start))

	const perGoroutine, goroutines = 1000, 100
	start = time.Now()
	total := ConcurrentIncrement(perGoroutine, goroutines)
	fmt.Printf("Safe counter (%d goroutines x %d increments): %d [%s]\n", goroutines, perGoroutine, total, time.Since(start))

	start = time.Now()
	var piped []int
	for v := range Pipeline(ctx, input) {
		piped = append(piped, v)
	}
	fmt.Printf("Pipeline (generate -> square): %v [%s]\n", piped, time.Since(start))
}
