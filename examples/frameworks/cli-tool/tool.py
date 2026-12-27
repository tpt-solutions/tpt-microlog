"""tpt-microlog in a short-lived command-line tool.

A CLI differs from a server in one way that matters: the process exits soon, so
the logger must be drained *before* exit, and a slow backend must never keep the
user waiting. This tool

* sends nothing slowly: `shutdown_timeout_ms` caps the final flush (what does not
  make it is spilled to the WAL and delivered by the next run);
* keeps stdout for results and sends diagnostics to the logger;
* always shuts down, including on errors and Ctrl+C, and returns a real exit code.

    python tool.py greet Ada
    TPT_LOG_BACKEND=loki TPT_LOG_ENDPOINT=http://localhost:3100 python tool.py greet Ada

Tested by running it as a subprocess (see test_tool.py).
"""

import argparse
import sys
import time

from tpt_microlog import MicroLog


def run(args, log: MicroLog) -> int:
    started = time.perf_counter()
    with log.trace_span(f"tool {args.command}") as span:
        log.info("command started", command=args.command, args=vars(args))
        if args.command == "greet":
            print(f"Hello, {args.name}!")
        elif args.command == "fail":
            log.error("command failed", reason="requested")
            return 3
        log.info("command finished", ms=round((time.perf_counter() - started) * 1000, 2), trace=span.traceparent)
    return 0


def main(argv=None) -> int:
    parser = argparse.ArgumentParser(prog="tool")
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("greet").add_argument("name")
    sub.add_parser("fail")
    args = parser.parse_args(argv)

    # Short exit budget: the user is waiting. Unsent entries go to the WAL.
    log = MicroLog(shutdown_timeout_ms=2000, service="tool")
    code = 1
    try:
        code = run(args, log)
    except KeyboardInterrupt:
        log.warn("interrupted by the user")
        code = 130
    except Exception as exc:
        log.error("unexpected error", error=repr(exc))
        raise
    finally:
        log.shutdown()  # always drain before the process exits
    return code


if __name__ == "__main__":
    sys.exit(main())
