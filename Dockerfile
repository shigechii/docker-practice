# syntax=docker/dockerfile:1
FROM node:24-slim AS deps

# tree-kill (@nestjs/cli) が子プロセスを終了させるために必須
RUN apt-get update \
 && apt-get install -y --no-install-recommends procps \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci

# 開発用
FROM deps AS dev
COPY . .
CMD ["npm", "run", "start:dev"]
