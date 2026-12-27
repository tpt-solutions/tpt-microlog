# Node batch worker (tpt-microlog starter)

A starter for a Node.js job that reads work from stdin, logs each job through
tpt-microlog, and exits with a meaningful status code. It is the shape of a
Kubernetes Job, a cron task, or a queue consumer run in batches.

## Layout

| File | Purpose |
| --- | --- |
| `src/worker.mjs` | Logger setup and `processJob()`: put your work here |
| `src/index.mjs` | Entry point: reads stdin, drains the logger, sets the exit code |
| `test/worker.test.js` | Runs against a captured transport, no network |
| `Dockerfile` | Container image |
| `.env.example` | Environment variables to copy to `.env` |
| `../kubernetes/worker-job.yaml` | Kubernetes ConfigMap, Secret and Job for this worker |

## Use it

```sh
npm install
npm test
printf 'invoice-1\nbad job!\ninvoice-2\n' | npm start   # no TPT_LOG_ENDPOINT: JSON lines on stderr
echo "exit code: $?"   # 0 ok, 1 some jobs failed, 2 crashed
```

## Make it yours

1. Replace the body of `processJob()` with your work. Keep the `try` so one bad
   job is logged and the batch continues.
2. Add context with fields: `log.info('charged', { order_id: 7 })`.
3. Set `TPT_LOG_ENDPOINT` in `.env` to ship logs (see `.env.example`), then set secrets outside the file.

## Why `shutdown()` and not just `flush()`

A batch process exits as soon as the script finishes. `shutdown()` flushes and
drains in-flight batches, bounded by `TPT_LOG_SHUTDOWN_TIMEOUT_MS`, so a slow
backend cannot hang the exit.

## Status

Tests run locally against the WASM package built from this repo. The Dockerfile
and `package.json` depend on `tpt-microlog` from npm, which is not yet published, so
`docker build` fails at the install step (npm `E404`) until it is. Build with a packed
local tarball instead: run `npm pack` in `tpt-microlog-wasm`, copy the `.tgz` next to the
Dockerfile, and pass `--build-arg TPT_MICROLOG_TGZ=<file>.tgz`. With that, the image
builds and runs: a clean batch exits 0, a batch with a failed job exits 1, and the process
runs as uid 1000. Locally, install the package with
`npm install ../../tpt-microlog-wasm --no-save`.
