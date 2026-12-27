import json
import os
import subprocess
import sys
import tempfile
import time
from pathlib import Path

HERE = Path(__file__).parent


def run_tool(*args, **env_extra):
    out = Path(tempfile.mkdtemp()) / "tool.jsonl"
    env = dict(
        os.environ,
        TPT_LOG_BACKEND="file",
        TPT_LOG_FILE_PATH=str(out),
        TPT_LOG_WAL_ENABLED="false",
        # A long flush interval proves the entries came from the exit-time drain.
        TPT_LOG_FLUSH_INTERVAL_MS="60000",
        **env_extra,
    )
    started = time.time()
    proc = subprocess.run(
        [sys.executable, str(HERE / "tool.py"), *args],
        env=env, capture_output=True, text=True, timeout=60,
    )
    entries = [json.loads(line) for line in out.read_text(encoding="utf-8").splitlines()] if out.exists() else []
    return proc, entries, time.time() - started


def test_success_prints_results_and_drains_logs_on_exit():
    proc, entries, _ = run_tool("greet", "Ada")
    assert proc.returncode == 0
    assert proc.stdout.strip() == "Hello, Ada!"  # stdout is for results only
    messages = [e["message"] for e in entries]
    assert "command started" in messages and "command finished" in messages
    assert any(e["type"] == "trace" for e in entries), "the span was recorded"


def test_failure_exit_code_is_preserved_and_logged():
    proc, entries, _ = run_tool("fail")
    assert proc.returncode == 3
    assert any(e["message"] == "command failed" and e["level"] == "ERROR" for e in entries)


def test_a_dead_backend_does_not_hold_the_user_hostage():
    # Port 9 refuses connections: delivery fails, the WAL takes over, and the
    # tool still exits promptly (well inside the 2 s shutdown budget plus startup).
    wal = tempfile.mkdtemp()
    proc = subprocess.run(
        [sys.executable, str(HERE / "tool.py"), "greet", "Ada"],
        env=dict(
            os.environ,
            TPT_LOG_BACKEND="custom",
            TPT_LOG_ENDPOINT="http://127.0.0.1:9/logs",
            TPT_LOG_WAL_DIR=wal,
            TPT_LOG_MAX_RETRIES="1",
            TPT_LOG_RETRY_BASE_MS="10",
        ),
        capture_output=True, text=True, timeout=30,
    )
    assert proc.returncode == 0
    assert "Hello, Ada!" in proc.stdout
    parked = [p for p in Path(wal).rglob("*.wal")]
    assert parked, "undelivered entries were spilled to the WAL for the next run"
