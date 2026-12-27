# tpt-microlog-transport

Delivery backends for [tpt-microlog](https://github.com/tpt-solutions/tpt-microlog) — the microscopic telemetry & log router.

`tpt-microlog-transport` implements the `tpt_microlog_core::Transport` trait for every
supported backend and provides `build_transport`, a config-to-transport factory
that picks the right implementation from a [`tpt_microlog_core::Config`].

The `Transport` contract is deliberately **blocking and runtime-free**: delivery
runs on the core's background worker thread, and retries, WAL persistence, and
graceful shutdown stay in [`tpt-microlog-core`](../tpt-microlog-core). This crate only
formats the wire protocol and performs I/O. The one exception is `grpc`: `GrpcTransport`
owns a small private tokio runtime for tonic's channel, and connects lazily, so a logger
can start while the collector is down.

- **API docs:** <https://docs.rs/tpt-microlog-transport>
- **Repository:** <https://github.com/tpt-solutions/tpt-microlog/tree/master/tpt-microlog-transport>

## Install

```toml
[dependencies]
tpt-microlog-transport = "0.1"
```

## Usage

```rust
use std::sync::Arc;
use tpt_microlog_core::{Config, MicroLog};
use tpt_microlog_transport::build_transport;

let config = Config::from_toml_str(r#"
    backend = "datadog"
    api_key = "your-api-key"
    service = "checkout-api"
"#)?;

let transport = build_transport(&config)?;
let log = MicroLog::new(config, Arc::from(transport));

log.info("user logged in");
log.metric("cpu_usage", 42.5, None);
log.shutdown();
```

`build_transport` returns `Result<Box<dyn Transport>, TransportError>` and
rejects unknown or incomplete backend selections (for example, `datadog`
without an `api_key`, or a `grpc` backend without a `grpc_endpoint`).

## Supported backends

| `backend` | Type | Endpoint source | Notes |
| --- | --- | --- | --- |
| `none` | `NullTransport` | — | Discards batches; benchmarking and tests |
| `console` | `ConsoleTransport` | — | Prints entries to stdout (`stdout` is accepted as an alias) |
| `custom` (or `http`) | `HttpTransport` | `endpoint` | Generic JSON `POST` |
| `datadog` | `HttpTransport` + `adapters::datadog` | default `https://http-intake.logs.datadoghq.com/api/v2/logs` | Logs API v2, `DD-API-KEY` header |
| `elasticsearch` | `HttpTransport` + `adapters::elasticsearch` | default `http://localhost:9200` | Bulk API, NDJSON |
| `cloudwatch` | `HttpTransport` + `adapters::cloudwatch` | AWS regional endpoint | `PutLogEvents` signed with SigV4 |
| `loki` | `LokiAdapter` | `endpoint` | Grafana Loki push API, grouped into streams by service and level |
| `splunk` | `SplunkAdapter` | `endpoint` | Splunk HTTP Event Collector (HEC) |
| `otlp-http` | `OtlpHttpAdapter` | `endpoint` (default `http://localhost:4318`) | OTLP logs over HTTP with JSON encoding (`/v1/logs`) |
| `prometheus` | `HttpTransport` + `adapters::prometheus` | `prometheus_bind` | Embedded `/metrics` pull endpoint |
| `grpc` | `GrpcTransport` | `grpc_endpoint` (`host:port`) | OTLP logs over gRPC |
| `udp` | `UdpTransport` | `net_endpoint` | Fire-and-forget datagrams |
| `tcp` | `TcpTransport` | `net_endpoint` | Ordered newline-delimited stream |
| `file` | `FileTransport` | `file_path` | JSONL with size/time rotation |
| `fanout` | `RoutingTransport` | `backends` | Sends each batch to every listed backend; `failover = true` tries them in order instead |

Backend names are validated against `tpt_microlog_core::config::backend`; `describe`
returns a human-readable summary of what `build_transport` would construct.

## Writing a custom transport

Implement `Transport` directly instead of using the factory:

```rust
use tpt_microlog_core::{CompressedBatch, Transport, TransportError};

struct MyTransport;

impl Transport for MyTransport {
    fn send(&self, batch: &CompressedBatch) -> Result<(), TransportError> {
        // batch.payload holds the zstd-compressed JSON, batch.entries the raw JSON.
        Ok(())
    }
    fn name(&self) -> &str {
        "my-transport"
    }
}
```

Return `TransportError::Transient` for retryable failures (timeouts, network errors, 5xx),
`TransportError::RateLimited { message, retry_after_ms }` for 408, 425 and 429 (with
`retry_after_ms` taken from `Retry-After` when the server sends it), and
`TransportError::Permanent` for failures that will never succeed (other 4xx). The core
decides whether to retry and whether to fall back to the WAL.

## HTTP behaviour

`HttpTransport` wraps a pooled blocking `reqwest` client with `rustls-tls`, so no
OpenSSL system dependency is required. `BodyMode` selects the request body
encoding (plain JSON, zstd-compressed, or the backend's bulk NDJSON form).

Failure classification is centralized in `http::request_once` and drives the
core's `RetryPolicy`.

## Adapters

Each adapter in `src/adapters/` converts a decoded batch into its backend's wire
format:

- `datadog` — Logs API v2 envelope with attributes and tags.
- `elasticsearch` — Bulk API action/ document pairs.
- `cloudwatch` — `PutLogEvents` batches (sorted by timestamp, within service limits).
- `loki` — push API streams grouped by service and level.
- `splunk` — HTTP Event Collector events.
- `otlp_http` — OTLP `ExportLogsServiceRequest` JSON posted to `/v1/logs`.
- `sigv4` — AWS Signature Version 4 request signing (HMAC-SHA256).
- `prometheus` — text exposition of metric entries.

## Development

```sh
cargo build -p tpt-microlog-transport
cargo test -p tpt-microlog-transport
```

`build.rs` compiles the vendored OpenTelemetry proto definitions from
`proto/opentelemetry/` into `src/gen.rs` at build time via `tonic-build` 0.13. Because
`tonic-build` needs `protoc`, the build uses the bundled binary from
`protoc-bin-vendored` unless the `PROTOC` environment variable is already set, so no
system protobuf compiler or network access is required.

## Changelog and compatibility

Release notes for this crate are in [CHANGELOG.md](CHANGELOG.md); the
workspace-wide summary is in the [root changelog](../CHANGELOG.md). Minimum
supported Rust version: 1.89. Bugs and feature requests go to the issue tracker;
see [CONTRIBUTING.md](../CONTRIBUTING.md).

## License

Dual-licensed under [MIT](https://github.com/tpt-solutions/tpt-microlog/blob/master/LICENSE-MIT) or [Apache-2.0](https://github.com/tpt-solutions/tpt-microlog/blob/master/LICENSE-APACHE),
at your option.
