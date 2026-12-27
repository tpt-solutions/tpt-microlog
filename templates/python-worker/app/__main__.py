"""Entry point: read jobs from stdin, one per line, and exit with a status code.

    cat jobs.txt | python -m app

The logger is drained before the process exits, so a batch run never loses its
last entries. Exit code 0 = all jobs succeeded, 1 = some failed, 2 = crashed.
"""

import sys

from .worker import make_logger, run


def main() -> int:
    log = make_logger()
    try:
        failed = run(log, sys.stdin)
        return 1 if failed else 0
    except Exception as exc:
        log.error("worker crashed", error=repr(exc))
        return 2
    finally:
        log.shutdown()  # flush and drain; bounded by shutdown_timeout_ms


if __name__ == "__main__":
    sys.exit(main())
