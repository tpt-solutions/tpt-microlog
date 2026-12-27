# Changelog

All notable changes to `tpt-microlog-axum-example` are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). This is an example, not a published
crate, so it is versioned independently of the workspace.

## [Unreleased]

### Added

- Axum example service: access-log middleware with request ids, W3C `traceparent`
  propagation, `RequestCtx::log` for explicit trace stamping, and graceful shutdown that
  drains the logger.
- In-process router tests (`tests/app.rs`).

### Changed

- Renamed the path dependencies to `tpt-microlog-core` and `tpt-microlog-transport`.
