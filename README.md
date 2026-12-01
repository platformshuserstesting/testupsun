# testupsun

A small Go program that exercises goroutines in a few common patterns, with
tests that check each one is correct and race-free.

Examples (see `goroutines.go`):

- **Fan-out**: `FanOut` starts N goroutines and waits for them with `sync.WaitGroup`.
- **Worker pool**: `WorkerPool` feeds jobs to a fixed number of workers over a
  channel and keeps results in input order.
- **Counters**: `CounterMutex` and `CounterAtomic` increment a shared counter
  safely with `sync.Mutex` and `sync/atomic`.
- **Pipeline**: `Pipeline` chains a generator stage and a squaring stage.
- **Cancellation**: `RunWithTimeout` stops waiting on work once a
  `context.WithTimeout` deadline passes.

Every goroutine exits when its input channel closes or its context is
cancelled, so nothing leaks.

## Requirements

Go 1.22 or newer. Only the standard library is used.

## Run

```sh
go run .
go run . -workers 4 -jobs 100 -timeout 500ms
```

Flags:

| Flag | Default | Meaning |
|---|---|---|
| `-workers` | number of CPUs | worker goroutines in the pool (must be >= 1) |
| `-jobs` | 20 | jobs sent to the pool (must be >= 0) |
| `-timeout` | 2s | deadline for the timeout example (must be > 0) |

Invalid values print an error on stderr and exit with code 2.

## Test

```sh
go test -race -v -timeout 30s ./...
go test -bench=. ./...
```
