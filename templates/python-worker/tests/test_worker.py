import json
import os
import tempfile

# Configure the logger before importing it: it reads TPT_LOG_* when created.
OUT = os.path.join(tempfile.mkdtemp(), "worker.jsonl")
os.environ.update(
    TPT_LOG_BACKEND="file",
    TPT_LOG_FILE_PATH=OUT,
    TPT_LOG_WAL_ENABLED="false",
    TPT_LOG_FLUSH_INTERVAL_MS="50",
)

from app.worker import make_logger, process_job, run  # noqa: E402


def read_entries(log):
    log.flush()
    with open(OUT, encoding="utf-8") as fh:
        return [json.loads(line) for line in fh if line.strip()]


def test_successful_job_logs_start_and_finish():
    log = make_logger()
    assert process_job(log, "invoice-42") is True
    messages = [e["message"] for e in read_entries(log) if e["metadata"].get("job_id") == "invoice-42"]
    assert messages == ["job started", "job finished"]
    log.shutdown()


def test_failed_job_is_logged_at_error_and_the_batch_continues():
    log = make_logger()
    failed = run(log, ["ok-1", "   ", "ok-2"])  # the blank line is skipped, not counted
    assert failed == 0

    failed = run(log, ["bad job!", "ok-3"])  # the invalid id fails; the next job still runs
    assert failed == 1
    entries = read_entries(log)
    errors = [e for e in entries if e["message"] == "job failed"]
    assert errors and errors[0]["level"] == "ERROR"
    assert "invalid job id" in errors[0]["metadata"]["error"]
    assert any(e["message"] == "job finished" and e["metadata"]["job_id"] == "ok-3" for e in entries)
    log.shutdown()
