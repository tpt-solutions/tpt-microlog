"""Job-processing logic, kept free of process setup so tests can call it directly.

`make_logger()` builds one MicroLog from the environment (`TPT_LOG_*`, see
.env.example). `process_job()` is where your work goes: every log call inside it
carries the job's `job_id` and `request_id`.
"""

import re
import uuid

from tpt_microlog import MicroLog

# Example validation: job ids are letters, digits, '-' and '_'.
JOB_ID = re.compile(r"[A-Za-z0-9_-]+")


def make_logger() -> MicroLog:
    # Reads tpt-log.toml (if present) and TPT_LOG_* environment variables.
    return MicroLog()


def process_job(log: MicroLog, job: str) -> bool:
    """Process one job line. Returns True on success, False on failure."""
    job_id = job.strip()
    request_id = uuid.uuid4().hex[:12]
    log.info("job started", job_id=job_id, request_id=request_id)
    try:
        # --- your work goes here ---
        if not JOB_ID.fullmatch(job_id):
            raise ValueError(f"invalid job id: {job_id!r}")
        log.info("job finished", job_id=job_id, request_id=request_id)
        return True
    except Exception as exc:  # keep going: one bad job must not stop the batch
        log.error("job failed", job_id=job_id, request_id=request_id, error=repr(exc))
        return False


def run(log: MicroLog, lines) -> int:
    """Process every non-blank line. Returns the number of failed jobs."""
    failed = 0
    for line in lines:
        if line.strip() and not process_job(log, line):
            failed += 1
    return failed
