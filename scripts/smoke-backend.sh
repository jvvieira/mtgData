#!/usr/bin/env bash
set -euo pipefail
docker compose up -d --build backend
trap 'docker compose down' EXIT
for _ in $(seq 1 30); do
  if curl -fsS http://localhost:8081/api/health | grep -q '"status":"ok"'; then
    echo "backend ok"; exit 0
  fi
  sleep 1
done
echo "backend did not become healthy" >&2; exit 1
