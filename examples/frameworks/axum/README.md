# tpt-microlog-axum-example

An example service showing [tpt-microlog](https://github.com/tpt-solutions/tpt-microlog) inside an [axum](https://crates.io/crates/axum) HTTP server:

- an access-log middleware that records every request with a generated request id, method, path, status and latency;
- W3C `traceparent` handling, so inbound trace context is propagated to every log line of that request;
- handlers that log through `RequestCtx::log`, which stamps `request_id`, `trace_id` and `span_id` explicitly;
- graceful shutdown that drains the logger before the process exits.

The crate is a **standalone** Cargo project. It declares its own `[workspace]` so building the tpt-microlog workspace never downloads axum. It is not published (`publish = false`).

## Why not the thread-local span?

Axum handlers are async tasks, and tokio can move a task between worker threads at every `.await`. The thread-local span API in `tpt_microlog_core::trace::start_span` would therefore attach to the wrong request. This example keeps the context in the request itself: the middleware builds a `TraceContext`, stores it in the request extensions, and handlers pass it to `RequestCtx::log`.

## Layout

| Path | What it is |
| --- | --- |
| `src/lib.rs` | `app(log)` builds the router; `access_log` is the middleware; `RequestCtx` carries per-request ids. |
| `src/main.rs` | Binds `0.0.0.0:3000`, serves the app, and calls `log.shutdown()` after Ctrl+C. |
| `tests/app.rs` | Exercises the router in-process with `tower::ServiceExt`, no sockets needed. |

## Status

> **Not currently building.** `cargo build` fails on `src/lib.rs` with an unsatisfied
> `Service` bound on the `from_fn_with_state(access_log)` layer (axum 0.8.9). This predates
> the crate rename and has not been diagnosed further. Until it is fixed, treat the code
> as a reference for the pattern rather than a runnable example.

## Run it

```sh
cd examples/frameworks/axum
TPT_LOG_BACKEND=console cargo run
```

`Builder::new()` reads `tpt-log.toml` and `TPT_LOG_*` variables, so any backend works; `console` prints entries to stdout for a quick look.

```sh
curl -i http://localhost:3000/hello/ada
curl -i -H 'traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01' http://localhost:3000/boom
```

Stop with Ctrl+C. The server finishes in-flight requests, then the logger flushes its queue and writes any undelivered batches to the WAL.

## Test it

```sh
cd examples/frameworks/axum
cargo test
```

## Adapting it

- Copy `access_log` and `RequestCtx` into your service, and keep `AppState` as the single place that owns `Arc<MicroLog>`.
- To log from code that is not a handler, pass the `RequestCtx` (or just its `request_id`) down explicitly rather than relying on thread-locals.
- Replace `Builder::new().service("axum-demo")` with your service name, or set `TPT_LOG_SERVICE`.

## Changelog and license

Release notes are in [CHANGELOG.md](CHANGELOG.md). Minimum supported Rust version: 1.89.

Dual-licensed under [MIT](https://github.com/tpt-solutions/tpt-microlog/blob/master/LICENSE-MIT) or [Apache-2.0](https://github.com/tpt-solutions/tpt-microlog/blob/master/LICENSE-APACHE), at your option.
