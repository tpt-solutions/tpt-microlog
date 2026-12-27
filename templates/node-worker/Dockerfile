# Batch worker image. Build: docker build -t my-node-worker .
# Run:   cat jobs.txt | docker run -i --env-file .env my-node-worker
FROM node:22-slim

ENV NODE_ENV=production

WORKDIR /app
COPY package.json ./
RUN npm install --omit=dev

COPY src ./src

USER 1000:1000
ENTRYPOINT ["node", "src/index.mjs"]
