package main

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// runWorkersPool squares every value in jobs using a fan-out/fan-in pool of
// worker goroutines. A producer goroutine feeds the jobs channel, the workers
// write to a results channel, and a sync.WaitGroup closes results once every
// worker has finished. The returned slice is sorted so the output is
// deterministic regardless of scheduling.
//
// If ctx is cancelled, the producer and workers stop early and the function
// returns whatever results were collected so far (possibly none).
func runWorkersPool(ctx context.Context, workers int, jobs []int) []int {
	if workers < 1 {
		workers = 1
	}

	jobCh := make(chan int)
	resultCh := make(chan int, len(jobs))

	// Producer: feed jobs until done or cancelled.
	go func() {
		defer close(jobCh)
		for _, j := range jobs {
			select {
			case jobCh <- j:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Workers: fan out.
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobCh:
					if !ok {
						return
					}
					select {
					case resultCh <- j * j:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	// Close results once every worker has returned.
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Fan in.
	results := make([]int, 0, len(jobs))
	for r := range resultCh {
		results = append(results, r)
	}
	sort.Ints(results)
	return results
}

// concurrentCounter starts the given number of goroutines, each incrementing a
// shared counter the given number of times. The counter is guarded by a
// sync.Mutex, so the result is always goroutines*increments.
func concurrentCounter(goroutines, increments int) int64 {
	var (
		mu      sync.Mutex
		counter int64
		wg      sync.WaitGroup
	)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < increments; i++ {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return counter
}

// atomicCounter is the lock-free variant of concurrentCounter, using
// atomic.Int64 instead of a mutex.
func atomicCounter(goroutines, increments int) int64 {
	var (
		counter atomic.Int64
		wg      sync.WaitGroup
	)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < increments; i++ {
				counter.Add(1)
			}
		}()
	}
	wg.Wait()
	return counter.Load()
}

// withTimeout runs work in its own goroutine and waits for it to finish or for
// the deadline d to pass, whichever comes first. The context handed to work is
// cancelled when withTimeout returns, so well-behaved work stops as well.
// It returns work's error, or ctx.Err() (e.g. context.DeadlineExceeded) if the
// deadline or a parent cancellation fires first.
func withTimeout(ctx context.Context, d time.Duration, work func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()

	// Buffered so the goroutine can always send and exit, even after timeout.
	done := make(chan error, 1)
	go func() {
		done <- work(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
