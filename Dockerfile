# syntax=docker/dockerfile:1
# Multi-stage build for the rodentacoustics.ca single binary:
#   1. build the Vue SPA
#   2. embed it into the Go server (internal/web/dist)
#   3. run the static binary on alpine
# All Go deps are pure Go (glebarez/sqlite, pgx, chi, go-qrcode), so the
# binary is fully static with CGO disabled.

# ---- Stage 1: frontend ---------------------------------------------------
FROM node:22-alpine AS web
WORKDIR /build/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# ---- Stage 2: Go server ---------------------------------------------------
FROM golang:1.26-alpine AS api
WORKDIR /build/api
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
# Embed the freshly built SPA (replaces the placeholder internal/web/dist).
COPY --from=web /build/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

# ---- Stage 3: runtime -----------------------------------------------------
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 rodent
WORKDIR /app
COPY --from=api /server /app/server
# Uploads land in <cwd>/uploads (see internal/httpapi/files.go); the prod
# compose file mounts a named volume here.
RUN mkdir -p /app/uploads && chown rodent:rodent /app/uploads
USER rodent
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health >/dev/null || exit 1
ENTRYPOINT ["/app/server"]
