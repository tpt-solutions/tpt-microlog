# Batch worker image. Build: docker build -t my-worker .
# Run:   cat jobs.txt | docker run -i --env-file .env my-worker
FROM python:3.12-slim

ENV PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1

WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt

COPY app ./app

# Console output by default; set TPT_LOG_BACKEND and friends at run time.
# The non-root user has no writable home directory, so the WAL goes under /tmp.
ENV TPT_LOG_BACKEND=console \
    TPT_LOG_WAL_DIR=/tmp/tpt-microlog-wal
USER 65534:65534
ENTRYPOINT ["python", "-m", "app"]
