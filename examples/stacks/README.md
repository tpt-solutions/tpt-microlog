# Stacks

One-command local observability stacks to try tpt-microlog against. Each
folder has a `docker-compose.yml`, a ready `tpt-log.toml` and a README.
`demo.py` generates traffic for all of them.

| Stack | Backend | Verified |
| --- | --- | --- |
| [`elk/`](elk) | `elasticsearch` | started; demo documents indexed and queried, Kibana up |
| [`loki-grafana/`](loki-grafana) | `loki` | started; demo streams queried by service and level, Grafana up |
| [`otel-collector/`](otel-collector) | `grpc` / `otlp-http` | started; collector received and printed records over gRPC and OTLP/HTTP |
| [`prometheus-grafana/`](prometheus-grafana) | `prometheus` | started; target UP, series queried in Prometheus and Grafana |

Each stack was started with Docker Desktop (Windows) and checked against the
backend's own API or logs, not just the exit code of `demo.py`. Image tags are
those in the compose files. If something differs on your machine, please report
what you had to change.

```sh
pip install tpt-microlog
cd examples/stacks/loki-grafana && docker compose up -d
TPT_LOG_CONFIG=tpt-log.toml python ../demo.py --seconds 20
```
