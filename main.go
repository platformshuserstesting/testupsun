// Command testupsun runs a set of small goroutine examples and prints their
// results: WaitGroup fan-out, a channel-fed worker pool, mutex and atomic
// counters, a pipeline and cancellation with a context timeout.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("testupsun", flag.ContinueOnError)
	fs.SetOutput(stderr)
	workers := fs.Int("workers", runtime.NumCPU(), "number of worker goroutines in the worker pool (>= 1)")
	jobs := fs.Int("jobs", 20, "number of jobs sent to the worker pool (>= 0)")
	timeout := fs.Duration("timeout", 2*time.Second, "deadline for the timeout example (> 0)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	switch {
	case *workers < 1:
		fmt.Fprintf(stderr, "error: -workers must be at least 1, got %d\n", *workers)
		return 2
	case *jobs < 0:
		fmt.Fprintf(stderr, "error: -jobs must not be negative, got %d\n", *jobs)
		return 2
	case *timeout <= 0:
		fmt.Fprintf(stderr, "error: -timeout must be positive, got %s\n", *timeout)
		return 2
	}

	ctx := context.Background()

	fmt.Fprintln(stdout, "== Fan-out with sync.WaitGroup ==")
	fmt.Fprintf(stdout, "squares of 0..9: %v\n\n", FanOut(10))

	fmt.Fprintf(stdout, "== Worker pool (%d workers, %d jobs) ==\n", *workers, *jobs)
	input := make([]int, *jobs)
	for i := range input {
		input[i] = i + 1
	}
	results := WorkerPool(ctx, *workers, input, func(n int) int { return n * n })
	fmt.Fprintf(stdout, "results: %v\n\n", results)

	const goroutines, increments = 100, 1000
	fmt.Fprintf(stdout, "== Counters (%d goroutines x %d increments) ==\n", goroutines, increments)
	fmt.Fprintf(stdout, "mutex:  %d\n", CounterMutex(goroutines, increments))
	fmt.Fprintf(stdout, "atomic: %d\n", CounterAtomic(goroutines, increments))
	fmt.Fprintf(stdout, "expected: %d\n\n", goroutines*increments)

	fmt.Fprintln(stdout, "== Pipeline (generate -> square) ==")
	var piped []int
	for v := range Pipeline(ctx, []int{1, 2, 3, 4, 5}) {
		piped = append(piped, v)
	}
	fmt.Fprintf(stdout, "output: %v\n\n", piped)

	fmt.Fprintf(stdout, "== Cancellation with context.WithTimeout (%s) ==\n", *timeout)
	fast := RunWithTimeout(ctx, *timeout, func(ctx context.Context) error { return nil })
	fmt.Fprintf(stdout, "fast work: %s\n", describe(fast))
	slow := RunWithTimeout(ctx, *timeout, func(ctx context.Context) error {
		// Slow work never finishes on its own; it stops when the deadline passes.
		<-ctx.Done()
		return ctx.Err()
	})
	fmt.Fprintf(stdout, "slow work: %s\n", describe(slow))

	return 0
}

func describe(err error) string {
	if err == nil {
		return "completed"
	}
	return err.Error()
}
