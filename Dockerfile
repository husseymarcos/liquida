# syntax=docker/dockerfile:1
# Liquida — Laravel for Go production image. Build with Kamal (config/deploy.yml)
# or by hand: docker build -t liquida .

# Frontend assets (Vite writes public/build)
FROM node:24-bookworm-slim AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Go binary (modernc SQLite is pure Go, so CGO stays off)
FROM golang:1.27-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /liquida .

# Runtime: binary + public/ + storage skeleton. The database and uploads
# live on the liquida_storage volume mounted over /app/storage.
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
