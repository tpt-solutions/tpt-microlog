# Go batch worker (tpt-microlog starter)

A starter for a Go program that reads jobs from stdin, logs each one through
tpt-microlog, and exits with a meaningful status code. It is the shape of a
Kubernetes Job, a cron task, or a queue consumer run in batches.

Unlike the Python and Node templates, this one calls the native engine through
cgo, so it needs a C toolchain and the `libtpt_log_ffi` library.

## Layout

| File | Purpose |
| --- | --- |
| `worker.go` | `processJob()` and `Run()`: put your work in `doWork()` |
| `config.go` | Builds the engine's TOML from `TPT_LOG_*` environment variables |
| `main.go` | Entry point: reads stdin, drains the logger, sets the exit code |
| `worker_test.go` | Unit tests with a fake logger, no native library needed |
| `worker_integration_test.go` | Runs the worker against the real engine (file backend) |
| `go.mod` | Module file, resolved from the Go module proxy once published |
| `dev.mod` | Same requirements, resolved from a local `tpt-log-go/` copy (see below) |
| `Dockerfile` | Container image (multi-stage, runs as uid 65534) |
| `.env.example` | Environment variables to copy to `.env` |
| `../helm/tpt-worker/` | Helm chart for a Kubernetes Job running this worker |

## Use it

Once `tpt-log-go` is published and tagged, a plain `go` command is enough:

```sh
go test ./...
go build -o my-worker .
printf 'invoice-1\ninvoice-2\n' | TPT_LOG_BACKEND=console ./my-worker
echo "exit code: $?"   # 0 ok, 1 some jobs failed, 2 crashed or bad config
```

### Before the module is published

`go.mod` requires `github.com/tpt-solutions/tpt-microlog/tpt-log-go v0.1.0`,
which is not on the module proxy yet. Use `dev.mod` instead, which replaces it
with a local folder:

1. Copy the module next to this file: `cp -r /path/to/tpt-microlog/tpt-log-go ./tpt-log-go`
2. Build and test with the alternate module file:
   `go test -modfile=dev.mod ./...` and `go build -modfile=dev.mod -o my-worker .`
3. Delete the `tpt-log-go/` copy before committing (`.gitignore` already excludes it).

The native library must be in `tpt-log-go/lib/<goos>_<goarch>/`, or passed with
`CGO_LDFLAGS`. On Windows, build with the GNU toolchain (see the tpt-log-go README).

## Make it yours

1. Replace the body of `doWork()` with your work. Return an error to fail the
   job; `processJob()` logs it and the batch carries on.
2. Add context to log calls through the metadata map:
   `log.Info("charged", map[string]any{"order_id": 7})`.
3. Choose a backend in `.env` (see `.env.example`), then set secrets outside the
   file.

## Why `Shutdown()` and then `Close()`

A batch process exits as soon as `main` returns. `Shutdown()` flushes and drains
in-flight batches, bounded by `TPT_LOG_SHUTDOWN_TIMEOUT_MS`, so a slow backend
cannot hang the exit. `Close()` then frees the native handle. `main` does both
in a `defer`, so the logger is drained on every return path.

## Docker

```sh
docker build --build-arg MODFILE=dev.mod -t my-go-worker .    # before publish
docker build -t my-go-worker .                                # after publish
cat jobs.txt | docker run -i --env-file .env my-go-worker
```

The build needs the Linux library at `tpt-log-go/lib/linux_amd64/libtpt_log_ffi.a`
in the build context, so run the `dev.mod` steps first.

## Status

- Unit tests and the end-to-end test against the file backend pass locally
  on Windows (GNU toolchain) with the module copied in.
- The compiled binary exits 0 for a clean batch, 1 when a job fails, and 2 for a
  bad configuration.
- The Docker image builds with `--build-arg MODFILE=dev.mod` (Linux library built
  in a `rust:1-bookworm` container). It runs as uid 65534: a clean batch exits 0,
  a batch with a failed job exits 1, and a bad configuration exits 2.
- Not run: `docker build` without `MODFILE`, which needs the published module.
