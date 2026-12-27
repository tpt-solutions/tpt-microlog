# tpt-worker Helm chart

A Kubernetes Job for any of the tpt-microlog worker templates (Python, Node or
Go). It replaces the hand-edited `kubernetes/worker-job.yaml` with values, so the
image, command, job list and logger settings live in one file.

## Layout

| File | Purpose |
| --- | --- |
| `Chart.yaml` | Chart metadata |
| `values.yaml` | Everything you change: image, command, jobs, `TPT_LOG_*` settings, resources |
| `templates/configmap.yaml` | Logger settings and the job list (`jobs.txt`) |
| `templates/job.yaml` | The Job: pipes `jobs.txt` into the worker and sets the failure policy |
| `templates/_helpers.tpl` | Names and labels |

## Install

Build and push the image first (see the template's README), then:

```sh
kubectl create secret generic my-worker-secrets \
  --from-literal=TPT_LOG_API_KEY='<your key>'

helm install my-run ./templates/helm/tpt-worker \
  --set image.repository=registry.example.com/my-worker \
  --set image.tag=0.1.0 \
  --set workerCommand="python -m app" \
  --set existingSecret=my-worker-secrets \
  --set 'jobs={invoice-1,invoice-2}'

kubectl logs job/my-run-tpt-worker -f
```

For Node use `--set workerCommand="node src/index.mjs"`; for Go use the binary
path from the image, for example `--set workerCommand=/app/my-worker`.

Put longer settings in your own values file and pass it with `-f`.

## Exit codes and retries

| Worker exit | Meaning | Job behaviour |
| --- | --- | --- |
| 0 | All jobs succeeded | Job completes |
| 1 | Some jobs failed (each one is already logged) | Job fails at once: `podFailurePolicy` stops retries, so successful jobs are not re-run |
| 2 | Crashed, or bad configuration | Retried up to `job.backoffLimit` |

`podFailurePolicy` needs Kubernetes 1.26 or later.

## Running again

A Job's spec cannot change after it is created. To run the same batch again, use
a new release name (`helm install my-run-2 ...`), or `helm uninstall` first.
`job.ttlSecondsAfterFinished` removes finished Jobs after an hour by default.

## Secrets

Keep credentials out of `values.yaml` and out of Helm's release history: create
the Secret yourself and reference it with `existingSecret`. The reference is
`optional`, so a missing Secret does not block the pod, but the worker then runs
without its credentials.

## Status

- `helm lint` passes, and `helm template` renders the expected ConfigMaps and Job
  with the default values and with `existingSecret` set. The job list must not be
  empty: the chart fails with a message if it is.
- Not applied to a cluster yet. No cluster was available for this check.
