#!/usr/bin/env bash
# Подаёт программе случайно испорченные данные: файлы базы, CSV, запросы
# расширения и адреса сайтов. Все цели сразу. Использование: fuzz.sh [секунд]
set -euo pipefail
cd "$(dirname "$0")/../.."
time="${1:-60}" log="$(mktemp -d)"; trap 'rm -rf "$log"' EXIT
pids=()
for t in vault/FuzzHeader vault/FuzzTamper bridge/FuzzMatch importer/FuzzParseCSV nativehost/FuzzRead; do
  go test "./internal/${t%/*}" -run '^$' -fuzz "^${t#*/}\$" -fuzztime "${time}s" -parallel 2 > "$log/${t#*/}" 2>&1 & pids+=($!)
done
bad=0; for p in "${pids[@]}"; do wait "$p" || bad=1; done
for f in "$log"/*; do
  if grep -q '^ok' "$f"; then echo "ok  $(basename "$f"): $(grep -o 'execs: [0-9]*' "$f" | tail -1)"; else cat "$f"; fi
done
exit $bad
