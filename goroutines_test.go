package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestFanOut(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{0, []int{}},
		{1, []int{0}},
		{5, []int{0, 1, 4, 9, 16}},
	}
	for _, tc := range tests {
		if got := FanOut(tc.n); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("FanOut(%d) = %v, want %v", tc.n, got, tc.want)
		}
	}

	got := FanOut(1000)
	for i, v := range got {
		if v != i*i {
			t.Fatalf("FanOut(1000)[%d] = %d, want %d", i, v, i*i)
		}
	}
}

func TestWorkerPool(t *testing.T) {
	square := func(n int) int { return n * n }
	jobs := make([]int, 100)
	want := make([]int, 100)
	for i := range jobs {
		jobs[i] = i
		want[i] = i * i
	}

	tests := []struct {
		name    string
		workers int
		jobs    []int
		want    []int
	}{
		{"one worker", 1, jobs, want},
		{"four workers", 4, jobs, want},
		{"sixteen workers", 16, jobs, want},
		{"empty jobs", 4, []int{}, []int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := WorkerPool(context.Background(), tc.workers, tc.jobs, square)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WorkerPool(%d workers) = %v, want %v", tc.workers, got, tc.want)
			}
		})
	}
}

func TestWorkerPoolCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make([]int, 1000)
	slow := func(n int) int {
		time.Sleep(10 * time.Millisecond)
		return n
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		WorkerPool(ctx, 4, jobs, slow)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("WorkerPool did not return after the context was cancelled")
	}
}

func TestCounters(t *testing.T) {
	tests := []struct {
		goroutines, increments int
	}{
		{1, 1},
		{10, 100},
		{100, 1000},
	}
	for _, tc := range tests {
		want := tc.goroutines * tc.increments
		if got := CounterMutex(tc.goroutines, tc.increments); got != want {
			t.Errorf("CounterMutex(%d, %d) = %d, want %d", tc.goroutines, tc.increments, got, want)
		}
		if got := CounterAtomic(tc.goroutines, tc.increments); got != int64(want) {
			t.Errorf("CounterAtomic(%d, %d) = %d, want %d", tc.goroutines, tc.increments, got, want)
		}
	}
}

func TestPipeline(t *testing.T) {
	var got []int
	for v := range Pipeline(context.Background(), []int{1, 2, 3, 4, 5}) {
		got = append(got, v)
	}
	want := []int{1, 4, 9, 16, 25}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Pipeline = %v, want %v", got, want)
	}

	var empty []int
	for v := range Pipeline(context.Background(), nil) {
		empty = append(empty, v)
	}
	if len(empty) != 0 {
		t.Errorf("Pipeline(nil) = %v, want empty", empty)
	}
}

func TestPipelineCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	nums := make([]int, 1_000_000)
	out := Pipeline(ctx, nums)

	// Read a couple of values, then stop consuming and cancel.
	<-out
	<-out
	cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range out {
		}
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Pipeline output channel was not closed after cancellation")
	}
}

func TestRunWithTimeout(t *testing.T) {
	t.Run("fast work", func(t *testing.T) {
		err := RunWithTimeout(context.Background(), time.Second, func(ctx context.Context) error {
			return nil
		})
		if err != nil {
			t.Errorf("RunWithTimeout(fast) = %v, want nil", err)
		}
	})

	t.Run("work error is returned", func(t *testing.T) {
		boom := errors.New("boom")
		err := RunWithTimeout(context.Background(), time.Second, func(ctx context.Context) error {
			return boom
		})
		if !errors.Is(err, boom) {
			t.Errorf("RunWithTimeout(error) = %v, want %v", err, boom)
		}
	})

	t.Run("slow work respecting ctx", func(t *testing.T) {
		err := RunWithTimeout(context.Background(), 20*time.Millisecond, func(ctx context.Context) error {
			select {
			case <-time.After(5 * time.Second):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("RunWithTimeout(slow) = %v, want %v", err, context.DeadlineExceeded)
		}
	})

	t.Run("slow work ignoring ctx is abandoned", func(t *testing.T) {
		start := time.Now()
		err := RunWithTimeout(context.Background(), 20*time.Millisecond, func(ctx context.Context) error {
			time.Sleep(500 * time.Millisecond)
			return nil
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("RunWithTimeout(ignoring) = %v, want %v", err, context.DeadlineExceeded)
		}
		if elapsed := time.Since(start); elapsed > 400*time.Millisecond {
			t.Errorf("RunWithTimeout waited %s for work that ignored the deadline", elapsed)
		}
	})
}

func BenchmarkWorkerPool(b *testing.B) {
	jobs := make([]int, 1000)
	for i := range jobs {
		jobs[i] = i
	}
	square := func(n int) int { return n * n }
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		WorkerPool(ctx, 8, jobs, square)
	}
}
