# Changelog

All notable changes to `tpt-microlog-py` are documented in this file.

This crate is published to PyPI as the `tpt-microlog` package; versions are
shared across the whole tpt-microlog workspace. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this crate adheres
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed — crate rename

- Renamed the package `tpt-log-py` to `tpt-microlog-py`. The Python import path
  (`tpt_microlog`) and the `tpt_microlog._native` module are unchanged.

### Changed — Phase 10 adapter correctness

- Constructor gained the adapter-correctness options: `datadog_site`,
  `datadog_metrics`, `es_index`, `es_basic_auth`, `aws_session_token`,
  `aws_auto_create_stream`, `body_mode` (validated `"json"`/`"zstd"`), and
  `tcp_ack`.


### Changed — Phase 9 reliability hardening

- Blocking calls (`shutdown`, `flush`, constructor) release the GIL while the
  engine works.
- NaN/Infinity metadata is kept as `"NaN"`/`"Infinity"` strings instead of
  raising `ValueError` — a float edge case can no longer break a log call.
- The Python-level `MicroLog` subclasses the native class and is registered
  for `atexit` shutdown and `os.register_at_fork` handling (children detach
  instead of deadlocking on the missing worker threads).
- `api_key`/`aws_secret_key` are redacted in repr/serde output.

### Added

- `flush()`, `stats()` (dict of delivery counters), context-manager support
  (`with MicroLog(...) as log:`), and `_detach_after_fork()`.
- `health()` snapshot and `set_on_error(callback)` for internal failures.
- `tpt_microlog.handler.MicroLogHandler`: a stdlib `logging.Handler` (`CRITICAL` maps to
  FATAL, `extra=` fields become metadata).
- `trace_span(name, traceparent=None)`, `current_trace()` and `TraceContext` for W3C
  trace context, and `event()` for typed events (dataclasses and pydantic v2 models).
- Options for redaction (`redact_keys`, `redact_patterns`, `redact_builtin`), filtering
  (`filter_tags`, `filter_regex`, `sample_rate_by_level`), volume control (`dedup_window_ms`,
  `rate_limit_per_sec`), `queue_full_policy`, `durability`, `preset`, `health_bind`, and
  `backends`/`failover` routing.

## [0.1.0] - 2026-09-29

Initial release on PyPI.

### Added

- `MicroLog` class with `trace`, `debug`, `info`, `warn`, `error`, and `fatal`
  methods accepting arbitrary keyword metadata.
- `metric(name, value, tags=None)` for numeric metrics and
  `span(name, trace_id, span_id, parent_span_id, duration_us)` for distributed
  traces.
- `queued()`, the `backend` property, and an idempotent `shutdown()`.
- `load_config(path)` constructor helper for `tpt-log.toml` files.
- Keyword-argument configuration covering backend selection, batching,
  compression, retries, WAL persistence, filtering, sampling, and enrichment.
- PyO3 0.29 extension module built with maturin against the stable ABI
  (`abi3-py39`), covering Python 3.9 through 3.13.
- Pure-Python `tpt_microlog` package with a type stub (`_native.pyi`) and a
  `py.typed` marker for full type-checker support.

[Unreleased]: https://github.com/tpt-solutions/tpt-microlog/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/tpt-solutions/tpt-microlog/releases/tag/v0.1.0
