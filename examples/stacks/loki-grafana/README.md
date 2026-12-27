# Loki + Grafana

```sh
docker compose up -d
TPT_LOG_CONFIG=tpt-log.toml python ../demo.py --seconds 20
```

Open <http://localhost:3000> -> **Explore** -> data source *Loki* and query:

```logql
{service="demo-app"}                  # everything
{service="demo-app", level="ERROR"}   # errors only
```

Entries are grouped into streams by `(service, level)`; the message is the log
line and the entry metadata travels as Loki structured metadata.

The `service` label comes from `enrichment = true` in `tpt-log.toml`; without it,
streams are labelled `service="unknown"`.

> **Status: verified** with Loki 3.2.0 and Grafana 11.2.0 on Docker Desktop. The demo
> streams were queried back from Loki by service and by level, and Grafana's health
> endpoint and provisioned data source were checked. Structured metadata needs the v13
> schema, which is the default config in the pinned image.
