# syntax=docker/dockerfile:1

FROM node:24-bookworm-slim AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm pkg delete scripts.prepare && npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM golang:1.27-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
# Compile the dependencies in a layer of their own, which the registry cache
# reuses until go.mod or go.sum changes. Same flags as the build below.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
    go.laravel.com \
    go.laravel.com/auth \
    go.laravel.com/cache \
    go.laravel.com/config \
    go.laravel.com/console \
    go.laravel.com/date \
    go.laravel.com/db \
    go.laravel.com/db/sqlite \
    go.laravel.com/factory \
    go.laravel.com/hash \
    go.laravel.com/inertia \
    go.laravel.com/inspiring \
    go.laravel.com/mail \
    go.laravel.com/middleware \
    go.laravel.com/model \
    go.laravel.com/queue \
    go.laravel.com/rate \
    go.laravel.com/routing \
    go.laravel.com/schedule \
    go.laravel.com/schema \
    go.laravel.com/session \
    go.laravel.com/storage \
    go.laravel.com/urls \
    go.laravel.com/validation \
    go.laravel.com/validation/rule \
    go.laravel.com/web \
    golang.org/x/text/encoding/charmap \
    golang.org/x/text/unicode/norm
COPY . .
COPY --from=frontend /app/public/build ./public/build
# This layer changes on every commit: drop the compiler's cache so it is not uploaded.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /liquida . && \
    rm -rf /root/.cache/go-build

FROM debian:bookworm-slim
RUN apt-get update -qq && \
    apt-get install --no-install-recommends -y ca-certificates && \
    rm -rf /var/lib/apt/lists /var/cache/apt/archives && \
    groupadd --system --gid 1000 liquida && \
    useradd --uid 1000 --gid 1000 --create-home --shell /bin/sh liquida

WORKDIR /app
COPY --from=build /liquida ./liquida
COPY --from=frontend /app/public ./public
COPY --from=build /app/storage ./storage
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./docker-entrypoint.sh && chown -R liquida:liquida /app

ENV SERVER_HOST="0.0.0.0" \
    SERVER_PORT="8000"

USER liquida
EXPOSE 8000
ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["./liquida", "serve"]
