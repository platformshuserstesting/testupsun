// Command testupsun demonstrates and exercises common goroutine patterns:
// a fan-out/fan-in worker pool, a mutex-guarded shared counter, and
// timeout/cancellation with context.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

const incrementsPerGoroutine = 1000

func main() {
	workers := flag.Int("workers", 4, "number of worker goroutines in the pool")
	jobs := flag.Int("jobs", 10, "number of jobs (squares of 1..jobs) to process")
	goroutines := flag.Int("goroutines", 100, "number of goroutines incrementing the shared counter")
	flag.Parse()

	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "-workers must be at least 1")
		flag.Usage()
		os.Exit(2)
	}
	if *jobs < 0 || *goroutines < 0 {
		fmt.Fprintln(os.Stderr, "-jobs and -goroutines must not be negative")
		flag.Usage()
		os.Exit(2)
	}

	ctx := context.Background()

	// 1. Worker pool (fan-out/fan-in).
	input := make([]int, *jobs)
	for i := range input {
		input[i] = i + 1
	}
	results := runWorkersPool(ctx, *workers, input)
	fmt.Printf("Worker pool (%d workers, %d jobs): %v\n", *workers, *jobs, results)

	// 2. Shared counter.
	expected := int64(*goroutines) * incrementsPerGoroutine
	mutexTotal := concurrentCounter(*goroutines, incrementsPerGoroutine)
	atomicTotal := atomicCounter(*goroutines, incrementsPerGoroutine)
	fmt.Printf("Mutex counter (%d goroutines x %d increments): %d (expected %d)\n",
		*goroutines, incrementsPerGoroutine, mutexTotal, expected)
	fmt.Printf("Atomic counter (%d goroutines x %d increments): %d (expected %d)\n",
		*goroutines, incrementsPerGoroutine, atomicTotal, expected)

	// 3. Timeout / cancellation.
	timeout := 100 * time.Millisecond
	for _, task := range []struct {
		name     string
		duration time.Duration
	}{
		{"fast task", 10 * time.Millisecond},
		{"slow task", 500 * time.Millisecond},
	} {
		err := withTimeout(ctx, timeout, sleepWork(task.duration))
		outcome := "finished"
		if err != nil {
			outcome = "error: " + err.Error()
		}
		fmt.Printf("Timeout demo (%s, %v, timeout %v): %s\n", task.name, task.duration, timeout, outcome)
	}
}

// sleepWork returns work that sleeps for d, stopping early if ctx is cancelled.
func sleepWork(d time.Duration) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		select {
		case <-time.After(d):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
