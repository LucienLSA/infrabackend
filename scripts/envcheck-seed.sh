#!/usr/bin/env bash
set -euo pipefail

# Seed envcheck-related mock data for frontend pages.
# Usage:
#   ./scripts/envcheck-seed.sh            # default count=30, append mode
#   ./scripts/envcheck-seed.sh 50         # count=50, append mode
#   ./scripts/envcheck-seed.sh 50 --drop  # reset then seed

COUNT="${1:-30}"
DROP_FLAG="${2:-}"

if [[ ! "$COUNT" =~ ^[0-9]+$ ]]; then
  echo "count must be a positive integer" >&2
  exit 1
fi

DROP_ARG=""
if [[ "$DROP_FLAG" == "--drop" ]]; then
  DROP_ARG="--drop"
fi

cd "$(dirname "$0")/.."

go run ./scripts/seed --modules=gpu,cpu,storage,serverlist,envcheck,connection,tasks --count="$COUNT" $DROP_ARG

echo "envcheck mock data seeded: count=$COUNT drop=${DROP_ARG:-false}"
