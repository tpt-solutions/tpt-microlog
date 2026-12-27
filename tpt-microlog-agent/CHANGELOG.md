# Changelog

All notable changes to `tpt-microlog-agent` are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this crate follows the
shared workspace version (pre-1.0, so minor versions may contain breaking changes).

## [Unreleased]

### Added

- `tpt-microlog-agent` sidecar binary: ingests logs and metrics over UDP, TCP, HTTP
  (`POST /ingest`, `GET /healthz`) and Unix-domain sockets, then delivers them
  through the normal tpt-microlog pipeline (batching, zstd, WAL, retries).
- Accepted formats: JSON objects, JSON arrays, `{"entries": [...]}`, metric records
  (`{"type":"metric",...}`) and plain text lines (recorded at INFO).
- Level parsing from names, pino numbers (10–60) and syslog severities (0–7).
- Flags `--udp`, `--tcp`, `--http`, `--unix`, `--max-connections` and `--config`.
- Limits: 1 MiB per line or datagram, 8 MiB per HTTP body; chunked bodies are
  refused with `411`.
- End-to-end tests over real UDP, TCP, HTTP and Unix sockets.

### Changed

- Renamed the package from `tpt-log-agent` to `tpt-microlog-agent`. The binary name
  was already `tpt-microlog-agent`.
