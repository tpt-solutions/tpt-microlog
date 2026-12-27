# Batch worker image. Build: docker build -t my-node-worker .
# Run:   cat jobs.txt | docker run -i --env-file .env my-node-worker
FROM node:22-slim

ENV NODE_ENV=production

WORKDIR /app
COPY package.json *.tgz ./

# tpt-microlog is installed from npm by default. Before it is published, pack the
# package next to this Dockerfile (npm pack in tpt-microlog-wasm) and build with
#   --build-arg TPT_MICROLOG_TGZ=tpt-microlog-0.1.0.tgz
ARG TPT_MICROLOG_TGZ=
RUN if [ -n "$TPT_MICROLOG_TGZ" ]; then \
      npm install --omit=dev "./$TPT_MICROLOG_TGZ"; \
    else \
      npm install --omit=dev; \
    fi

COPY src ./src

USER 1000:1000
ENTRYPOINT ["node", "src/index.mjs"]
