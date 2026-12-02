# Cloud Run: website builder SPA (/website-builder/) + CMS (/cms-api) via syncserver (Go).
# Set SYNC_APP_ORIGIN on the portfolio Website service to this URL.

FROM node:22-bookworm-slim AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.24-bookworm AS gobuild
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /syncserver ./cmd/syncserver

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=frontend /app/dist /website-builder
COPY --from=gobuild /syncserver /usr/local/bin/syncserver
RUN mkdir -p /var/cms-layout

ENV PORT=8080 \
    APP_ROOT=/app \
    STATIC_ROOT=/website-builder \
    LAYOUT_PATH=/var/cms-layout/layout.json

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/syncserver"]