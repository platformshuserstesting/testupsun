# testupsun

A small Go program (standard library only) that exercises goroutines:

- **Worker pool** – fan-out/fan-in: a channel of jobs feeds N worker goroutines that square each value; a `sync.WaitGroup` closes the results channel when all workers are done.
- **Shared counter** – many goroutines increment one counter, guarded by a `sync.Mutex` (plus an `atomic.Int64` variant).
- **Timeout / cancellation** – work runs in a goroutine and is raced against a `context` deadline.

## Run

```sh
go run .
go run . -workers 8 -jobs 50 -goroutines 200
```

Flags:

| Flag          | Default | Description                                         |
|---------------|---------|-----------------------------------------------------|
| `-workers`    | 4       | number of worker goroutines in the pool             |
| `-jobs`       | 10      | number of jobs (squares of 1..jobs) to process      |
| `-goroutines` | 100     | number of goroutines incrementing the shared counter |

## Test

```sh
go vet ./...
go test -race ./...
```

The race detector (`-race`) checks the concurrency for data races; it needs cgo on some platforms, and plain `go test ./...` works without it.
