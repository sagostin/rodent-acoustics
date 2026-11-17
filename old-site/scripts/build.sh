#!/bin/sh
# Build the Vue SPA, embed it into the Go binary (internal/web/dist), and
# produce the single deployable server binary.
set -e
cd "$(dirname "$0")/.."

(cd web && npm run build)
mkdir -p api/internal/web/dist
cp -R web/dist/ api/internal/web/dist/
(cd api && go build -o bin/server ./cmd/server)

echo "Built api/bin/server (SPA embedded)"
