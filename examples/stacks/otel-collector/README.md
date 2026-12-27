# OpenTelemetry Collector

```sh
docker compose up -d
TPT_LOG_CONFIG=tpt-log.toml python ../demo.py --seconds 10
docker compose logs otel-collector     # the debug exporter prints each record
```

Replace the `debug` exporter in `otel-collector.yaml` with whatever backend you
actually use (Loki, a vendor exporter, ...); tpt-microlog only needs to reach
the OTLP receiver.

> **Status: verified** with `otel/opentelemetry-collector-contrib` 0.111.0 on Docker Desktop.
> Over gRPC (the default preset) and over OTLP/HTTP, the collector printed the records with
> their bodies, severities and `service.name`.
