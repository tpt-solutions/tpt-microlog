# Starter templates

Copy-and-go starting points for a tpt-microlog project. Each template is a
self-contained folder, so you can copy it out (or fetch it with degit once the
repository is on GitHub) and start from it.

| Template | Language | Shape | Tests |
| --- | --- | --- | --- |
| [`python-worker/`](python-worker) | Python 3.12 | Batch worker: reads jobs from stdin, exit code 0/1/2 | `pytest` |
| [`node-worker/`](node-worker) | Node.js 18+ | Batch worker: reads jobs from stdin, exit code 0/1/2 | `npm test` |
| [`go-worker/`](go-worker) | Go 1.22+ (cgo) | Batch worker: reads jobs from stdin, exit code 0/1/2 | `go test` (needs the native library) |
| [`helm/tpt-worker/`](helm/tpt-worker) | any | Helm chart: ConfigMaps and a Job for any of the workers, driven by values | `helm lint`, `helm template` |
| [`kubernetes/worker-job.yaml`](kubernetes/worker-job.yaml) | any | ConfigMaps, Secret reference and a Job for either worker, as plain YAML | structure checked, not applied |

Every template reads its configuration from `TPT_LOG_*` environment variables,
ships a `.env.example`, and drains the logger before exit.

## Fetch one

```sh
npx degit tpt-solutions/tpt-microlog/templates/python-worker my-worker
npx degit tpt-solutions/tpt-microlog/templates/node-worker my-node-worker
```

`degit` needs the repository on GitHub. Until the packages are published, see the
Status section in each template for how to point it at a local build.

## Status

- Python and Node worker templates: unit tests pass against the local packages.
- Docker images: built and run with Docker Desktop (Linux containers). Until
  `tpt-microlog` is on PyPI and npm, the default `docker build` fails at the install
  step (`No matching distribution` and npm `E404`). Pass the local package instead:
  - Python: `--build-arg TPT_MICROLOG=./tpt_microlog-<version>-<platform>.whl` with the
    wheel in the build context (built for Linux, for example in a `rust` container).
  - Node: `--build-arg TPT_MICROLOG_TGZ=tpt-microlog-<version>.tgz` with the tarball from
    `npm pack` in `tpt-microlog-wasm` in the build context.

  With those, both images build and run: a clean batch exits 0, a batch with a failed
  job exits 1, and the process runs as a non-root user (65534 for Python, 1000 for Node).
- Kubernetes manifest: parsed and its references checked. No cluster was available,
  so it was not applied.
- Helm chart (`helm/tpt-worker`): `helm lint` passes and `helm template` renders the
  ConfigMaps and Job with the default values and with an existing Secret. It has not
  been applied to a cluster. An empty job list fails with a clear message.
- Go template (`go-worker`): unit tests and an end-to-end run against the file backend
  pass with the native engine on Windows. The compiled binary exits 0, 1 and 2 as
  documented. Its Docker build status is recorded in the go-worker README.
- Not yet written: a GitHub template repository (so `degit` can fetch from it).

### Retry behaviour fix

The Kubernetes manifest and the Helm chart now set a `podFailurePolicy` so that exit
code 1 (some jobs failed) fails the Job immediately. Before, `backoffLimit` retried it,
which re-ran the whole batch, including jobs that had already succeeded.
