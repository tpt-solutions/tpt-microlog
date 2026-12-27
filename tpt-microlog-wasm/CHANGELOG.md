# Changelog

All notable changes to `tpt-microlog-wasm` are documented in this file.

This crate is published to npm as the `tpt-microlog` package; versions are
shared across the whole tpt-microlog workspace. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this crate adheres
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed — crate rename

- Renamed the package `tpt-log-wasm` to `tpt-microlog-wasm`. The library artifact stays
  `tpt_log_wasm` (pinned with `[lib] name`), so the npm `dist/tpt_log_wasm*` files and
  their import paths are unchanged.

### Fixed (docs and typings)

- `index.d.ts` declares `stats()`, with the snake_case keys the binding returns. The Rust
  doc comment and README described camelCase keys.

### Added

- `tpt-microlog/pino`: a pino destination / worker transport
  (`createStream`) that forwards pino's JSON lines to tpt-microlog.
- `redactKeys`, `redactPatterns`, `redactBuiltin` and `onError` options.
- `exports` map in `package.json` (`.`, `./pino`, `./dist/*`).

- `tpt-microlog/browser`: `installErrorCapture` (uncaught errors, unhandled
  rejections, optional resource failures, de-duplicated).
- `tpt-microlog/offline`: `installOfflineQueue` with IndexedDB and memory stores.
- `event(name, fields, options)` for structured events, with an augmentable
  `EventMap` for type-checked event names.

### Fixed

- `shutdown()` / `dispose()` cancel the pending flush timer instead of leaving
  a timeout that fired into a dropped closure.
- README: the web-target package needs `init()` / `initSync()` before use.

### Changed — Phase 10 adapter correctness

- `backend: "datadog"` emits Datadog Logs API v2 event arrays
  (`{message, status, timestamp, ddsource: "browser", ...attributes}`) with
  native-style severity mapping.
- The `pagehide` hook uses `fetch(..., { keepalive: true })` when custom
  headers (e.g. `DD-API-KEY`) are configured — `sendBeacon` cannot set
  headers — and `sendBeacon` otherwise.
- The README documents the "never ship API keys in browser bundles" rule and
  gains a full feature-parity table vs the native core.


### Changed — Phase 9 reliability hardening

- Delivery outcomes are classified like the native core: network errors, 5xx,
  and 408/425/429 retry; other 4xx drop the batch immediately instead of
  blocking every batch behind it (head-of-line fix).
- Retries are capped (`maxRetries` option, default 10) — batches that keep
  failing transiently are dropped and counted instead of retrying forever.

### Added

- `stats()` — `{ deliveredEntries, droppedEntries, queued, maxBuffer }`.
- Delivery/drop counters maintained by the flush loop.

## [0.1.0] - 2026-09-29

Initial release on npm.

### Added

- `MicroLog` class with `trace`, `debug`, `info`, `warn`, `error`, and `fatal`
  methods, plus `logWithLevel` for explicit level strings.
- `metric` and `span` entry points with optional tag objects.
- `flush()` and idempotent `shutdown()` returning the number of entries still
  queued, so callers can detect a failed delivery.
- `dispose()` and `free()` (also invoked by `Symbol.dispose`) for releasing the
  background timer, unload hooks, and the underlying WASM object.
- Browser `fetch` delivery with configurable endpoint, backend label, API key
  (`DD-API-KEY` for Datadog), and extra headers.
- Client-side `minLevel` filtering, `sampleRate` sampling, and `service`
  enrichment.
- Batching by `batchSize` and `flushInterval` with a bounded `maxBuffer` that
  drops oldest entries during outages.
- In-memory retry of failed batches, plus a `navigator.sendBeacon()` last-ditch
  delivery bound to the `pagehide` event.
- Self-contained build with no dependency on the native engine, since browsers
  have no threads, no disk WAL, and no blocking HTTP stack.
- Committed `wasm-bindgen` output under `dist/` and hand-written public typings
  in `index.d.ts`, targeting Node.js 18+ and modern browsers.

[Unreleased]: https://github.com/tpt-solutions/tpt-microlog/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/tpt-solutions/tpt-microlog/releases/tag/v0.1.0
