"""tpt-microlog with Django: a middleware for access logs, ids and trace correlation.

A single-file Django project so the whole integration is visible. In a real
project put `LoggingMiddleware` in your own module and list it in MIDDLEWARE.

    pip install django tpt-microlog
    TPT_LOG_BACKEND=console python app.py runserver

The logger is created lazily on first use (`get_log()`), so it is built once per
worker process *after* a pre-forking server has forked (gunicorn, uWSGI).

Tested with Django's test client (see test_app.py).
"""

import sys
import time
import uuid

from django.conf import settings
from django.http import JsonResponse
from django.urls import path
from tpt_microlog import MicroLog

_log = None


def get_log() -> MicroLog:
    global _log
    if _log is None:
        _log = MicroLog()  # tpt-log.toml / TPT_LOG_*
    return _log


class LoggingMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        log = get_log()
        request_id = request.headers.get("x-request-id") or uuid.uuid4().hex[:12]
        request.request_id = request_id
        started = time.perf_counter()
        with log.trace_span(
            f"{request.method} {request.path}",
            traceparent=request.headers.get("traceparent"),
        ) as span:
            response = self.get_response(request)
            log.info(
                "request",
                request_id=request_id,
                method=request.method,
                path=request.path,
                status=response.status_code,
                ms=round((time.perf_counter() - started) * 1000, 2),
            )
        response["x-request-id"] = request_id
        response["traceparent"] = span.traceparent
        return response

    def process_exception(self, request, exception):
        get_log().error(
            "unhandled exception",
            request_id=getattr(request, "request_id", None),
            path=request.path,
            error=repr(exception),
        )
        return None  # let Django render its normal 500


def hello(request, name):
    get_log().info("greeting", name=name)
    return JsonResponse({"hello": name})


def boom(request):
    raise RuntimeError("something broke")


urlpatterns = [path("hello/<str:name>", hello), path("boom", boom)]

if not settings.configured:
    settings.configure(
        DEBUG=False,
        SECRET_KEY="example-only",
        ROOT_URLCONF=__name__,
        ALLOWED_HOSTS=["*"],
        MIDDLEWARE=[f"{__name__}.LoggingMiddleware"],
    )

if __name__ == "__main__":
    from django.core.management import execute_from_command_line

    execute_from_command_line(sys.argv)
