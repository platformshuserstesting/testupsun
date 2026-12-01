package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// FanOut starts n goroutines; goroutine i writes i*i into its own slot of a
// pre-sized slice. A sync.WaitGroup waits for all of them to finish. Each
// goroutine owns a distinct index, so no further synchronisation is needed.
func FanOut(n int) []int {
	if n <= 0 {
		return []int{}
	}
	out := make([]int, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			out[i] = i * i
		}(i)
	}
	wg.Wait()
	return out
}

type indexed struct {
	idx int
	val int
}

// WorkerPool processes jobs with a fixed number of worker goroutines. Jobs are
// fed through a channel and results come back through another; each result
// carries its input index so the returned slice keeps the input order.
//
// If ctx is cancelled, every goroutine stops, the results channel is closed and
// WorkerPool returns whatever was computed so far (unprocessed slots are zero).
func WorkerPool(ctx context.Context, workers int, jobs []int, fn func(int) int) []int {
	out := make([]int, len(jobs))
	if len(jobs) == 0 {
		return out
	}
	if workers < 1 {
		workers = 1
	}

	jobsCh := make(chan indexed)
	results := make(chan indexed)

	// Producer: feeds jobs until done or cancelled.
	go func() {
		defer close(jobsCh)
		for i, v := range jobs {
			select {
			case jobsCh <- indexed{idx: i, val: v}:
			case <-ctx.Done():
				return
			}
		}
	}()

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for j := range jobsCh {
				r := indexed{idx: j.idx, val: fn(j.val)}
				select {
				case results <- r:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	// Close results once every worker has exited.
	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		out[r.idx] = r.val
	}
	return out
}

// CounterMutex increments a shared int from many goroutines, guarding it with
// a sync.Mutex. It returns goroutines*increments.
func CounterMutex(goroutines, increments int) int {
	var (
		mu    sync.Mutex
		count int
		wg    sync.WaitGroup
	)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < increments; i++ {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return count
}

// CounterAtomic increments a shared counter from many goroutines using
// sync/atomic. It returns goroutines*increments.
func CounterAtomic(goroutines, increments int) int64 {
	var (
		count atomic.Int64
		wg    sync.WaitGroup
	)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < increments; i++ {
				count.Add(1)
			}
		}()
	}
	wg.Wait()
	return count.Load()
}

// Pipeline wires a generator stage to a squaring stage and returns the final
// channel. Each stage closes its output channel when its input is exhausted or
// ctx is cancelled, so ranging over the result always terminates.
func Pipeline(ctx context.Context, nums []int) <-chan int {
	gen := make(chan int)
	go func() {
		defer close(gen)
		for _, n := range nums {
			select {
			case gen <- n:
			case <-ctx.Done():
				return
			}
		}
	}()

	sq := make(chan int)
	go func() {
		defer close(sq)
		for n := range gen {
			select {
			case sq <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return sq
}

// RunWithTimeout runs work in a goroutine with a context that expires after d.
// It returns work's error if work finishes first, or the context's error
// (context.DeadlineExceeded on timeout) otherwise. Work that ignores the
// deadline is abandoned; its result channel is buffered so the goroutine can
// still exit once work eventually returns.
func RunWithTimeout(ctx context.Context, d time.Duration, work func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()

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
