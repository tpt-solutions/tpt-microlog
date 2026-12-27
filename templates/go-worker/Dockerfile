# Batch worker image. Build: docker build -t my-go-worker .
# Run:   cat jobs.txt | docker run -i --env-file .env my-go-worker
#
# The worker links the native tpt-microlog engine through cgo, so the build needs
# the Linux library. Until tpt-log-go is published, the build uses dev.mod and a
# local tpt-log-go/ folder in this directory (see README.md); pass the file in:
#   docker build --build-arg MODFILE=dev.mod -t my-go-worker .
# After publishing, drop the build-arg and go.mod resolves the module from the proxy.

FROM golang:1.22-bookworm AS build
ARG MODFILE=go.mod
WORKDIR /src
COPY . .
RUN CGO_ENABLED=1 go build -modfile="${MODFILE}" -trimpath -ldflags="-s -w" -o /out/my-worker .

FROM debian:bookworm-slim
COPY --from=build /out/my-worker /app/my-worker

# Console output by default; set TPT_LOG_BACKEND and friends at run time.
# The non-root user has no writable home directory, so the WAL goes under /tmp.
ENV TPT_LOG_BACKEND=console \
    TPT_LOG_WAL_DIR=/tmp/tpt-microlog-wal
USER 65534:65534
ENTRYPOINT ["/app/my-worker"]
