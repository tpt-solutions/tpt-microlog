# Changelog

All notable changes to `tpt-microlog-cli` are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this crate follows the
shared workspace version (pre-1.0, so minor versions may contain breaking changes).

## [Unreleased]

### Added

- `tpt-microlog` operator binary with the `init`, `doctor`, `send-test`, `wal`
  (`ls`, `replay`, `dead`, `purge`, `query`), `support-bundle` and `tail` commands.
- Configuration lookup across `--config`, `TPT_LOG_CONFIG`, the standard search
  path and `TPT_LOG_*` environment overrides.
- Exit codes: `0` success, `1` a reported failure, `2` usage or I/O error.

### Changed

- Renamed the package from `tpt-log-cli` to `tpt-microlog-cli`. The binary is still
  `tpt-microlog`.
