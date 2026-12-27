"""tpt-microlog in AWS Lambda (Python runtime).

Lambda freezes the process the moment the handler returns, so background
threads stop mid-send. The pattern that works:

* create the logger once, outside the handler (it is reused across warm
  invocations);
* **flush before returning** (`flush()`, not `shutdown()`: the environment is
  reused);
* keep the WAL under `/tmp`, the only writable path. It survives warm reuse but
  not a new execution environment, so treat it as a short-term buffer.

Configure through environment variables, for example:

    TPT_LOG_PRESET=cloudwatch-lambda      (or TPT_LOG_BACKEND=datadog + TPT_LOG_API_KEY)
    TPT_LOG_WAL_DIR=/tmp/tpt-microlog
    TPT_LOG_SHUTDOWN_TIMEOUT_MS=2000      (bounds flush() so a slow backend cannot burn the timeout)

For plain stdout logging into CloudWatch you do not need tpt-microlog; use it
when logs go to a vendor API directly.

Tested locally with a fake context (see test_handler.py); not deployed.
"""

import os

from tpt_microlog import MicroLog

os.environ.setdefault("TPT_LOG_WAL_DIR", "/tmp/tpt-microlog")

log = MicroLog()


def handler(event, context):
    headers = (event or {}).get("headers") or {}
    request_id = getattr(context, "aws_request_id", None)
    with log.trace_span(
        getattr(context, "function_name", "lambda"),
        traceparent=headers.get("traceparent") or headers.get("Traceparent"),
    ) as span:
        try:
            log.info(
                "invocation started",
                request_id=request_id,
                remaining_ms=context.get_remaining_time_in_millis()
                if hasattr(context, "get_remaining_time_in_millis")
                else None,
            )
            result = {"statusCode": 200, "body": "ok", "headers": {"traceparent": span.traceparent}}
            log.info("invocation finished", request_id=request_id, status=200)
            return result
        except Exception as exc:
            log.error("invocation failed", request_id=request_id, error=repr(exc))
            raise
        finally:
            # The runtime freezes right after we return: push logs out now.
            log.flush()
