import json
import os
import tempfile

OUT = os.path.join(tempfile.mkdtemp(), "django.jsonl")
os.environ.update(
    TPT_LOG_BACKEND="file",
    TPT_LOG_FILE_PATH=OUT,
    TPT_LOG_WAL_ENABLED="false",
    TPT_LOG_FLUSH_INTERVAL_MS="50",
)

import app  # noqa: E402,F401  (configures Django settings on import)
import django  # noqa: E402
from django.test import Client  # noqa: E402

django.setup()

TRACEPARENT = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"


def entries():
    app.get_log().flush()
    with open(OUT, encoding="utf-8") as fh:
        return [json.loads(line) for line in fh if line.strip()]


def test_middleware_logs_requests_with_ids_and_trace_correlation():
    client = Client()
    r = client.get("/hello/ada", headers={"traceparent": TRACEPARENT, "x-request-id": "req-3"})
    assert r.status_code == 200 and r.json() == {"hello": "ada"}
    assert r["x-request-id"] == "req-3"
    by_message = {e["message"]: e for e in entries()}
    greeting, access = by_message["greeting"]["metadata"], by_message["request"]["metadata"]
    assert greeting["trace_id"] == "4bf92f3577b34da6a3ce929d0e0e4736"
    assert greeting["span_id"] == access["span_id"]
    assert access["request_id"] == "req-3" and access["status"] == 200


def test_unhandled_exceptions_are_logged():
    client = Client(raise_request_exception=False)
    assert client.get("/boom").status_code == 500
    errors = [e for e in entries() if e["message"] == "unhandled exception"]
    assert errors and "something broke" in errors[0]["metadata"]["error"]
