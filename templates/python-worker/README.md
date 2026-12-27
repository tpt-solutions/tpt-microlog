# Python batch worker (tpt-microlog starter)

A starter for a Python job that reads work from stdin, logs each job through
tpt-microlog, and exits with a meaningful status code. It is the shape of a
Kubernetes Job, a cron task, or a queue consumer run in batches.

## Layout

| File | Purpose |
| --- | --- |
| `app/worker.py` | Logger setup and `process_job()`: put your work here |
| `app/__main__.py` | Entry point: reads stdin, drains the logger, sets the exit code |
| `tests/test_worker.py` | Runs against the file backend, no network |
| `Dockerfile` | Container image |
| `.env.example` | Environment variables to copy to `.env` |
| `../kubernetes/worker-job.yaml` | Kubernetes ConfigMap, Secret and Job for this worker |

## Use it

```sh
pip install -r requirements.txt
pytest
printf 'invoice-1\ninvoice-2\n' | TPT_LOG_BACKEND=console python -m app
echo "exit code: $?"   # 0 ok, 1 some jobs failed, 2 crashed
```

## Make it yours

1. Replace the body of `process_job()` with your work. Keep the `try` so one bad
   job is logged and the batch continues.
2. Add context with keyword arguments: `log.info("charged", order_id=7)`.
3. Choose a backend in `.env` (see `.env.example`), then set secrets outside the file.

## Why `shutdown()` and not just `flush()`

A batch process exits as soon as `main()` returns. `shutdown()` flushes and drains
in-flight batches, bounded by `TPT_LOG_SHUTDOWN_TIMEOUT_MS`, so a slow backend
cannot hang the exit. Use `flush()` only in long-running processes that keep
running afterwards.

## Status

Tests run locally against the Python wrapper built from this repo. The Dockerfile
installs `tpt-microlog` from PyPI, which is not yet published, so the default
`docker build` fails at the install step. Build with a local Linux wheel instead:
copy it next to the Dockerfile and pass `--build-arg TPT_MICROLOG=./<wheel-file>`.
With that, the image builds and runs: a clean batch exits 0, a batch with a failed job
exits 1, and the process runs as uid 65534. The image sets `TPT_LOG_WAL_DIR` to a
writable path under `/tmp`, because that user has no home directory.
