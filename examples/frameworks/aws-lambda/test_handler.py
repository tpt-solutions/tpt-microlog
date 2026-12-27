import json
import os
import tempfile

OUT = os.path.join(tempfile.mkdtemp(), "lambda.jsonl")
os.environ.update(
    TPT_LOG_BACKEND="file",
    TPT_LOG_FILE_PATH=OUT,
    TPT_LOG_WAL_ENABLED="false",
    TPT_LOG_FLUSH_INTERVAL_MS="60000",  # only an explicit flush() may ship these
)

import handler as lambda_module  # noqa: E402


class FakeContext:
    aws_request_id = "abc-123"
    function_name = "demo-fn"

    def get_remaining_time_in_millis(self):
        return 2500


def lines():
    with open(OUT, encoding="utf-8") as fh:
        return [json.loads(line) for line in fh if line.strip()]


def test_logs_are_flushed_before_the_handler_returns():
    event = {"headers": {"traceparent": "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"}}
    result = lambda_module.handler(event, FakeContext())
    assert result["statusCode"] == 200
    # No sleeping, no shutdown: everything is already on disk because the
    # handler flushed (the 60 s flush interval proves nothing else did).
    by_message = {e["message"]: e for e in lines()}
    started = by_message["invocation started"]["metadata"]
    assert started["request_id"] == "abc-123"
    assert started["trace_id"] == "4bf92f3577b34da6a3ce929d0e0e4736"
    assert by_message["invocation finished"]["metadata"]["status"] == 200


def test_failures_are_logged_and_still_flushed():
    class Boom(FakeContext):
        def get_remaining_time_in_millis(self):
            raise RuntimeError("context broke")

    try:
        lambda_module.handler({}, Boom())
    except RuntimeError:
        pass
    else:
        raise AssertionError("the handler must re-raise")
    failed = [e for e in lines() if e["message"] == "invocation failed"]
    assert failed and "context broke" in failed[0]["metadata"]["error"]
