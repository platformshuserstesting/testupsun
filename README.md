# Goroutine test program

A small Go program that exercises common goroutine patterns using only the
standard library:

- **Worker pool**: N goroutines read jobs from a channel and return results in
  input order, stopping early when the context is cancelled.
- **Parallel sum**: a `sync.WaitGroup` fan-out that sums slice chunks
  concurrently.
- **Safe counter**: shared state protected by a `sync.Mutex`, incremented from
  many goroutines.
- **Pipeline**: a generator → square chain of channel stages.

## Run

```sh
go run .
go run . -workers 8 -jobs 50
```

`-workers` must be between 1 and 10000 and `-jobs` must be between 0 and 100000;
invalid values print an error and exit with status 2.

## Test

```sh
go test -race ./...
```

The race detector requires cgo; if it is unavailable, run `go test ./...`.
