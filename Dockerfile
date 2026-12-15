# syntax=docker/dockerfile:1

# ---- Frontend assets (Vite) ----
FROM node:24-slim AS frontend
COPY --from=oven/bun:1 /usr/local/bin/bun /usr/local/bin/bun
WORKDIR /app
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile
COPY tsconfig.json vite.config.ts components.json ./
COPY resources ./resources
COPY public ./public
RUN bun run build

# ---- Go binary ----
FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# ---- Runtime ----
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=backend /out/app ./app
COPY --from=frontend /app/public ./public
RUN mkdir -p storage/app/public storage/app/private storage/framework/sessions storage/logs \
    && chown -R app:app /app
USER app

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8000/up >/dev/null || exit 1

CMD ["./app"]
