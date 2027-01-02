#!/usr/bin/env bash
# Ищет известные уязвимости в Go и библиотеках (govulncheck) и опасные места
# в коде (gosec) для всех трёх систем.
set -euo pipefail
cd "$(dirname "$0")/../.."
bin="$(mktemp -d)"; trap 'rm -rf "$bin"' EXIT
GOBIN="$bin" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
GOBIN="$bin" go install github.com/securego/gosec/v2/cmd/gosec@v2.31.0
check() {
  local os=$1
  GOOS=$os "$bin/govulncheck" ./...
  # Выключены правила, которые здесь срабатывают всегда: G103 — вызовы системных
  # библиотек без cgo, G104 — ошибки при уборке, G304 — файл выбирает пользователь.
  # Остальные исключения отмечены в коде словом nosec с причиной.
  GOOS=$os "$bin/gosec" -quiet -exclude=G103,G104,G304 -exclude-dir=tests -exclude-dir=tools ./...
}
pids=()
for os in linux windows darwin; do check $os > "$bin/$os.log" 2>&1 & pids+=($!); done
bad=0; for p in "${pids[@]}"; do wait "$p" || bad=1; done
for os in linux windows darwin; do echo "== $os"; cat "$bin/$os.log"; done
[ "$bad" = 0 ] || exit 1
echo "ok  известных уязвимостей и неразобранных замечаний нет"
