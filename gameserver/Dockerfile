# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS web
WORKDIR /src/gameweb
ENV CI=true
ENV PNPM_HOME=/pnpm
ENV PATH=$PNPM_HOME:$PATH
ENV NODE_OPTIONS=--max-old-space-size=1536
RUN corepack enable && corepack prepare pnpm@10.32.0 --activate
COPY gameweb/package.json gameweb/pnpm-lock.yaml ./
RUN --mount=type=cache,id=pnpm-store-game,target=/pnpm/store \
    pnpm install --frozen-lockfile
COPY gameweb/ .
ENV VITE_CHAT_ORIGIN=https://im.clprince.top
RUN --mount=type=cache,id=gameweb-vite,target=/src/gameweb/node_modules/.vite \
    pnpm run build:docker

FROM golang:1.25-bookworm AS builder
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /src/gameserver
COPY --from=web /src/gameweb/dist/index.html /tmp/gameweb-ready.html
ENV GOMAXPROCS=1
COPY gameserver/go.mod gameserver/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY gameserver/ .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /gameserver ./cmd/gameserver

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /gameserver /app/gameserver
COPY --from=web /src/gameweb/dist /app/gameweb
ENV GAME_HTTP_ADDR=:8091
ENV GAME_WEB_DIST=/app/gameweb
EXPOSE 8091
CMD ["/app/gameserver"]
