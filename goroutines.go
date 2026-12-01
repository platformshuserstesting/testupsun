package main

import (
	"context"
	"sync"
)

// result pairs a computed value with the index of the job that produced it,
// so results can be put back in input order.
type result struct {
	index int
	value int
}

// WorkerPool applies fn to every job using the given number of worker
// goroutines and returns the results in input order.
//
// If ctx is cancelled before all jobs are processed, WorkerPool stops
// dispatching work, waits for its workers to exit, and returns the results
// computed so far (unfinished slots hold zero) together with ctx.Err().
func WorkerPool(ctx context.Context, workers int, jobs []int, fn func(int) int) ([]int, error) {
	if workers < 1 {
		workers = 1
	}

	jobCh := make(chan int)
	resCh := make(chan result)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobCh {
				r := result{index: i, value: fn(jobs[i])}
				select {
				case resCh <- r:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	// Producer: feed job indexes until done or cancelled.
	go func() {
		defer close(jobCh)
		for i := range jobs {
			select {
			case jobCh <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Close the results channel once every worker has exited.
	go func() {
		wg.Wait()
		close(resCh)
	}()

	out := make([]int, len(jobs))
	received := 0
	for r := range resCh {
		out[r.index] = r.value
		received++
	}
	if received < len(jobs) {
		return out, ctx.Err()
	}
	return out, nil
}

// ParallelSums splits nums into up to parts chunks, sums each chunk in its own
// goroutine and combines the partial sums.
func ParallelSums(nums []int, parts int) int {
	if len(nums) == 0 {
		return 0
	}
	if parts < 1 {
		parts = 1
	}
	if parts > len(nums) {
		parts = len(nums)
	}

	chunk := (len(nums) + parts - 1) / parts
	partials := make(chan int, parts)

	var wg sync.WaitGroup
	for start := 0; start < len(nums); start += chunk {
		end := start + chunk
		if end > len(nums) {
			end = len(nums)
		}
		wg.Add(1)
		go func(part []int) {
			defer wg.Done()
			s := 0
			for _, n := range part {
				s += n
			}
			partials <- s
		}(nums[start:end])
	}

	wg.Wait()
	close(partials)

	total := 0
	for s := range partials {
		total += s
	}
	return total
}

// SafeCounter is a counter that is safe for concurrent use.
type SafeCounter struct {
	mu sync.Mutex
	n  int
}

// Inc increments the counter by one.
func (c *SafeCounter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

// Value returns the current counter value.
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// ConcurrentIncrements starts the given number of goroutines, each of which
// increments a shared SafeCounter n times, and returns the final total.
func ConcurrentIncrements(n, goroutines int) int {
	var c SafeCounter
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < n; i++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()
	return c.Value()
}

// Pipeline builds a generator -> square chain of goroutine stages and returns
// the output channel. Every stage closes its output channel when it is done
// or when ctx is cancelled.
func Pipeline(ctx context.Context, in []int) <-chan int {
	gen := make(chan int)
	go func() {
		defer close(gen)
		for _, n := range in {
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
