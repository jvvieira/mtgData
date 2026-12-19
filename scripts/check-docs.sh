#!/usr/bin/env bash
set -euo pipefail
for needle in "docker compose up" "MTGDATA_DIR" "want" "wish" "Credits" "Scryfall" "go test ./..." "npm test"; do
  grep -qi -- "$needle" README.md || { echo "README missing: $needle"; exit 1; }
done
echo "docs ok"
