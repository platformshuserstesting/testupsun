package main

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i + 1
	}
	return s
}

func square(n int) int { return n * n }

func TestWorkerPoolPreservesOrder(t *testing.T) {
	jobs := seq(100)
	want := make([]int, len(jobs))
	for i, j := range jobs {
		want[i] = square(j)
	}

	for _, workers := range []int{1, 4, 16} {
		got, err := WorkerPool(context.Background(), workers, jobs, square)
		if err != nil {
			t.Fatalf("workers=%d: unexpected error: %v", workers, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("workers=%d: got %v, want %v", workers, got, want)
		}
	}
}

func TestWorkerPoolEmpty(t *testing.T) {
	got, err := WorkerPool(context.Background(), 4, nil, square)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestWorkerPoolCancellation(t *testing.T) {
	before := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	slow := func(n int) int {
		time.Sleep(10 * time.Millisecond)
		return n
	}
	time.AfterFunc(20*time.Millisecond, cancel)

	done := make(chan error, 1)
	go func() {
		_, err := WorkerPool(ctx, 2, seq(1000), slow)
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got error %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("WorkerPool did not stop after cancellation")
	}

	// Allow exiting goroutines to be reaped, then check for leaks.
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before+1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before+1 {
		t.Errorf("possible goroutine leak: %d goroutines before, %d after", before, n)
	}
}

func TestParallelSum(t *testing.T) {
	tests := []struct {
		name  string
		nums  []int
		parts int
	}{
		{"empty", nil, 4},
		{"single", []int{7}, 1},
		{"even split", seq(100), 4},
		{"uneven split", seq(101), 7},
		{"parts greater than len", seq(3), 10},
		{"zero parts", seq(10), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := 0
			for _, n := range tt.nums {
				want += n
			}
			if got := ParallelSum(tt.nums, tt.parts); got != want {
				t.Errorf("ParallelSum(%v, %d) = %d, want %d", tt.nums, tt.parts, got, want)
			}
		})
	}
}

func TestConcurrentIncrement(t *testing.T) {
	tests := []struct{ n, goroutines int }{
		{0, 10},
		{1, 1},
		{1000, 100},
		{50, 500},
	}
	for _, tt := range tests {
		if got, want := ConcurrentIncrement(tt.n, tt.goroutines), tt.n*tt.goroutines; got != want {
			t.Errorf("ConcurrentIncrement(%d, %d) = %d, want %d", tt.n, tt.goroutines, got, want)
		}
	}
}

func TestPipeline(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", nil, nil},
		{"values", []int{1, 2, 3, 4}, []int{1, 4, 9, 16}},
		{"negative", []int{-3, 0, 3}, []int{9, 0, 9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			for v := range Pipeline(context.Background(), tt.in) {
				got = append(got, v)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPipelineCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	out := Pipeline(ctx, seq(1000))
	<-out
	cancel()

	timeout := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("pipeline output was not closed after cancellation")
		}
	}
}
