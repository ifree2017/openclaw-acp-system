#!/usr/bin/env bash
# Approve all pending ACP/operator devices on the gateway (run after gateway + agents start).
set -euo pipefail

list_out=$(docker exec openclaw-gateway openclaw devices list 2>/dev/null || true)
if ! echo "$list_out" | grep -q 'Pending'; then
  echo "No pending devices."
  exit 0
fi

# Parse Request IDs (UUIDs in the table)
ids=$(echo "$list_out" | grep -oE '[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}' || true)
count=0
for id in $ids; do
  [[ -z "$id" ]] && continue
  if docker exec openclaw-gateway openclaw devices approve "$id" 2>&1; then
    ((count++)) || true
  fi
done
echo "Approved $count device(s)."
