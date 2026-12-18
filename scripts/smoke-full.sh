#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

docker compose up --build -d
trap 'docker compose down' EXIT

for i in $(seq 1 60); do
  if curl -fsS http://localhost:8080/api/health >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

curl -fsS http://localhost:8080/api/health >/dev/null
curl -fsS http://localhost:8080/ | grep -q '<div id="app">'
echo "full stack ok"
