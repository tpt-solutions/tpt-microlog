# tpt-microlog-cli

The operator command line for [tpt-microlog](https://github.com/tpt-solutions/tpt-microlog) — the microscopic telemetry & log router. It installs the `tpt-microlog` binary and is the tool you reach for when a service's logs are not arriving: it checks configuration and connectivity, inspects the write-ahead log (WAL) of undelivered batches, replays or purges them, and sends a test entry through the real delivery path.

The crate is part of the workspace and ships as a prebuilt binary on each GitHub release; it is not published to crates.io (`publish = false`).

- **Repository:** <https://github.com/tpt-solutions/tpt-microlog/tree/master/tpt-microlog-cli>
- **Library crates it wraps:** [`tpt-microlog-core`](../tpt-microlog-core) and [`tpt-microlog-transport`](../tpt-microlog-transport)

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [Commands](#commands)
- [Configuration lookup](#configuration-lookup)
- [Exit codes](#exit-codes)
- [Examples](#examples)
- [Development](#development)
- [Changelog, support and license](#changelog-support-and-license)

## Install

From a release, download the `tpt-microlog` archive for your platform and put the binary on your `PATH`.

From source (Rust 1.89 or newer):

```sh
cargo install --path tpt-microlog-cli
# or, without installing:
cargo build --release -p tpt-microlog-cli
./target/release/tpt-microlog --help
```

## Quick start

```sh
tpt-microlog init --preset prod        # write ./tpt-log.toml
$EDITOR tpt-log.toml                   # set service, endpoint, api_key (or TPT_LOG_* env)
tpt-microlog doctor                    # config, transport, DNS, TCP connect, WAL
tpt-microlog send-test "hello from ops"
tpt-microlog wal ls                    # anything stuck on disk?
```

## Commands

| Command | Purpose |
| --- | --- |
| `init [--preset NAME] [--force]` | Write a starter `./tpt-log.toml` with the chosen preset and commented-out keys. Refuses to overwrite unless `--force` is given. |
| `doctor [--config PATH]` | Check the configuration (`validate()` problems), that the transport builds, DNS resolution and a TCP connect to the backend endpoint, and that the WAL directory opens. Prints one `[ ok ]` or `[FAIL]` line per check. |
| `send-test [MESSAGE] [--config PATH]` | Deliver one entry through the configured transport and report the outcome, so you know end-to-end delivery works before relying on it. |
| `wal ls [--config PATH]` | List pending WAL batches: the undelivered work that the retry loop will resend. |
| `wal replay [--config PATH]` | Resend the pending batches now, using the configured transport. |
| `wal dead [--config PATH]` | List dead-lettered batches: batches that failed permanently and were set aside. |
| `wal purge [--dead] [--config PATH]` | Delete pending batches, or dead-lettered ones with `--dead`. Destructive; there is no undo. |
| `wal query [--dead] [--level L] [--grep S] [--limit N] [--json]` | Decode and search the entries inside undelivered batches, filtered by level or substring, as text or JSON lines. |
| `support-bundle [--out FILE\|-] [--entries N]` | Write a JSON diagnostics bundle to attach to a bug report: tool and platform versions, the configuration with secrets masked, config problems, the transport, masked environment variables, WAL summary, and up to `N` (default 20) recent undelivered entries. Writes `tpt-microlog-support-bundle.json` unless `--out` is given; `--out -` writes to stdout. Review it before sharing. |
| `tail FILE [-f]` | Pretty-print a file-backend JSONL log, optionally following it like `tail -f`. |
| `-h`, `--help`, `help` | Print usage. |

`--config PATH` points at an explicit configuration file for any command that reads configuration. The WAL commands operate on the same namespace the running service uses, which is derived from the service, backend and endpoint, so `wal` must see the same configuration as the process that wrote the batches.

### Presets

`init --preset` accepts these presets (the ones defined in `tpt-microlog-core`):

| Preset | Intent |
| --- | --- |
| `dev` | Verbose: `DEBUG` and up. |
| `prod` | `INFO` and up. |
| `datadog-eu` | Datadog with the EU site. |
| `elastic-cloud` | Elasticsearch with an index named `tpt-microlog`. |
| `grafana-loki` | Grafana Loki. |
| `otel-collector` | An OpenTelemetry Collector endpoint. |
| `cloudwatch-lambda` | AWS Lambda with CloudWatch. |

## Configuration lookup

The CLI loads configuration in this order, with later sources overriding earlier ones:

1. Defaults.
2. The first file found among `TPT_LOG_CONFIG`, `./tpt-log.toml`, `~/.config/tpt-microlog/tpt-log.toml` and `/etc/tpt-microlog/tpt-log.toml`, or the file named by `--config`.
3. `TPT_LOG_*` environment variables (for example `TPT_LOG_BACKEND`, `TPT_LOG_ENDPOINT`, `TPT_LOG_API_KEY`, `TPT_LOG_WAL_DIR`).

`tpt-log.toml` files can point their editor at the JSON Schema shipped in [`tpt-microlog-core`](../tpt-microlog-core/tpt-log.schema.json) for completion and validation; `init` adds that line for you.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | The command succeeded (every `doctor` check passed, the test entry was delivered, and so on). |
| `1` | The command ran but reported a failure, such as a failed `doctor` check. |
| `2` | Usage or I/O error (unknown command, unreadable file, existing `tpt-log.toml` without `--force`). |

## Examples

Diagnose a service that is not shipping logs:

```sh
tpt-microlog doctor --config /etc/myservice/tpt-log.toml
```

Find out what is waiting in the WAL, then resend it:

```sh
tpt-microlog wal ls
tpt-microlog wal replay
tpt-microlog wal dead            # anything that failed permanently?
```

Search undelivered errors without touching the backend:

```sh
tpt-microlog wal query --level error --grep "timeout" --limit 50
tpt-microlog wal query --json --limit 200 > undelivered.jsonl
```

Watch a file-backend log as it grows:

```sh
tpt-microlog tail /var/log/myservice/tpt-log.jsonl -f
```

Prepare a bug report (secrets are masked, but review the file before sharing it):

```sh
tpt-microlog support-bundle --out tpt-support.json --entries 200
```

## Development

```sh
cargo test -p tpt-microlog-cli
cargo run -p tpt-microlog-cli -- --help
```

The command implementations live in `src/main.rs`; `src/inspect.rs` holds the WAL and file-inspection logic used by `wal query`, `tail` and `support-bundle`.

## Changelog, support and license

- Release notes: [CHANGELOG.md](CHANGELOG.md). The workspace-wide summary is in the root [CHANGELOG.md](../CHANGELOG.md).
- Bugs and feature requests: open an issue, see [CONTRIBUTING.md](../CONTRIBUTING.md). 
- Minimum supported Rust version: 1.89.

Dual-licensed under [MIT](https://github.com/tpt-solutions/tpt-microlog/blob/master/LICENSE-MIT) or [Apache-2.0](https://github.com/tpt-solutions/tpt-microlog/blob/master/LICENSE-APACHE), at your option.
