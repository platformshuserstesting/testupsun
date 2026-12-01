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

// maxJobs and maxWorkers cap -jobs and -workers so a huge value is rejected
// instead of exhausting memory. maxJobs is the largest n whose square (and the
// sum 1..n) still fits in a 32-bit int, so results are correct on 386 and arm.
const (
	maxJobs    = 46340
	maxWorkers = 10000
)

func main() {
	workers := flag.Int("workers", 10, "number of worker goroutines (must be between 1 and 10000)")
	jobs := flag.Int("jobs", 20, "number of jobs to process (must be between 0 and 46340)")
	flag.Parse()

	if *workers <= 0 || *workers > maxWorkers {
		fmt.Fprintf(os.Stderr, "error: -workers must be between 1 and %d\n", maxWorkers)
		os.Exit(2)
	}
	if *jobs < 0 || *jobs > maxJobs {
		fmt.Fprintf(os.Stderr, "error: -jobs must be between 0 and %d\n", maxJobs)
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
	sum := ParallelSums(input, *workers)
	fmt.Printf("Parallel sum of 1..%d in %d parts: %d [%s]\n", *jobs, *workers, sum, time.Since(start))

	const perGoroutine, goroutines = 1000, 100
	start = time.Now()
	total := ConcurrentIncrements(perGoroutine, goroutines)
	fmt.Printf("Safe counter (%d goroutines x %d increments): %d [%s]\n", goroutines, perGoroutine, total, time.Since(start))

	start = time.Now()
	var piped []int
	for v := range Pipeline(ctx, input) {
		piped = append(piped, v)
	}
	fmt.Printf("Pipeline (generate -> square): %v [%s]\n", piped, time.Since(start))
}
