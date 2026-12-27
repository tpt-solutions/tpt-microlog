# ELK (Elasticsearch + Kibana)

```sh
docker compose up -d            # wait for Kibana at http://localhost:5601
TPT_LOG_CONFIG=tpt-log.toml python ../demo.py --seconds 20
```

Then in Kibana: **Stack Management -> Data Views -> Create data view**, index
pattern `tpt-microlog*`, timestamp field `@timestamp`, and open **Discover**.

The adapter uses the Bulk API (`/_bulk`) and reports per-item bulk failures, so
mapping conflicts surface as delivery errors instead of silent data loss.

The first run can spill batches to the WAL when Elasticsearch is still starting:
`demo.py` reports "persisted ... batch(es) to the WAL". They are delivered the next
time a process starts with the same configuration, so run `demo.py` a second time
to see the full set.

> **Status: verified** with Elasticsearch and Kibana 8.15.3 on Docker Desktop. The
> demo documents were indexed and read back from `tpt-microlog`, and Kibana came up
> on port 5601. Security is disabled in the compose file, so do not reuse it as is.
