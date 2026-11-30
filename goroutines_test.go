package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestRunWorkersPool(t *testing.T) {
	tests := []struct {
		name    string
		workers int
		jobs    int
	}{
		{"single worker", 1, 10},
		{"several workers", 4, 10},
		{"more workers than jobs", 16, 3},
		{"many jobs", 8, 500},
		{"no jobs", 4, 0},
		{"zero workers falls back to one", 0, 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := make([]int, tc.jobs)
			want := make([]int, tc.jobs)
			for i := range input {
				input[i] = i + 1
				want[i] = (i + 1) * (i + 1)
			}
			got := runWorkersPool(context.Background(), tc.workers, input)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("runWorkersPool(%d workers, %d jobs) = %v, want %v", tc.workers, tc.jobs, got, want)
			}
		})
	}
}

func TestRunWorkersPoolCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	input := make([]int, 10000)
	for i := range input {
		input[i] = i + 1
	}

	done := make(chan []int, 1)
	go func() {
		done <- runWorkersPool(ctx, 4, input)
	}()

	select {
	case got := <-done:
		if len(got) >= len(input)/2 {
			t.Fatalf("got %d results after cancellation, want fewer than %d", len(got), len(input)/2)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runWorkersPool did not return promptly after cancellation")
	}
}

func TestCounters(t *testing.T) {
	tests := []struct {
		goroutines int
		increments int
	}{
		{1, 1},
		{10, 100},
		{100, 1000},
		{0, 1000},
	}
	for _, tc := range tests {
		want := int64(tc.goroutines * tc.increments)
		if got := concurrentCounter(tc.goroutines, tc.increments); got != want {
			t.Errorf("concurrentCounter(%d, %d) = %d, want %d", tc.goroutines, tc.increments, got, want)
		}
		if got := atomicCounter(tc.goroutines, tc.increments); got != want {
			t.Errorf("atomicCounter(%d, %d) = %d, want %d", tc.goroutines, tc.increments, got, want)
		}
	}
}

func TestWithTimeout(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		work    func(ctx context.Context) error
		wantErr error
	}{
		{"fast work finishes", sleepWork(time.Millisecond), nil},
		{"slow work hits deadline", sleepWork(5 * time.Second), context.DeadlineExceeded},
		{"work error is returned", func(context.Context) error { return errBoom }, errBoom},
		{
			"work ignoring context still times out",
			func(context.Context) error { time.Sleep(500 * time.Millisecond); return nil },
			context.DeadlineExceeded,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := withTimeout(context.Background(), 50*time.Millisecond, tc.work)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("withTimeout() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestWithTimeoutParentCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := withTimeout(ctx, time.Second, sleepWork(5*time.Second))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("withTimeout() error = %v, want %v", err, context.Canceled)
	}
}
